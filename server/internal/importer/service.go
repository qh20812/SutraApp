package importer

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/ids"
	"sutraapp/server/internal/outbox"
)

// ImportError lỗi nghiệp vụ import (map sang HTTP status ở handler).
type ImportError struct {
	Code    string
	Message string
	Details any
}

func (e *ImportError) Error() string { return e.Message }

// ErrorCode trả mã lỗi import nếu err là *ImportError.
func ErrorCode(err error) string {
	var ie *ImportError
	if errors.As(err, &ie) {
		return ie.Code
	}
	return ""
}

// Resolution chỉ định cách xử lý một xung đột slug.
type Resolution struct {
	Slug     string `json:"slug"`
	HanhDong string `json:"hanhDong"`
	SlugMoi  string `json:"slugMoi,omitempty"`
}

// ExpectedVersion là phiên bản bản ghi tại thời điểm xem trước.
type ExpectedVersion struct {
	ID       string `json:"id,omitempty"`
	Slug     string `json:"slug"`
	PhienBan *int   `json:"phienBan"`
}

// PreviewItem mô tả một bản ghi trong báo cáo xem trước.
type PreviewItem struct {
	ThuTu       int     `json:"thuTu"`
	ID          *string `json:"id,omitempty"`
	Khoa        string  `json:"khoa"`
	HanhDong    string  `json:"hanhDong"`
	PhienBan    *int    `json:"phienBan"`
	XungDotSlug bool    `json:"xungDotSlug"`
	SlugHienCo  *string `json:"slugHienCo,omitempty"`
}

// XungDotSlug mô tả slug trùng với nội dung đã có trong hệ thống.
type XungDotSlug struct {
	ThuTu       int      `json:"thuTu"`
	Slug        string   `json:"slug"`
	LoaiNoiDung string   `json:"loaiNoiDung"`
	IDHienCo    string   `json:"idHienCo"`
	LuaChon     []string `json:"luaChon"`
}

// Preview là báo cáo xem trước tệp import.
type Preview struct {
	DinhDang    string        `json:"dinhDang"`
	LoaiNoiDung string        `json:"loaiNoiDung"`
	TongBanGhi  int           `json:"tongBanGhi"`
	SeTaoMoi    int           `json:"seTaoMoi"`
	SeCapNhat   int           `json:"seCapNhat"`
	SeBoQua     int           `json:"seBoQua"`
	Items       []PreviewItem `json:"items"`
	Loi         []ParseError  `json:"loi"`
	XungDot     []XungDotSlug `json:"xungDot"`
	CoTheGhi    bool          `json:"coTheGhi"`
}

// CommitItem là kết quả ghi một bản ghi.
type CommitItem struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	HanhDong  string `json:"hanhDong"`
	TrangThai string `json:"trangThai"`
	PhienBan  int    `json:"phienBan"`
}

// CommitResult tổng hợp kết quả commit.
type CommitResult struct {
	Created int          `json:"created"`
	Updated int          `json:"updated"`
	Skipped int          `json:"skipped"`
	Items   []CommitItem `json:"items"`
}

// ServiceOption cấu hình Service.
type ServiceOption func(*Service)

// WithBeforeWriteHook cho phép chèn lỗi trước khi ghi bản ghi thứ recordIndex (dùng test).
func WithBeforeWriteHook(fn func(recordIndex int) error) ServiceOption {
	return func(s *Service) { s.beforeWriteHook = fn }
}

// Service xem trước và ghi dữ liệu import.
type Service struct {
	db              *database.DB
	queue           *outbox.Queue
	kinh            *content.KinhService
	truyen          *content.TruyenService
	thanChu         *content.ThanChuService
	nhomKinh        *content.NhomKinhService
	boColl          *mongo.Collection
	tagColl         *mongo.Collection
	chuDeColl       *mongo.Collection
	beforeWriteHook func(recordIndex int) error
}

