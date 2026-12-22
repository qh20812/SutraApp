//go:build integration

package content_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
)

type publicKinhEnv struct {
	db      *database.DB
	ctx     context.Context
	q       *outbox.Queue
	boSvc   *content.BoService
	nhomSvc *content.NhomKinhService
	kinhSvc *content.KinhService
	status  *content.StatusService
	pub     *content.PublicKinhService
}

func newPublicKinhEnv(t *testing.T) *publicKinhEnv {
	t.Helper()
	db, ctx, cancel := newContentDB(t)
	t.Cleanup(cancel)
	q := outbox.NewQueue(db)
	if err := q.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes outbox: %v", err)
	}
	env := &publicKinhEnv{
		db: db, ctx: ctx, q: q,
		boSvc:   content.NewBoService(db),
		nhomSvc: content.NewNhomKinhService(db),
		kinhSvc: content.NewKinhService(db, q),
		status:  content.NewStatusService(db, q),
		pub:     content.NewPublicKinhService(db),
	}
	for name, fn := range map[string]func(context.Context) error{
		"bo":    env.boSvc.EnsureIndexes,
		"nhom":  env.nhomSvc.EnsureIndexes,
		"kinh":  env.kinhSvc.EnsureIndexes,
		"tag":   content.NewTagService(db, q).EnsureIndexes,
		"chude": content.NewChuDeService(db, q).EnsureIndexes,
	} {
		if err := fn(ctx); err != nil {
			t.Fatalf("EnsureIndexes %s: %v", name, err)
		}
	}
	return env
}

func (e *publicKinhEnv) tag(t *testing.T, slug, ten string) content.Tag {
	t.Helper()
	tag, err := content.NewTagService(e.db, e.q).Create(e.ctx, content.TagInput{Slug: slug, Ten: ten})
	if err != nil {
		t.Fatalf("tạo Tag %s: %v", slug, err)
	}
	return tag
}

func (e *publicKinhEnv) bo(t *testing.T, ten, hePhai string, thuTu int) content.Bo {
	t.Helper()
	bo, err := e.boSvc.Create(e.ctx, content.BoInput{Ten: ten, HePhai: hePhai, ThuTu: thuTu})
	if err != nil {
		t.Fatalf("tạo Bộ %s: %v", ten, err)
	}
	return bo
}

func (e *publicKinhEnv) nhom(t *testing.T, boID bson.ObjectID, chaID *bson.ObjectID, ten string, thuTu int) content.NhomKinh {
	t.Helper()
	nk, err := e.nhomSvc.Create(e.ctx, content.NhomKinhInput{BoID: boID, ChaID: chaID, Ten: ten, ThuTu: thuTu})
	if err != nil {
		t.Fatalf("tạo Nhóm kinh %s: %v", ten, err)
	}
	return nk
}

func (e *publicKinhEnv) kinh(t *testing.T, in content.KinhInput) content.KinhDetail {
	t.Helper()
	d, err := e.kinhSvc.Create(e.ctx, in)
	if err != nil {
		t.Fatalf("tạo Kinh %s: %v", in.Ten, err)
	}
	return d
}

func pham(ten string, thuTu int, doans ...string) content.MucConInput {
	ds := make([]content.DoanInput, 0, len(doans))
	for _, d := range doans {
		ds = append(ds, content.DoanInput{NoiDung: d})
	}
	return content.MucConInput{Loai: content.LoaiPham, Ten: ten, ThuTu: thuTu, Doan: ds}
}

func findSummary(list []content.PublicKinhSummary, slug string) *content.PublicKinhSummary {
	for i := range list {
		if list[i].Slug == slug {
			return &list[i]
		}
	}
	return nil
}

