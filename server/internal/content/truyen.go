package content

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"sutraapp/server/internal/database"
	"sutraapp/server/internal/ids"
	"sutraapp/server/internal/outbox"
)

const (
	MaxDoanPerTruyen = 500
	MaxTruyenChars   = 200000
)

type Truyen struct {
	ID            bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Slug          string        `bson:"slug" json:"slug"`
	Ten           string        `bson:"ten" json:"ten"`
	NguonTrichDan string        `bson:"nguonTrichDan,omitempty" json:"nguonTrichDan,omitempty"`
	ChuDe         []string      `bson:"chuDe" json:"chuDe"`
	AnhBia        string        `bson:"anhBia,omitempty" json:"anhBia,omitempty"`
	TrangThai     string        `bson:"trangThai" json:"trangThai"`
	ThuTu         int           `bson:"thuTu" json:"thuTu"`
	XuatBanLuc    *time.Time    `bson:"xuatBanLuc,omitempty" json:"xuatBanLuc,omitempty"`
	PhienBan      int           `bson:"phienBan" json:"phienBan"`
	DaXoa         bool          `bson:"daXoa" json:"daXoa"`
	DeletedAt     *time.Time    `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt     time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt     time.Time     `bson:"updatedAt" json:"updatedAt"`
}

type TruyenInput struct {
	Ten           string
	Slug          string
	NguonTrichDan string
	ChuDe         []string
	AnhBia        string
	TrangThai     string
	ThuTu         int
	PhienBan      int
	Doan          []DoanInput
}

type TruyenDetail struct {
	Truyen
	Doan []Doan `json:"doan"`
}

type TruyenListItem struct {
	Truyen
	SoDoan int `json:"soDoan"`
}

type TruyenListFilter struct {
	Q         string
	ChuDe     string
	TrangThai string
	Page      int
	PageSize  int
}

type TruyenService struct {
	db        *database.DB
	coll      *mongo.Collection
	doanColl  *mongo.Collection
	redirects *SlugRedirectService
	queue     *outbox.Queue
}

func NewTruyenService(db *database.DB, q ...*outbox.Queue) *TruyenService {
	var queue *outbox.Queue
	if len(q) > 0 && q[0] != nil {
		queue = q[0]
	} else {
		queue = outbox.NewQueue(db)
	}
	return &TruyenService{
		db:        db,
		coll:      db.Collection(CollectionTruyen),
		doanColl:  db.Collection(CollectionDoan),
		redirects: NewSlugRedirectService(db),
		queue:     queue,
	}
}

func (s *TruyenService) EnsureIndexes(ctx context.Context) error {
	partialActive := bson.M{"daXoa": false}
	if _, err := s.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "slug", Value: 1}},
			Options: options.Index().SetName("slug_1").SetUnique(true).SetPartialFilterExpression(partialActive),
		},
		{
			Keys:    bson.D{{Key: "trangThai", Value: 1}, {Key: "xuatBanLuc", Value: -1}},
			Options: options.Index().SetName("trangThai_1_xuatBanLuc_-1"),
		},
		{
			Keys:    bson.D{{Key: "trangThai", Value: 1}, {Key: "thuTu", Value: 1}},
			Options: options.Index().SetName("trangThai_1_thuTu_1"),
		},
		{
			Keys:    bson.D{{Key: "trangThai", Value: 1}, {Key: "chuDe", Value: 1}},
			Options: options.Index().SetName("trangThai_1_chuDe_1"),
		},
	}); err != nil {
		return fmt.Errorf("tạo index truyen: %w", err)
	}
	if _, err := s.doanColl.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "truyenId", Value: 1}, {Key: "thuTu", Value: 1}},
			Options: options.Index().SetName("truyenId_1_thuTu_1").SetPartialFilterExpression(partialActive),
		},
	}); err != nil {
		return fmt.Errorf("tạo index doan cho truyen: %w", err)
	}
	return s.redirects.EnsureIndexes(ctx)
}

func cleanChuDeSlugs(raw []string) []string {
	out := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, item := range raw {
		slug := strings.TrimSpace(item)
		if slug == "" || seen[slug] {
			continue
		}
		seen[slug] = true
		out = append(out, slug)
	}
	return out
}

func validateTruyenChuDe(ctx context.Context, db *database.DB, raw []string) ([]string, error) {
	slugs := cleanChuDeSlugs(raw)
	if len(slugs) == 0 {
		return []string{}, nil
	}
	cur, err := db.Collection(CollectionChuDe).Find(ctx,
		bson.M{"slug": bson.M{"$in": slugs}, "daXoa": false},
		options.Find().SetProjection(bson.M{"slug": 1}))
	if err != nil {
		return nil, fmt.Errorf("kiểm tra Chủ đề của Truyện: %w", err)
	}
	defer cur.Close(ctx)
	var rows []struct {
		Slug string `bson:"slug"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("đọc Chủ đề của Truyện: %w", err)
	}
	exists := make(map[string]bool, len(rows))
	for _, r := range rows {
		exists[r.Slug] = true
	}
	var fields []FieldError
	for _, slug := range slugs {
		if !exists[slug] {
			fields = append(fields, fieldErr("chuDe", "NOT_FOUND", "Chủ đề %q không tồn tại.", slug))
		}
	}
	if len(fields) > 0 {
		return nil, validationErrors(fields...)
	}
	return slugs, nil
}