func NewService(db *database.DB, q *outbox.Queue, opts ...ServiceOption) *Service {
	if q == nil {
		q = outbox.NewQueue(db)
	}
	s := &Service{
		db:        db,
		queue:     q,
		kinh:      content.NewKinhService(db, q),
		truyen:    content.NewTruyenService(db, q),
		thanChu:   content.NewThanChuService(db, q),
		nhomKinh:  content.NewNhomKinhService(db),
		boColl:    db.Collection(content.CollectionBo),
		tagColl:   db.Collection(content.CollectionTag),
		chuDeColl: db.Collection(content.CollectionChuDe),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func loaiFromSnake(s string) string {
	switch s {
	case LoaiKinh:
		return content.LoaiNoiDungKinh
	case LoaiTruyen:
		return content.LoaiNoiDungTruyen
	case LoaiThanChu:
		return content.LoaiNoiDungThanChu
	default:
		return ""
	}
}

func loaiToSnake(loai string) string {
	switch loai {
	case content.LoaiNoiDungKinh:
		return LoaiKinh
	case content.LoaiNoiDungTruyen:
		return LoaiTruyen
	case content.LoaiNoiDungThanChu:
		return LoaiThanChu
	default:
		return loai
	}
}

func collectionFor(loai string) string {
	switch loai {
	case content.LoaiNoiDungKinh:
		return content.CollectionKinh
	case content.LoaiNoiDungTruyen:
		return content.CollectionTruyen
	case content.LoaiNoiDungThanChu:
		return content.CollectionThanChu
	default:
		return ""
	}
}

type existingRecord struct {
	ID        bson.ObjectID `bson:"_id"`
	Slug      string        `bson:"slug"`
	PhienBan  int           `bson:"phienBan"`
	TrangThai string        `bson:"trangThai"`
}

func (s *Service) findActiveBySlug(ctx context.Context, loai, slug string) (*existingRecord, error) {
	collName := collectionFor(loai)
	if collName == "" || slug == "" {
		return nil, nil
	}
	var rec existingRecord
	err := s.db.Collection(collName).FindOne(ctx,
		bson.M{"slug": slug, "daXoa": false},
		options.FindOne().SetProjection(bson.M{"_id": 1, "slug": 1, "phienBan": 1, "trangThai": 1}),
	).Decode(&rec)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("tìm bản ghi %s theo slug: %w", loai, err)
	}
	return &rec, nil
}

func (s *Service) findActiveByID(ctx context.Context, loai string, id bson.ObjectID) (*existingRecord, error) {
	collName := collectionFor(loai)
	if collName == "" || id.IsZero() {
		return nil, nil
	}
	var rec existingRecord
	err := s.db.Collection(collName).FindOne(ctx,
		bson.M{"_id": id, "daXoa": false},
		options.FindOne().SetProjection(bson.M{"_id": 1, "slug": 1, "phienBan": 1, "trangThai": 1}),
	).Decode(&rec)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("tìm bản ghi %s theo id: %w", loai, err)
	}
	return &rec, nil
}

type itemPlan struct {
	index          int
	item           Item
	loai           string
	fileSlug       string
	target         *existingRecord
	conflict       *XungDotSlug
	errors         []ParseError
	bo             *content.Bo
	nhomKinh       []NhomKinhInput
	tagIDs         []bson.ObjectID
	chuDe          []string
	kinhLienQuanID *bson.ObjectID
	markdown       bool
}

func (p *itemPlan) addErr(relPath, ma, msg string) {
	path := relPath
	if !p.markdown && relPath != "" {
		path = "items[" + fmt.Sprint(p.index) + "]." + relPath
	} else if !p.markdown && relPath == "" {
		path = "items[" + fmt.Sprint(p.index) + "]"
	}
	p.errors = append(p.errors, ParseError{
		ThuTu:     p.index,
		DuongDan:  path,
		Ma:        ma,
		ThongDiep: msg,
	})
}

// Preview phân tích tệp và trả báo cáo xem trước, không ghi dữ liệu.
func (s *Service) Preview(ctx context.Context, data []byte, formLoai string) (Preview, error) {
	_, _, preview, err := s.buildPlan(ctx, data, formLoai)
	return preview, err
}

func (s *Service) buildPlan(ctx context.Context, data []byte, formLoai string) (Document, []*itemPlan, Preview, error) {
	doc := Parse(data, formLoai)
	preview := Preview{
		DinhDang:    doc.DinhDang,
		LoaiNoiDung: doc.LoaiNoiDung,
		TongBanGhi:  len(doc.Items),
		Items:       make([]PreviewItem, 0, len(doc.Items)),
		Loi:         make([]ParseError, 0),
		XungDot:     make([]XungDotSlug, 0),
	}
	preview.Loi = append(preview.Loi, doc.Loi...)
	allErrors := preview.Loi
	plans := make([]*itemPlan, 0, len(doc.Items))
	loai := loaiFromSnake(doc.LoaiNoiDung)
	for i := range doc.Items {
		it := doc.Items[i]
		p := &itemPlan{
			index:    i,
			item:     it,
			loai:     loai,
			fileSlug: it.Slug,
			markdown: doc.DinhDang == DinhDangMarkdown,
		}
		if loai == "" {
			plans = append(plans, p)
			preview.Items = append(preview.Items, PreviewItem{
				ThuTu: i, Khoa: it.Slug, HanhDong: "", PhienBan: nil,
			})
			continue
		}
		// Xác định bản ghi đích theo id (ưu tiên) hoặc slug.
		if it.ID != "" {
			if id, err := bson.ObjectIDFromHex(it.ID); err == nil {
				target, derr := s.findActiveByID(ctx, loai, id)
				if derr != nil {
					return doc, nil, preview, derr
				}
				if target == nil {
					p.addErr("id", MaValidationError, "Không tìm thấy bản ghi cần cập nhật.")
				} else {
					p.target = target
					if it.Slug != "" && it.Slug != target.Slug {
						other, serr := s.findActiveBySlug(ctx, loai, it.Slug)
						if serr != nil {
							return doc, nil, preview, serr
						}
						if other != nil && other.ID != target.ID {
							p.addErr("slug", MaValidationError, "Slug đã được sử dụng bởi bản ghi khác.")
						}
					}
				}
			}
		} else if it.Slug != "" {
			target, derr := s.findActiveBySlug(ctx, loai, it.Slug)
			if derr != nil {
				return doc, nil, preview, derr
			}
			if target != nil {
				p.target = target
				p.conflict = &XungDotSlug{
					ThuTu:       i,
					Slug:        it.Slug,
					LoaiNoiDung: loaiToSnake(loai),
					IDHienCo:    target.ID.Hex(),
					LuaChon:     []string{HanhDongCapNhat, HanhDongBoQua, HanhDongTaoMoi},
				}
			}
		}
		// Kiểm tra tham chiếu DB theo loại nội dung.
		var rerr error
		switch loai {
		case content.LoaiNoiDungKinh:
			rerr = s.resolveKinhRefs(ctx, p)
		case content.LoaiNoiDungTruyen:
			rerr = s.resolveTruyenRefs(ctx, p)
		case content.LoaiNoiDungThanChu:
			rerr = s.resolveThanChuRefs(ctx, p)
		}
		if rerr != nil {
			return doc, nil, preview, rerr
		}
		allErrors = append(allErrors, p.errors...)
		plans = append(plans, p)

		action := HanhDongTaoMoi
		if p.target != nil {
			action = HanhDongCapNhat
		}
		pi := PreviewItem{
			ThuTu:    i,
			Khoa:     it.Slug,
			HanhDong: action,
		}
		if p.target != nil {
			hid := p.target.ID.Hex()
			pi.ID = &hid
			v := p.target.PhienBan
			pi.PhienBan = &v
		}
		if p.conflict != nil {
			pi.XungDotSlug = true
			sh := p.target.Slug
			pi.SlugHienCo = &sh
			preview.XungDot = append(preview.XungDot, *p.conflict)
			preview.SeCapNhat++
		} else if p.target != nil {
			preview.SeCapNhat++
		} else {
			preview.SeTaoMoi++
		}
		preview.Items = append(preview.Items, pi)
	}
	preview.Loi = allErrors
	if preview.Loi == nil {
		preview.Loi = make([]ParseError, 0)
	}
	preview.CoTheGhi = len(preview.Loi) == 0 && len(preview.XungDot) == 0
	return doc, plans, preview, nil
}

