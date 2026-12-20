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
	"sutraapp/server/internal/outbox"
)

const (
	LoaiChuThanChu  = "ThanChu"
	LoaiChuDaLaNi   = "DaLaNi"
	LoaiChuChanNgon = "ChanNgon"

	MaxSoLanGoiY = 100000
)

type ThanChu struct {
	ID             bson.ObjectID   `bson:"_id,omitempty" json:"id"`
	Slug           string          `bson:"slug" json:"slug"`
	Ten            string          `bson:"ten" json:"ten"`
	LoaiChu        string          `bson:"loaiChu" json:"loaiChu"`
	LoiChu         string          `bson:"loiChu" json:"loiChu"`
	YNghiaCongDung string          `bson:"yNghiaCongDung" json:"yNghiaCongDung"`
	CachTung       string          `bson:"cachTung" json:"cachTung"`
	SoLanGoiY      int             `bson:"soLanGoiY" json:"soLanGoiY"`
	Nguon          string          `bson:"nguon" json:"nguon"`
	KinhLienQuanID *bson.ObjectID  `bson:"kinhLienQuanId,omitempty" json:"kinhLienQuanId,omitempty"`
	TagIDs         []bson.ObjectID `bson:"tagIds" json:"tagIds"`
	AnhBia         string          `bson:"anhBia,omitempty" json:"anhBia,omitempty"`
	TrangThai      string          `bson:"trangThai" json:"trangThai"`
	ThuTu          int             `bson:"thuTu" json:"thuTu"`
	XuatBanLuc     *time.Time      `bson:"xuatBanLuc,omitempty" json:"xuatBanLuc,omitempty"`
	PhienBan       int             `bson:"phienBan" json:"phienBan"`
	DaXoa          bool            `bson:"daXoa" json:"daXoa"`
	DeletedAt      *time.Time      `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt      time.Time       `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time       `bson:"updatedAt" json:"updatedAt"`
}

type ThanChuInput struct {
	Ten            string
	Slug           string
	LoaiChu        string
	LoiChu         string
	YNghiaCongDung string
	CachTung       string
	SoLanGoiY      int
	Nguon          string
	KinhLienQuanID *bson.ObjectID
	TagIDs         []bson.ObjectID
	AnhBia         string
	TrangThai      string
	ThuTu          int
	PhienBan       int
}

type KinhLienQuanSummary struct {
	ID     bson.ObjectID `json:"id"`
	Slug   string        `json:"slug"`
	Ten    string        `json:"ten"`
	AnhBia string        `json:"anhBia,omitempty"`
}

// ThanChuDetail kèm Kinh liên quan chỉ khi Kinh đó đang Xuất bản và chưa xoá.
type ThanChuDetail struct {
	ThanChu
	KinhLienQuan *KinhLienQuanSummary `json:"kinhLienQuan,omitempty"`
}

type ThanChuListFilter struct {
	Q         string
	LoaiChu   string
	Tag       string
	TrangThai string
	Page      int
	PageSize  int
}

type ThanChuService struct {
	db        *database.DB
	coll      *mongo.Collection
	redirects *SlugRedirectService
	queue     *outbox.Queue
}

func NewThanChuService(db *database.DB, q ...*outbox.Queue) *ThanChuService {
	var queue *outbox.Queue
	if len(q) > 0 && q[0] != nil {
		queue = q[0]
	} else {
		queue = outbox.NewQueue(db)
	}
	return &ThanChuService{
		db:        db,
		coll:      db.Collection(CollectionThanChu),
		redirects: NewSlugRedirectService(db),
		queue:     queue,
	}
}

func (s *ThanChuService) EnsureIndexes(ctx context.Context) error {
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
			Keys:    bson.D{{Key: "loaiChu", Value: 1}, {Key: "trangThai", Value: 1}},
			Options: options.Index().SetName("loaiChu_1_trangThai_1"),
		},
		{
			Keys:    bson.D{{Key: "tagIds", Value: 1}},
			Options: options.Index().SetName("tagIds_1").SetPartialFilterExpression(partialActive),
		},
		{
			Keys:    bson.D{{Key: "kinhLienQuanId", Value: 1}},
			Options: options.Index().SetName("kinhLienQuanId_1").SetPartialFilterExpression(partialActive),
		},
	}); err != nil {
		return fmt.Errorf("tạo index than_chu: %w", err)
	}
	return s.redirects.EnsureIndexes(ctx)
}