func validateTruyenDoans(doans []DoanInput) error {
	if len(doans) == 0 {
		return validationErr("doan", "REQUIRED", "Truyện cần ít nhất một Đoạn.")
	}
	if len(doans) > MaxDoanPerTruyen {
		return fmt.Errorf("%w: Truyện có %d Đoạn (tối đa %d)", ErrContentTooLarge, len(doans), MaxDoanPerTruyen)
	}
	total := 0
	for i, d := range doans {
		n := utf8.RuneCountInString(d.NoiDung)
		if n > MaxDoanChars {
			return fmt.Errorf("%w: doan[%d] vượt %d ký tự", ErrContentTooLarge, i, MaxDoanChars)
		}
		total += n
	}
	if total > MaxTruyenChars {
		return fmt.Errorf("%w: Truyện có tổng %d ký tự (tối đa %d)", ErrContentTooLarge, total, MaxTruyenChars)
	}
	return nil
}

func (s *TruyenService) enqueueTimKiem(ctx context.Context, id bson.ObjectID, hanhDong string) error {
	return enqueueSearchOutbox(ctx, s.queue, LoaiNoiDungTruyen, id, hanhDong)
}

func (s *TruyenService) Create(ctx context.Context, in TruyenInput) (TruyenDetail, error) {
	in.Ten = strings.TrimSpace(in.Ten)
	in.Slug = strings.TrimSpace(in.Slug)
	in.NguonTrichDan = strings.TrimSpace(in.NguonTrichDan)
	in.AnhBia = strings.TrimSpace(in.AnhBia)
	in.TrangThai = strings.TrimSpace(in.TrangThai)
	if in.TrangThai == "" {
		in.TrangThai = TrangThaiNhap
	}
	if in.Ten == "" {
		return TruyenDetail{}, validationErr("ten", "REQUIRED", "Tên Truyện không được để trống.")
	}
	if !validTrangThai(in.TrangThai) {
		return TruyenDetail{}, validationErr("trangThai", "INVALID_ENUM", "Trạng thái phải là Nhap, XuatBan hoặc LuuTru.")
	}
	chuDe, err := validateTruyenChuDe(ctx, s.db, in.ChuDe)
	if err != nil {
		return TruyenDetail{}, err
	}
	if err := validateTruyenDoans(in.Doan); err != nil {
		return TruyenDetail{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, in.Slug, in.Ten, bson.M{"daXoa": false}, "", nil)
	if err != nil {
		return TruyenDetail{}, err
	}

	now := time.Now().UTC()
	truyen := Truyen{
		ID:            bson.NewObjectID(),
		Slug:          slug,
		Ten:           in.Ten,
		NguonTrichDan: in.NguonTrichDan,
		ChuDe:         chuDe,
		AnhBia:        in.AnhBia,
		TrangThai:     in.TrangThai,
		ThuTu:         in.ThuTu,
		PhienBan:      1,
		DaXoa:         false,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if in.TrangThai == TrangThaiXuatBan {
		truyen.XuatBanLuc = &now
	}

	doans := make([]Doan, 0, len(in.Doan))
	seenIDs := make(map[string]bool, len(in.Doan))
	for i, dIn := range in.Doan {
		doanID := strings.TrimSpace(dIn.ID)
		if doanID == "" {
			generated, err := ids.NewULID()
			if err != nil {
				return TruyenDetail{}, fmt.Errorf("sinh ULID Đoạn: %w", err)
			}
			doanID = generated
		} else {
			if !ids.IsValidULID(doanID) {
				return TruyenDetail{}, validationErr("doan.id", "INVALID_ULID", "ID Đoạn phải là ULID hợp lệ.")
			}
			n, err := s.doanColl.CountDocuments(ctx, bson.M{"_id": doanID}, nil)
			if err != nil {
				return TruyenDetail{}, fmt.Errorf("kiểm tra ID Đoạn: %w", err)
			}
			if n > 0 {
				return TruyenDetail{}, fmt.Errorf("%w: Đoạn %s đã tồn tại", ErrConflict, doanID)
			}
		}
		if seenIDs[doanID] {
			return TruyenDetail{}, validationErr("doan.id", "DUPLICATE", "ID Đoạn bị trùng trong nội dung.")
		}
		seenIDs[doanID] = true
		doans = append(doans, Doan{
			ID:          doanID,
			LoaiNoiDung: LoaiNoiDungTruyen,
			TruyenID:    objectIDPtr(truyen.ID),
			ThuTu:       i + 1,
			NoiDung:     dIn.NoiDung,
			DaXoa:       false,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}

	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		if _, err := s.coll.InsertOne(txCtx, truyen); err != nil {
			return err
		}
		docs := make([]any, len(doans))
		for i := range doans {
			docs[i] = doans[i]
		}
		if _, err := s.doanColl.InsertMany(txCtx, docs); err != nil {
			return err
		}
		if err := s.redirects.DeleteBySlugCu(txCtx, LoaiNoiDungTruyen, truyen.Slug); err != nil {
			return err
		}
		if truyen.TrangThai == TrangThaiXuatBan {
			return s.enqueueTimKiem(txCtx, truyen.ID, HanhDongUpsert)
		}
		return nil
	})
	if err != nil {
		return TruyenDetail{}, fmt.Errorf("tạo Truyện: %w", err)
	}
	return s.GetDetail(ctx, truyen.ID)
}

func (s *TruyenService) Get(ctx context.Context, id bson.ObjectID) (Truyen, error) {
	var t Truyen
	err := s.coll.FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&t)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Truyen{}, ErrNotFound
	}
	if err != nil {
		return Truyen{}, fmt.Errorf("đọc Truyện: %w", err)
	}
	return t, nil
}

