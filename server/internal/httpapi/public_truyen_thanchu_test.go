//go:build integration

package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/content"
	"sutraapp/server/test/testutil"
)

func setupPublicOtherDB(t *testing.T) (context.Context, *gin.Engine, *content.BoService, *content.KinhService, *content.TruyenService, *content.ThanChuService) {
	t.Helper()
	db, ctx, cancel, q := setupAdminDB(t)
	t.Cleanup(cancel)
	truyenSvc := content.NewTruyenService(db, q)
	thanChuSvc := content.NewThanChuService(db, q)
	tagSvc := content.NewTagService(db, q)
	chuDeSvc := content.NewChuDeService(db, q)
	for name, fn := range map[string]func() error{
		"truyen":  func() error { return truyenSvc.EnsureIndexes(ctx) },
		"thanchu": func() error { return thanChuSvc.EnsureIndexes(ctx) },
		"tag":     func() error { return tagSvc.EnsureIndexes(ctx) },
		"chude":   func() error { return chuDeSvc.EnsureIndexes(ctx) },
	} {
		if err := fn(); err != nil {
			t.Fatalf("EnsureIndexes %s: %v", name, err)
		}
	}
	admin := testutil.AdminPrincipal()
	r := newAdminEngine(t, db, q, &admin)
	return ctx, r, content.NewBoService(db), content.NewKinhService(db, q), truyenSvc, thanChuSvc
}

