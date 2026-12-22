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

const CollectionTienDoDoc = "tien_do_doc"

// PublicRef là tham chiếu công khai tối giản (Bộ hoặc Nhóm kinh tổ tiên).
type PublicRef struct {
	Ten  string `json:"ten"`
	Slug string `json:"slug"`
}

// PublicBoSummary là Bộ trong API công khai.
type PublicBoSummary struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Ten         string `json:"ten"`
	HePhai      string `json:"hePhai"`
	MauTrinhBay string `json:"mauTrinhBay"`
	SoKinh      int    `json:"soKinh"`
}

// PublicKinhSummary là Kinh trong danh sách/cây thư viện công khai.
type PublicKinhSummary struct {
	ID         string          `json:"id"`
	Slug       string          `json:"slug"`
	Ten        string          `json:"ten"`
	HePhai     string          `json:"hePhai"`
	Bo         PublicBoSummary `json:"bo"`
	NhanSoKinh string          `json:"nhanSoKinh"`
	AnhBia     string          `json:"anhBia,omitempty"`
	Tags       []string        `json:"tags"`
	SoPham     int             `json:"soPham"`
}

// PublicKinhList là danh sách Kinh công khai có phân trang.
type PublicKinhList struct {
	Items    []PublicKinhSummary `json:"items"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
	Total    int                 `json:"total"`
}

// PublicBoDetail là chi tiết Bộ công khai (danh sách Kinh hoặc cây Nhóm kinh).
type PublicBoDetail struct {
	Bo           PublicBoSummary      `json:"bo"`
	MauTrinhBay  string               `json:"mauTrinhBay"`
	DanhSachKinh PublicKinhList       `json:"danhSachKinh"`
	CayNhomKinh  []PublicNhomKinhNode `json:"cayNhomKinh,omitempty"`
}

// PublicNhomKinhNode là nút cây Nhóm kinh công khai.
type PublicNhomKinhNode struct {
	ID    string               `json:"id"`
	Ten   string               `json:"ten"`
	Slug  string               `json:"slug"`
	ThuTu int                  `json:"thuTu"`
	Con   []PublicNhomKinhNode `json:"con"`
	Kinh  []PublicKinhSummary  `json:"kinh"`
}

// PublicMucCon là metadata mục con trong trình đọc.
type PublicMucCon struct {
	ID          string  `json:"id"`
	Loai        string  `json:"loai"`
	Ten         string  `json:"ten"`
	Slug        *string `json:"slug"`
	NhanHienThi string  `json:"nhanHienThi"`
	ThuTu       int     `json:"thuTu"`
}

// PublicDoan là một Đoạn trong trình đọc.
type PublicDoan struct {
	ID      string `json:"id"`
	ThuTu   int    `json:"thuTu"`
	NoiDung string `json:"noiDung"`
}

// PublicMucConContent là mục con hiện tại kèm toàn bộ Đoạn để SSR.
type PublicMucConContent struct {
	MucCon PublicMucCon `json:"mucCon"`
	Doan   []PublicDoan `json:"doan"`
}

// PublicLink là liên kết mục con/Kinh kế tiếp.
type PublicLink struct {
	Slug string `json:"slug"`
	Ten  string `json:"ten"`
}

// PublicKinhHeader là đầu đề Kinh trong trình đọc công khai.
type PublicKinhHeader struct {
	ID             string      `json:"id"`
	Slug           string      `json:"slug"`
	Ten            string      `json:"ten"`
	HePhai         string      `json:"hePhai"`
	MauTrinhBay    string      `json:"mauTrinhBay"`
	Bo             PublicRef   `json:"bo"`
	NhomKinhToTien []PublicRef `json:"nhomKinhToTien"`
	NhanSoKinh     string      `json:"nhanSoKinh"`
	AnhBia         string      `json:"anhBia,omitempty"`
	Tags           []string    `json:"tags"`
}

// PublicKinhReader là dữ liệu SSR cho trang đọc Kinh.
type PublicKinhReader struct {
	Kinh          PublicKinhHeader    `json:"kinh"`
	MucCons       []PublicMucCon      `json:"mucCons"`
	MucConHienTai PublicMucConContent `json:"mucConHienTai"`
	MucConTruoc   *PublicLink         `json:"mucConTruoc"`
	MucConKe      *PublicLink         `json:"mucConKe"`
	KinhKeTiep    *PublicLink         `json:"kinhKeTiep"`
	Khach         bool                `json:"khach"`
}

// PublicBoDetailFilter bộ lọc danh sách/cây Kinh trong Bộ công khai.
type PublicBoDetailFilter struct {
	Tag      string
	Page     int
	PageSize int
}

// PublicKinhFilter bộ lọc danh sách Kinh công khai.
type PublicKinhFilter struct {
	HePhai   string
	Bo       string
	Tag      string
	Page     int
	PageSize int
}

// PublicKinhService đọc dữ liệu Kinh công khai (chỉ nội dung Xuất bản, chưa xoá mềm).
type PublicKinhService struct {
	db           *database.DB
	boColl       *mongo.Collection
	nhomColl     *mongo.Collection
	kinhColl     *mongo.Collection
	mucColl      *mongo.Collection
	doanColl     *mongo.Collection
	tagColl      *mongo.Collection
	progressColl *mongo.Collection
	redirects    *SlugRedirectService
}

func NewPublicKinhService(db *database.DB) *PublicKinhService {
	return &PublicKinhService{
		db:           db,
		boColl:       db.Collection(CollectionBo),
		nhomColl:     db.Collection(CollectionNhomKinh),
		kinhColl:     db.Collection(CollectionKinh),
		mucColl:      db.Collection(CollectionMucCon),
		doanColl:     db.Collection(CollectionDoan),
		tagColl:      db.Collection(CollectionTag),
		progressColl: db.Collection(CollectionTienDoDoc),
		redirects:    NewSlugRedirectService(db),
	}
}

func normalizePublicPage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 50 {
		pageSize = 50
	}
	return page, pageSize
}

func publicPaginate(total int, page, pageSize int) (offset, end int) {
	offset = (page - 1) * pageSize
	if offset > total {
		offset = total
	}
	end = offset + pageSize
	if end > total {
		end = total
	}
	return offset, end
}

type publicKinhResolver struct {
	s            *PublicKinhService
	boByID       map[bson.ObjectID]*Bo
	boCount      map[bson.ObjectID]int
	scopeOrders  map[string]map[string]int
	tagSlugsByID map[bson.ObjectID]string
	tagsLoaded   bool
}

func newPublicKinhResolver(s *PublicKinhService) *publicKinhResolver {
	return &publicKinhResolver{
		s:            s,
		boByID:       make(map[bson.ObjectID]*Bo),
		boCount:      make(map[bson.ObjectID]int),
		scopeOrders:  make(map[string]map[string]int),
		tagSlugsByID: make(map[bson.ObjectID]string),
	}
}

func (r *publicKinhResolver) loadBo(ctx context.Context, id bson.ObjectID) (*Bo, error) {
	if bo, ok := r.boByID[id]; ok {
		return bo, nil
	}
	var bo Bo
	err := r.s.boColl.FindOne(ctx, bson.M{"_id": id, "daXoa": false}).Decode(&bo)
	if errors.Is(err, mongo.ErrNoDocuments) {
		r.boByID[id] = nil
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("đọc Bộ công khai: %w", err)
	}
	r.boByID[id] = &bo
	return &bo, nil
}

func (r *publicKinhResolver) countPublished(ctx context.Context, boID bson.ObjectID) (int, error) {
	if n, ok := r.boCount[boID]; ok {
		return n, nil
	}
	n, err := r.s.kinhColl.CountDocuments(ctx, bson.M{
		"boId": boID, "trangThai": TrangThaiXuatBan, "daXoa": false,
	})
	if err != nil {
		return 0, fmt.Errorf("đếm Kinh Xuất bản của Bộ: %w", err)
	}
	r.boCount[boID] = int(n)
	return int(n), nil
}

func (r *publicKinhResolver) loadTags(ctx context.Context) error {
	if r.tagsLoaded {
		return nil
	}
	cur, err := r.s.tagColl.Find(ctx, bson.M{"daXoa": false})
	if err != nil {
		return fmt.Errorf("đọc Tag công khai: %w", err)
	}
	var tags []Tag
	if err := cur.All(ctx, &tags); err != nil {
		return fmt.Errorf("decode Tag công khai: %w", err)
	}
	for _, t := range tags {
		r.tagSlugsByID[t.ID] = t.Slug
	}
	r.tagsLoaded = true
	return nil
}

func (r *publicKinhResolver) tagSlugs(ctx context.Context, ids []bson.ObjectID) ([]string, error) {
	if len(ids) == 0 {
		return []string{}, nil
	}
	if err := r.loadTags(ctx); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if slug, ok := r.tagSlugsByID[id]; ok {
			out = append(out, slug)
		}
	}
	return out, nil
}

func publicScopeKey(boID bson.ObjectID, nhomID *bson.ObjectID) string {
	nhom := "direct"
	if nhomID != nil {
		nhom = nhomID.Hex()
	}
	return boID.Hex() + ":" + nhom
}

func (r *publicKinhResolver) scopeOrder(ctx context.Context, boID bson.ObjectID, nhomID *bson.ObjectID) (map[string]int, error) {
	key := publicScopeKey(boID, nhomID)
	if order, ok := r.scopeOrders[key]; ok {
		return order, nil
	}
	filter := bson.M{"boId": boID, "daXoa": false}
	if nhomID != nil {
		filter["nhomKinhId"] = *nhomID
	} else {
		filter["nhomKinhId"] = nil
	}
	cur, err := r.s.kinhColl.Find(ctx, filter,
		options.Find().
			SetProjection(bson.M{"_id": 1}).
			SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("đọc thứ tự Kinh trong phạm vi: %w", err)
	}
	var rows []struct {
		ID bson.ObjectID `bson:"_id"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("decode thứ tự Kinh: %w", err)
	}
	order := make(map[string]int, len(rows))
	for i, row := range rows {
		order[row.ID.Hex()] = i + 1
	}
	r.scopeOrders[key] = order
	return order, nil
}

