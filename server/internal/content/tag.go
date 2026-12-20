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

type Tag struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Slug      string        `bson:"slug" json:"slug"`
	Ten       string        `bson:"ten" json:"ten"`
	DaXoa     bool          `bson:"daXoa" json:"daXoa"`
	DeletedAt *time.Time    `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CreatedAt time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time     `bson:"updatedAt" json:"updatedAt"`
}

type TagInput struct {
	Ten  string
	Slug string
}

type TagService struct {
	db    *database.DB
	coll  *mongo.Collection
	queue *outbox.Queue
}

func NewTagService(db *database.DB, q ...*outbox.Queue) *TagService {
	var queue *outbox.Queue
	if len(q) > 0 && q[0] != nil {
		queue = q[0]
	} else {
		queue = outbox.NewQueue(db)
	}
	return &TagService{db: db, coll: db.Collection(CollectionTag), queue: queue}
}

func (s *TagService) EnsureIndexes(ctx context.Context) error {
	_, err := s.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "slug", Value: 1}},
			Options: options.Index().SetName("slug_1").SetUnique(true).SetPartialFilterExpression(bson.M{"daXoa": false}),
		},
		{
			Keys:    bson.D{{Key: "daXoa", Value: 1}, {Key: "ten", Value: 1}},
			Options: options.Index().SetName("daXoa_1_ten_1"),
		},
	})
	if err != nil {
		return fmt.Errorf("tạo index tag: %w", err)
	}
	return nil
}

func validateTagInput(in TagInput) (TagInput, error) {
	in.Ten = strings.TrimSpace(in.Ten)
	in.Slug = strings.TrimSpace(in.Slug)
	if in.Ten == "" {
		return in, validationErr("ten", "REQUIRED", "Tên Tag không được để trống.")
	}
	return in, nil
}

func (s *TagService) Create(ctx context.Context, in TagInput) (Tag, error) {
	vin, err := validateTagInput(in)
	if err != nil {
		return Tag{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, vin.Slug, vin.Ten, bson.M{"daXoa": false}, "", nil)
	if err != nil {
		return Tag{}, err
	}
	now := time.Now().UTC()
	tag := Tag{
		ID:        bson.NewObjectID(),
		Slug:      slug,
		Ten:       vin.Ten,
		DaXoa:     false,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if _, err := s.coll.InsertOne(ctx, tag); err != nil {
		return Tag{}, fmt.Errorf("tạo Tag: %w", err)
	}
	return tag, nil
}

func (s *TagService) Get(ctx context.Context, id bson.ObjectID) (Tag, error) {
	var tag Tag
	err := s.coll.FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&tag)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Tag{}, ErrNotFound
	}
	if err != nil {
		return Tag{}, fmt.Errorf("đọc Tag: %w", err)
	}
	return tag, nil
}

func (s *TagService) List(ctx context.Context) ([]Tag, error) {
	cur, err := s.coll.Find(ctx, bson.M{"daXoa": false},
		options.Find().SetSort(bson.D{{Key: "ten", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("liệt kê Tag: %w", err)
	}
	defer cur.Close(ctx)
	items := make([]Tag, 0)
	if err := cur.All(ctx, &items); err != nil {
		return nil, fmt.Errorf("đọc danh sách Tag: %w", err)
	}
	return items, nil
}

// Update sửa tên/slug Tag; tham chiếu Kinh/Thần chú dùng tagIds tự nhiên nên không cần cập nhật.
// Các Kinh/Thần chú Xuất bản tham chiếu Tag được enqueue lại để tài liệu tìm kiếm cập nhật nhãn.
func (s *TagService) Update(ctx context.Context, id bson.ObjectID, in TagInput) (Tag, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return Tag{}, err
	}
	vin, err := validateTagInput(in)
	if err != nil {
		return Tag{}, err
	}
	slug, err := resolveSlug(ctx, s.coll, vin.Slug, vin.Ten, bson.M{"daXoa": false}, existing.Slug, &id)
	if err != nil {
		return Tag{}, err
	}
	now := time.Now().UTC()
	var updated Tag
	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		affectedKinh, err := s.publishedIDsByTag(txCtx, CollectionKinh, "tagIds", id)
		if err != nil {
			return err
		}
		affectedThanChu, err := s.publishedIDsByTag(txCtx, CollectionThanChu, "tagIds", id)
		if err != nil {
			return err
		}
		err = s.coll.FindOneAndUpdate(txCtx,
			bson.M{"_id": id, "daXoa": false},
			bson.M{"$set": bson.M{"slug": slug, "ten": vin.Ten, "updatedAt": now}},
			options.FindOneAndUpdate().SetReturnDocument(options.After),
		).Decode(&updated)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		for _, kinhID := range affectedKinh {
			if err := enqueueSearchOutbox(txCtx, s.queue, LoaiNoiDungKinh, kinhID, HanhDongUpsert); err != nil {
				return err
			}
		}
		for _, tcID := range affectedThanChu {
			if err := enqueueSearchOutbox(txCtx, s.queue, LoaiNoiDungThanChu, tcID, HanhDongUpsert); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return Tag{}, ErrNotFound
		}
		return Tag{}, fmt.Errorf("cập nhật Tag: %w", err)
	}
	return updated, nil
}

func (s *TagService) publishedIDsByTag(ctx context.Context, collName, field string, tagID bson.ObjectID) ([]bson.ObjectID, error) {
	cur, err := s.db.Collection(collName).Find(ctx,
		bson.M{field: tagID, "trangThai": TrangThaiXuatBan, "daXoa": false},
		options.Find().SetProjection(bson.M{"_id": 1}))
	if err != nil {
		return nil, fmt.Errorf("tìm %s Xuất bản theo Tag: %w", collName, err)
	}
	defer cur.Close(ctx)
	var rows []struct {
		ID bson.ObjectID `bson:"_id"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("đọc %s Xuất bản theo Tag: %w", collName, err)
	}
	ids := make([]bson.ObjectID, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	return ids, nil
}

// Delete xoá mềm Tag; từ chối ErrInUse khi còn Kinh hoặc Thần chú chưa xoá mềm tham chiếu _id.
func (s *TagService) Delete(ctx context.Context, id bson.ObjectID) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	kinhCount, err := s.db.Collection(CollectionKinh).CountDocuments(ctx,
		bson.M{"tagIds": id, "daXoa": false}, nil)
	if err != nil {
		return fmt.Errorf("kiểm tra Kinh tham chiếu Tag: %w", err)
	}
	thanChuCount, err := s.db.Collection(CollectionThanChu).CountDocuments(ctx,
		bson.M{"tagIds": id, "daXoa": false}, nil)
	if err != nil {
		return fmt.Errorf("kiểm tra Thần chú tham chiếu Tag: %w", err)
	}
	if total := kinhCount + thanChuCount; total > 0 {
		return fmt.Errorf("%w: Tag còn %d nội dung tham chiếu", ErrInUse, total)
	}
	now := time.Now().UTC()
	res, err := s.coll.UpdateOne(ctx, bson.M{"_id": id, "daXoa": false},
		bson.M{"$set": bson.M{"daXoa": true, "deletedAt": now, "updatedAt": now}})
	if err != nil {
		return fmt.Errorf("xoá mềm Tag: %w", err)
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}