func (s *Service) resolveTagIDs(ctx context.Context, p *itemPlan, rawTags []string) ([]bson.ObjectID, error) {
	out := make([]bson.ObjectID, 0, len(rawTags))
	seen := make(map[bson.ObjectID]bool, len(rawTags))
	for k, raw := range rawTags {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		var doc struct {
			ID bson.ObjectID `bson:"_id"`
		}
		err := s.tagColl.FindOne(ctx, bson.M{
			"daXoa": false,
			"$or":   []bson.M{{"slug": t}, {"ten": t}},
		}, options.FindOne().SetProjection(bson.M{"_id": 1})).Decode(&doc)
		if errors.Is(err, mongo.ErrNoDocuments) {
			p.addErr(fmt.Sprintf("tag[%d]", k), MaValidationError, "Tag không tồn tại: "+t+".")
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("tìm Tag: %w", err)
		}
		if !seen[doc.ID] {
			seen[doc.ID] = true
			out = append(out, doc.ID)
		}
	}
	return out, nil
}

func (s *Service) resolveKinhRefs(ctx context.Context, p *itemPlan) error {
	it := &p.item
	if it.Bo != "" {
		var bo content.Bo
		err := s.boColl.FindOne(ctx, bson.M{"slug": it.Bo, "daXoa": false}).Decode(&bo)
		if errors.Is(err, mongo.ErrNoDocuments) {
			p.addErr("bo", MaUnknownBo, "Bộ không tồn tại: "+it.Bo+".")
		} else if err != nil {
			return fmt.Errorf("tìm Bộ: %w", err)
		} else {
			p.bo = &bo
		}
	}
	if p.bo != nil {
		if len(it.NhomKinh) > 0 {
			if p.bo.MauTrinhBay != content.MauNamTongKinhRoi {
				p.addErr("nhomKinh", MaInvalidMucCon, "Nhóm kinh chỉ dùng cho Bộ Nam tông — Kinh rời.")
			} else {
				for j, nk := range it.NhomKinh {
					slug := strings.TrimSpace(nk.Slug)
					if slug == "" {
						slug = ids.Slugify(nk.Ten)
					}
					if !ids.IsValidSlug(slug) {
						p.addErr(fmt.Sprintf("nhomKinh[%d].slug", j), MaInvalidSlug, "Slug Nhóm kinh không hợp lệ.")
						continue
					}
					p.nhomKinh = append(p.nhomKinh, NhomKinhInput{Ten: nk.Ten, Slug: slug})
				}
			}
		}
		// Gán loại mục con theo mẫu trình bày của Bộ (cần cho Markdown).
		for j := range p.item.MucCons {
			mc := &p.item.MucCons[j]
			switch p.bo.MauTrinhBay {
			case content.MauDaiThua, content.MauNamTongTieuBo:
				if mc.Loai == "" {
					mc.Loai = content.LoaiPham
				} else if mc.Loai != content.LoaiPham {
					p.addErr(fmt.Sprintf("mucCons[%d].loai", j), MaInvalidMucCon, "Mẫu trình bày này chỉ cho phép Phẩm.")
				}
			case content.MauNamTongKinhRoi:
				if mc.Loai == "" {
					mc.Loai = content.LoaiTungPham
				} else if mc.Loai != content.LoaiTungPham && mc.Loai != content.LoaiToanVan {
					p.addErr(fmt.Sprintf("mucCons[%d].loai", j), MaInvalidMucCon, "Kinh Nam tông — Kinh rời chỉ cho phép Tụng phẩm hoặc Toàn văn.")
				}
			}
		}
	}
	// Kiểm tra ID mục con/Đoạn theo bản ghi đích (hoặc tạo mới).
	var err error
	if err = s.validateKinhChildIDs(ctx, p); err != nil {
		return err
	}
	if len(p.item.Tag) > 0 {
		idsList, terr := s.resolveTagIDs(ctx, p, p.item.Tag)
		if terr != nil {
			return terr
		}
		p.tagIDs = idsList
	}
	return nil
}