func (s *PublicKinhService) resolveTagSlug(ctx context.Context, slug string) (bson.ObjectID, bool, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return bson.NilObjectID, false, nil
	}
	var tag struct {
		ID bson.ObjectID `bson:"_id"`
	}
	err := s.tagColl.FindOne(ctx, bson.M{"slug": slug, "daXoa": false},
		options.FindOne().SetProjection(bson.M{"_id": 1})).Decode(&tag)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return bson.NilObjectID, false, nil
	}
	if err != nil {
		return bson.NilObjectID, false, fmt.Errorf("tìm Tag công khai: %w", err)
	}
	return tag.ID, true, nil
}

func (r *publicKinhResolver) kinhSummary(ctx context.Context, k Kinh) (PublicKinhSummary, error) {
	bo, err := r.loadBo(ctx, k.BoID)
	if err != nil {
		return PublicKinhSummary{}, err
	}
	boSummary := PublicBoSummary{}
	nhan := ""
	hePhai := ""
	mau := ""
	if bo != nil {
		soKinh, err := r.countPublished(ctx, bo.ID)
		if err != nil {
			return PublicKinhSummary{}, err
		}
		boSummary = PublicBoSummary{
			ID: bo.ID.Hex(), Slug: bo.Slug, Ten: bo.Ten, HePhai: bo.HePhai, MauTrinhBay: bo.MauTrinhBay, SoKinh: soKinh,
		}
		hePhai = bo.HePhai
		mau = bo.MauTrinhBay
		if mau == MauNamTongKinhRoi {
			if override := strings.TrimSpace(k.NhanSoKinh); override != "" {
				nhan = override
			} else {
				order, err := r.scopeOrder(ctx, k.BoID, k.NhomKinhID)
				if err != nil {
					return PublicKinhSummary{}, err
				}
				if n := order[k.ID.Hex()]; n > 0 {
					nhan = fmt.Sprintf("Kinh số %d", n)
				}
			}
		}
	}
	tags, err := r.tagSlugs(ctx, k.TagIDs)
	if err != nil {
		return PublicKinhSummary{}, err
	}
	soPham, err := r.s.mucColl.CountDocuments(ctx, bson.M{"kinhId": k.ID, "daXoa": false})
	if err != nil {
		return PublicKinhSummary{}, fmt.Errorf("đếm mục con công khai: %w", err)
	}
	return PublicKinhSummary{
		ID: k.ID.Hex(), Slug: k.Slug, Ten: k.Ten, HePhai: hePhai, Bo: boSummary,
		NhanSoKinh: nhan, AnhBia: k.AnhBia, Tags: tags, SoPham: int(soPham),
	}, nil
}

