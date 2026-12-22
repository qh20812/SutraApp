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

// PublicThanChuKinhRef là tham chiếu Kinh liên quan được phép công khai.
type PublicThanChuKinhRef struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	Ten    string `json:"ten"`
	AnhBia string `json:"anhBia,omitempty"`
}

// PublicThanChuDetail là dữ liệu trang Thần chú công khai (trang tĩnh một trang).
type PublicThanChuDetail struct {
	ID             string                `json:"id"`
	Slug           string                `json:"slug"`
	Ten            string                `json:"ten"`
	LoaiChu        string                `json:"loaiChu"`
	LoiChu         string                `json:"loiChu"`
	YNghiaCongDung string                `json:"yNghiaCongDung"`
	CachTung       string                `json:"cachTung"`
	SoLanGoiY      int                   `json:"soLanGoiY"`
	Nguon          string                `json:"nguon"`
	Tags           []string              `json:"tags"`
	AnhBia         string                `json:"anhBia,omitempty"`
	KinhLienQuan   *PublicThanChuKinhRef `json:"kinhLienQuan"`
}

// PublicThanChuService đọc Thần chú công khai.
type PublicThanChuService struct {
	db        *database.DB
	coll      *mongo.Collection
	kinhColl  *mongo.Collection
	tagColl   *mongo.Collection
	redirects *SlugRedirectService
}

func NewPublicThanChuService(db *database.DB) *PublicThanChuService {
	return &PublicThanChuService{
		db:        db,
		coll:      db.Collection(CollectionThanChu),
		kinhColl:  db.Collection(CollectionKinh),
		tagColl:   db.Collection(CollectionTag),
		redirects: NewSlugRedirectService(db),
	}
}

func (s *PublicThanChuService) resolvePublished(ctx context.Context, slug string) (ThanChu, string, error) {
	slug = strings.TrimSpace(slug)
	var tc ThanChu
	err := s.coll.FindOne(ctx, bson.M{"slug": slug, "daXoa": false}).Decode(&tc)
	if err == nil {
		if tc.TrangThai != TrangThaiXuatBan {
			return ThanChu{}, "", ErrNotFound
		}
		return tc, "", nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return ThanChu{}, "", fmt.Errorf("đọc Thần chú công khai: %w", err)
	}
	rd, rerr := s.redirects.Resolve(ctx, LoaiNoiDungThanChu, slug)
	if errors.Is(rerr, ErrNotFound) {
		return ThanChu{}, "", ErrNotFound
	}
	if rerr != nil {
		return ThanChu{}, "", rerr
	}
	var target ThanChu
	terr := s.coll.FindOne(ctx, bson.M{"_id": rd.NoiDungID, "daXoa": false}).Decode(&target)
	if errors.Is(terr, mongo.ErrNoDocuments) {
		return ThanChu{}, "", ErrNotFound
	}
	if terr != nil {
		return ThanChu{}, "", fmt.Errorf("đọc Thần chú đích chuyển hướng: %w", terr)
	}
	if target.TrangThai != TrangThaiXuatBan || target.Slug == "" {
		return ThanChu{}, "", ErrNotFound
	}
	return target, target.Slug, nil
}

func (s *PublicThanChuService) tagSlugs(ctx context.Context, ids []bson.ObjectID) ([]string, error) {
	if len(ids) == 0 {
		return []string{}, nil
	}
	cur, err := s.tagColl.Find(ctx, bson.M{"_id": bson.M{"$in": ids}, "daXoa": false})
	if err != nil {
		return nil, fmt.Errorf("đọc Tag Thần chú công khai: %w", err)
	}
	var tags []Tag
	if err := cur.All(ctx, &tags); err != nil {
		return nil, fmt.Errorf("decode Tag Thần chú công khai: %w", err)
	}
	byID := make(map[bson.ObjectID]string, len(tags))
	for _, t := range tags {
		byID[t.ID] = t.Slug
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if slug, ok := byID[id]; ok {
			out = append(out, slug)
		}
	}
	return out, nil
}

func (s *PublicThanChuService) kinhLienQuan(ctx context.Context, id *bson.ObjectID) (*PublicThanChuKinhRef, error) {
	if id == nil || id.IsZero() {
		return nil, nil
	}
	var k Kinh
	err := s.kinhColl.FindOne(ctx, bson.M{
		"_id": *id, "daXoa": false, "trangThai": TrangThaiXuatBan,
	}, options.FindOne().SetProjection(bson.M{
		"_id": 1, "slug": 1, "ten": 1, "anhBia": 1,
	})).Decode(&k)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("đọc Kinh liên quan công khai: %w", err)
	}
	return &PublicThanChuKinhRef{ID: k.ID.Hex(), Slug: k.Slug, Ten: k.Ten, AnhBia: k.AnhBia}, nil
}

// Detail trả Thần chú Xuất bản theo slug; redirectSlug khác rỗng khi slug cũ cần 301.
func (s *PublicThanChuService) Detail(ctx context.Context, slug string) (PublicThanChuDetail, string, error) {
	tc, redirectSlug, err := s.resolvePublished(ctx, slug)
	if err != nil {
		return PublicThanChuDetail{}, "", err
	}
	if redirectSlug != "" {
		return PublicThanChuDetail{}, redirectSlug, nil
	}
	tags, err := s.tagSlugs(ctx, tc.TagIDs)
	if err != nil {
		return PublicThanChuDetail{}, "", err
	}
	kinhRef, err := s.kinhLienQuan(ctx, tc.KinhLienQuanID)
	if err != nil {
		return PublicThanChuDetail{}, "", err
	}
	return PublicThanChuDetail{
		ID:             tc.ID.Hex(),
		Slug:           tc.Slug,
		Ten:            tc.Ten,
		LoaiChu:        tc.LoaiChu,
		LoiChu:         tc.LoiChu,
		YNghiaCongDung: tc.YNghiaCongDung,
		CachTung:       tc.CachTung,
		SoLanGoiY:      tc.SoLanGoiY,
		Nguon:          tc.Nguon,
		Tags:           tags,
		AnhBia:         tc.AnhBia,
		KinhLienQuan:   kinhRef,
	}, "", nil
}