func TestPublicTruyenThanChuHTTPRoutesRedirectsAnd404(t *testing.T) {
	aCtx, r, boSvc, kinhSvc, truyenSvc, thanChuSvc := setupPublicOtherDB(t)
	bo, err := boSvc.Create(aCtx, content.BoInput{Ten: "Kinh Đại Thừa", HePhai: content.HePhaiDaiThua})
	if err != nil {
		t.Fatalf("tạo Bộ: %v", err)
	}
	kinhPub, err := kinhSvc.Create(aCtx, content.KinhInput{
		Ten: "Kinh Dược Sư", Slug: "kinh-duoc-su", BoID: bo.ID, TrangThai: content.TrangThaiXuatBan,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm Một", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Kinh Dược Sư."}}}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Xuất bản: %v", err)
	}
	kinhNhap, err := kinhSvc.Create(aCtx, content.KinhInput{
		Ten: "Kinh Nháp", Slug: "kinh-nhap", BoID: bo.ID, TrangThai: content.TrangThaiNhap,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm Nháp", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Nháp."}}}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Nháp: %v", err)
	}
	// Tạo Chủ đề để Truyện hợp lệ.
	rec := adminDo(t, r, http.MethodPost, "/api/v1/admin/chu-de", map[string]any{"ten": "Nhân quả", "slug": "nhan-qua"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("tạo Chủ đề qua admin = %d: %s", rec.Code, rec.Body.String())
	}
	truyen, err := truyenSvc.Create(aCtx, content.TruyenInput{
		Ten: "Chuyện người ăn thịt chó", Slug: "truyen-mau", NguonTrichDan: "Nguồn mẫu",
		ChuDe: []string{"nhan-qua"}, TrangThai: content.TrangThaiXuatBan,
		Doan: []content.DoanInput{{NoiDung: "Đoạn một."}, {NoiDung: "Đoạn hai."}},
	})
	if err != nil {
		t.Fatalf("tạo Truyện: %v", err)
	}
	if _, err := truyenSvc.Create(aCtx, content.TruyenInput{
		Ten: "Truyện Nháp", Slug: "truyen-nhap", ChuDe: []string{"nhan-qua"},
		TrangThai: content.TrangThaiNhap, Doan: []content.DoanInput{{NoiDung: "Nháp."}},
	}); err != nil {
		t.Fatalf("tạo Truyện Nháp: %v", err)
	}
	thanChu, err := thanChuSvc.Create(aCtx, content.ThanChuInput{
		Ten: "Thần Chú Dược Sư", Slug: "than-chu-duoc-su", LoaiChu: content.LoaiChuDaLaNi,
		LoiChu: "Nam mô Dược Sư\nTụng 21 lần.", YNghiaCongDung: "Cầu an.", CachTung: "Tụng mỗi ngày.",
		SoLanGoiY: 21, Nguon: "Kinh Dược Sư", KinhLienQuanID: &kinhPub.ID,
		TrangThai: content.TrangThaiXuatBan,
	})
	if err != nil {
		t.Fatalf("tạo Thần chú: %v", err)
	}
	if _, err := thanChuSvc.Create(aCtx, content.ThanChuInput{
		Ten: "Thần Chú Ẩn Kinh", Slug: "than-chu-an-kinh", LoiChu: "Chú.",
		SoLanGoiY: 3, KinhLienQuanID: &kinhNhap.ID, TrangThai: content.TrangThaiXuatBan,
	}); err != nil {
		t.Fatalf("tạo Thần chú ẩn Kinh: %v", err)
	}
	if _, err := thanChuSvc.Create(aCtx, content.ThanChuInput{
		Ten: "Thần Chú Nháp", Slug: "than-chu-nhap", LoiChu: "Nháp.", SoLanGoiY: 1,
		TrangThai: content.TrangThaiNhap,
	}); err != nil {
		t.Fatalf("tạo Thần chú Nháp: %v", err)
	}

	// 1) Truyện detail + 404.
	rec = publicDo(t, r, http.MethodGet, "/api/v1/truyen/truyen-mau")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET truyen = %d: %s", rec.Code, rec.Body.String())
	}
	var truyenDetail content.PublicTruyenDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &truyenDetail); err != nil {
		t.Fatalf("decode TruyenDetail: %v", err)
	}
	if truyenDetail.Slug != "truyen-mau" || truyenDetail.Ten != "Chuyện người ăn thịt chó" || len(truyenDetail.Doan) != 2 {
		t.Fatalf("TruyenDetail sai: %+v", truyenDetail)
	}
	if len(truyenDetail.ChuDe) != 1 || truyenDetail.ChuDe[0] != "nhan-qua" || truyenDetail.NguonTrichDan != "Nguồn mẫu" {
		t.Fatalf("TruyenDetail metadata sai: %+v", truyenDetail)
	}
	for _, path := range []string{"/api/v1/truyen/truyen-nhap", "/api/v1/truyen/khong-co"} {
		rec = publicDo(t, r, http.MethodGet, path)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s = %d, muốn 404", path, rec.Code)
		}
		if _, code, _, _ := decodeErrEnvelope(t, rec); code != "NOT_FOUND" {
			t.Fatalf("mã 404 %s = %q", path, code)
		}
	}

	// 2) Redirect 301 Truyện khi đổi slug.
	cur, err := truyenSvc.GetDetail(aCtx, truyen.ID)
	if err != nil {
		t.Fatalf("đọc Truyện hiện tại: %v", err)
	}
	doans := make([]content.DoanInput, 0, len(cur.Doan))
	for _, d := range cur.Doan {
		doans = append(doans, content.DoanInput{ID: d.ID, NoiDung: d.NoiDung})
	}
	if _, err := truyenSvc.Update(aCtx, truyen.ID, content.TruyenInput{
		Ten: cur.Ten, Slug: "truyen-moi", NguonTrichDan: cur.NguonTrichDan, ChuDe: cur.ChuDe,
		AnhBia: cur.AnhBia, TrangThai: cur.TrangThai, ThuTu: cur.ThuTu, PhienBan: cur.PhienBan, Doan: doans,
	}); err != nil {
		t.Fatalf("đổi slug Truyện: %v", err)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/truyen/truyen-mau")
	if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "/api/v1/truyen/truyen-moi" {
		t.Fatalf("redirect Truyện sai: code=%d location=%q body=%s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/truyen/truyen-moi")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET slug Truyện mới = %d: %s", rec.Code, rec.Body.String())
	}

	// 3) Thần chú detail, kinhLienQuan hiện/ẩn đúng.
	rec = publicDo(t, r, http.MethodGet, "/api/v1/than-chu/than-chu-duoc-su")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET than-chu = %d: %s", rec.Code, rec.Body.String())
	}
	var thanChuDetail content.PublicThanChuDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &thanChuDetail); err != nil {
		t.Fatalf("decode ThanChuDetail: %v", err)
	}
	if thanChuDetail.Slug != "than-chu-duoc-su" || thanChuDetail.LoaiChu != content.LoaiChuDaLaNi ||
		thanChuDetail.LoiChu != "Nam mô Dược Sư\nTụng 21 lần." || thanChuDetail.SoLanGoiY != 21 {
		t.Fatalf("ThanChuDetail sai: %+v", thanChuDetail)
	}
	if thanChuDetail.KinhLienQuan == nil || thanChuDetail.KinhLienQuan.Slug != "kinh-duoc-su" {
		t.Fatalf("kinhLienQuan phải hiện: %+v", thanChuDetail.KinhLienQuan)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/than-chu/than-chu-an-kinh")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET than-chu-an-kinh = %d: %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &thanChuDetail); err != nil {
		t.Fatalf("decode ThanChuDetail ẩn Kinh: %v", err)
	}
	if thanChuDetail.KinhLienQuan != nil {
		t.Fatalf("kinhLienQuan Nháp phải null: %+v", thanChuDetail.KinhLienQuan)
	}
	if strings.Contains(rec.Body.String(), "kinhLienQuan\":{") {
		t.Fatalf("body không được chứa kinhLienQuan object khi ẩn: %s", rec.Body.String())
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/than-chu/than-chu-nhap")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET than-chu Nháp = %d, muốn 404", rec.Code)
	}

	// 4) Redirect 301 Thần chú.
	thanChuCur, err := thanChuSvc.Get(aCtx, thanChu.ID)
	if err != nil {
		t.Fatalf("đọc Thần chú hiện tại: %v", err)
	}
	if _, err := thanChuSvc.Update(aCtx, thanChu.ID, content.ThanChuInput{
		Ten: thanChuCur.Ten, Slug: "than-chu-moi", LoaiChu: thanChuCur.LoaiChu, LoiChu: thanChuCur.LoiChu,
		YNghiaCongDung: thanChuCur.YNghiaCongDung, CachTung: thanChuCur.CachTung, SoLanGoiY: thanChuCur.SoLanGoiY,
		Nguon: thanChuCur.Nguon, KinhLienQuanID: thanChuCur.KinhLienQuanID, TagIDs: thanChuCur.TagIDs,
		AnhBia: thanChuCur.AnhBia, TrangThai: thanChuCur.TrangThai, ThuTu: thanChuCur.ThuTu, PhienBan: thanChuCur.PhienBan,
	}); err != nil {
		t.Fatalf("đổi slug Thần chú: %v", err)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/than-chu/than-chu-duoc-su")
	if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "/api/v1/than-chu/than-chu-moi" {
		t.Fatalf("redirect Thần chú sai: code=%d location=%q body=%s", rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/than-chu/than-chu-moi")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET slug Thần chú mới = %d: %s", rec.Code, rec.Body.String())
	}
}