func (s *Service) validateKinhChildIDs(ctx context.Context, p *itemPlan) error {
	if p.target == nil {
		for j, mc := range p.item.MucCons {
			if mc.ID != "" {
				p.addErr(fmt.Sprintf("mucCons[%d].id", j), MaValidationError, "Mục con mới không được có id.")
			}
			for k, d := range mc.Doan {
				if d.ID == "" {
					continue
				}
				n, err := s.db.Collection(content.CollectionDoan).CountDocuments(ctx, bson.M{"_id": d.ID})
				if err != nil {
					return fmt.Errorf("kiểm tra ID Đoạn: %w", err)
				}
				if n > 0 {
					p.addErr(fmt.Sprintf("mucCons[%d].doan[%d].id", j, k), MaValidationError, "ID Đoạn đã tồn tại.")
				}
			}
		}
		return nil
	}
	cur, err := s.db.Collection(content.CollectionMucCon).Find(ctx,
		bson.M{"kinhId": p.target.ID, "daXoa": false})
	if err != nil {
		return fmt.Errorf("đọc mục con hiện có: %w", err)
	}
	var existingMucs []content.MucCon
	if err := cur.All(ctx, &existingMucs); err != nil {
		return fmt.Errorf("decode mục con hiện có: %w", err)
	}
	byID := make(map[bson.ObjectID]content.MucCon, len(existingMucs))
	for _, mc := range existingMucs {
		byID[mc.ID] = mc
	}
	for j, mc := range p.item.MucCons {
		if mc.ID != "" {
			mcID, perr := bson.ObjectIDFromHex(mc.ID)
			if perr != nil {
				continue // parser đã báo lỗi
			}
			if _, ok := byID[mcID]; !ok {
				p.addErr(fmt.Sprintf("mucCons[%d].id", j), MaValidationError, "Mục con cần cập nhật không thuộc Kinh này.")
				continue
			}
			for k, d := range mc.Doan {
				if d.ID == "" {
					continue
				}
				var old content.Doan
				derr := s.db.Collection(content.CollectionDoan).FindOne(ctx,
					bson.M{"_id": d.ID, "kinhId": p.target.ID, "daXoa": false}).Decode(&old)
				if errors.Is(derr, mongo.ErrNoDocuments) || (derr == nil && (old.MucConID == nil || *old.MucConID != mcID)) {
					p.addErr(fmt.Sprintf("mucCons[%d].doan[%d].id", j, k), MaValidationError, "Đoạn cần giữ không thuộc mục con này của Kinh.")
				} else if derr != nil {
					return fmt.Errorf("kiểm tra Đoạn hiện có: %w", derr)
				}
			}
			continue
		}
		for k, d := range mc.Doan {
			if d.ID == "" {
				continue
			}
			n, cerr := s.db.Collection(content.CollectionDoan).CountDocuments(ctx, bson.M{"_id": d.ID})
			if cerr != nil {
				return fmt.Errorf("kiểm tra ID Đoạn: %w", cerr)
			}
			if n > 0 {
				p.addErr(fmt.Sprintf("mucCons[%d].doan[%d].id", j, k), MaValidationError, "ID Đoạn đã tồn tại.")
			}
		}
	}
	return nil
}

func (s *Service) resolveTruyenRefs(ctx context.Context, p *itemPlan) error {
	it := &p.item
	for k, raw := range it.ChuDe {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		var cd content.ChuDe
		err := s.chuDeColl.FindOne(ctx, bson.M{
			"daXoa": false,
			"$or":   []bson.M{{"slug": t}, {"ten": t}},
		}).Decode(&cd)
		if errors.Is(err, mongo.ErrNoDocuments) {
			p.addErr(fmt.Sprintf("chuDe[%d]", k), MaUnknownChuDe, "Chủ đề không tồn tại: "+t+".")
			continue
		}
		if err != nil {
			return fmt.Errorf("tìm Chủ đề: %w", err)
		}
		found := false
		for _, exist := range p.chuDe {
			if exist == cd.Slug {
				found = true
				break
			}
		}
		if !found {
			p.chuDe = append(p.chuDe, cd.Slug)
		}
	}
	// Kiểm tra ID Đoạn.
	if p.target == nil {
		for k, d := range it.Doan {
			if d.ID == "" {
				continue
			}
			n, err := s.db.Collection(content.CollectionDoan).CountDocuments(ctx, bson.M{"_id": d.ID})
			if err != nil {
				return fmt.Errorf("kiểm tra ID Đoạn Truyện: %w", err)
			}
			if n > 0 {
				p.addErr(fmt.Sprintf("doan[%d].id", k), MaValidationError, "ID Đoạn đã tồn tại.")
			}
		}
	} else {
		for k, d := range it.Doan {
			if d.ID == "" {
				continue
			}
			n, err := s.db.Collection(content.CollectionDoan).CountDocuments(ctx,
				bson.M{"_id": d.ID, "truyenId": p.target.ID, "daXoa": false})
			if err != nil {
				return fmt.Errorf("kiểm tra Đoạn Truyện hiện có: %w", err)
			}
			if n == 0 {
				p.addErr(fmt.Sprintf("doan[%d].id", k), MaValidationError, "Đoạn cần giữ không thuộc Truyện này.")
			}
		}
	}
	return nil
}