// ListBo trả các Bộ đang hoạt động có ít nhất một Kinh Xuất bản.
func (s *PublicKinhService) ListBo(ctx context.Context, hePhai string) ([]PublicBoSummary, error) {
	hePhai = strings.TrimSpace(hePhai)
	if hePhai != "" && hePhai != HePhaiDaiThua && hePhai != HePhaiNamTong {
		return nil, validationErr("hePhai", "INVALID_ENUM", "Hệ phái không hợp lệ.")
	}
	filter := bson.M{"daXoa": false}
	if hePhai != "" {
		filter["hePhai"] = hePhai
	}
	cur, err := s.boColl.Find(ctx, filter,
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("liệt kê Bộ công khai: %w", err)
	}
	var bos []Bo
	if err := cur.All(ctx, &bos); err != nil {
		return nil, fmt.Errorf("decode Bộ công khai: %w", err)
	}
	res := newPublicKinhResolver(s)
	out := make([]PublicBoSummary, 0, len(bos))
	for _, bo := range bos {
		n, err := res.countPublished(ctx, bo.ID)
		if err != nil {
			return nil, err
		}
		if n == 0 {
			continue
		}
		out = append(out, PublicBoSummary{
			ID: bo.ID.Hex(), Slug: bo.Slug, Ten: bo.Ten, HePhai: bo.HePhai, MauTrinhBay: bo.MauTrinhBay, SoKinh: n,
		})
	}
	return out, nil
}