func validLoaiChu(loai string) bool {
	return loai == LoaiChuThanChu || loai == LoaiChuDaLaNi || loai == LoaiChuChanNgon
}

func validateThanChuTextFields(in ThanChuInput) error {
	if strings.TrimSpace(in.Ten) == "" {
		return validationErr("ten", "REQUIRED", "Tên Thần chú không được để trống.")
	}
	if !validLoaiChu(in.LoaiChu) {
		return validationErr("loaiChu", "INVALID_ENUM", "Loại chú phải là ThanChu, DaLaNi hoặc ChanNgon.")
	}
	if strings.TrimSpace(in.LoiChu) == "" {
		return validationErr("loiChu", "REQUIRED", "Lời chú không được để trống.")
	}
	for _, item := range []struct {
		field string
		value string
	}{
		{"loiChu", in.LoiChu},
		{"yNghiaCongDung", in.YNghiaCongDung},
		{"cachTung", in.CachTung},
		{"nguon", in.Nguon},
	} {
		if utf8.RuneCountInString(item.value) > MaxDoanChars {
			return fmt.Errorf("%w: %s vượt %d ký tự", ErrContentTooLarge, item.field, MaxDoanChars)
		}
	}
	if in.SoLanGoiY < 1 || in.SoLanGoiY > MaxSoLanGoiY {
		return validationErr("soLanGoiY", "INVALID_RANGE", "Số lần gợi ý phải từ 1 đến 100000.")
	}
	return nil
}

func (s *ThanChuService) validateKinhLienQuan(ctx context.Context, kinhID *bson.ObjectID) error {
	if kinhID == nil {
		return nil
	}
	if kinhID.IsZero() {
		return validationErr("kinhLienQuanId", "INVALID_ID", "ID Kinh liên quan không hợp lệ.")
	}
	n, err := s.db.Collection(CollectionKinh).CountDocuments(ctx, bson.M{"_id": *kinhID, "daXoa": false}, nil)
	if err != nil {
		return fmt.Errorf("kiểm tra Kinh liên quan: %w", err)
	}
	if n == 0 {
		return validationErr("kinhLienQuanId", "NOT_FOUND", "Kinh liên quan không tồn tại.")
	}
	return nil
}

func (s *ThanChuService) enqueueTimKiem(ctx context.Context, id bson.ObjectID, hanhDong string) error {
	return enqueueSearchOutbox(ctx, s.queue, LoaiNoiDungThanChu, id, hanhDong)
}

func (s *ThanChuService) Create(ctx context.Context, in ThanChuInput) (ThanChuDetail, error) {
	in.Ten = strings.TrimSpace(in.Ten)
	in.Slug = strings.TrimSpace(in.Slug)
	in.LoaiChu = strings.TrimSpace(in.LoaiChu)
	in.Nguon = strings.TrimSpace(in.Nguon)
	in.AnhBia = strings.TrimSpace(in.AnhBia)
	in.TrangThai = strings.TrimSpace(in.TrangThai)
	if in.LoaiChu == "" {
		in.LoaiChu = LoaiChuThanChu
	}
	if in.TrangThai == "" {
		in.TrangThai = TrangThaiNhap
	}
	if err := validateThanChuTextFields(in); err != nil {
		return ThanChuDetail{}, err
	}
	if !validTrangThai(in.TrangThai) {
		return ThanChuDetail{}, validationErr("trangThai", "INVALID_ENUM", "Trạng thái phải là Nhap, XuatBan hoặc LuuTru.")
	}
	if err := s.validateKinhLienQuan(ctx, in.KinhLienQuanID); err != nil {
		return ThanChuDetail{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, in.Slug, in.Ten, bson.M{"daXoa": false}, "", nil)
	if err != nil {
		return ThanChuDetail{}, err
	}
	now := time.Now().UTC()
	tc := ThanChu{
		ID:             bson.NewObjectID(),
		Slug:           slug,
		Ten:            in.Ten,
		LoaiChu:        in.LoaiChu,
		LoiChu:         in.LoiChu,
		YNghiaCongDung: in.YNghiaCongDung,
		CachTung:       in.CachTung,
		SoLanGoiY:      in.SoLanGoiY,
		Nguon:          in.Nguon,
		KinhLienQuanID: in.KinhLienQuanID,
		TagIDs:         nonNilObjectIDs(in.TagIDs),
		AnhBia:         in.AnhBia,
		TrangThai:      in.TrangThai,
		ThuTu:          in.ThuTu,
		PhienBan:       1,
		DaXoa:          false,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if in.TrangThai == TrangThaiXuatBan {
		tc.XuatBanLuc = &now
	}
	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		if _, err := s.coll.InsertOne(txCtx, tc); err != nil {
			return err
		}
		if err := s.redirects.DeleteBySlugCu(txCtx, LoaiNoiDungThanChu, tc.Slug); err != nil {
			return err
		}
		if tc.TrangThai == TrangThaiXuatBan {
			return s.enqueueTimKiem(txCtx, tc.ID, HanhDongUpsert)
		}
		return nil
	})
	if err != nil {
		return ThanChuDetail{}, fmt.Errorf("tạo Thần chú: %w", err)
	}
	return s.GetDetail(ctx, tc.ID)
}