func (s *Service) resolveThanChuRefs(ctx context.Context, p *itemPlan) error {
	it := &p.item
	if it.KinhLienQuan != "" {
		var k struct {
			ID bson.ObjectID `bson:"_id"`
		}
		err := s.db.Collection(content.CollectionKinh).FindOne(ctx,
			bson.M{"slug": it.KinhLienQuan, "daXoa": false},
			options.FindOne().SetProjection(bson.M{"_id": 1}),
		).Decode(&k)
		if errors.Is(err, mongo.ErrNoDocuments) {
			p.addErr("kinhLienQuan", MaUnknownKinh, "Kinh liên quan không tồn tại: "+it.KinhLienQuan+".")
		} else if err != nil {
			return fmt.Errorf("tìm Kinh liên quan: %w", err)
		} else {
			id := k.ID
			p.kinhLienQuanID = &id
		}
	}
	if len(p.item.Tag) > 0 {
		idList, err := s.resolveTagIDs(ctx, p, p.item.Tag)
		if err != nil {
			return err
		}
		p.tagIDs = idList
	}
	return nil
}

type writePlan struct {
	plan   *itemPlan
	action string
	slug   string
	target *existingRecord
}

type expectedIndex struct {
	list []ExpectedVersion
}

func newExpectedIndex(list []ExpectedVersion) *expectedIndex {
	return &expectedIndex{list: list}
}

func (x *expectedIndex) findUpdate(idHex string, slugs ...string) *ExpectedVersion {
	for i := range x.list {
		e := &x.list[i]
		if e.ID != "" && e.ID == idHex {
			return e
		}
	}
	for i := range x.list {
		e := &x.list[i]
		if e.ID != "" {
			continue
		}
		for _, s := range slugs {
			if s != "" && e.Slug == s {
				return e
			}
		}
	}
	return nil
}

func (x *expectedIndex) findCreateBySlug(slug string) *ExpectedVersion {
	for i := range x.list {
		e := &x.list[i]
		if e.ID == "" && e.Slug == slug {
			return e
		}
	}
	return nil
}