// ListKinh trả danh sách Kinh Xuất bản theo bộ lọc và phân trang.
func (s *PublicKinhService) ListKinh(ctx context.Context, f PublicKinhFilter) (PublicKinhList, error) {
	page, pageSize := normalizePublicPage(f.Page, f.PageSize)
	hePhai := strings.TrimSpace(f.HePhai)
	if hePhai != "" && hePhai != HePhaiDaiThua && hePhai != HePhaiNamTong {
		return PublicKinhList{}, validationErr("hePhai", "INVALID_ENUM", "Hệ phái không hợp lệ.")
	}
	out := PublicKinhList{Items: []PublicKinhSummary{}, Page: page, PageSize: pageSize}
	filter := bson.M{"trangThai": TrangThaiXuatBan, "daXoa": false}

	if boSlug := strings.TrimSpace(f.Bo); boSlug != "" {
		var bo Bo
		err := s.boColl.FindOne(ctx, bson.M{"slug": boSlug, "daXoa": false}).Decode(&bo)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return out, nil
		}
		if err != nil {
			return PublicKinhList{}, fmt.Errorf("tìm Bộ công khai: %w", err)
		}
		if hePhai != "" && bo.HePhai != hePhai {
			return out, nil
		}
		filter["boId"] = bo.ID
	} else if hePhai != "" {
		cur, err := s.boColl.Find(ctx, bson.M{"hePhai": hePhai, "daXoa": false},
			options.Find().SetProjection(bson.M{"_id": 1}))
		if err != nil {
			return PublicKinhList{}, fmt.Errorf("tìm Bộ theo Hệ phái: %w", err)
		}
		var bos []struct {
			ID bson.ObjectID `bson:"_id"`
		}
		if err := cur.All(ctx, &bos); err != nil {
			return PublicKinhList{}, fmt.Errorf("decode Bộ theo Hệ phái: %w", err)
		}
		if len(bos) == 0 {
			return out, nil
		}
		ids := make([]bson.ObjectID, len(bos))
		for i, bo := range bos {
			ids[i] = bo.ID
		}
		filter["boId"] = bson.M{"$in": ids}
	}
	if tagSlug := strings.TrimSpace(f.Tag); tagSlug != "" {
		tagID, ok, err := s.resolveTagSlug(ctx, tagSlug)
		if err != nil {
			return PublicKinhList{}, err
		}
		if !ok {
			return out, nil
		}
		filter["tagIds"] = tagID
	}
	total, err := s.kinhColl.CountDocuments(ctx, filter)
	if err != nil {
		return PublicKinhList{}, fmt.Errorf("đếm Kinh công khai: %w", err)
	}
	out.Total = int(total)
	cur, err := s.kinhColl.Find(ctx, filter,
		options.Find().
			SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}).
			SetSkip(int64((page-1)*pageSize)).
			SetLimit(int64(pageSize)))
	if err != nil {
		return PublicKinhList{}, fmt.Errorf("liệt kê Kinh công khai: %w", err)
	}
	var kins []Kinh
	if err := cur.All(ctx, &kins); err != nil {
		return PublicKinhList{}, fmt.Errorf("decode Kinh công khai: %w", err)
	}
	res := newPublicKinhResolver(s)
	for _, k := range kins {
		summary, err := res.kinhSummary(ctx, k)
		if err != nil {
			return PublicKinhList{}, err
		}
		out.Items = append(out.Items, summary)
	}
	return out, nil
}

