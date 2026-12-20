package content

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"sutraapp/server/internal/database"
)

type ChuyenHuongSlug struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	LoaiNoiDung string        `bson:"loaiNoiDung" json:"loaiNoiDung"`
	SlugCu      string        `bson:"slugCu" json:"slugCu"`
	NoiDungID   bson.ObjectID `bson:"noiDungId" json:"noiDungId"`
	SlugMoi     string        `bson:"slugMoi" json:"slugMoi"`
	CreatedAt   time.Time     `bson:"createdAt" json:"createdAt"`
}

type SlugRedirectService struct {
	coll *mongo.Collection
}

func NewSlugRedirectService(db *database.DB) *SlugRedirectService {
	return &SlugRedirectService{coll: db.Collection(CollectionChuyenHuongSlug)}
}

func (s *SlugRedirectService) EnsureIndexes(ctx context.Context) error {
	_, err := s.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "loaiNoiDung", Value: 1}, {Key: "slugCu", Value: 1}},
			Options: options.Index().SetName("loaiNoiDung_1_slugCu_1").SetUnique(true),
		},
		{
			Keys:    bson.D{{Key: "loaiNoiDung", Value: 1}, {Key: "noiDungId", Value: 1}},
			Options: options.Index().SetName("loaiNoiDung_1_noiDungId_1"),
		},
	})
	if err != nil {
		return fmt.Errorf("tạo index chuyen_huong_slug: %w", err)
	}
	return nil
}

// Record ghi nhận slug cũ → slug mới cho nội dung đang Xuất bản và cập nhật slugMoi
// cho mọi redirect cũ của nội dung đó. Có thể gọi trong transaction context.
func (s *SlugRedirectService) Record(ctx context.Context, loai, slugCu string, noiDungID bson.ObjectID, slugMoi string) error {
	now := time.Now().UTC()
	_, err := s.coll.UpdateOne(ctx,
		bson.M{"loaiNoiDung": loai, "slugCu": slugCu},
		bson.M{
			"$set":         bson.M{"noiDungId": noiDungID, "slugMoi": slugMoi},
			"$setOnInsert": bson.M{"_id": bson.NewObjectID(), "createdAt": now},
		},
		options.UpdateOne().SetUpsert(true),
	)
	if err != nil {
		return fmt.Errorf("ghi chuyển hướng slug: %w", err)
	}
	_, err = s.coll.UpdateMany(ctx,
		bson.M{"loaiNoiDung": loai, "noiDungId": noiDungID},
		bson.M{"$set": bson.M{"slugMoi": slugMoi}},
	)
	if err != nil {
		return fmt.Errorf("cập nhật slugMoi chuyển hướng: %w", err)
	}
	return nil
}

func (s *SlugRedirectService) DeleteBySlugCu(ctx context.Context, loai, slugCu string) error {
	_, err := s.coll.DeleteMany(ctx, bson.M{"loaiNoiDung": loai, "slugCu": slugCu})
	if err != nil {
		return fmt.Errorf("xoá chuyển hướng slug: %w", err)
	}
	return nil
}

func (s *SlugRedirectService) Resolve(ctx context.Context, loai, slugCu string) (ChuyenHuongSlug, error) {
	var out ChuyenHuongSlug
	err := s.coll.FindOne(ctx, bson.M{"loaiNoiDung": loai, "slugCu": slugCu}).Decode(&out)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ChuyenHuongSlug{}, ErrNotFound
	}
	if err != nil {
		return ChuyenHuongSlug{}, fmt.Errorf("đọc chuyển hướng slug: %w", err)
	}
	return out, nil
}