func (s *TruyenService) GetDetail(ctx context.Context, id bson.ObjectID) (TruyenDetail, error) {
	t, err := s.Get(ctx, id)
	if err != nil {
		return TruyenDetail{}, err
	}
	cur, err := s.doanColl.Find(ctx, bson.M{"truyenId": id, "daXoa": false},
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return TruyenDetail{}, fmt.Errorf("đọc Đoạn của Truyện: %w", err)
	}
	var doans []Doan
	if err := cur.All(ctx, &doans); err != nil {
		return TruyenDetail{}, fmt.Errorf("decode Đoạn của Truyện: %w", err)
	}
	if doans == nil {
		doans = []Doan{}
	}
	return TruyenDetail{Truyen: t, Doan: doans}, nil
}

func (s *TruyenService) List(ctx context.Context, f TruyenListFilter) ([]TruyenListItem, int64, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 20
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
	filter := bson.M{"daXoa": false}
	if st := strings.TrimSpace(f.TrangThai); st != "" {
		if !validTrangThai(st) {
			return nil, 0, validationErr("trangThai", "INVALID_ENUM", "Trạng thái lọc không hợp lệ.")
		}
		filter["trangThai"] = st
	}
	if chuDe := strings.TrimSpace(f.ChuDe); chuDe != "" {
		filter["chuDe"] = chuDe
	}
	if q := strings.TrimSpace(f.Q); q != "" {
		pattern := bson.M{"$regex": regexp.QuoteMeta(q), "$options": "i"}
		filter["$or"] = []bson.M{{"ten": pattern}, {"slug": pattern}}
	}
	total, err := s.coll.CountDocuments(ctx, filter, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("đếm Truyện: %w", err)
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}).
		SetSkip(int64((f.Page - 1) * f.PageSize)).
		SetLimit(int64(f.PageSize))
	cur, err := s.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("liệt kê Truyện: %w", err)
	}
	defer cur.Close(ctx)
	var rows []Truyen
	if err := cur.All(ctx, &rows); err != nil {
		return nil, 0, fmt.Errorf("đọc danh sách Truyện: %w", err)
	}
	items := make([]TruyenListItem, 0, len(rows))
	if len(rows) == 0 {
		return items, total, nil
	}
	idsList := make([]bson.ObjectID, len(rows))
	for i, r := range rows {
		idsList[i] = r.ID
	}
	counts := make(map[bson.ObjectID]int, len(rows))
	countCur, err := s.doanColl.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"truyenId": bson.M{"$in": idsList}, "daXoa": false}}},
		{{Key: "$group", Value: bson.M{"_id": "$truyenId", "n": bson.M{"$sum": 1}}}},
	})
	if err != nil {
		return nil, 0, fmt.Errorf("đếm Đoạn cho danh sách Truyện: %w", err)
	}
	var countRows []struct {
		ID bson.ObjectID `bson:"_id"`
		N  int           `bson:"n"`
	}
	if err := countCur.All(ctx, &countRows); err != nil {
		return nil, 0, fmt.Errorf("decode đếm Đoạn Truyện: %w", err)
	}
	for _, row := range countRows {
		counts[row.ID] = row.N
	}
	for _, r := range rows {
		if r.ChuDe == nil {
			r.ChuDe = []string{}
		}
		items = append(items, TruyenListItem{Truyen: r, SoDoan: counts[r.ID]})
	}
	return items, total, nil
}