// Commit phân tích lại toàn bộ tệp, áp dụng resolutions/expectedVersions rồi ghi tuần tự từng bản ghi.
func (s *Service) Commit(ctx context.Context, data []byte, formLoai string, resolutions []Resolution, expected []ExpectedVersion) (CommitResult, error) {
	doc, plans, _, err := s.buildPlan(ctx, data, formLoai)
	if err != nil {
		return CommitResult{}, err
	}
	resMap := make(map[string]Resolution, len(resolutions))
	for _, r := range resolutions {
		slug := strings.TrimSpace(r.Slug)
		if slug == "" {
			continue
		}
		resMap[slug] = r
	}
	exp := newExpectedIndex(expected)
	usedEffective := make(map[string]map[string]bool)
	unresolved := make([]map[string]any, 0)
	staleFromAppear := make([]map[string]any, 0)
	skipped := make(map[int]bool)
	writes := make([]*writePlan, 0, len(plans))

	for _, p := range plans {
		wp := &writePlan{plan: p, action: HanhDongTaoMoi, slug: p.fileSlug, target: p.target}
		if p.target != nil {
			wp.action = HanhDongCapNhat
		}
		if p.conflict != nil {
			r, hasRes := resMap[p.fileSlug]
			if !hasRes {
				if e := exp.findCreateBySlug(p.fileSlug); e != nil && e.PhienBan == nil {
					staleFromAppear = append(staleFromAppear, map[string]any{
						"thuTu": p.index,
						"id":    p.target.ID.Hex(),
						"slug":  p.fileSlug,
						"lyDo":  "bản ghi đã xuất hiện so với lần xem trước",
					})
				} else {
					unresolved = append(unresolved, map[string]any{
						"thuTu":     p.index,
						"slug":      p.fileSlug,
						"ma":        MaImportConflict,
						"thongDiep": "Xung đột slug chưa có cách xử lý.",
					})
				}
				wp.action = ""
				writes = append(writes, wp)
				continue
			}
			switch strings.TrimSpace(r.HanhDong) {
			case HanhDongCapNhat:
				wp.action = HanhDongCapNhat
				wp.target = p.target
				wp.slug = p.fileSlug
			case HanhDongBoQua:
				wp.action = HanhDongBoQua
				skipped[p.index] = true
			case HanhDongTaoMoi:
				slugMoi := strings.TrimSpace(r.SlugMoi)
				if !ids.IsValidSlug(slugMoi) {
					unresolved = append(unresolved, map[string]any{
						"thuTu": p.index, "slug": p.fileSlug, "slugMoi": slugMoi,
						"ma": MaInvalidSlug, "thongDiep": "slugMoi không hợp lệ.",
					})
					wp.action = ""
					writes = append(writes, wp)
					continue
				}
				exists, ferr := s.findActiveBySlug(ctx, p.loai, slugMoi)
				if ferr != nil {
					return CommitResult{}, ferr
				}
				if exists != nil || usedEffective[p.loai][slugMoi] {
					unresolved = append(unresolved, map[string]any{
						"thuTu": p.index, "slug": p.fileSlug, "slugMoi": slugMoi,
						"ma": MaValidationError, "thongDiep": "slugMoi đã được sử dụng.",
					})
					wp.action = ""
					writes = append(writes, wp)
					continue
				}
				wp.action = HanhDongTaoMoi
				wp.target = nil
				wp.slug = slugMoi
			default:
				unresolved = append(unresolved, map[string]any{
					"thuTu": p.index, "slug": p.fileSlug,
					"ma": MaInvalidEnum, "thongDiep": "hanhDong không hợp lệ.",
				})
				wp.action = ""
				writes = append(writes, wp)
				continue
			}
		}
		if wp.action == HanhDongTaoMoi {
			if wp.slug != "" {
				if usedEffective[p.loai] == nil {
					usedEffective[p.loai] = make(map[string]bool)
				}
				if usedEffective[p.loai][wp.slug] {
					unresolved = append(unresolved, map[string]any{
						"thuTu": p.index, "slug": wp.slug,
						"ma": MaDuplicateSlugInFile, "thongDiep": "Slug bị trùng trong cùng giao dịch import.",
					})
					wp.action = ""
					writes = append(writes, wp)
					continue
				}
				usedEffective[p.loai][wp.slug] = true
			}
		}
		writes = append(writes, wp)
	}

	// 1) Lỗi chặn → 422, không ghi.
	valErrors := make([]ParseError, 0)
	for _, e := range doc.Loi {
		if docErrorSkipped(e, doc.DinhDang, skipped) {
			continue
		}
		valErrors = append(valErrors, e)
	}
	for _, wp := range writes {
		if wp.action == HanhDongBoQua || skipped[wp.plan.index] {
			continue
		}
		valErrors = append(valErrors, wp.plan.errors...)
	}
	if len(valErrors) > 0 {
		return CommitResult{}, &ImportError{
			Code:    MaImportValidation,
			Message: "Tệp import còn lỗi chặn.",
			Details: valErrors,
		}
	}

	// 2) Bản ghi mới xuất hiện so với expectedVersions (phienBan null) → stale.
	if len(staleFromAppear) > 0 {
		return CommitResult{}, &ImportError{
			Code:    MaImportStalePreview,
			Message: "Bản xem trước đã cũ, vui lòng xem trước lại.",
			Details: staleFromAppear,
		}
	}

	// 3) Xung đột chưa xử lý → 409.
	if len(unresolved) > 0 {
		return CommitResult{}, &ImportError{
			Code:    MaImportConflict,
			Message: "Còn xung đột slug chưa được xử lý.",
			Details: unresolved,
		}
	}

	// 4) Kiểm tra expectedVersions trước khi ghi bất kỳ bản ghi nào.
	stale := make([]map[string]any, 0)
	for _, wp := range writes {
		if wp.action != HanhDongTaoMoi && wp.action != HanhDongCapNhat {
			continue
		}
		p := wp.plan
		if wp.action == HanhDongCapNhat {
			cur, ferr := s.findActiveByID(ctx, p.loai, wp.target.ID)
			if ferr != nil {
				return CommitResult{}, ferr
			}
			if cur == nil {
				stale = append(stale, staleDetail(p, wp.slug, wp.target, "bản ghi đích không còn tồn tại"))
				continue
			}
			e := exp.findUpdate(wp.target.ID.Hex(), p.fileSlug, wp.target.Slug)
			if e == nil {
				stale = append(stale, staleDetail(p, wp.slug, cur, "thiếu expectedVersions"))
				continue
			}
			if e.PhienBan == nil || *e.PhienBan != cur.PhienBan {
				stale = append(stale, staleDetail(p, wp.slug, cur, "phienBan đã thay đổi so với lần xem trước"))
				continue
			}
			wp.target = cur
			continue
		}
		// Tạo mới.
		exists, ferr := s.findActiveBySlug(ctx, p.loai, wp.slug)
		if ferr != nil {
			return CommitResult{}, ferr
		}
		if exists != nil {
			stale = append(stale, staleDetail(p, wp.slug, &existingRecord{ID: exists.ID, Slug: exists.Slug, PhienBan: exists.PhienBan, TrangThai: exists.TrangThai}, "slug đã xuất hiện so với lần xem trước"))
			continue
		}
		ok := false
		if e := exp.findCreateBySlug(wp.slug); e != nil && e.PhienBan == nil {
			ok = true
		}
		if !ok && p.conflict != nil && p.target != nil {
			// Cho phép expectedVersions lấy từ item xung đột của preview, miễn bản ghi xung đột không đổi.
			e := exp.findUpdate(p.target.ID.Hex(), p.fileSlug, p.target.Slug)
			if e != nil && e.PhienBan != nil {
				cur, cerr := s.findActiveByID(ctx, p.loai, p.target.ID)
				if cerr != nil {
					return CommitResult{}, cerr
				}
				if cur != nil && cur.PhienBan == *e.PhienBan {
					ok = true
				}
			}
		}
		if !ok {
			stale = append(stale, staleDetail(p, wp.slug, nil, "thiếu expectedVersions hoặc slug không khớp lần xem trước"))
		}
	}
	if len(stale) > 0 {
		return CommitResult{}, &ImportError{
			Code:    MaImportStalePreview,
			Message: "Bản xem trước đã cũ, vui lòng xem trước lại.",
			Details: stale,
		}
	}

	// 5) Ghi tuần tự từng bản ghi trong transaction riêng của content service.
	result := CommitResult{Items: make([]CommitItem, 0, len(writes))}
	daGhi := make([]map[string]any, 0)
	writeIndex := 0
	for wi, wp := range writes {
		p := wp.plan
		if wp.action == HanhDongBoQua {
			result.Skipped++
			ci := CommitItem{Slug: p.fileSlug, HanhDong: HanhDongBoQua}
			if wp.target != nil {
				ci.ID = wp.target.ID.Hex()
				ci.TrangThai = wp.target.TrangThai
				ci.PhienBan = wp.target.PhienBan
			}
			result.Items = append(result.Items, ci)
			continue
		}
		if s.beforeWriteHook != nil {
			if herr := s.beforeWriteHook(writeIndex); herr != nil {
				return CommitResult{}, partialFailure(herr, writes[wi:], daGhi)
			}
		}
		ci, werr := s.writeRecord(ctx, wp)
		if werr != nil {
			return CommitResult{}, partialFailure(werr, writes[wi:], daGhi)
		}
		result.Items = append(result.Items, ci)
		if wp.action == HanhDongCapNhat {
			result.Updated++
		} else {
			result.Created++
		}
		daGhi = append(daGhi, map[string]any{
			"id": ci.ID, "slug": ci.Slug, "phienBan": ci.PhienBan,
		})
		writeIndex++
	}
	return result, nil
}