// BoDetail trả chi tiết Bộ công khai: danh sách Kinh (Đại thừa/Tiểu Bộ) hoặc cây
// Nhóm kinh + Kinh trực tiếp dưới Bộ (Nam tông — Kinh rời).
func (s *PublicKinhService) BoDetail(ctx context.Context, slug string, f PublicBoDetailFilter) (PublicBoDetail, error) {
	page, pageSize := normalizePublicPage(f.Page, f.PageSize)
	var bo Bo
	err := s.boColl.FindOne(ctx, bson.M{"slug": strings.TrimSpace(slug), "daXoa": false}).Decode(&bo)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return PublicBoDetail{}, ErrNotFound
	}
	if err != nil {
		return PublicBoDetail{}, fmt.Errorf("đọc Bộ công khai: %w", err)
	}
	res := newPublicKinhResolver(s)
	totalPublished, err := res.countPublished(ctx, bo.ID)
	if err != nil {
		return PublicBoDetail{}, err
	}
	if totalPublished == 0 {
		return PublicBoDetail{}, ErrNotFound
	}
	detail := PublicBoDetail{
		Bo: PublicBoSummary{
			ID: bo.ID.Hex(), Slug: bo.Slug, Ten: bo.Ten, HePhai: bo.HePhai, MauTrinhBay: bo.MauTrinhBay, SoKinh: totalPublished,
		},
		MauTrinhBay:  bo.MauTrinhBay,
		DanhSachKinh: PublicKinhList{Items: []PublicKinhSummary{}, Page: page, PageSize: pageSize},
	}

	noMatch := false
	baseFilter := bson.M{"boId": bo.ID, "trangThai": TrangThaiXuatBan, "daXoa": false}
	if tagSlug := strings.TrimSpace(f.Tag); tagSlug != "" {
		tagID, ok, err := s.resolveTagSlug(ctx, tagSlug)
		if err != nil {
			return PublicBoDetail{}, err
		}
		if !ok {
			noMatch = true
		} else {
			baseFilter["tagIds"] = tagID
		}
	}
	if bo.MauTrinhBay != MauNamTongKinhRoi {
		if noMatch {
			return detail, nil
		}
		total, err := s.kinhColl.CountDocuments(ctx, baseFilter)
		if err != nil {
			return PublicBoDetail{}, fmt.Errorf("đếm Kinh của Bộ: %w", err)
		}
		detail.DanhSachKinh.Total = int(total)
		cur, err := s.kinhColl.Find(ctx, baseFilter,
			options.Find().
				SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}).
				SetSkip(int64((page-1)*pageSize)).
				SetLimit(int64(pageSize)))
		if err != nil {
			return PublicBoDetail{}, fmt.Errorf("liệt kê Kinh của Bộ: %w", err)
		}
		var kins []Kinh
		if err := cur.All(ctx, &kins); err != nil {
			return PublicBoDetail{}, fmt.Errorf("decode Kinh của Bộ: %w", err)
		}
		for _, k := range kins {
			summary, err := res.kinhSummary(ctx, k)
			if err != nil {
				return PublicBoDetail{}, err
			}
			detail.DanhSachKinh.Items = append(detail.DanhSachKinh.Items, summary)
		}
		return detail, nil
	}

	// Nam tông — Kinh rời: cây Nhóm kinh + Kinh trực tiếp dưới Bộ.
	detail.CayNhomKinh = []PublicNhomKinhNode{}
	if noMatch {
		return detail, nil
	}
	cur, err := s.kinhColl.Find(ctx, baseFilter,
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return PublicBoDetail{}, fmt.Errorf("liệt kê Kinh Nam tông công khai: %w", err)
	}
	var allKins []Kinh
	if err := cur.All(ctx, &allKins); err != nil {
		return PublicBoDetail{}, fmt.Errorf("decode Kinh Nam tông công khai: %w", err)
	}
	direct := make([]Kinh, 0)
	byNhom := make(map[bson.ObjectID][]Kinh)
	for _, k := range allKins {
		if k.NhomKinhID == nil {
			direct = append(direct, k)
		} else {
			byNhom[*k.NhomKinhID] = append(byNhom[*k.NhomKinhID], k)
		}
	}
	detail.DanhSachKinh.Total = len(direct)
	offset, end := publicPaginate(len(direct), page, pageSize)
	for _, k := range direct[offset:end] {
		summary, err := res.kinhSummary(ctx, k)
		if err != nil {
			return PublicBoDetail{}, err
		}
		detail.DanhSachKinh.Items = append(detail.DanhSachKinh.Items, summary)
	}

	// Dựng cây Nhóm kinh đang hoạt động, cắt nhánh không có Kinh Xuất bản khớp lọc.
	ncur, err := s.nhomColl.Find(ctx, bson.M{"boId": bo.ID, "daXoa": false},
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return PublicBoDetail{}, fmt.Errorf("liệt kê Nhóm kinh công khai: %w", err)
	}
	var nodes []NhomKinh
	if err := ncur.All(ctx, &nodes); err != nil {
		return PublicBoDetail{}, fmt.Errorf("decode Nhóm kinh công khai: %w", err)
	}
	children := make(map[string][]NhomKinh)
	for _, nk := range nodes {
		parentKey := ""
		if nk.ChaID != nil {
			parentKey = nk.ChaID.Hex()
		}
		children[parentKey] = append(children[parentKey], nk)
	}
	// Prepare summaries for Kinh under groups once.
	summaryByNhom := make(map[bson.ObjectID][]PublicKinhSummary)
	for nhomID, kins := range byNhom {
		list := make([]PublicKinhSummary, 0, len(kins))
		for _, k := range kins {
			summary, err := res.kinhSummary(ctx, k)
			if err != nil {
				return PublicBoDetail{}, err
			}
			list = append(list, summary)
		}
		summaryByNhom[nhomID] = list
	}
	var build func(parentKey string) ([]PublicNhomKinhNode, error)
	build = func(parentKey string) ([]PublicNhomKinhNode, error) {
		out := make([]PublicNhomKinhNode, 0)
		for _, nk := range children[parentKey] {
			con, err := build(nk.ID.Hex())
			if err != nil {
				return nil, err
			}
			kinh := summaryByNhom[nk.ID]
			if kinh == nil {
				kinh = []PublicKinhSummary{}
			}
			if len(con) == 0 && len(kinh) == 0 {
				continue
			}
			out = append(out, PublicNhomKinhNode{
				ID: nk.ID.Hex(), Ten: nk.Ten, Slug: nk.Slug, ThuTu: nk.ThuTu, Con: con, Kinh: kinh,
			})
		}
		return out, nil
	}
	tree, err := build("")
	if err != nil {
		return PublicBoDetail{}, err
	}
	detail.CayNhomKinh = tree
	return detail, nil
}