func (s *TruyenService) Update(ctx context.Context, id bson.ObjectID, in TruyenInput) (TruyenDetail, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return TruyenDetail{}, err
	}
	if in.PhienBan != existing.PhienBan {
		return TruyenDetail{}, fmt.Errorf("%w: phienBan %d, hiện tại %d", ErrConflict, in.PhienBan, existing.PhienBan)
	}
	in.Ten = strings.TrimSpace(in.Ten)
	in.Slug = strings.TrimSpace(in.Slug)
	in.NguonTrichDan = strings.TrimSpace(in.NguonTrichDan)
	in.AnhBia = strings.TrimSpace(in.AnhBia)
	in.TrangThai = strings.TrimSpace(in.TrangThai)
	if in.TrangThai == "" {
		in.TrangThai = existing.TrangThai
	}
	if in.Ten == "" {
		return TruyenDetail{}, validationErr("ten", "REQUIRED", "Tên Truyện không được để trống.")
	}
	if !validTrangThai(in.TrangThai) {
		return TruyenDetail{}, validationErr("trangThai", "INVALID_ENUM", "Trạng thái phải là Nhap, XuatBan hoặc LuuTru.")
	}
	if in.TrangThai != existing.TrangThai && !ValidTransition(existing.TrangThai, in.TrangThai) {
		return TruyenDetail{}, validationErr("trangThai", "INVALID_TRANSITION",
			fmt.Sprintf("Không thể chuyển từ %s sang %s.", existing.TrangThai, in.TrangThai))
	}
	chuDe, err := validateTruyenChuDe(ctx, s.db, in.ChuDe)
	if err != nil {
		return TruyenDetail{}, err
	}
	if err := validateTruyenDoans(in.Doan); err != nil {
		return TruyenDetail{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, in.Slug, in.Ten, bson.M{"daXoa": false}, existing.Slug, &id)
	if err != nil {
		return TruyenDetail{}, err
	}

	exCur, err := s.doanColl.Find(ctx, bson.M{"truyenId": id, "daXoa": false})
	if err != nil {
		return TruyenDetail{}, fmt.Errorf("tải Đoạn hiện có của Truyện: %w", err)
	}
	var existingDoans []Doan
	if err := exCur.All(ctx, &existingDoans); err != nil {
		return TruyenDetail{}, fmt.Errorf("decode Đoạn hiện có của Truyện: %w", err)
	}
	existingByID := make(map[string]Doan, len(existingDoans))
	for _, d := range existingDoans {
		existingByID[d.ID] = d
	}

	now := time.Now().UTC()
	type doanUpdate struct {
		doc   Doan
		isNew bool
	}
	prepared := make([]doanUpdate, 0, len(in.Doan))
	keptIDs := make(map[string]bool, len(in.Doan))
	seenIDs := make(map[string]bool, len(in.Doan))
	for i, dIn := range in.Doan {
		doanID := strings.TrimSpace(dIn.ID)
		if doanID != "" {
			if !ids.IsValidULID(doanID) {
				return TruyenDetail{}, validationErr("doan.id", "INVALID_ULID", "ID Đoạn phải là ULID hợp lệ.")
			}
			if seenIDs[doanID] {
				return TruyenDetail{}, validationErr("doan.id", "DUPLICATE", "ID Đoạn bị trùng trong nội dung.")
			}
			old, ok := existingByID[doanID]
			if !ok {
				return TruyenDetail{}, validationErr("doan.id", "NOT_FOUND", "Đoạn cần giữ không thuộc Truyện này.")
			}
			seenIDs[doanID] = true
			keptIDs[doanID] = true
			updated := old
			updated.NoiDung = dIn.NoiDung
			updated.ThuTu = i + 1
			updated.UpdatedAt = now
			prepared = append(prepared, doanUpdate{doc: updated})
			continue
		}
		generated, err := ids.NewULID()
		if err != nil {
			return TruyenDetail{}, fmt.Errorf("sinh ULID Đoạn: %w", err)
		}
		seenIDs[generated] = true
		prepared = append(prepared, doanUpdate{
			doc: Doan{
				ID:          generated,
				LoaiNoiDung: LoaiNoiDungTruyen,
				TruyenID:    objectIDPtr(id),
				ThuTu:       i + 1,
				NoiDung:     dIn.NoiDung,
				DaXoa:       false,
				CreatedAt:   now,
				UpdatedAt:   now,
			},
			isNew: true,
		})
	}
	var staleIDs []string
	for oldID := range existingByID {
		if !keptIDs[oldID] {
			staleIDs = append(staleIDs, oldID)
		}
	}
	sort.Strings(staleIDs)

	newXuatBanLuc := existing.XuatBanLuc
	if existing.TrangThai != TrangThaiXuatBan && in.TrangThai == TrangThaiXuatBan {
		t := now
		newXuatBanLuc = &t
	}
	needOutbox := existing.TrangThai == TrangThaiXuatBan || in.TrangThai == TrangThaiXuatBan
	outboxAction := HanhDongUpsert
	if in.TrangThai != TrangThaiXuatBan {
		outboxAction = HanhDongDelete
	}
	newVersion := existing.PhienBan + 1

	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		res, err := s.coll.UpdateOne(txCtx,
			bson.M{"_id": id, "daXoa": false, "phienBan": existing.PhienBan},
			bson.M{"$set": bson.M{
				"slug":          slug,
				"ten":           in.Ten,
				"nguonTrichDan": in.NguonTrichDan,
				"chuDe":         chuDe,
				"anhBia":        in.AnhBia,
				"trangThai":     in.TrangThai,
				"thuTu":         in.ThuTu,
				"xuatBanLuc":    newXuatBanLuc,
				"phienBan":      newVersion,
				"updatedAt":     now,
			}},
		)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return fmt.Errorf("%w: Truyện đã bị thay đổi đồng thời", ErrConflict)
		}
		if slug != existing.Slug {
			if err := s.redirects.DeleteBySlugCu(txCtx, LoaiNoiDungTruyen, slug); err != nil {
				return err
			}
			if existing.TrangThai == TrangThaiXuatBan {
				if err := s.redirects.Record(txCtx, LoaiNoiDungTruyen, existing.Slug, id, slug); err != nil {
					return err
				}
			}
		}
		for _, pu := range prepared {
			if pu.isNew {
				if _, err := s.doanColl.InsertOne(txCtx, pu.doc); err != nil {
					return err
				}
				continue
			}
			if _, err := s.doanColl.UpdateOne(txCtx,
				bson.M{"_id": pu.doc.ID, "truyenId": id, "daXoa": false},
				bson.M{"$set": bson.M{"noiDung": pu.doc.NoiDung, "thuTu": pu.doc.ThuTu, "updatedAt": now}},
			); err != nil {
				return err
			}
		}
		if len(staleIDs) > 0 {
			if _, err := s.doanColl.UpdateMany(txCtx,
				bson.M{"_id": bson.M{"$in": staleIDs}, "truyenId": id, "daXoa": false},
				bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}},
			); err != nil {
				return err
			}
		}
		if needOutbox {
			return s.enqueueTimKiem(txCtx, id, outboxAction)
		}
		return nil
	})
	if err != nil {
		return TruyenDetail{}, fmt.Errorf("cập nhật Truyện: %w", err)
	}
	return s.GetDetail(ctx, id)
}

func (s *TruyenService) Delete(ctx context.Context, id bson.ObjectID) error {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		res, err := s.coll.UpdateOne(txCtx,
			bson.M{"_id": id, "daXoa": false, "phienBan": existing.PhienBan},
			bson.M{"$set": bson.M{
				"daXoa": true, "deletedAt": now, "phienBan": existing.PhienBan + 1, "updatedAt": now,
			}},
		)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return fmt.Errorf("%w: Truyện đã bị thay đổi đồng thời", ErrConflict)
		}
		if _, err := s.doanColl.UpdateMany(txCtx,
			bson.M{"truyenId": id, "daXoa": false},
			bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}},
		); err != nil {
			return err
		}
		return s.enqueueTimKiem(txCtx, id, HanhDongDelete)
	})
	if err != nil {
		return fmt.Errorf("xoá mềm Truyện: %w", err)
	}
	return nil
}
