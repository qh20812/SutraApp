package content

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"sutraapp/server/internal/database"
)

// PublicTruyenDetail là dữ liệu trang đọc Truyện công khai (chỉ Xuất bản).
type PublicTruyenDetail struct {
	ID            string       `json:"id"`
	Slug          string       `json:"slug"`
	Ten           string       `json:"ten"`
	ChuDe         []string     `json:"chuDe"`
	NguonTrichDan string       `json:"nguonTrichDan,omitempty"`
	AnhBia        string       `json:"anhBia,omitempty"`
	Doan          []PublicDoan `json:"doan"`
}

// PublicTruyenService đọc Truyện công khai.
type PublicTruyenService struct {
	db        *database.DB
	coll      *mongo.Collection
	doanColl  *mongo.Collection
	redirects *SlugRedirectService
}

func NewPublicTruyenService(db *database.DB) *PublicTruyenService {
	return &PublicTruyenService{
		db:        db,
		coll:      db.Collection(CollectionTruyen),
		doanColl:  db.Collection(CollectionDoan),
		redirects: NewSlugRedirectService(db),
	}
}

func (s *PublicTruyenService) resolvePublished(ctx context.Context, slug string) (Truyen, string, error) {
	slug = strings.TrimSpace(slug)
	var t Truyen
	err := s.coll.FindOne(ctx, bson.M{"slug": slug, "daXoa": false}).Decode(&t)
	if err == nil {
		if t.TrangThai != TrangThaiXuatBan {
			return Truyen{}, "", ErrNotFound
		}
		return t, "", nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return Truyen{}, "", fmt.Errorf("đọc Truyện công khai: %w", err)
	}
	rd, rerr := s.redirects.Resolve(ctx, LoaiNoiDungTruyen, slug)
	if errors.Is(rerr, ErrNotFound) {
		return Truyen{}, "", ErrNotFound
	}
	if rerr != nil {
		return Truyen{}, "", rerr
	}
	var target Truyen
	terr := s.coll.FindOne(ctx, bson.M{"_id": rd.NoiDungID, "daXoa": false}).Decode(&target)
	if errors.Is(terr, mongo.ErrNoDocuments) {
		return Truyen{}, "", ErrNotFound
	}
	if terr != nil {
		return Truyen{}, "", fmt.Errorf("đọc Truyện đích chuyển hướng: %w", terr)
	}
	if target.TrangThai != TrangThaiXuatBan || target.Slug == "" {
		return Truyen{}, "", ErrNotFound
	}
	return target, target.Slug, nil
}

// Detail trả Truyện Xuất bản theo slug; redirectSlug khác rỗng khi slug cũ cần 301.
func (s *PublicTruyenService) Detail(ctx context.Context, slug string) (PublicTruyenDetail, string, error) {
	t, redirectSlug, err := s.resolvePublished(ctx, slug)
	if err != nil {
		return PublicTruyenDetail{}, "", err
	}
	if redirectSlug != "" {
		return PublicTruyenDetail{}, redirectSlug, nil
	}
	cur, err := s.doanColl.Find(ctx, bson.M{"truyenId": t.ID, "daXoa": false},
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return PublicTruyenDetail{}, "", fmt.Errorf("đọc Đoạn Truyện công khai: %w", err)
	}
	var rows []Doan
	if err := cur.All(ctx, &rows); err != nil {
		return PublicTruyenDetail{}, "", fmt.Errorf("decode Đoạn Truyện công khai: %w", err)
	}
	doans := make([]PublicDoan, 0, len(rows))
	for _, d := range rows {
		doans = append(doans, PublicDoan{ID: d.ID, ThuTu: d.ThuTu, NoiDung: d.NoiDung})
	}
	chuDe := t.ChuDe
	if chuDe == nil {
		chuDe = []string{}
	}
	return PublicTruyenDetail{
		ID:            t.ID.Hex(),
		Slug:          t.Slug,
		Ten:           t.Ten,
		ChuDe:         chuDe,
		NguonTrichDan: t.NguonTrichDan,
		AnhBia:        t.AnhBia,
		Doan:          doans,
	}, "", nil
}
