package content

import (
	"context"
	"errors"
	"fmt"
	"regexp"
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
	TrangThaiNhap    = "Nhap"
	TrangThaiXuatBan = "XuatBan"
	TrangThaiLuuTru  = "LuuTru"
)

type Kinh struct {
	ID         bson.ObjectID   `bson:"_id,omitempty" json:"id"`
	Slug       string          `bson:"slug" json:"slug"`
	Ten        string          `bson:"ten" json:"ten"`
	BoID       bson.ObjectID   `bson:"boId" json:"boId"`
	NhomKinhID *bson.ObjectID  `bson:"nhomKinhId,omitempty" json:"nhomKinhId,omitempty"`
	NhanSoKinh string          `bson:"nhanSoKinh,omitempty" json:"nhanSoKinh,omitempty"`
	AnhBia     string          `bson:"anhBia,omitempty" json:"anhBia,omitempty"`
	TagIDs     []bson.ObjectID `bson:"tagIds" json:"tagIds"`
	TrangThai  string          `bson:"trangThai" json:"trangThai"`
	ThuTu      int             `bson:"thuTu" json:"thuTu"`
	XuatBanLuc *time.Time      `bson:"xuatBanLuc,omitempty" json:"xuatBanLuc,omitempty"`
	PhienBan   int             `bson:"phienBan" json:"phienBan"`
	DaXoa      bool            `bson:"daXoa" json:"daXoa"`
	DeletedAt  *time.Time      `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt  time.Time       `bson:"createdAt" json:"createdAt"`
	UpdatedAt  time.Time       `bson:"updatedAt" json:"updatedAt"`
}

type KinhInput struct {
	Ten        string
	Slug       string
	BoID       bson.ObjectID
	NhomKinhID *bson.ObjectID
	NhanSoKinh string
	AnhBia     string
	TagIDs     []bson.ObjectID
	TrangThai  string
	ThuTu      int
	PhienBan   int
	MucCons    []MucConInput
}

type KinhListFilter struct {
	Q         string
	HePhai    string
	Bo        string
	TrangThai string
	Tag       string
	Page      int
	PageSize  int
}

type KinhListItem struct {
	Kinh
	BoTen       string `json:"boTen"`
	HePhai      string `json:"hePhai"`
	MauTrinhBay string `json:"mauTrinhBay"`
	SoMucCon    int    `json:"soMucCon"`
}

type KinhDetail struct {
	Kinh
	MucCons        []MucConDetail `json:"mucCons"`
	NhomKinhToTien []NhomKinh     `json:"nhomKinhToTien"`
}

type KinhService struct {
	db        *database.DB
	coll      *mongo.Collection
	mucColl   *mongo.Collection
	doanColl  *mongo.Collection
	redirects *SlugRedirectService
	queue     *outbox.Queue
}

func NewKinhService(db *database.DB, q *outbox.Queue) *KinhService {
	if q == nil {
		q = outbox.NewQueue(db)
	}
	return &KinhService{
		db:        db,
		coll:      db.Collection(CollectionKinh),
		mucColl:   db.Collection(CollectionMucCon),
		doanColl:  db.Collection(CollectionDoan),
		redirects: NewSlugRedirectService(db),
		queue:     q,
	}
}

func (s *KinhService) EnsureIndexes(ctx context.Context) error {
	partialActive := bson.M{"daXoa": false}
	if _, err := s.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "slug", Value: 1}},
			Options: options.Index().SetName("slug_1").SetUnique(true).SetPartialFilterExpression(partialActive),
		},
		{
			Keys: bson.D{
				{Key: "trangThai", Value: 1}, {Key: "boId", Value: 1}, {Key: "nhomKinhId", Value: 1}, {Key: "thuTu", Value: 1},
			},
			Options: options.Index().SetName("trangThai_1_boId_1_nhomKinhId_1_thuTu_1").SetPartialFilterExpression(partialActive),
		},
		{
			Keys:    bson.D{{Key: "boId", Value: 1}, {Key: "nhomKinhId", Value: 1}, {Key: "thuTu", Value: 1}},
			Options: options.Index().SetName("boId_1_nhomKinhId_1_thuTu_1").SetPartialFilterExpression(partialActive),
		},
		{
			Keys:    bson.D{{Key: "trangThai", Value: 1}, {Key: "xuatBanLuc", Value: -1}},
			Options: options.Index().SetName("trangThai_1_xuatBanLuc_-1"),
		},
		{
			Keys:    bson.D{{Key: "tagIds", Value: 1}},
			Options: options.Index().SetName("tagIds_1").SetPartialFilterExpression(partialActive),
		},
	}); err != nil {
		return fmt.Errorf("tạo index kinh: %w", err)
	}
	if _, err := s.mucColl.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "kinhId", Value: 1}, {Key: "thuTu", Value: 1}},
			Options: options.Index().SetName("kinhId_1_thuTu_1").SetPartialFilterExpression(partialActive),
		},
		{
			Keys: bson.D{{Key: "kinhId", Value: 1}, {Key: "slug", Value: 1}},
			Options: options.Index().SetName("kinhId_1_slug_1").SetUnique(true).
				SetPartialFilterExpression(bson.M{"daXoa": false, "slug": bson.M{"$type": "string"}}),
		},
	}); err != nil {
		return fmt.Errorf("tạo index muc_con: %w", err)
	}
	if _, err := s.doanColl.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "mucConId", Value: 1}, {Key: "thuTu", Value: 1}},
			Options: options.Index().SetName("mucConId_1_thuTu_1").SetPartialFilterExpression(partialActive),
		},
		{
			Keys:    bson.D{{Key: "truyenId", Value: 1}, {Key: "thuTu", Value: 1}},
			Options: options.Index().SetName("truyenId_1_thuTu_1").SetPartialFilterExpression(partialActive),
		},
		{
			Keys:    bson.D{{Key: "kinhId", Value: 1}, {Key: "mucConId", Value: 1}},
			Options: options.Index().SetName("kinhId_1_mucConId_1").SetPartialFilterExpression(partialActive),
		},
	}); err != nil {
		return fmt.Errorf("tạo index doan: %w", err)
	}
	return s.redirects.EnsureIndexes(ctx)
}

func (s *KinhService) validateBo(ctx context.Context, boID bson.ObjectID) (Bo, error) {
	if boID.IsZero() {
		return Bo{}, validationErr("boId", "REQUIRED", "Thiếu Bộ.")
	}
	var bo Bo
	err := s.db.Collection(CollectionBo).FindOne(ctx, bson.M{"_id": boID, "daXoa": false}).Decode(&bo)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Bo{}, validationErr("boId", "NOT_FOUND", "Bộ không tồn tại.")
	}
	if err != nil {
		return Bo{}, fmt.Errorf("kiểm tra Bộ: %w", err)
	}
	return bo, nil
}

func (s *KinhService) validateNhomKinh(ctx context.Context, bo Bo, nhomID *bson.ObjectID) error {
	if nhomID == nil {
		return nil
	}
	if bo.MauTrinhBay != MauNamTongKinhRoi {
		return validationErr("nhomKinhId", "INVALID_TEMPLATE", "Chỉ Kinh thuộc Bộ Nam tông — Kinh rời mới có Nhóm kinh.")
	}
	var nk NhomKinh
	err := s.db.Collection(CollectionNhomKinh).FindOne(ctx, bson.M{"_id": *nhomID, "daXoa": false}).Decode(&nk)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return validationErr("nhomKinhId", "NOT_FOUND", "Nhóm kinh không tồn tại.")
	}
	if err != nil {
		return fmt.Errorf("kiểm tra Nhóm kinh: %w", err)
	}
	if nk.BoID != bo.ID {
		return validationErr("nhomKinhId", "CROSS_BO", "Nhóm kinh phải thuộc cùng Bộ với Kinh.")
	}
	return nil
}

func validTrangThai(status string) bool {
	return status == TrangThaiNhap || status == TrangThaiXuatBan || status == TrangThaiLuuTru
}

func validateKinhMucCons(mau string, mucCons []MucConInput) error {
	if len(mucCons) == 0 {
		return validationErr("mucCons", "REQUIRED", "Kinh cần ít nhất một mục con.")
	}
	if len(mucCons) > MaxMucConPerKinh {
		return fmt.Errorf("%w: Kinh có %d mục con (tối đa %d)", ErrContentTooLarge, len(mucCons), MaxMucConPerKinh)
	}
	var fields []FieldError
	toanVanCount := 0
	for i, mc := range mucCons {
		prefix := fmt.Sprintf("mucCons[%d]", i)
		ten := strings.TrimSpace(mc.Ten)
		if ten == "" {
			fields = append(fields, fieldErr(prefix+".ten", "REQUIRED", "Tên mục con không được để trống."))
		}
		switch mc.Loai {
		case LoaiPham, LoaiTungPham, LoaiToanVan:
		default:
			fields = append(fields, fieldErr(prefix+".loai", "INVALID_ENUM", "Loại mục con phải là Pham, TungPham hoặc ToanVan."))
		}
		switch mau {
		case MauDaiThua, MauNamTongTieuBo:
			if mc.Loai != LoaiPham {
				fields = append(fields, fieldErr(prefix+".loai", "INVALID_TEMPLATE", "Mẫu này chỉ cho phép Phẩm."))
			}
		case MauNamTongKinhRoi:
			if mc.Loai == LoaiPham {
				fields = append(fields, fieldErr(prefix+".loai", "INVALID_TEMPLATE", "Kinh Nam tông — Kinh rời chỉ cho phép Tụng phẩm hoặc Toàn văn."))
			}
			if mc.Loai == LoaiToanVan {
				toanVanCount++
				if strings.TrimSpace(mc.Slug) != "" {
					fields = append(fields, fieldErr(prefix+".slug", "INVALID_TEMPLATE", "Mục Toàn văn không có slug."))
				}
			}
		}
		if len(mc.Doan) > MaxDoanPerMucCon {
			return fmt.Errorf("%w: mục con có %d Đoạn (tối đa %d)", ErrContentTooLarge, len(mc.Doan), MaxDoanPerMucCon)
		}
		for j, d := range mc.Doan {
			if utf8.RuneCountInString(d.NoiDung) > MaxDoanChars {
				return fmt.Errorf("%w: %s.doan[%d] vượt %d ký tự", ErrContentTooLarge, prefix, j, MaxDoanChars)
			}
		}
	}
	if mau == MauNamTongKinhRoi && toanVanCount > 0 && len(mucCons) != 1 {
		fields = append(fields, fieldErr("mucCons", "INVALID_TEMPLATE", "Toàn văn phải là mục con duy nhất của Kinh."))
	}
	if len(fields) > 0 {
		return validationErrors(fields...)
	}
	return nil
}

func nonNilObjectIDs(in []bson.ObjectID) []bson.ObjectID {
	if len(in) == 0 {
		return []bson.ObjectID{}
	}
	out := make([]bson.ObjectID, len(in))
	copy(out, in)
	return out
}

func objectIDPtr(id bson.ObjectID) *bson.ObjectID {
	cp := id
	return &cp
}

func stringPtr(s string) *string {
	cp := s
	return &cp
}

type preparedMuc struct {
	mc    MucCon
	doans []Doan
}

func uniqueSlugInSet(base string, used map[string]bool) string {
	candidate := base
	for n := 2; used[candidate]; n++ {
		candidate = withSlugSuffix(base, n)
	}
	return candidate
}

func (s *KinhService) enqueueTimKiem(ctx context.Context, kinhID bson.ObjectID, hanhDong string) error {
	_, err := s.queue.Enqueue(ctx, outbox.LoaiTimKiem, map[string]any{
		"loaiNoiDung": "Kinh",
		"noiDungId":   kinhID.Hex(),
		"hanhDong":    hanhDong,
	})
	if err != nil {
		return fmt.Errorf("enqueue TimKiem Kinh: %w", err)
	}
	return nil
}

func (s *KinhService) Create(ctx context.Context, in KinhInput) (KinhDetail, error) {
	in.Ten = strings.TrimSpace(in.Ten)
	in.Slug = strings.TrimSpace(in.Slug)
	in.TrangThai = strings.TrimSpace(in.TrangThai)
	in.NhanSoKinh = strings.TrimSpace(in.NhanSoKinh)
	in.AnhBia = strings.TrimSpace(in.AnhBia)
	if in.TrangThai == "" {
		in.TrangThai = TrangThaiNhap
	}
	if in.Ten == "" {
		return KinhDetail{}, validationErr("ten", "REQUIRED", "Tên Kinh không được để trống.")
	}
	if !validTrangThai(in.TrangThai) {
		return KinhDetail{}, validationErr("trangThai", "INVALID_ENUM", "Trạng thái phải là Nhap, XuatBan hoặc LuuTru.")
	}
	bo, err := s.validateBo(ctx, in.BoID)
	if err != nil {
		return KinhDetail{}, err
	}
	if err := s.validateNhomKinh(ctx, bo, in.NhomKinhID); err != nil {
		return KinhDetail{}, err
	}
	if err := validateKinhMucCons(bo.MauTrinhBay, in.MucCons); err != nil {
		return KinhDetail{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, in.Slug, in.Ten, bson.M{"daXoa": false}, "", nil)
	if err != nil {
		return KinhDetail{}, err
	}

	now := time.Now().UTC()
	kinh := Kinh{
		ID:         bson.NewObjectID(),
		Slug:       slug,
		Ten:        in.Ten,
		BoID:       in.BoID,
		NhomKinhID: in.NhomKinhID,
		NhanSoKinh: in.NhanSoKinh,
		AnhBia:     in.AnhBia,
		TagIDs:     nonNilObjectIDs(in.TagIDs),
		TrangThai:  in.TrangThai,
		ThuTu:      in.ThuTu,
		PhienBan:   1,
		DaXoa:      false,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if in.TrangThai == TrangThaiXuatBan {
		kinh.XuatBanLuc = &now
	}

	usedSlugs := make(map[string]bool)
	usedDoanIDs := make(map[string]bool)
	prepared := make([]preparedMuc, 0, len(in.MucCons))
	kinhIDRef := objectIDPtr(kinh.ID)
	for _, mcIn := range in.MucCons {
		mcID := bson.NewObjectID()
		mc := MucCon{
			ID:        mcID,
			KinhID:    kinh.ID,
			Loai:      mcIn.Loai,
			Ten:       strings.TrimSpace(mcIn.Ten),
			NhanGhiDe: strings.TrimSpace(mcIn.NhanGhiDe),
			ThuTu:     mcIn.ThuTu,
			DaXoa:     false,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if mc.Loai != LoaiToanVan {
			raw := strings.TrimSpace(mcIn.Slug)
			if raw == "" {
				base := ids.Slugify(mc.Ten)
				if base == "" {
					return KinhDetail{}, validationErr("slug", "INVALID_SLUG", "Không thể sinh slug cho mục con; hãy nhập slug.")
				}
				raw = uniqueSlugInSet(base, usedSlugs)
			} else {
				if !ids.IsValidSlug(raw) {
					return KinhDetail{}, validationErr("slug", "INVALID_SLUG", "Slug mục con không hợp lệ.")
				}
				if usedSlugs[raw] {
					return KinhDetail{}, fmt.Errorf("%w: %s", ErrSlugTaken, raw)
				}
			}
			usedSlugs[raw] = true
			mc.Slug = stringPtr(raw)
		}
		pm := preparedMuc{mc: mc}
		for j, dIn := range mcIn.Doan {
			doanID := strings.TrimSpace(dIn.ID)
			if doanID == "" {
				generated, err := ids.NewULID()
				if err != nil {
					return KinhDetail{}, fmt.Errorf("sinh ULID Đoạn: %w", err)
				}
				doanID = generated
			} else {
				if !ids.IsValidULID(doanID) {
					return KinhDetail{}, validationErr("doan.id", "INVALID_ULID", "ID Đoạn phải là ULID hợp lệ.")
				}
				exists, err := s.doanColl.CountDocuments(ctx, bson.M{"_id": doanID}, nil)
				if err != nil {
					return KinhDetail{}, fmt.Errorf("kiểm tra ID Đoạn: %w", err)
				}
				if exists > 0 {
					return KinhDetail{}, fmt.Errorf("%w: Đoạn %s đã tồn tại", ErrConflict, doanID)
				}
			}
			if usedDoanIDs[doanID] {
				return KinhDetail{}, validationErr("doan.id", "DUPLICATE", "ID Đoạn bị trùng trong nội dung.")
			}
			usedDoanIDs[doanID] = true
			pm.doans = append(pm.doans, Doan{
				ID:          doanID,
				LoaiNoiDung: LoaiNoiDungKinh,
				KinhID:      kinhIDRef,
				MucConID:    objectIDPtr(mcID),
				ThuTu:       j + 1,
				NoiDung:     dIn.NoiDung,
				DaXoa:       false,
				CreatedAt:   now,
				UpdatedAt:   now,
			})
		}
		prepared = append(prepared, pm)
	}

	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		if _, err := s.coll.InsertOne(txCtx, kinh); err != nil {
			return err
		}
		for _, pm := range prepared {
			if _, err := s.mucColl.InsertOne(txCtx, pm.mc); err != nil {
				return err
			}
			if len(pm.doans) > 0 {
				docs := make([]any, len(pm.doans))
				for i := range pm.doans {
					docs[i] = pm.doans[i]
				}
				if _, err := s.doanColl.InsertMany(txCtx, docs); err != nil {
					return err
				}
			}
		}
		if err := s.redirects.DeleteBySlugCu(txCtx, LoaiNoiDungKinh, kinh.Slug); err != nil {
			return err
		}
		if kinh.TrangThai == TrangThaiXuatBan {
			if err := s.enqueueTimKiem(txCtx, kinh.ID, "Upsert"); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return KinhDetail{}, fmt.Errorf("tạo Kinh: %w", err)
	}
	return s.GetDetail(ctx, kinh.ID)
}

func (s *KinhService) Get(ctx context.Context, id bson.ObjectID) (Kinh, error) {
	var k Kinh
	err := s.coll.FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&k)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Kinh{}, ErrNotFound
	}
	if err != nil {
		return Kinh{}, fmt.Errorf("đọc Kinh: %w", err)
	}
	return k, nil
}

func (s *KinhService) GetDetail(ctx context.Context, id bson.ObjectID) (KinhDetail, error) {
	k, err := s.Get(ctx, id)
	if err != nil {
		return KinhDetail{}, err
	}
	cur, err := s.mucColl.Find(ctx, bson.M{"kinhId": id, "daXoa": false},
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return KinhDetail{}, fmt.Errorf("đọc mục con: %w", err)
	}
	var mucCons []MucCon
	if err := cur.All(ctx, &mucCons); err != nil {
		return KinhDetail{}, fmt.Errorf("decode mục con: %w", err)
	}
	details := make([]MucConDetail, len(mucCons))
	indexByID := make(map[bson.ObjectID]int, len(mucCons))
	for i, mc := range mucCons {
		details[i] = MucConDetail{MucCon: mc, Doan: []Doan{}}
		indexByID[mc.ID] = i
	}
	if len(mucCons) > 0 {
		mucIDs := make([]bson.ObjectID, len(mucCons))
		for i, mc := range mucCons {
			mucIDs[i] = mc.ID
		}
		dcur, err := s.doanColl.Find(ctx, bson.M{"kinhId": id, "mucConId": bson.M{"$in": mucIDs}, "daXoa": false},
			options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
		if err != nil {
			return KinhDetail{}, fmt.Errorf("đọc Đoạn: %w", err)
		}
		var doans []Doan
		if err := dcur.All(ctx, &doans); err != nil {
			return KinhDetail{}, fmt.Errorf("decode Đoạn: %w", err)
		}
		for _, d := range doans {
			if d.MucConID == nil {
				continue
			}
			if idx, ok := indexByID[*d.MucConID]; ok {
				details[idx].Doan = append(details[idx].Doan, d)
			}
		}
	}
	path := make([]NhomKinh, 0)
	if k.NhomKinhID != nil {
		p, err := NewNhomKinhService(s.db).Breadcrumb(ctx, *k.NhomKinhID)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return KinhDetail{}, err
		}
		if err == nil {
			path = p
		}
	}
	return KinhDetail{Kinh: k, MucCons: details, NhomKinhToTien: path}, nil
}

// List trả danh sách Kinh admin theo lọc/tìm kiếm/phân trang (chỉ Kinh chưa xoá mềm).
func (s *KinhService) List(ctx context.Context, f KinhListFilter) ([]KinhListItem, int64, error) {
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
	if f.TrangThai != "" {
		if !validTrangThai(f.TrangThai) {
			return nil, 0, validationErr("trangThai", "INVALID_ENUM", "Trạng thái lọc không hợp lệ.")
		}
		filter["trangThai"] = f.TrangThai
	}
	if q := strings.TrimSpace(f.Q); q != "" {
		pattern := bson.M{"$regex": regexp.QuoteMeta(q), "$options": "i"}
		filter["$or"] = []bson.M{{"ten": pattern}, {"slug": pattern}}
	}
	if f.HePhai != "" {
		if f.HePhai != HePhaiDaiThua && f.HePhai != HePhaiNamTong {
			return nil, 0, validationErr("hePhai", "INVALID_ENUM", "Hệ phái lọc không hợp lệ.")
		}
		cur, err := s.db.Collection(CollectionBo).Find(ctx, bson.M{"hePhai": f.HePhai, "daXoa": false})
		if err != nil {
			return nil, 0, fmt.Errorf("lọc Bộ theo Hệ phái: %w", err)
		}
		var bos []Bo
		if err := cur.All(ctx, &bos); err != nil {
			return nil, 0, err
		}
		if len(bos) == 0 {
			return []KinhListItem{}, 0, nil
		}
		ids := make([]bson.ObjectID, len(bos))
		for i, b := range bos {
			ids[i] = b.ID
		}
		filter["boId"] = bson.M{"$in": ids}
	}
	if bo := strings.TrimSpace(f.Bo); bo != "" {
		var boID bson.ObjectID
		if id, err := bson.ObjectIDFromHex(bo); err == nil {
			boID = id
		} else {
			var b Bo
			if err := s.db.Collection(CollectionBo).FindOne(ctx, bson.M{"slug": bo, "daXoa": false}).Decode(&b); errors.Is(err, mongo.ErrNoDocuments) {
				return []KinhListItem{}, 0, nil
			} else if err != nil {
				return nil, 0, fmt.Errorf("tìm Bộ theo slug: %w", err)
			}
			boID = b.ID
		}
		filter["boId"] = boID
	}
	if tag := strings.TrimSpace(f.Tag); tag != "" {
		var tagID bson.ObjectID
		if id, err := bson.ObjectIDFromHex(tag); err == nil {
			tagID = id
		} else {
			var t struct {
				ID bson.ObjectID `bson:"_id"`
			}
			if err := s.db.Collection("tag").FindOne(ctx, bson.M{"slug": tag, "daXoa": false}).Decode(&t); errors.Is(err, mongo.ErrNoDocuments) {
				return []KinhListItem{}, 0, nil
			} else if err != nil {
				return nil, 0, fmt.Errorf("tìm Tag theo slug: %w", err)
			}
			tagID = t.ID
		}
		filter["tagIds"] = tagID
	}

	total, err := s.coll.CountDocuments(ctx, filter, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("đếm Kinh: %w", err)
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}).
		SetSkip(int64((f.Page - 1) * f.PageSize)).
		SetLimit(int64(f.PageSize))
	cur, err := s.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("liệt kê Kinh: %w", err)
	}
	defer cur.Close(ctx)
	var kins []Kinh
	if err := cur.All(ctx, &kins); err != nil {
		return nil, 0, fmt.Errorf("đọc danh sách Kinh: %w", err)
	}
	items := make([]KinhListItem, 0, len(kins))
	if len(kins) == 0 {
		return items, total, nil
	}

	boIDs := make([]bson.ObjectID, 0, len(kins))
	kinhIDs := make([]bson.ObjectID, 0, len(kins))
	seenBo := make(map[bson.ObjectID]bool)
	for _, k := range kins {
		kinhIDs = append(kinhIDs, k.ID)
		if !seenBo[k.BoID] {
			seenBo[k.BoID] = true
			boIDs = append(boIDs, k.BoID)
		}
	}
	boMap := make(map[bson.ObjectID]Bo, len(boIDs))
	bcur, err := s.db.Collection(CollectionBo).Find(ctx, bson.M{"_id": bson.M{"$in": boIDs}})
	if err != nil {
		return nil, 0, fmt.Errorf("đọc Bộ cho danh sách: %w", err)
	}
	var bos []Bo
	if err := bcur.All(ctx, &bos); err != nil {
		return nil, 0, err
	}
	for _, b := range bos {
		boMap[b.ID] = b
	}
	mucCounts := make(map[bson.ObjectID]int)
	mcur, err := s.mucColl.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"kinhId": bson.M{"$in": kinhIDs}, "daXoa": false}}},
		{{Key: "$group", Value: bson.M{"_id": "$kinhId", "n": bson.M{"$sum": 1}}}},
	})
	if err != nil {
		return nil, 0, fmt.Errorf("đếm mục con cho danh sách: %w", err)
	}
	var countRows []struct {
		ID bson.ObjectID `bson:"_id"`
		N  int           `bson:"n"`
	}
	if err := mcur.All(ctx, &countRows); err != nil {
		return nil, 0, err
	}
	for _, row := range countRows {
		mucCounts[row.ID] = row.N
	}

	for _, k := range kins {
		bo := boMap[k.BoID]
		items = append(items, KinhListItem{
			Kinh:        k,
			BoTen:       bo.Ten,
			HePhai:      bo.HePhai,
			MauTrinhBay: bo.MauTrinhBay,
			SoMucCon:    mucCounts[k.ID],
		})
	}
	return items, total, nil
}

func (s *KinhService) Update(ctx context.Context, id bson.ObjectID, in KinhInput) (KinhDetail, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return KinhDetail{}, err
	}
	if in.PhienBan != existing.PhienBan {
		return KinhDetail{}, fmt.Errorf("%w: phienBan %d, hiện tại %d", ErrConflict, in.PhienBan, existing.PhienBan)
	}
	in.Ten = strings.TrimSpace(in.Ten)
	in.Slug = strings.TrimSpace(in.Slug)
	in.TrangThai = strings.TrimSpace(in.TrangThai)
	in.NhanSoKinh = strings.TrimSpace(in.NhanSoKinh)
	in.AnhBia = strings.TrimSpace(in.AnhBia)
	if in.TrangThai == "" {
		in.TrangThai = existing.TrangThai
	}
	if in.Ten == "" {
		return KinhDetail{}, validationErr("ten", "REQUIRED", "Tên Kinh không được để trống.")
	}
	if !validTrangThai(in.TrangThai) {
		return KinhDetail{}, validationErr("trangThai", "INVALID_ENUM", "Trạng thái phải là Nhap, XuatBan hoặc LuuTru.")
	}
	if in.BoID.IsZero() {
		in.BoID = existing.BoID
	}
	bo, err := s.validateBo(ctx, in.BoID)
	if err != nil {
		return KinhDetail{}, err
	}
	if err := s.validateNhomKinh(ctx, bo, in.NhomKinhID); err != nil {
		return KinhDetail{}, err
	}
	if err := validateKinhMucCons(bo.MauTrinhBay, in.MucCons); err != nil {
		return KinhDetail{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, in.Slug, in.Ten, bson.M{"daXoa": false}, existing.Slug, &id)
	if err != nil {
		return KinhDetail{}, err
	}

	// Nạp mục con & Đoạn active hiện có của Kinh.
	exMucCur, err := s.mucColl.Find(ctx, bson.M{"kinhId": id, "daXoa": false})
	if err != nil {
		return KinhDetail{}, fmt.Errorf("tải mục con hiện có: %w", err)
	}
	var existingMuc []MucCon
	if err := exMucCur.All(ctx, &existingMuc); err != nil {
		return KinhDetail{}, fmt.Errorf("decode mục con hiện có: %w", err)
	}
	existingMucByID := make(map[bson.ObjectID]MucCon, len(existingMuc))
	for _, mc := range existingMuc {
		existingMucByID[mc.ID] = mc
	}
	exDoanCur, err := s.doanColl.Find(ctx, bson.M{"kinhId": id, "daXoa": false})
	if err != nil {
		return KinhDetail{}, fmt.Errorf("tải Đoạn hiện có: %w", err)
	}
	var existingDoan []Doan
	if err := exDoanCur.All(ctx, &existingDoan); err != nil {
		return KinhDetail{}, fmt.Errorf("decode Đoạn hiện có: %w", err)
	}
	existingDoanByID := make(map[string]Doan, len(existingDoan))
	for _, d := range existingDoan {
		existingDoanByID[d.ID] = d
	}

	now := time.Now().UTC()
	inputMucIDs := make(map[bson.ObjectID]bool)
	usedSlugs := make(map[string]bool)
	for _, mc := range existingMuc {
		inputIn := false
		for _, inMC := range in.MucCons {
			if !inMC.ID.IsZero() && inMC.ID == mc.ID {
				inputIn = true
				break
			}
		}
		if !inputIn && mc.Slug != nil {
			usedSlugs[*mc.Slug] = true
		}
	}

	type preparedUpdate struct {
		mc      MucCon
		isNew   bool
		doanUpd []Doan
		doanNew []Doan
	}
	prepared := make([]preparedUpdate, 0, len(in.MucCons))
	keptDoanIDs := make(map[string]bool)
	seenDoanIDs := make(map[string]bool)

	for _, mcIn := range in.MucCons {
		if !mcIn.ID.IsZero() {
			if inputMucIDs[mcIn.ID] {
				return KinhDetail{}, validationErr("mucCons.id", "DUPLICATE", "Mục con bị trùng ID.")
			}
			if _, ok := existingMucByID[mcIn.ID]; !ok {
				return KinhDetail{}, validationErr("mucCons.id", "NOT_FOUND", "Mục con cần cập nhật không thuộc Kinh này.")
			}
			inputMucIDs[mcIn.ID] = true
		}
		mc := MucCon{
			ID:        mcIn.ID,
			KinhID:    id,
			Loai:      mcIn.Loai,
			Ten:       strings.TrimSpace(mcIn.Ten),
			NhanGhiDe: strings.TrimSpace(mcIn.NhanGhiDe),
			ThuTu:     mcIn.ThuTu,
			DaXoa:     false,
			UpdatedAt: now,
		}
		pu := preparedUpdate{}
		if mc.ID.IsZero() {
			mc.ID = bson.NewObjectID()
			mc.CreatedAt = now
			pu.isNew = true
		} else {
			old := existingMucByID[mc.ID]
			mc.CreatedAt = old.CreatedAt
		}
		if mc.Loai != LoaiToanVan {
			raw := strings.TrimSpace(mcIn.Slug)
			if raw == "" {
				if !mcIn.ID.IsZero() && existingMucByID[mcIn.ID].Slug != nil {
					raw = *existingMucByID[mcIn.ID].Slug
				} else {
					base := ids.Slugify(mc.Ten)
					if base == "" {
						return KinhDetail{}, validationErr("slug", "INVALID_SLUG", "Không thể sinh slug cho mục con; hãy nhập slug.")
					}
					raw = uniqueSlugInSet(base, usedSlugs)
				}
			} else {
				if !ids.IsValidSlug(raw) {
					return KinhDetail{}, validationErr("slug", "INVALID_SLUG", "Slug mục con không hợp lệ.")
				}
				if usedSlugs[raw] {
					return KinhDetail{}, fmt.Errorf("%w: %s", ErrSlugTaken, raw)
				}
			}
			usedSlugs[raw] = true
			mc.Slug = stringPtr(raw)
		}
		pu.mc = mc
		doanThuTu := 0
		for _, dIn := range mcIn.Doan {
			doanThuTu++
			doanID := strings.TrimSpace(dIn.ID)
			if doanID != "" {
				if !ids.IsValidULID(doanID) {
					return KinhDetail{}, validationErr("doan.id", "INVALID_ULID", "ID Đoạn phải là ULID hợp lệ.")
				}
				if seenDoanIDs[doanID] {
					return KinhDetail{}, validationErr("doan.id", "DUPLICATE", "ID Đoạn bị trùng trong nội dung.")
				}
				old, ok := existingDoanByID[doanID]
				if !ok || mc.ID.IsZero() || old.MucConID == nil || *old.MucConID != mc.ID {
					return KinhDetail{}, validationErr("doan.id", "NOT_FOUND", "Đoạn cần giữ không thuộc mục con này của Kinh.")
				}
				seenDoanIDs[doanID] = true
				keptDoanIDs[doanID] = true
				updated := old
				updated.NoiDung = dIn.NoiDung
				updated.ThuTu = doanThuTu
				updated.UpdatedAt = now
				pu.doanUpd = append(pu.doanUpd, updated)
			} else {
				generated, err := ids.NewULID()
				if err != nil {
					return KinhDetail{}, fmt.Errorf("sinh ULID Đoạn: %w", err)
				}
				seenDoanIDs[generated] = true
				pu.doanNew = append(pu.doanNew, Doan{
					ID:          generated,
					LoaiNoiDung: LoaiNoiDungKinh,
					KinhID:      objectIDPtr(id),
					MucConID:    objectIDPtr(mc.ID),
					ThuTu:       doanThuTu,
					NoiDung:     dIn.NoiDung,
					DaXoa:       false,
					CreatedAt:   now,
					UpdatedAt:   now,
				})
			}
		}
		prepared = append(prepared, pu)
	}

	var removedMucIDs []bson.ObjectID
	for mcID := range existingMucByID {
		if !inputMucIDs[mcID] {
			removedMucIDs = append(removedMucIDs, mcID)
		}
	}
	var staleDoanIDs []string
	for idStr := range existingDoanByID {
		if !keptDoanIDs[idStr] {
			staleDoanIDs = append(staleDoanIDs, idStr)
		}
	}

	newVersion := existing.PhienBan + 1
	newXuatBanLuc := existing.XuatBanLuc
	if existing.TrangThai != TrangThaiXuatBan && in.TrangThai == TrangThaiXuatBan {
		t := now
		newXuatBanLuc = &t
	}
	needOutbox := existing.TrangThai == TrangThaiXuatBan || in.TrangThai == TrangThaiXuatBan
	outboxAction := "Upsert"
	if in.TrangThai != TrangThaiXuatBan {
		outboxAction = "Delete"
	}

	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		set := bson.M{
			"slug":       slug,
			"ten":        in.Ten,
			"boId":       in.BoID,
			"nhomKinhId": in.NhomKinhID,
			"nhanSoKinh": in.NhanSoKinh,
			"anhBia":     in.AnhBia,
			"tagIds":     nonNilObjectIDs(in.TagIDs),
			"trangThai":  in.TrangThai,
			"thuTu":      in.ThuTu,
			"xuatBanLuc": newXuatBanLuc,
			"phienBan":   newVersion,
			"updatedAt":  now,
		}
		res, err := s.coll.UpdateOne(txCtx,
			bson.M{"_id": id, "daXoa": false, "phienBan": existing.PhienBan},
			bson.M{"$set": set},
		)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return fmt.Errorf("%w: Kinh đã bị thay đổi đồng thời", ErrConflict)
		}

		if slug != existing.Slug {
			if err := s.redirects.DeleteBySlugCu(txCtx, LoaiNoiDungKinh, slug); err != nil {
				return err
			}
			if existing.TrangThai == TrangThaiXuatBan {
				if err := s.redirects.Record(txCtx, LoaiNoiDungKinh, existing.Slug, id, slug); err != nil {
					return err
				}
			}
		}

		for _, pu := range prepared {
			if pu.isNew {
				if _, err := s.mucColl.InsertOne(txCtx, pu.mc); err != nil {
					return err
				}
			} else {
				mcSet := bson.M{
					"loai":      pu.mc.Loai,
					"ten":       pu.mc.Ten,
					"nhanGhiDe": pu.mc.NhanGhiDe,
					"thuTu":     pu.mc.ThuTu,
					"updatedAt": now,
				}
				updateDoc := bson.M{"$set": mcSet}
				if pu.mc.Slug == nil {
					updateDoc["$unset"] = bson.M{"slug": ""}
				} else {
					mcSet["slug"] = *pu.mc.Slug
				}
				if _, err := s.mucColl.UpdateOne(txCtx, bson.M{"_id": pu.mc.ID, "kinhId": id, "daXoa": false}, updateDoc); err != nil {
					return err
				}
			}
			for _, d := range pu.doanUpd {
				if _, err := s.doanColl.UpdateOne(txCtx,
					bson.M{"_id": d.ID, "kinhId": id, "daXoa": false},
					bson.M{"$set": bson.M{"noiDung": d.NoiDung, "thuTu": d.ThuTu, "updatedAt": now}},
				); err != nil {
					return err
				}
			}
			if len(pu.doanNew) > 0 {
				docs := make([]any, len(pu.doanNew))
				for i := range pu.doanNew {
					docs[i] = pu.doanNew[i]
				}
				if _, err := s.doanColl.InsertMany(txCtx, docs); err != nil {
					return err
				}
			}
		}
		if len(removedMucIDs) > 0 {
			if _, err := s.mucColl.UpdateMany(txCtx,
				bson.M{"_id": bson.M{"$in": removedMucIDs}, "kinhId": id, "daXoa": false},
				bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}},
			); err != nil {
				return err
			}
		}
		if len(staleDoanIDs) > 0 {
			if _, err := s.doanColl.UpdateMany(txCtx,
				bson.M{"_id": bson.M{"$in": staleDoanIDs}, "kinhId": id, "daXoa": false},
				bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}},
			); err != nil {
				return err
			}
		}
		if needOutbox {
			if err := s.enqueueTimKiem(txCtx, id, outboxAction); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return KinhDetail{}, err
		}
		var ve *ValidationError
		if errors.As(err, &ve) || errors.Is(err, ErrSlugTaken) || errors.Is(err, ErrContentTooLarge) {
			return KinhDetail{}, err
		}
		return KinhDetail{}, fmt.Errorf("cập nhật Kinh: %w", err)
	}
	return s.GetDetail(ctx, id)
}

func (s *KinhService) Delete(ctx context.Context, id bson.ObjectID) error {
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
			return fmt.Errorf("%w: Kinh đã bị thay đổi đồng thời", ErrConflict)
		}
		if _, err := s.mucColl.UpdateMany(txCtx,
			bson.M{"kinhId": id, "daXoa": false},
			bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}},
		); err != nil {
			return err
		}
		if _, err := s.doanColl.UpdateMany(txCtx,
			bson.M{"kinhId": id, "daXoa": false},
			bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}},
		); err != nil {
			return err
		}
		return s.enqueueTimKiem(txCtx, id, "Delete")
	})
	if err != nil {
		return fmt.Errorf("xoá mềm Kinh: %w", err)
	}
	return nil
}