func docErrorSkipped(e ParseError, format string, skipped map[int]bool) bool {
	if len(skipped) == 0 {
		return false
	}
	if format == DinhDangJSON {
		for idx := range skipped {
			prefix := fmt.Sprintf("items[%d]", idx)
			if e.DuongDan == prefix || strings.HasPrefix(e.DuongDan, prefix+".") || strings.HasPrefix(e.DuongDan, prefix+"[") {
				return true
			}
		}
		return false
	}
	if skipped[0] && e.DuongDan != "loaiNoiDung" {
		return true
	}
	return false
}

func staleDetail(p *itemPlan, slug string, rec *existingRecord, reason string) map[string]any {
	d := map[string]any{
		"thuTu": p.index,
		"slug":  slug,
		"lyDo":  reason,
	}
	if rec != nil {
		d["id"] = rec.ID.Hex()
		d["phienBanHienTai"] = rec.PhienBan
	}
	return d
}

func partialFailure(cause error, remaining []*writePlan, daGhi []map[string]any) *ImportError {
	chuaGhi := make([]map[string]any, 0)
	first := true
	for _, wp := range remaining {
		if wp.action == HanhDongBoQua {
			continue
		}
		reason := "Chưa ghi do dừng ở bản ghi trước."
		if first {
			reason = cause.Error()
			first = false
		}
		slug := wp.slug
		if slug == "" {
			slug = wp.plan.fileSlug
		}
		entry := map[string]any{
			"thuTu":    wp.plan.index,
			"khoa":     slug,
			"hanhDong": wp.action,
			"lyDo":     reason,
		}
		if wp.target != nil {
			entry["id"] = wp.target.ID.Hex()
		}
		chuaGhi = append(chuaGhi, entry)
	}
	return &ImportError{
		Code:    MaImportPartial,
		Message: "Ghi dữ liệu thất bại giữa chừng.",
		Details: []map[string]any{{
			"daGhi":   daGhi,
			"chuaGhi": chuaGhi,
		}},
	}
}

func (s *Service) ensureNhomKinh(ctx context.Context, boID bson.ObjectID, chain []NhomKinhInput) (*bson.ObjectID, error) {
	var parent *bson.ObjectID
	var last bson.ObjectID
	for _, nk := range chain {
		slug := strings.TrimSpace(nk.Slug)
		if slug == "" {
			slug = ids.Slugify(nk.Ten)
		}
		var existing content.NhomKinh
		err := s.db.Collection(content.CollectionNhomKinh).FindOne(ctx,
			bson.M{"boId": boID, "slug": slug, "daXoa": false}).Decode(&existing)
		if errors.Is(err, mongo.ErrNoDocuments) {
			created, cerr := s.nhomKinh.Create(ctx, content.NhomKinhInput{
				BoID: boID, ChaID: parent, Ten: nk.Ten, Slug: slug,
			})
			if cerr != nil {
				return nil, fmt.Errorf("tạo Nhóm kinh %q: %w", nk.Ten, cerr)
			}
			last = created.ID
		} else if err != nil {
			return nil, fmt.Errorf("tìm Nhóm kinh: %w", err)
		} else {
			last = existing.ID
		}
		id := last
		parent = &id
	}
	return &last, nil
}