func TestPublicKinhCatalogOnlyPublishedAndThreeTemplates(t *testing.T) {
	env := newPublicKinhEnv(t)
	tagBatNha := env.tag(t, "bat-nha", "Bát Nhã")
	_ = env.tag(t, "khac", "Khác")

	boDT := env.bo(t, "Kinh Đại Thừa", content.HePhaiDaiThua, 1)
	boNT := env.bo(t, "Trung Bộ Kinh", content.HePhaiNamTong, 2)
	boTB := env.bo(t, "Tiểu Bộ Kinh", content.HePhaiNamTong, 3)
	_ = env.bo(t, "Bộ Rỗng", content.HePhaiDaiThua, 4)

	kinhDTPub := env.kinh(t, content.KinhInput{
		Ten: "Kinh Pháp Hoa", Slug: "kinh-phap-hoa", BoID: boDT.ID,
		TagIDs: []bson.ObjectID{tagBatNha.ID}, TrangThai: content.TrangThaiXuatBan, ThuTu: 1,
		MucCons: []content.MucConInput{
			pham("Phẩm Tựa", 1, "Đoạn tựa."),
			{Loai: content.LoaiPham, Ten: "Phẩm Phổ Môn", NhanGhiDe: "Phẩm Đặc Biệt", ThuTu: 2, Doan: []content.DoanInput{{NoiDung: "Đoạn Phổ Môn."}}},
		},
	})
	// Kinh Nháp cùng Bộ không được công khai.
	env.kinh(t, content.KinhInput{
		Ten: "Kinh Nháp", Slug: "kinh-nhap-dt", BoID: boDT.ID,
		TrangThai: content.TrangThaiNhap, ThuTu: 0,
		MucCons: []content.MucConInput{pham("Phẩm Nháp", 1, "Nháp.")},
	})

	// Cây Nhóm kinh 2 cấp Nam tông; có nhóm rỗng phải bị cắt khỏi cây công khai.
	root := env.nhom(t, boNT.ID, nil, "Phần Căn Bản", 1)
	child := env.nhom(t, boNT.ID, &root.ID, "Phẩm Pháp Môn Căn Bản", 1)
	_ = env.nhom(t, boNT.ID, &root.ID, "Nhóm Rỗng", 2)

	// Kinh Nháp xếp trước trong cùng Nhóm kinh vẫn tính vào số thứ tự ổn định.
	env.kinh(t, content.KinhInput{
		Ten: "Kinh Ẩn", Slug: "kinh-an", BoID: boNT.ID, NhomKinhID: &child.ID,
		TrangThai: content.TrangThaiNhap, ThuTu: 1,
		MucCons: []content.MucConInput{{Loai: content.LoaiTungPham, Ten: "Tụng phẩm Ẩn", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Ẩn."}}}},
	})
	kinhNTPub := env.kinh(t, content.KinhInput{
		Ten: "Kinh Trung Bộ Một", Slug: "kinh-trung-bo-mot", BoID: boNT.ID, NhomKinhID: &child.ID,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 2,
		MucCons: []content.MucConInput{{Loai: content.LoaiTungPham, Ten: "Tụng phẩm Một", NhanGhiDe: "TỤNG PHẨM I", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Nội dung một."}}}},
	})
	kinhNTOverride := env.kinh(t, content.KinhInput{
		Ten: "Kinh Trung Bộ Hai", Slug: "kinh-trung-bo-hai", BoID: boNT.ID, NhomKinhID: &child.ID,
		NhanSoKinh: "I", TrangThai: content.TrangThaiXuatBan, ThuTu: 3,
		MucCons: []content.MucConInput{{Loai: content.LoaiTungPham, Ten: "Tụng phẩm Hai", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Nội dung hai."}}}},
	})
	kinhNTDirect := env.kinh(t, content.KinhInput{
		Ten: "Kinh Trực Tiếp", Slug: "kinh-truc-tiep", BoID: boNT.ID,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 1,
		MucCons: []content.MucConInput{{Loai: content.LoaiToanVan, Ten: "Toàn văn", Doan: []content.DoanInput{{NoiDung: "Toàn văn trực tiếp."}}}},
	})
	kinhTBPub := env.kinh(t, content.KinhInput{
		Ten: "Kinh Tiểu Bộ Một", Slug: "kinh-tieu-bo-mot", BoID: boTB.ID,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 1,
		MucCons: []content.MucConInput{pham("Phẩm Tiểu", 1, "Tiểu bộ.")},
	})
	_ = kinhNTPub

	// 1) Danh sách Bộ chỉ gồm Bộ có Kinh Xuất bản, lọc Hệ phái.
	bos, err := env.pub.ListBo(env.ctx, "")
	if err != nil {
		t.Fatalf("ListBo: %v", err)
	}
	if len(bos) != 3 {
		t.Fatalf("mong đợi 3 Bộ công khai, got %+v", bos)
	}
	bySlug := map[string]content.PublicBoSummary{}
	for _, b := range bos {
		bySlug[b.Slug] = b
	}
	if _, exists := bySlug["bo-rong"]; exists {
		t.Fatalf("Bộ rỗng không được xuất hiện trong /bo")
	}
	if bySlug["kinh-dai-thua"].SoKinh != 1 || bySlug["kinh-dai-thua"].MauTrinhBay != content.MauDaiThua {
		t.Fatalf("BoSummary Đại thừa sai: %+v", bySlug["kinh-dai-thua"])
	}
	if bySlug["trung-bo-kinh"].SoKinh != 3 || bySlug["trung-bo-kinh"].MauTrinhBay != content.MauNamTongKinhRoi {
		t.Fatalf("BoSummary Nam tông sai: %+v", bySlug["trung-bo-kinh"])
	}
	if bySlug["tieu-bo-kinh"].MauTrinhBay != content.MauNamTongTieuBo || bySlug["tieu-bo-kinh"].SoKinh != 1 {
		t.Fatalf("BoSummary Tiểu Bộ sai: %+v", bySlug["tieu-bo-kinh"])
	}
	namTongBos, err := env.pub.ListBo(env.ctx, content.HePhaiNamTong)
	if err != nil || len(namTongBos) != 2 {
		t.Fatalf("ListBo NamTong sai: err=%v items=%+v", err, namTongBos)
	}

	// 2) BoDetail Đại thừa: chỉ Kinh Xuất bản, đủ metadata 3 mẫu.
	dtDetail, err := env.pub.BoDetail(env.ctx, "kinh-dai-thua", content.PublicBoDetailFilter{})
	if err != nil {
		t.Fatalf("BoDetail Đại thừa: %v", err)
	}
	if dtDetail.MauTrinhBay != content.MauDaiThua || dtDetail.DanhSachKinh.Total != 1 || len(dtDetail.DanhSachKinh.Items) != 1 {
		t.Fatalf("BoDetail Đại thừa sai: %+v", dtDetail)
	}
	item := dtDetail.DanhSachKinh.Items[0]
	if item.Slug != "kinh-phap-hoa" || item.Ten != "Kinh Pháp Hoa" || item.HePhai != content.HePhaiDaiThua {
		t.Fatalf("KinhSummary sai: %+v", item)
	}
	if item.Bo.ID != boDT.ID.Hex() || item.Bo.Slug != "kinh-dai-thua" || item.Bo.SoKinh != 1 {
		t.Fatalf("BoSummary lồng sai: %+v", item.Bo)
	}
	if item.NhanSoKinh != "" || item.SoPham != 2 {
		t.Fatalf("nhãn/số phẩm Đại thừa sai: %+v", item)
	}
	if len(item.Tags) != 1 || item.Tags[0] != "bat-nha" {
		t.Fatalf("Tags sai: %+v", item.Tags)
	}
	if len(dtDetail.CayNhomKinh) != 0 {
		t.Fatalf("Đại thừa không có cây Nhóm kinh: %+v", dtDetail.CayNhomKinh)
	}
	// Lọc tag: có kết quả / rỗng.
	dtTag, err := env.pub.BoDetail(env.ctx, "kinh-dai-thua", content.PublicBoDetailFilter{Tag: "bat-nha"})
	if err != nil || dtTag.DanhSachKinh.Total != 1 {
		t.Fatalf("BoDetail lọc tag khớp sai: err=%v total=%d", err, dtTag.DanhSachKinh.Total)
	}
	dtNoTag, err := env.pub.BoDetail(env.ctx, "kinh-dai-thua", content.PublicBoDetailFilter{Tag: "khac"})
	if err != nil || dtNoTag.DanhSachKinh.Total != 0 || len(dtNoTag.DanhSachKinh.Items) != 0 {
		t.Fatalf("BoDetail lọc tag không khớp sai: err=%v detail=%+v", err, dtNoTag)
	}

	// 3) BoDetail Nam tông — Kinh rời: cây Nhóm kinh (cắt nhóm rỗng) + Kinh trực tiếp + Nhãn số kinh.
	ntDetail, err := env.pub.BoDetail(env.ctx, "trung-bo-kinh", content.PublicBoDetailFilter{})
	if err != nil {
		t.Fatalf("BoDetail Nam tông: %v", err)
	}
	if ntDetail.MauTrinhBay != content.MauNamTongKinhRoi {
		t.Fatalf("mẫu trình bày Nam tông sai: %q", ntDetail.MauTrinhBay)
	}
	if len(ntDetail.CayNhomKinh) != 1 || ntDetail.CayNhomKinh[0].Slug != "phan-can-ban" {
		t.Fatalf("cây Nhóm kinh gốc sai: %+v", ntDetail.CayNhomKinh)
	}
	rootNode := ntDetail.CayNhomKinh[0]
	if len(rootNode.Con) != 1 || rootNode.Con[0].Slug != "pham-phap-mon-can-ban" {
		t.Fatalf("nhóm rỗng phải bị cắt, con sai: %+v", rootNode.Con)
	}
	childNode := rootNode.Con[0]
	if len(childNode.Kinh) != 2 {
		t.Fatalf("nhóm con phải có 2 Kinh Xuất bản (ẩn Nháp): %+v", childNode.Kinh)
	}
	n1 := findSummary(childNode.Kinh, "kinh-trung-bo-mot")
	n2 := findSummary(childNode.Kinh, "kinh-trung-bo-hai")
	if n1 == nil || n2 == nil {
		t.Fatalf("thiếu Kinh trong cây: %+v", childNode.Kinh)
	}
	if n1.NhanSoKinh != "Kinh số 2" {
		t.Errorf("Nhãn số kinh mặc định = %q, muốn Kinh số 2 (tính cả Kinh Nháp trước)", n1.NhanSoKinh)
	}
	if n2.NhanSoKinh != "I" {
		t.Errorf("Nhãn số kinh ghi đè = %q, muốn I", n2.NhanSoKinh)
	}
	// Kinh trực tiếp dưới Bộ nằm ở danhSachKinh.
	if ntDetail.DanhSachKinh.Total != 1 || ntDetail.DanhSachKinh.Items[0].Slug != "kinh-truc-tiep" {
		t.Fatalf("Kinh trực tiếp dưới Bộ sai: %+v", ntDetail.DanhSachKinh)
	}
	if ntDetail.DanhSachKinh.Items[0].NhanSoKinh != "Kinh số 1" {
		t.Errorf("Nhãn Kinh trực tiếp = %q, muốn Kinh số 1", ntDetail.DanhSachKinh.Items[0].NhanSoKinh)
	}
	_ = kinhNTOverride
	_ = kinhNTDirect

	// 4) BoDetail Tiểu Bộ.
	tbDetail, err := env.pub.BoDetail(env.ctx, "tieu-bo-kinh", content.PublicBoDetailFilter{})
	if err != nil {
		t.Fatalf("BoDetail Tiểu Bộ: %v", err)
	}
	if tbDetail.MauTrinhBay != content.MauNamTongTieuBo || tbDetail.DanhSachKinh.Total != 1 || tbDetail.DanhSachKinh.Items[0].Slug != kinhTBPub.Slug {
		t.Fatalf("BoDetail Tiểu Bộ sai: %+v", tbDetail)
	}
	if tbDetail.DanhSachKinh.Items[0].NhanSoKinh != "" {
		t.Errorf("Tiểu Bộ không hiển thị Nhãn số kinh: %q", tbDetail.DanhSachKinh.Items[0].NhanSoKinh)
	}

	// 5) Bộ rỗng / không tồn tại → ErrNotFound.
	if _, err := env.pub.BoDetail(env.ctx, "bo-rong", content.PublicBoDetailFilter{}); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("BoDetail Bộ rỗng err = %v, muốn ErrNotFound", err)
	}
	if _, err := env.pub.BoDetail(env.ctx, "khong-ton-tai", content.PublicBoDetailFilter{}); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("BoDetail Bộ lạ err = %v, muốn ErrNotFound", err)
	}

	// 6) /kinh chỉ Xuất bản + bộ lọc + phân trang.
	all, err := env.pub.ListKinh(env.ctx, content.PublicKinhFilter{})
	if err != nil {
		t.Fatalf("ListKinh: %v", err)
	}
	if all.Total != 5 || len(all.Items) != 5 || all.Page != 1 || all.PageSize != 20 {
		t.Fatalf("ListKinh toàn bộ sai: total=%d len=%d page=%d size=%d", all.Total, len(all.Items), all.Page, all.PageSize)
	}
	for _, it := range all.Items {
		if it.Slug == "kinh-nhap-dt" || it.Slug == "kinh-an" {
			t.Fatalf("Kinh Nháp lọt vào /kinh: %s", it.Slug)
		}
	}
	filterNT, err := env.pub.ListKinh(env.ctx, content.PublicKinhFilter{HePhai: content.HePhaiNamTong})
	if err != nil || filterNT.Total != 4 {
		t.Fatalf("ListKinh lọc NamTong sai: err=%v total=%d", err, filterNT.Total)
	}
	for _, it := range filterNT.Items {
		if it.HePhai != content.HePhaiNamTong {
			t.Fatalf("lọc Hệ phái trả sai item: %+v", it)
		}
	}
	filterBo, err := env.pub.ListKinh(env.ctx, content.PublicKinhFilter{Bo: "kinh-dai-thua"})
	if err != nil || filterBo.Total != 1 || filterBo.Items[0].Slug != kinhDTPub.Slug {
		t.Fatalf("ListKinh lọc Bộ sai: err=%v list=%+v", err, filterBo)
	}
	filterTag, err := env.pub.ListKinh(env.ctx, content.PublicKinhFilter{Tag: "bat-nha"})
	if err != nil || filterTag.Total != 1 || filterTag.Items[0].Slug != kinhDTPub.Slug {
		t.Fatalf("ListKinh lọc Tag sai: err=%v list=%+v", err, filterTag)
	}
	filterTagNone, err := env.pub.ListKinh(env.ctx, content.PublicKinhFilter{Tag: "khac"})
	if err != nil || filterTagNone.Total != 0 || len(filterTagNone.Items) != 0 {
		t.Fatalf("ListKinh lọc Tag rỗng sai: err=%v list=%+v", err, filterTagNone)
	}
	page1, err := env.pub.ListKinh(env.ctx, content.PublicKinhFilter{Page: 1, PageSize: 2})
	if err != nil || len(page1.Items) != 2 || page1.Total != 5 || page1.PageSize != 2 {
		t.Fatalf("ListKinh trang 1 sai: err=%v list=%+v", err, page1)
	}
	page3, err := env.pub.ListKinh(env.ctx, content.PublicKinhFilter{Page: 3, PageSize: 2})
	if err != nil || len(page3.Items) != 1 || page3.Total != 5 {
		t.Fatalf("ListKinh trang 3 sai: err=%v list=%+v", err, page3)
	}
	// PageSize > 50 bị chặn về 50 (public max 50).
	bigPage, err := env.pub.ListKinh(env.ctx, content.PublicKinhFilter{PageSize: 100})
	if err != nil || bigPage.PageSize != 50 {
		t.Fatalf("ListKinh pageSize clamp sai: err=%v pageSize=%d", err, bigPage.PageSize)
	}
}

func TestPublicKinhReaderLabelsPrevNextNextKinhAndResume(t *testing.T) {
	env := newPublicKinhEnv(t)
	boDT := env.bo(t, "Kinh Đại Thừa", content.HePhaiDaiThua, 1)
	kinh := env.kinh(t, content.KinhInput{
		Ten: "Kinh Pháp Hoa", Slug: "kinh-phap-hoa", BoID: boDT.ID,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 1,
		MucCons: []content.MucConInput{
			pham("Phẩm Tựa", 1, "Đoạn tựa một.", "Đoạn tựa hai."),
			{Loai: content.LoaiPham, Ten: "Phẩm Phổ Môn", NhanGhiDe: "Phẩm Đặc Biệt", ThuTu: 2, Doan: []content.DoanInput{{NoiDung: "Đoạn Phổ Môn một."}, {NoiDung: "Đoạn Phổ Môn hai."}}},
			pham("Phẩm Ba", 3, "Đoạn phẩm ba."),
		},
	})
	// Kinh Nháp để kiểm tra 404 reader, Kinh thứ hai cùng Bộ để test Kinh kế tiếp không áp dụng cho Kinh nhiều Phẩm.
	nhap := env.kinh(t, content.KinhInput{
		Ten: "Kinh Nháp", Slug: "kinh-nhap", BoID: boDT.ID, TrangThai: content.TrangThaiNhap, ThuTu: 2,
		MucCons: []content.MucConInput{pham("Phẩm Nháp", 1, "Nháp.")},
	})
	env.kinh(t, content.KinhInput{
		Ten: "Kinh Kế", Slug: "kinh-ke", BoID: boDT.ID, TrangThai: content.TrangThaiXuatBan, ThuTu: 3,
		MucCons: []content.MucConInput{pham("Phẩm Kế", 1, "Kế.")},
	})

	reader, redirect, err := env.pub.Reader(env.ctx, "kinh-phap-hoa", "", nil)
	if err != nil || redirect != "" {
		t.Fatalf("Reader mặc định: err=%v redirect=%q", err, redirect)
	}
	if !reader.Khach {
		t.Errorf("Không có userId phải là khách")
	}
	if reader.Kinh.Slug != "kinh-phap-hoa" || reader.Kinh.Ten != "Kinh Pháp Hoa" || reader.Kinh.HePhai != content.HePhaiDaiThua || reader.Kinh.MauTrinhBay != content.MauDaiThua {
		t.Fatalf("header Kinh sai: %+v", reader.Kinh)
	}
	if reader.Kinh.Bo.Slug != "kinh-dai-thua" || reader.Kinh.Bo.Ten != "Kinh Đại Thừa" {
		t.Fatalf("header Bo sai: %+v", reader.Kinh.Bo)
	}
	if reader.Kinh.NhanSoKinh != "" || len(reader.Kinh.NhomKinhToTien) != 0 {
		t.Fatalf("header Đại thừa sai: %+v", reader.Kinh)
	}
	if len(reader.MucCons) != 3 {
		t.Fatalf("mucCons len = %d", len(reader.MucCons))
	}
	if reader.MucCons[0].NhanHienThi != "Phẩm Thứ Nhất" || reader.MucCons[1].NhanHienThi != "Phẩm Đặc Biệt" || reader.MucCons[2].NhanHienThi != "Phẩm Thứ Ba" {
		t.Fatalf("NhanHienThi 3 Phẩm sai: %+v", reader.MucCons)
	}
	if reader.MucCons[0].Slug == nil || *reader.MucCons[0].Slug == "" {
		t.Fatalf("Phẩm phải có slug: %+v", reader.MucCons[0])
	}
	if reader.MucConHienTai.MucCon.ID != reader.MucCons[0].ID || len(reader.MucConHienTai.Doan) != 2 {
		t.Fatalf("mục con hiện tại đầu tiên sai: %+v", reader.MucConHienTai)
	}
	if reader.MucConHienTai.Doan[0].NoiDung != "Đoạn tựa một." || reader.MucConHienTai.Doan[1].NoiDung != "Đoạn tựa hai." {
		t.Fatalf("Đoạn hiện tại sai: %+v", reader.MucConHienTai.Doan)
	}
	if reader.MucConTruoc != nil {
		t.Errorf("mục đầu không có mục trước")
	}
	if reader.MucConKe == nil || reader.MucConKe.Slug != *reader.MucCons[1].Slug || reader.MucConKe.Ten != "Phẩm Phổ Môn" {
		t.Fatalf("mục kế sai: %+v", reader.MucConKe)
	}
	if reader.KinhKeTiep != nil {
		t.Errorf("Kinh nhiều Phẩm không có Kinh kế tiếp: %+v", reader.KinhKeTiep)
	}

	// Mở theo mucSlug.
	slug2 := *reader.MucCons[1].Slug
	reader2, _, err := env.pub.Reader(env.ctx, "kinh-phap-hoa", slug2, nil)
	if err != nil {
		t.Fatalf("Reader theo mucSlug: %v", err)
	}
	if reader2.MucConHienTai.MucCon.Ten != "Phẩm Phổ Môn" || len(reader2.MucConHienTai.Doan) != 2 {
		t.Fatalf("Reader mục 2 sai: %+v", reader2.MucConHienTai)
	}
	if reader2.MucConTruoc == nil || reader2.MucConTruoc.Slug != *reader.MucCons[0].Slug {
		t.Fatalf("mục trước của mục 2 sai: %+v", reader2.MucConTruoc)
	}
	if reader2.MucConKe == nil || reader2.MucConKe.Slug != *reader.MucCons[2].Slug {
		t.Fatalf("mục kế của mục 2 sai: %+v", reader2.MucConKe)
	}
	if _, _, err := env.pub.Reader(env.ctx, "kinh-phap-hoa", "khong-co", nil); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("mucSlug lạ err = %v, muốn ErrNotFound", err)
	}

	// Nháp và không tồn tại → ErrNotFound.
	if _, _, err := env.pub.Reader(env.ctx, "kinh-nhap", "", nil); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Kinh Nháp reader err = %v, muốn ErrNotFound", err)
	}
	if _, _, err := env.pub.Reader(env.ctx, "khong-ton-tai", "", nil); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Kinh lạ reader err = %v, muốn ErrNotFound", err)
	}

	// Tiến độ đọc: mở đúng mục con đã đọc gần nhất; khach=false.
	userID := bson.NewObjectID()
	// Bản ghi người dùng tối thiểu để đảm bảo không phụ thuộc FK.
	if _, err := env.db.Collection("nguoi_dung").InsertOne(env.ctx, bson.M{"_id": userID, "email": "reader@example.com"}); err != nil {
		t.Fatalf("seed người dùng: %v", err)
	}
	muc2ID := reader.MucCons[1].ID
	muc2ObjID, _ := bson.ObjectIDFromHex(muc2ID)
	doan2ID := reader2.MucConHienTai.Doan[1].ID
	if _, err := env.db.Collection("tien_do_doc").InsertOne(env.ctx, bson.M{
		"nguoiDungId": userID, "kinhId": kinh.ID, "mucConId": muc2ObjID, "doanId": doan2ID,
		"mucConDaXong": []bson.M{}, "createdAt": time.Now().UTC(), "updatedAt": time.Now().UTC(),
	}); err != nil {
		t.Fatalf("seed tiến độ: %v", err)
	}
	resumed, _, err := env.pub.Reader(env.ctx, "kinh-phap-hoa", "", &userID)
	if err != nil {
		t.Fatalf("Reader resume: %v", err)
	}
	if resumed.Khach {
		t.Errorf("Có userId hợp lệ phải khach=false")
	}
	if resumed.MucConHienTai.MucCon.ID != muc2ID || resumed.MucConHienTai.Doan[1].ID != doan2ID {
		t.Fatalf("Resume không mở đúng mục/Đoạn: %+v", resumed.MucConHienTai.MucCon)
	}
	// Đoạn đã lưu bị tombstone → bỏ qua, mở mục con đầu tiên còn hiệu lực.
	if _, err := env.db.Collection("doan").UpdateOne(env.ctx, bson.M{"_id": doan2ID}, bson.M{"$set": bson.M{"daXoa": true, "deletedAt": time.Now().UTC()}}); err != nil {
		t.Fatalf("tombstone Đoạn: %v", err)
	}
	fallback, _, err := env.pub.Reader(env.ctx, "kinh-phap-hoa", "", &userID)
	if err != nil {
		t.Fatalf("Reader fallback: %v", err)
	}
	if fallback.MucConHienTai.MucCon.ID != reader.MucCons[0].ID {
		t.Fatalf("Đoạn tombstone phải fallback mục đầu tiên, got %s", fallback.MucConHienTai.MucCon.ID)
	}

	// Tiến độ trỏ mục con đã xoá mềm → fallback mục đầu tiên.
	user2 := bson.NewObjectID()
	muc3ObjID, _ := bson.ObjectIDFromHex(reader.MucCons[2].ID)
	if _, err := env.db.Collection("tien_do_doc").InsertOne(env.ctx, bson.M{
		"nguoiDungId": user2, "kinhId": kinh.ID, "mucConId": muc3ObjID, "doanId": reader.MucConHienTai.Doan[0].ID,
		"mucConDaXong": []bson.M{},
	}); err != nil {
		t.Fatalf("seed tiến độ 2: %v", err)
	}
	if _, err := env.db.Collection("muc_con").UpdateOne(env.ctx, bson.M{"_id": muc3ObjID}, bson.M{"$set": bson.M{"daXoa": true}}); err != nil {
		t.Fatalf("tombstone mục con: %v", err)
	}
	fallback2, _, err := env.pub.Reader(env.ctx, "kinh-phap-hoa", "", &user2)
	if err != nil {
		t.Fatalf("Reader fallback mục con: %v", err)
	}
	if fallback2.MucConHienTai.MucCon.ID != reader.MucCons[0].ID || len(fallback2.MucCons) != 2 {
		t.Fatalf("Mục con tombstone phải fallback mục đầu và loại khỏi mucCons: %+v", fallback2.MucCons)
	}

	// 301 redirect slug cũ khi Kinh Xuất bản đổi slug.
	cur, err := env.kinhSvc.GetDetail(env.ctx, kinh.ID)
	if err != nil {
		t.Fatalf("đọc Kinh hiện tại: %v", err)
	}
	mucInputs := make([]content.MucConInput, 0, len(cur.MucCons))
	for _, mc := range cur.MucCons {
		doans := make([]content.DoanInput, 0, len(mc.Doan))
		for _, d := range mc.Doan {
			if !d.DaXoa {
				doans = append(doans, content.DoanInput{ID: d.ID, NoiDung: d.NoiDung})
			}
		}
		mucInputs = append(mucInputs, content.MucConInput{
			ID: mc.ID, Loai: mc.Loai, Ten: mc.Ten, NhanGhiDe: mc.NhanGhiDe, ThuTu: mc.ThuTu, Doan: doans,
		})
	}
	if _, err := env.kinhSvc.Update(env.ctx, kinh.ID, content.KinhInput{
		Ten: cur.Ten, Slug: "kinh-phap-hoa-moi", BoID: cur.BoID, TrangThai: cur.TrangThai,
		ThuTu: cur.ThuTu, PhienBan: cur.PhienBan, MucCons: mucInputs,
	}); err != nil {
		t.Fatalf("đổi slug Kinh: %v", err)
	}
	_, redirect, err = env.pub.Reader(env.ctx, "kinh-phap-hoa", "", nil)
	if err != nil || redirect != "kinh-phap-hoa-moi" {
		t.Fatalf("Reader slug cũ phải redirect: err=%v redirect=%q", err, redirect)
	}
	_, redirect2, err := env.pub.Reader(env.ctx, "kinh-phap-hoa", slug2, nil)
	if err != nil || redirect2 != "kinh-phap-hoa-moi" {
		t.Fatalf("Reader slug cũ + mucSlug phải redirect: err=%v redirect=%q", err, redirect2)
	}
	// Lưu trữ Kinh đích → slug cũ 404, không 301.
	if err := env.status.SetTrangThai(env.ctx, "Kinh", kinh.ID, content.TrangThaiLuuTru); err != nil {
		t.Fatalf("Lưu trữ Kinh: %v", err)
	}
	if _, redirect, err := env.pub.Reader(env.ctx, "kinh-phap-hoa", "", nil); !errors.Is(err, content.ErrNotFound) || redirect != "" {
		t.Errorf("Lưu trữ Kinh đích phải 404, got err=%v redirect=%q", err, redirect)
	}
	if _, _, err := env.pub.Reader(env.ctx, "kinh-phap-hoa-moi", "", nil); !errors.Is(err, content.ErrNotFound) {
		t.Errorf("Kinh Lưu trữ đọc trực tiếp phải ErrNotFound, got %v", err)
	}
	_ = nhap
}

func TestPublicKinhReaderToanVanNextKinhAndGroupMetadata(t *testing.T) {
	env := newPublicKinhEnv(t)
	boNT := env.bo(t, "Trung Bộ Kinh", content.HePhaiNamTong, 1)
	root := env.nhom(t, boNT.ID, nil, "Phần Căn Bản", 1)
	child := env.nhom(t, boNT.ID, &root.ID, "Phần Hai", 2)

	kinhA := env.kinh(t, content.KinhInput{
		Ten: "Kinh Toàn Văn A", Slug: "kinh-toan-van-a", BoID: boNT.ID, NhomKinhID: &child.ID,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 1, NhanSoKinh: "",
		MucCons: []content.MucConInput{{Loai: content.LoaiToanVan, Ten: "Toàn văn", Doan: []content.DoanInput{{NoiDung: "Nội dung toàn văn A."}, {NoiDung: "Đoạn hai A."}}}},
	})
	env.kinh(t, content.KinhInput{
		Ten: "Kinh Nháp Chen", Slug: "kinh-nhap-chen", BoID: boNT.ID, NhomKinhID: &child.ID,
		TrangThai: content.TrangThaiNhap, ThuTu: 2,
		MucCons: []content.MucConInput{{Loai: content.LoaiToanVan, Ten: "Toàn văn", Doan: []content.DoanInput{{NoiDung: "Nháp."}}}},
	})
	kinhB := env.kinh(t, content.KinhInput{
		Ten: "Kinh Toàn Văn B", Slug: "kinh-toan-van-b", BoID: boNT.ID, NhomKinhID: &child.ID,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 3,
		MucCons: []content.MucConInput{{Loai: content.LoaiToanVan, Ten: "Toàn văn", Doan: []content.DoanInput{{NoiDung: "Nội dung B."}}}},
	})
	// Kinh ở nhóm khác không phải Kinh kế tiếp.
	env.kinh(t, content.KinhInput{
		Ten: "Kinh Nhóm Khác", Slug: "kinh-nhom-khac", BoID: boNT.ID,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 1,
		MucCons: []content.MucConInput{{Loai: content.LoaiToanVan, Ten: "Toàn văn", Doan: []content.DoanInput{{NoiDung: "Khác."}}}},
	})

	readerA, _, err := env.pub.Reader(env.ctx, "kinh-toan-van-a", "", nil)
	if err != nil {
		t.Fatalf("Reader Toàn văn A: %v", err)
	}
	if readerA.Kinh.HePhai != content.HePhaiNamTong || readerA.Kinh.MauTrinhBay != content.MauNamTongKinhRoi {
		t.Fatalf("header Hệ phái/mẫu sai: %+v", readerA.Kinh)
	}
	if len(readerA.Kinh.NhomKinhToTien) != 2 || readerA.Kinh.NhomKinhToTien[0].Slug != root.Slug || readerA.Kinh.NhomKinhToTien[1].Slug != child.Slug {
		t.Fatalf("nhomKinhToTien sai: %+v", readerA.Kinh.NhomKinhToTien)
	}
	if readerA.Kinh.NhanSoKinh != "Kinh số 1" {
		t.Errorf("Nhãn số kinh Kinh A = %q, muốn Kinh số 1", readerA.Kinh.NhanSoKinh)
	}
	if len(readerA.MucCons) != 1 || readerA.MucCons[0].Loai != content.LoaiToanVan || readerA.MucCons[0].Slug != nil || readerA.MucCons[0].NhanHienThi != "" {
		t.Fatalf("Toàn văn mục con phải ẩn nhãn/slug: %+v", readerA.MucCons)
	}
	if readerA.MucConHienTai.MucCon.Loai != content.LoaiToanVan || len(readerA.MucConHienTai.Doan) != 2 {
		t.Fatalf("Toàn văn nội dung sai: %+v", readerA.MucConHienTai)
	}
	if readerA.MucConTruoc != nil || readerA.MucConKe != nil {
		t.Errorf("Toàn văn một mục không có trước/kế: %+v / %+v", readerA.MucConTruoc, readerA.MucConKe)
	}
	if readerA.KinhKeTiep == nil || readerA.KinhKeTiep.Slug != "kinh-toan-van-b" || readerA.KinhKeTiep.Ten != "Kinh Toàn Văn B" {
		t.Fatalf("Kinh kế tiếp A sai: %+v", readerA.KinhKeTiep)
	}
	readerB, _, err := env.pub.Reader(env.ctx, "kinh-toan-van-b", "", nil)
	if err != nil {
		t.Fatalf("Reader Toàn văn B: %v", err)
	}
	if readerB.Kinh.NhanSoKinh != "Kinh số 3" {
		t.Errorf("Nhãn Kinh B phải tính cả Kinh Nháp chen giữa: %q, muốn Kinh số 3", readerB.Kinh.NhanSoKinh)
	}
	if readerB.KinhKeTiep != nil {
		t.Errorf("Kinh B là cuối nhóm nên Kinh kế tiếp phải nil: %+v", readerB.KinhKeTiep)
	}
	_ = kinhA
	_ = kinhB
}