func (s *PublicKinhService) publicMucSummaries(mucs []MucCon) []PublicMucCon {
	out := make([]PublicMucCon, 0, len(mucs))
	for i, mc := range mucs {
		nhan := ""
		if mc.Loai != LoaiToanVan {
			if override := strings.TrimSpace(mc.NhanGhiDe); override != "" {
				nhan = override
			} else if mc.Loai == LoaiTungPham {
				nhan = NhanTungPhamMacDinh(i + 1)
			} else {
				nhan = NhanSoPhamMacDinh(i + 1)
			}
		}
		var slug *string
		if mc.Loai != LoaiToanVan && mc.Slug != nil && strings.TrimSpace(*mc.Slug) != "" {
			v := *mc.Slug
			slug = &v
		}
		out = append(out, PublicMucCon{
			ID: mc.ID.Hex(), Loai: mc.Loai, Ten: mc.Ten, Slug: slug, NhanHienThi: nhan, ThuTu: mc.ThuTu,
		})
	}
	return out
}

func (s *PublicKinhService) resolvePublishedKinh(ctx context.Context, slug string) (Kinh, string, error) {
	var k Kinh
	err := s.kinhColl.FindOne(ctx, bson.M{"slug": strings.TrimSpace(slug), "daXoa": false}).Decode(&k)
	if err == nil {
		if k.TrangThai != TrangThaiXuatBan {
			return Kinh{}, "", ErrNotFound
		}
		return k, "", nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return Kinh{}, "", fmt.Errorf("đọc Kinh công khai: %w", err)
	}
	rd, rerr := s.redirects.Resolve(ctx, LoaiNoiDungKinh, strings.TrimSpace(slug))
	if errors.Is(rerr, ErrNotFound) {
		return Kinh{}, "", ErrNotFound
	}
	if rerr != nil {
		return Kinh{}, "", rerr
	}
	var target Kinh
	terr := s.kinhColl.FindOne(ctx, bson.M{"_id": rd.NoiDungID, "daXoa": false}).Decode(&target)
	if errors.Is(terr, mongo.ErrNoDocuments) {
		return Kinh{}, "", ErrNotFound
	}
	if terr != nil {
		return Kinh{}, "", fmt.Errorf("đọc Kinh đích chuyển hướng: %w", terr)
	}
	if target.TrangThai != TrangThaiXuatBan || target.Slug == "" {
		return Kinh{}, "", ErrNotFound
	}
	return target, target.Slug, nil
}