func (s *Service) writeRecord(ctx context.Context, wp *writePlan) (CommitItem, error) {
	p := wp.plan
	it := p.item
	isUpdate := wp.action == HanhDongCapNhat
	switch p.loai {
	case content.LoaiNoiDungKinh:
		if p.bo == nil {
			return CommitItem{}, fmt.Errorf("thiếu Bộ đã xác thực")
		}
		var nhomID *bson.ObjectID
		if len(p.nhomKinh) > 0 {
			id, err := s.ensureNhomKinh(ctx, p.bo.ID, p.nhomKinh)
			if err != nil {
				return CommitItem{}, err
			}
			nhomID = id
		}
		mucs := make([]content.MucConInput, 0, len(it.MucCons))
		for _, mc := range it.MucCons {
			var mcID bson.ObjectID
			if mc.ID != "" {
				if parsed, err := bson.ObjectIDFromHex(mc.ID); err == nil {
					mcID = parsed
				}
			}
			doans := make([]content.DoanInput, 0, len(mc.Doan))
			for _, d := range mc.Doan {
				doans = append(doans, content.DoanInput{ID: d.ID, NoiDung: d.NoiDung})
			}
			mucs = append(mucs, content.MucConInput{
				ID:        mcID,
				Loai:      mc.Loai,
				Ten:       mc.Ten,
				NhanGhiDe: mc.NhanGhiDe,
				Slug:      mc.Slug,
				ThuTu:     mc.ThuTu,
				Doan:      doans,
			})
		}
		tagIDs := p.tagIDs
		if tagIDs == nil {
			tagIDs = []bson.ObjectID{}
		}
		in := content.KinhInput{
			Ten:        it.Ten,
			Slug:       wp.slug,
			BoID:       p.bo.ID,
			NhomKinhID: nhomID,
			NhanSoKinh: it.NhanSoKinh,
			AnhBia:     it.AnhBia,
			TagIDs:     tagIDs,
			TrangThai:  it.TrangThai,
			ThuTu:      it.ThuTu,
			MucCons:    mucs,
		}
		if isUpdate {
			in.PhienBan = wp.target.PhienBan
			detail, err := s.kinh.Update(ctx, wp.target.ID, in)
			if err != nil {
				return CommitItem{}, err
			}
			return CommitItem{
				ID: detail.ID.Hex(), Slug: detail.Slug, HanhDong: wp.action,
				TrangThai: detail.TrangThai, PhienBan: detail.PhienBan,
			}, nil
		}
		detail, err := s.kinh.Create(ctx, in)
		if err != nil {
			return CommitItem{}, err
		}
		return CommitItem{
			ID: detail.ID.Hex(), Slug: detail.Slug, HanhDong: wp.action,
			TrangThai: detail.TrangThai, PhienBan: detail.PhienBan,
		}, nil

	case content.LoaiNoiDungTruyen:
		chuDe := p.chuDe
		if chuDe == nil {
			chuDe = []string{}
		}
		doans := make([]content.DoanInput, 0, len(it.Doan))
		for _, d := range it.Doan {
			doans = append(doans, content.DoanInput{ID: d.ID, NoiDung: d.NoiDung})
		}
		in := content.TruyenInput{
			Ten:           it.Ten,
			Slug:          wp.slug,
			NguonTrichDan: it.NguonTrichDan,
			ChuDe:         chuDe,
			AnhBia:        it.AnhBia,
			TrangThai:     it.TrangThai,
			ThuTu:         it.ThuTu,
			Doan:          doans,
		}
		if isUpdate {
			in.PhienBan = wp.target.PhienBan
			detail, err := s.truyen.Update(ctx, wp.target.ID, in)
			if err != nil {
				return CommitItem{}, err
			}
			return CommitItem{
				ID: detail.ID.Hex(), Slug: detail.Slug, HanhDong: wp.action,
				TrangThai: detail.TrangThai, PhienBan: detail.PhienBan,
			}, nil
		}
		detail, err := s.truyen.Create(ctx, in)
		if err != nil {
			return CommitItem{}, err
		}
		return CommitItem{
			ID: detail.ID.Hex(), Slug: detail.Slug, HanhDong: wp.action,
			TrangThai: detail.TrangThai, PhienBan: detail.PhienBan,
		}, nil

	case content.LoaiNoiDungThanChu:
		tagIDs := p.tagIDs
		if tagIDs == nil {
			tagIDs = []bson.ObjectID{}
		}
		in := content.ThanChuInput{
			Ten:            it.Ten,
			Slug:           wp.slug,
			LoaiChu:        it.LoaiChu,
			LoiChu:         it.LoiChu,
			YNghiaCongDung: it.YNghiaCongDung,
			CachTung:       it.CachTung,
			SoLanGoiY:      it.SoLanGoiY,
			Nguon:          it.Nguon,
			KinhLienQuanID: p.kinhLienQuanID,
			TagIDs:         tagIDs,
			AnhBia:         it.AnhBia,
			TrangThai:      it.TrangThai,
			ThuTu:          it.ThuTu,
		}
		if isUpdate {
			in.PhienBan = wp.target.PhienBan
			detail, err := s.thanChu.Update(ctx, wp.target.ID, in)
			if err != nil {
				return CommitItem{}, err
			}
			return CommitItem{
				ID: detail.ID.Hex(), Slug: detail.Slug, HanhDong: wp.action,
				TrangThai: detail.TrangThai, PhienBan: detail.PhienBan,
			}, nil
		}
		detail, err := s.thanChu.Create(ctx, in)
		if err != nil {
			return CommitItem{}, err
		}
		return CommitItem{
			ID: detail.ID.Hex(), Slug: detail.Slug, HanhDong: wp.action,
			TrangThai: detail.TrangThai, PhienBan: detail.PhienBan,
		}, nil
	}
	return CommitItem{}, fmt.Errorf("loại nội dung không hỗ trợ: %s", p.loai)
}