func (s *ThanChuService) Get(ctx context.Context, id bson.ObjectID) (ThanChu, error) {
	var tc ThanChu
	err := s.coll.FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&tc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ThanChu{}, ErrNotFound
	}
	if err != nil {
		return ThanChu{}, fmt.Errorf("đọc Thần chú: %w", err)
	}
	if tc.TagIDs == nil {
		tc.TagIDs = []bson.ObjectID{}
	}
	return tc, nil
}

func (s *ThanChuService) GetDetail(ctx context.Context, id bson.ObjectID) (ThanChuDetail, error) {
	tc, err := s.Get(ctx, id)
	if err != nil {
		return ThanChuDetail{}, err
	}
	detail := ThanChuDetail{ThanChu: tc}
	if tc.KinhLienQuanID != nil {
		var k Kinh
		err := s.db.Collection(CollectionKinh).FindOne(ctx, bson.M{"_id": *tc.KinhLienQuanID, "daXoa": false}).Decode(&k)
		if err == nil && k.TrangThai == TrangThaiXuatBan {
			detail.KinhLienQuan = &KinhLienQuanSummary{
				ID:     k.ID,
				Slug:   k.Slug,
				Ten:    k.Ten,
				AnhBia: k.AnhBia,
			}
		} else if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
			return ThanChuDetail{}, fmt.Errorf("đọc Kinh liên quan: %w", err)
		}
	}
	return detail, nil
}

func (s *ThanChuService) resolveTagFilter(ctx context.Context, raw string) (bson.ObjectID, bool, error) {
	if raw == "" {
		return bson.NilObjectID, true, nil
	}
	if id, err := bson.ObjectIDFromHex(raw); err == nil {
		return id, true, nil
	}
	var tag struct {
		ID bson.ObjectID `bson:"_id"`
	}
	err := s.db.Collection(CollectionTag).FindOne(ctx, bson.M{"slug": raw, "daXoa": false}).Decode(&tag)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return bson.NilObjectID, false, nil
	}
	if err != nil {
		return bson.NilObjectID, false, fmt.Errorf("tìm Tag theo slug: %w", err)
	}
	return tag.ID, true, nil
}

func (s *ThanChuService) List(ctx context.Context, f ThanChuListFilter) ([]ThanChu, int64, error) {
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
	if loai := strings.TrimSpace(f.LoaiChu); loai != "" {
		if !validLoaiChu(loai) {
			return nil, 0, validationErr("loaiChu", "INVALID_ENUM", "Loại chú lọc không hợp lệ.")
		}
		filter["loaiChu"] = loai
	}
	if tag := strings.TrimSpace(f.Tag); tag != "" {
		tagID, ok, err := s.resolveTagFilter(ctx, tag)
		if err != nil {
			return nil, 0, err
		}
		if !ok {
			return []ThanChu{}, 0, nil
		}
		filter["tagIds"] = tagID
	}
	if q := strings.TrimSpace(f.Q); q != "" {
		pattern := bson.M{"$regex": regexp.QuoteMeta(q), "$options": "i"}
		filter["$or"] = []bson.M{{"ten": pattern}, {"slug": pattern}}
	}
	total, err := s.coll.CountDocuments(ctx, filter, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("đếm Thần chú: %w", err)
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}).
		SetSkip(int64((f.Page - 1) * f.PageSize)).
		SetLimit(int64(f.PageSize))
	cur, err := s.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("liệt kê Thần chú: %w", err)
	}
	defer cur.Close(ctx)
	items := make([]ThanChu, 0)
	if err := cur.All(ctx, &items); err != nil {
		return nil, 0, fmt.Errorf("đọc danh sách Thần chú: %w", err)
	}
	for i := range items {
		if items[i].TagIDs == nil {
			items[i].TagIDs = []bson.ObjectID{}
		}
	}
	return items, total, nil
}

