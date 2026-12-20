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
	"sutraapp/server/internal/outbox"
)

type ChuDe struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Slug      string        `bson:"slug" json:"slug"`
	Ten       string        `bson:"ten" json:"ten"`
	ThuTu     int           `bson:"thuTu" json:"thuTu"`
	DaXoa     bool          `bson:"daXoa" json:"daXoa"`
	DeletedAt *time.Time    `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time     `bson:"updatedAt" json:"updatedAt"`
}

type ChuDeInput struct {
	Ten   string
	Slug  string
	ThuTu int
}

type ChuDeService struct {
	db    *database.DB
	coll  *mongo.Collection
	queue *outbox.Queue
}

func NewChuDeService(db *database.DB, q ...*outbox.Queue) *ChuDeService {
	var queue *outbox.Queue
	if len(q) > 0 && q[0] != nil {
		queue = q[0]
	} else {
		queue = outbox.NewQueue(db)
	}
	return &ChuDeService{db: db, coll: db.Collection(CollectionChuDe), queue: queue}
}

func (s *ChuDeService) EnsureIndexes(ctx context.Context) error {
	_, err := s.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "slug", Value: 1}},
			Options: options.Index().SetName("slug_1").SetUnique(true).SetPartialFilterExpression(bson.M{"daXoa": false}),
		},
		{
			Keys:    bson.D{{Key: "daXoa", Value: 1}, {Key: "thuTu", Value: 1}},
			Options: options.Index().SetName("daXoa_1_thuTu_1"),
		},
	})
	if err != nil {
		return fmt.Errorf("tạo index chu_de: %w", err)
	}
	return nil
}

func validateChuDeInput(in ChuDeInput) (ChuDeInput, error) {
	in.Ten = strings.TrimSpace(in.Ten)
	in.Slug = strings.TrimSpace(in.Slug)
	if in.Ten == "" {
		return in, validationErr("ten", "REQUIRED", "Tên Chủ đề không được để trống.")
	}
	return in, nil
}

func (s *ChuDeService) Create(ctx context.Context, in ChuDeInput) (ChuDe, error) {
	vin, err := validateChuDeInput(in)
	if err != nil {
		return ChuDe{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, vin.Slug, vin.Ten, bson.M{"daXoa": false}, "", nil)
	if err != nil {
		return ChuDe{}, err
	}
	now := time.Now().UTC()
	cd := ChuDe{
		ID:        bson.NewObjectID(),
		Slug:      slug,
		Ten:       vin.Ten,
		ThuTu:     vin.ThuTu,
		DaXoa:     false,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if _, err := s.coll.InsertOne(ctx, cd); err != nil {
		return ChuDe{}, fmt.Errorf("tạo Chủ đề: %w", err)
	}
	return cd, nil
}

func (s *ChuDeService) Get(ctx context.Context, id bson.ObjectID) (ChuDe, error) {
	var cd ChuDe
	err := s.coll.FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&cd)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ChuDe{}, ErrNotFound
	}
	if err != nil {
		return ChuDe{}, fmt.Errorf("đọc Chủ đề: %w", err)
	}
	return cd, nil
}

func (s *ChuDeService) List(ctx context.Context) ([]ChuDe, error) {
	cur, err := s.coll.Find(ctx, bson.M{"daXoa": false},
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "ten", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("liệt kê Chủ đề: %w", err)
	}
	defer cur.Close(ctx)
	items := make([]ChuDe, 0)
	if err := cur.All(ctx, &items); err != nil {
		return nil, fmt.Errorf("đọc danh sách Chủ đề: %w", err)
	}
	return items, nil
}

// Update sửa Chủ đề; khi đổi slug, cascade thay slug cũ bằng slug mới trong
// truyen.chuDe của mọi Truyện chưa xoá mềm trong cùng transaction.
func (s *ChuDeService) Update(ctx context.Context, id bson.ObjectID, in ChuDeInput) (ChuDe, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return ChuDe{}, err
	}
	vin, err := validateChuDeInput(in)
	if err != nil {
		return ChuDe{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, vin.Slug, vin.Ten, bson.M{"daXoa": false}, existing.Slug, &id)
	if err != nil {
		return ChuDe{}, err
	}
	now := time.Now().UTC()
	var updated ChuDe
	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		// Ảnh hưởng tới kết quả tìm kiếm của Truyện Xuất bản (tên/slug Chủ đề).
		affected, err := s.publishedTruyenIDs(txCtx, existing.Slug)
		if err != nil {
			return err
		}
		err = s.coll.FindOneAndUpdate(txCtx,
			bson.M{"_id": id, "daXoa": false},
			bson.M{"$set": bson.M{
				"slug":      slug,
				"ten":       vin.Ten,
				"thuTu":     vin.ThuTu,
				"updatedAt": now,
			}},
			options.FindOneAndUpdate().SetReturnDocument(options.After),
		).Decode(&updated)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if slug != existing.Slug {
			if _, err := s.db.Collection(CollectionTruyen).UpdateMany(txCtx,
				bson.M{"chuDe": existing.Slug, "daXoa": false},
				bson.M{"$set": bson.M{"chuDe.$": slug, "updatedAt": now}},
			); err != nil {
				return fmt.Errorf("cascade slug Chủ đề sang Truyện: %w", err)
			}
		}
		for _, truyenID := range affected {
			if err := enqueueSearchOutbox(txCtx, s.queue, LoaiNoiDungTruyen, truyenID, HanhDongUpsert); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return ChuDe{}, ErrNotFound
		}
		return ChuDe{}, fmt.Errorf("cập nhật Chủ đề: %w", err)
	}
	return updated, nil
}

func (s *ChuDeService) publishedTruyenIDs(ctx context.Context, slug string) ([]bson.ObjectID, error) {
	cur, err := s.db.Collection(CollectionTruyen).Find(ctx,
		bson.M{"chuDe": slug, "trangThai": TrangThaiXuatBan, "daXoa": false},
		options.Find().SetProjection(bson.M{"_id": 1}))
	if err != nil {
		return nil, fmt.Errorf("tìm Truyện Xuất bản theo Chủ đề: %w", err)
	}
	defer cur.Close(ctx)
	var rows []struct {
		ID bson.ObjectID `bson:"_id"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("đọc Truyện Xuất bản theo Chủ đề: %w", err)
	}
	ids := make([]bson.ObjectID, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	return ids, nil
}

// Delete xoá mềm Chủ đề; từ chối ErrInUse khi còn Truyện chưa xoá tham chiếu slug.
func (s *ChuDeService) Delete(ctx context.Context, id bson.ObjectID) error {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	count, err := s.db.Collection(CollectionTruyen).CountDocuments(ctx,
		bson.M{"chuDe": existing.Slug, "daXoa": false}, nil)
	if err != nil {
		return fmt.Errorf("kiểm tra Truyện tham chiếu Chủ đề: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("%w: Chủ đề còn %d Truyện tham chiếu", ErrInUse, count)
	}
	now := time.Now().UTC()
	res, err := s.coll.UpdateOne(ctx, bson.M{"_id": id, "daXoa": false},
		bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}})
	if err != nil {
		return fmt.Errorf("xoá mềm Chủ đề: %w", err)
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}
