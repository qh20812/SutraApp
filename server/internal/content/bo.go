package content

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"sutraapp/server/internal/database"
)

const CollectionBo = "bo"

const (
	HePhaiDaiThua = "DaiThua"
	HePhaiNamTong = "NamTong"
)

// Bo ánh xạ collection bo (data-model.md §2).
type Bo struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Slug        string        `bson:"slug" json:"slug"`
	Ten         string        `bson:"ten" json:"ten"`
	HePhai      string        `bson:"hePhai" json:"hePhai"`
	MauTrinhBay string        `bson:"mauTrinhBay" json:"mauTrinhBay"`
	ThuTu       int           `bson:"thuTu" json:"thuTu"`
	DaXoa       bool          `bson:"daXoa" json:"daXoa"`
	DeletedAt   *time.Time    `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt   time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time     `bson:"updatedAt" json:"updatedAt"`
}

type BoInput struct {
	Ten         string
	Slug        string
	HePhai      string
	MauTrinhBay string
	ThuTu       int
}

type BoService struct {
	db   *database.DB
	coll *mongo.Collection
}

func NewBoService(db *database.DB) *BoService {
	return &BoService{db: db, coll: db.Collection(CollectionBo)}
}

func (s *BoService) EnsureIndexes(ctx context.Context) error {
	_, err := s.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "slug", Value: 1}},
			Options: options.Index().
				SetName("slug_1").
				SetUnique(true).
				SetPartialFilterExpression(bson.M{"daXoa": false}),
		},
		{
			Keys: bson.D{{Key: "hePhai", Value: 1}, {Key: "thuTu", Value: 1}},
			Options: options.Index().
				SetName("hePhai_1_thuTu_1").
				SetPartialFilterExpression(bson.M{"daXoa": false}),
		},
	})
	if err != nil {
		return fmt.Errorf("tạo index bo: %w", err)
	}
	return nil
}

func isTieuBoKinh(ten, slug string) bool {
	if strings.EqualFold(strings.TrimSpace(ten), "Tiểu Bộ Kinh") {
		return true
	}
	norm := strings.TrimSpace(slug)
	return norm != "" && strings.ToLower(norm) == "tieu-bo-kinh"
}

func validateBoInput(in BoInput) (BoInput, error) {
	in.Ten = strings.TrimSpace(in.Ten)
	in.Slug = strings.TrimSpace(in.Slug)
	in.HePhai = strings.TrimSpace(in.HePhai)
	in.MauTrinhBay = strings.TrimSpace(in.MauTrinhBay)

	var fields []FieldError
	if in.Ten == "" {
		fields = append(fields, fieldErr("ten", "REQUIRED", "Tên Bộ không được để trống."))
	}
	if in.HePhai != HePhaiDaiThua && in.HePhai != HePhaiNamTong {
		fields = append(fields, fieldErr("hePhai", "INVALID_ENUM", "Hệ phái phải là DaiThua hoặc NamTong."))
	}
	if len(fields) > 0 {
		return in, validationErrors(fields...)
	}

	slugForDetect := in.Slug
	if slugForDetect == "" {
		slugForDetect = strings.ToLower(strings.ReplaceAll(in.Ten, " ", "-"))
	}
	tieuBo := isTieuBoKinh(in.Ten, slugForDetect)

	if in.MauTrinhBay == "" {
		switch in.HePhai {
		case HePhaiDaiThua:
			in.MauTrinhBay = MauDaiThua
		case HePhaiNamTong:
			if tieuBo {
				in.MauTrinhBay = MauNamTongTieuBo
			} else {
				in.MauTrinhBay = MauNamTongKinhRoi
			}
		}
	} else {
		if in.HePhai == HePhaiDaiThua && in.MauTrinhBay != MauDaiThua {
			fields = append(fields, fieldErr("mauTrinhBay", "INVALID_TEMPLATE", "Bộ Đại thừa phải dùng mẫu DaiThua."))
		}
		if in.HePhai == HePhaiNamTong && in.MauTrinhBay == MauDaiThua {
			fields = append(fields, fieldErr("mauTrinhBay", "INVALID_TEMPLATE", "Bộ Nam tông không dùng mẫu DaiThua."))
		}
		if in.MauTrinhBay != MauDaiThua && in.MauTrinhBay != MauNamTongKinhRoi && in.MauTrinhBay != MauNamTongTieuBo {
			fields = append(fields, fieldErr("mauTrinhBay", "INVALID_ENUM", "Mẫu trình bày không hợp lệ."))
		}
		if tieuBo && in.HePhai == HePhaiNamTong && in.MauTrinhBay != MauNamTongTieuBo {
			fields = append(fields, fieldErr("mauTrinhBay", "INVALID_TEMPLATE", "Bộ Tiểu Bộ Kinh phải dùng mẫu NamTongTieuBo."))
		}
	}
	if len(fields) > 0 {
		return in, validationErrors(fields...)
	}
	return in, nil
}

func (s *BoService) Create(ctx context.Context, in BoInput) (Bo, error) {
	vin, err := validateBoInput(in)
	if err != nil {
		return Bo{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, vin.Slug, vin.Ten, bson.M{"daXoa": false}, "", nil)
	if err != nil {
		return Bo{}, err
	}
	now := time.Now().UTC()
	bo := Bo{
		ID:          bson.NewObjectID(),
		Slug:        slug,
		Ten:         vin.Ten,
		HePhai:      vin.HePhai,
		MauTrinhBay: vin.MauTrinhBay,
		ThuTu:       vin.ThuTu,
		DaXoa:       false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if _, err := s.coll.InsertOne(ctx, bo); err != nil {
		return Bo{}, fmt.Errorf("tạo Bộ: %w", err)
	}
	return bo, nil
}

func (s *BoService) Get(ctx context.Context, id bson.ObjectID) (Bo, error) {
	var bo Bo
	err := s.coll.FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&bo)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Bo{}, ErrNotFound
	}
	if err != nil {
		return Bo{}, fmt.Errorf("đọc Bộ: %w", err)
	}
	return bo, nil
}

func (s *BoService) List(ctx context.Context) ([]Bo, error) {
	cur, err := s.coll.Find(ctx, bson.M{"daXoa": false},
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "ten", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("liệt kê Bộ: %w", err)
	}
	defer cur.Close(ctx)
	items := make([]Bo, 0)
	if err := cur.All(ctx, &items); err != nil {
		return nil, fmt.Errorf("đọc danh sách Bộ: %w", err)
	}
	return items, nil
}

func (s *BoService) Update(ctx context.Context, id bson.ObjectID, in BoInput) (Bo, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return Bo{}, err
	}
	vin, err := validateBoInput(in)
	if err != nil {
		return Bo{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, vin.Slug, vin.Ten, bson.M{"daXoa": false}, existing.Slug, &id)
	if err != nil {
		return Bo{}, err
	}
	if slug != existing.Slug {
		taken, err := slugExists(ctx, s.coll, slug, bson.M{"daXoa": false}, &id)
		if err != nil {
			return Bo{}, err
		}
		if taken {
			return Bo{}, fmt.Errorf("%w: %s", ErrSlugTaken, slug)
		}
	}
	now := time.Now().UTC()
	update := bson.M{
		"$set": bson.M{
			"slug":        slug,
			"ten":         vin.Ten,
			"hePhai":      vin.HePhai,
			"mauTrinhBay": vin.MauTrinhBay,
			"thuTu":       vin.ThuTu,
			"updatedAt":   now,
		},
	}
	var updated Bo
	err = s.coll.FindOneAndUpdate(ctx, bson.M{"_id": id, "daXoa": false}, update,
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&updated)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Bo{}, ErrNotFound
	}
	if err != nil {
		return Bo{}, fmt.Errorf("cập nhật Bộ: %w", err)
	}
	return updated, nil
}

func (s *BoService) Delete(ctx context.Context, id bson.ObjectID) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	kinhCount, err := s.db.Collection(CollectionKinh).CountDocuments(ctx, bson.M{"boId": id, "daXoa": false}, nil)
	if err != nil {
		return fmt.Errorf("kiểm tra Kinh của Bộ: %w", err)
	}
	if kinhCount > 0 {
		return fmt.Errorf("%w: Bộ còn %d Kinh", ErrInUse, kinhCount)
	}
	nhomCount, err := s.db.Collection(CollectionNhomKinh).CountDocuments(ctx, bson.M{"boId": id, "daXoa": false}, nil)
	if err != nil {
		return fmt.Errorf("kiểm tra Nhóm kinh của Bộ: %w", err)
	}
	if nhomCount > 0 {
		return fmt.Errorf("%w: Bộ còn %d Nhóm kinh", ErrInUse, nhomCount)
	}
	now := time.Now().UTC()
	res, err := s.coll.UpdateOne(ctx, bson.M{"_id": id, "daXoa": false},
		bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}})
	if err != nil {
		return fmt.Errorf("xoá mềm Bộ: %w", err)
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}