func (s *ThanChuService) Update(ctx context.Context, id bson.ObjectID, in ThanChuInput) (ThanChuDetail, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return ThanChuDetail{}, err
	}
	if in.PhienBan != existing.PhienBan {
		return ThanChuDetail{}, fmt.Errorf("%w: phienBan %d, hiện tại %d", ErrConflict, in.PhienBan, existing.PhienBan)
	}
	in.Ten = strings.TrimSpace(in.Ten)
	in.Slug = strings.TrimSpace(in.Slug)
	in.LoaiChu = strings.TrimSpace(in.LoaiChu)
	in.Nguon = strings.TrimSpace(in.Nguon)
	in.AnhBia = strings.TrimSpace(in.AnhBia)
	in.TrangThai = strings.TrimSpace(in.TrangThai)
	if in.LoaiChu == "" {
		in.LoaiChu = existing.LoaiChu
	}
	if in.TrangThai == "" {
		in.TrangThai = existing.TrangThai
	}
	if err := validateThanChuTextFields(in); err != nil {
		return ThanChuDetail{}, err
	}
	if !validTrangThai(in.TrangThai) {
		return ThanChuDetail{}, validationErr("trangThai", "INVALID_ENUM", "Trạng thái phải là Nhap, XuatBan hoặc LuuTru.")
	}
	if in.TrangThai != existing.TrangThai && !ValidTransition(existing.TrangThai, in.TrangThai) {
		return ThanChuDetail{}, validationErr("trangThai", "INVALID_TRANSITION",
			fmt.Sprintf("Không thể chuyển từ %s sang %s.", existing.TrangThai, in.TrangThai))
	}
	if err := s.validateKinhLienQuan(ctx, in.KinhLienQuanID); err != nil {
		return ThanChuDetail{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, in.Slug, in.Ten, bson.M{"daXoa": false}, existing.Slug, &id)
	if err != nil {
		return ThanChuDetail{}, err
	}
	now := time.Now().UTC()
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
				"slug":           slug,
				"ten":            in.Ten,
				"loaiChu":        in.LoaiChu,
				"loiChu":         in.LoiChu,
				"yNghiaCongDung": in.YNghiaCongDung,
				"cachTung":       in.CachTung,
				"soLanGoiY":      in.SoLanGoiY,
				"nguon":          in.Nguon,
				"kinhLienQuanId": in.KinhLienQuanID,
				"tagIds":         nonNilObjectIDs(in.TagIDs),
				"anhBia":         in.AnhBia,
				"trangThai":      in.TrangThai,
				"thuTu":          in.ThuTu,
				"xuatBanLuc":     newXuatBanLuc,
				"phienBan":       newVersion,
				"updatedAt":      now,
			}},
		)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return fmt.Errorf("%w: Thần chú đã bị thay đổi đồng thời", ErrConflict)
		}
		if slug != existing.Slug {
			if err := s.redirects.DeleteBySlugCu(txCtx, LoaiNoiDungThanChu, slug); err != nil {
				return err
			}
			if existing.TrangThai == TrangThaiXuatBan {
				if err := s.redirects.Record(txCtx, LoaiNoiDungThanChu, existing.Slug, id, slug); err != nil {
					return err
				}
			}
		}
		if needOutbox {
			return s.enqueueTimKiem(txCtx, id, outboxAction)
		}
		return nil
	})
	if err != nil {
		return ThanChuDetail{}, fmt.Errorf("cập nhật Thần chú: %w", err)
	}
	return s.GetDetail(ctx, id)
}

func (s *ThanChuService) Delete(ctx context.Context, id bson.ObjectID) error {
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
			return fmt.Errorf("%w: Thần chú đã bị thay đổi đồng thời", ErrConflict)
		}
		return s.enqueueTimKiem(txCtx, id, HanhDongDelete)
	})
	if err != nil {
		return fmt.Errorf("xoá mềm Thần chú: %w", err)
	}
	return nil
}