func (s *PublicKinhService) nextPublishedKinh(ctx context.Context, k Kinh) (*PublicLink, error) {
	filter := bson.M{"boId": k.BoID, "trangThai": TrangThaiXuatBan, "daXoa": false}
	if k.NhomKinhID != nil {
		filter["nhomKinhId"] = *k.NhomKinhID
	} else {
		filter["nhomKinhId"] = nil
	}
	cur, err := s.kinhColl.Find(ctx, filter,
		options.Find().
			SetProjection(bson.M{"_id": 1, "slug": 1, "ten": 1}).
			SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("tìm Kinh kế tiếp: %w", err)
	}
	var rows []struct {
		ID   bson.ObjectID `bson:"_id"`
		Slug string        `bson:"slug"`
		Ten  string        `bson:"ten"`
	}
	if err := cur.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("decode Kinh kế tiếp: %w", err)
	}
	for i, row := range rows {
		if row.ID == k.ID && i+1 < len(rows) {
			next := rows[i+1]
			return &PublicLink{Slug: next.Slug, Ten: next.Ten}, nil
		}
	}
	return nil, nil
}

// Reader trả dữ liệu đọc Kinh Xuất bản cho slug/mucSlug; redirectSlug khác rỗng khi slug cũ
// cần 301. userID nil nghĩa là Khách; nếu có Tiến độ đọc hợp lệ thì mở đúng mục/Đoạn đã lưu.
func (s *PublicKinhService) Reader(ctx context.Context, slug, mucSlug string, userID *bson.ObjectID) (PublicKinhReader, string, error) {
	k, redirectSlug, err := s.resolvePublishedKinh(ctx, slug)
	if err != nil {
		return PublicKinhReader{}, "", err
	}
	if redirectSlug != "" {
		return PublicKinhReader{}, redirectSlug, nil
	}

	cur, err := s.mucColl.Find(ctx, bson.M{"kinhId": k.ID, "daXoa": false},
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return PublicKinhReader{}, "", fmt.Errorf("đọc mục con Kinh công khai: %w", err)
	}
	var mucs []MucCon
	if err := cur.All(ctx, &mucs); err != nil {
		return PublicKinhReader{}, "", fmt.Errorf("decode mục con Kinh công khai: %w", err)
	}
	if len(mucs) == 0 {
		return PublicKinhReader{}, "", ErrNotFound
	}
	summaries := s.publicMucSummaries(mucs)
	currentIdx := 0

	mucSlug = strings.TrimSpace(mucSlug)
	if mucSlug != "" {
		found := -1
		for i := range summaries {
			if summaries[i].Slug != nil && *summaries[i].Slug == mucSlug {
				found = i
				break
			}
		}
		if found < 0 {
			return PublicKinhReader{}, "", ErrNotFound
		}
		currentIdx = found
	} else if userID != nil {
		var prog struct {
			MucConID bson.ObjectID `bson:"mucConId"`
			DoanID   string        `bson:"doanId"`
		}
		perr := s.progressColl.FindOne(ctx, bson.M{"nguoiDungId": *userID, "kinhId": k.ID}).Decode(&prog)
		if perr != nil && !errors.Is(perr, mongo.ErrNoDocuments) {
			return PublicKinhReader{}, "", fmt.Errorf("đọc Tiến độ đọc: %w", perr)
		}
		if perr == nil && !prog.MucConID.IsZero() && prog.DoanID != "" {
			savedIdx := -1
			for i, mc := range mucs {
				if mc.ID == prog.MucConID {
					savedIdx = i
					break
				}
			}
			if savedIdx >= 0 {
				n, cerr := s.doanColl.CountDocuments(ctx, bson.M{
					"_id": prog.DoanID, "kinhId": k.ID, "mucConId": prog.MucConID, "daXoa": false,
				})
				if cerr != nil {
					return PublicKinhReader{}, "", fmt.Errorf("kiểm tra Đoạn Tiến độ đọc: %w", cerr)
				}
				if n > 0 {
					currentIdx = savedIdx
				}
			}
		}
	}

	current := mucs[currentIdx]
	dcur, err := s.doanColl.Find(ctx, bson.M{"mucConId": current.ID, "kinhId": k.ID, "daXoa": false},
		options.Find().SetSort(bson.D{{Key: "thuTu", Value: 1}, {Key: "_id", Value: 1}}))
	if err != nil {
		return PublicKinhReader{}, "", fmt.Errorf("đọc Đoạn công khai: %w", err)
	}
	var doanRows []Doan
	if err := dcur.All(ctx, &doanRows); err != nil {
		return PublicKinhReader{}, "", fmt.Errorf("decode Đoạn công khai: %w", err)
	}
	doans := make([]PublicDoan, 0, len(doanRows))
	for _, d := range doanRows {
		doans = append(doans, PublicDoan{ID: d.ID, ThuTu: d.ThuTu, NoiDung: d.NoiDung})
	}

	res := newPublicKinhResolver(s)
	bo, err := res.loadBo(ctx, k.BoID)
	if err != nil {
		return PublicKinhReader{}, "", err
	}
	header := PublicKinhHeader{
		ID: k.ID.Hex(), Slug: k.Slug, Ten: k.Ten, AnhBia: k.AnhBia,
		NhomKinhToTien: []PublicRef{}, Tags: []string{},
	}
	if bo != nil {
		header.HePhai = bo.HePhai
		header.MauTrinhBay = bo.MauTrinhBay
		header.Bo = PublicRef{Ten: bo.Ten, Slug: bo.Slug}
		if bo.MauTrinhBay == MauNamTongKinhRoi {
			if override := strings.TrimSpace(k.NhanSoKinh); override != "" {
				header.NhanSoKinh = override
			} else {
				order, oerr := res.scopeOrder(ctx, k.BoID, k.NhomKinhID)
				if oerr != nil {
					return PublicKinhReader{}, "", oerr
				}
				if n := order[k.ID.Hex()]; n > 0 {
					header.NhanSoKinh = fmt.Sprintf("Kinh số %d", n)
				}
			}
		}
	}
	if k.NhomKinhID != nil {
		path, berr := NewNhomKinhService(s.db).Breadcrumb(ctx, *k.NhomKinhID)
		if berr == nil {
			for _, nk := range path {
				header.NhomKinhToTien = append(header.NhomKinhToTien, PublicRef{Ten: nk.Ten, Slug: nk.Slug})
			}
		} else if !errors.Is(berr, ErrNotFound) {
			return PublicKinhReader{}, "", berr
		}
	}
	tags, err := res.tagSlugs(ctx, k.TagIDs)
	if err != nil {
		return PublicKinhReader{}, "", err
	}
	header.Tags = tags

	var prev, next *PublicLink
	linkFor := func(s PublicMucCon) *PublicLink {
		if s.Slug == nil {
			return nil
		}
		return &PublicLink{Slug: *s.Slug, Ten: s.Ten}
	}
	if currentIdx > 0 {
		prev = linkFor(summaries[currentIdx-1])
	}
	if currentIdx+1 < len(summaries) {
		next = linkFor(summaries[currentIdx+1])
	}
	var kinhKeTiep *PublicLink
	if len(mucs) == 1 && mucs[0].Loai == LoaiToanVan {
		kinhKeTiep, err = s.nextPublishedKinh(ctx, k)
		if err != nil {
			return PublicKinhReader{}, "", err
		}
	}

	reader := PublicKinhReader{
		Kinh:    header,
		MucCons: summaries,
		MucConHienTai: PublicMucConContent{
			MucCon: summaries[currentIdx],
			Doan:   doans,
		},
		MucConTruoc: prev,
		MucConKe:    next,
		KinhKeTiep:  kinhKeTiep,
		Khach:       userID == nil,
	}
	return reader, "", nil
}
