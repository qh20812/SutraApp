//go:build integration

package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/app"
	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/content"
)

func publicDo(t *testing.T, r http.Handler, method, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestPublicKinhHTTPRoutesFiltersRedirectsAnd404(t *testing.T) {
	db, ctx, cancel, q := setupAdminDB(t)
	defer cancel()
	boSvc := content.NewBoService(db)
	nhomSvc := content.NewNhomKinhService(db)
	kinhSvc := content.NewKinhService(db, q)
	statusSvc := content.NewStatusService(db, q)
	tagSvc := content.NewTagService(db, q)
	if err := tagSvc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes tag: %v", err)
	}
	boDaiThua, err := boSvc.Create(ctx, content.BoInput{Ten: "Kinh Đại Thừa", Slug: "kinh-dai-thua", HePhai: content.HePhaiDaiThua, ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo Bộ Đại thừa: %v", err)
	}
	boNamTong, err := boSvc.Create(ctx, content.BoInput{Ten: "Trung Bộ Kinh", Slug: "trung-bo-kinh", HePhai: content.HePhaiNamTong, ThuTu: 2})
	if err != nil {
		t.Fatalf("tạo Bộ Nam tông: %v", err)
	}
	tag, err := tagSvc.Create(ctx, content.TagInput{Slug: "bat-nha", Ten: "Bát Nhã"})
	if err != nil {
		t.Fatalf("tạo Tag: %v", err)
	}
	root, err := nhomSvc.Create(ctx, content.NhomKinhInput{BoID: boNamTong.ID, Ten: "Phần Căn Bản", ThuTu: 1})
	if err != nil {
		t.Fatalf("tạo Nhóm kinh: %v", err)
	}

	kinhMau, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Pháp Hoa", Slug: "kinh-mau", BoID: boDaiThua.ID,
		TagIDs: []bson.ObjectID{tag.ID}, TrangThai: content.TrangThaiXuatBan, ThuTu: 1,
		MucCons: []content.MucConInput{
			{Loai: content.LoaiPham, Ten: "Phẩm Tựa", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Đoạn tựa."}}},
			{Loai: content.LoaiPham, Ten: "Phẩm Phổ Môn", ThuTu: 2, Doan: []content.DoanInput{{NoiDung: "Đoạn Phổ Môn."}}},
		},
	})
	if err != nil {
		t.Fatalf("tạo Kinh mẫu: %v", err)
	}
	if _, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Nháp", Slug: "kinh-nhap", BoID: boDaiThua.ID, TrangThai: content.TrangThaiNhap, ThuTu: 2,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm Nháp", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Nháp."}}}},
	}); err != nil {
		t.Fatalf("tạo Kinh Nháp: %v", err)
	}
	kinhLuuTru, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Lưu Trữ", Slug: "kinh-luu-tru", BoID: boDaiThua.ID, TrangThai: content.TrangThaiNhap, ThuTu: 3,
		MucCons: []content.MucConInput{{Loai: content.LoaiPham, Ten: "Phẩm Lưu Trữ", ThuTu: 1, Doan: []content.DoanInput{{NoiDung: "Lưu trữ."}}}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Lưu trữ: %v", err)
	}
	if err := statusSvc.SetTrangThai(ctx, "Kinh", kinhLuuTru.ID, content.TrangThaiXuatBan); err != nil {
		t.Fatalf("Xuất bản Kinh Lưu trữ: %v", err)
	}
	if err := statusSvc.SetTrangThai(ctx, "Kinh", kinhLuuTru.ID, content.TrangThaiLuuTru); err != nil {
		t.Fatalf("Lưu trữ Kinh: %v", err)
	}
	kinhNTA, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Toàn Văn A", Slug: "kinh-nt-a", BoID: boNamTong.ID, NhomKinhID: &root.ID,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 1,
		MucCons: []content.MucConInput{{Loai: content.LoaiToanVan, Ten: "Toàn văn", Doan: []content.DoanInput{{NoiDung: "Toàn văn A."}}}},
	})
	if err != nil {
		t.Fatalf("tạo Kinh Nam tông A: %v", err)
	}
	if _, err := kinhSvc.Create(ctx, content.KinhInput{
		Ten: "Kinh Toàn Văn B", Slug: "kinh-nt-b", BoID: boNamTong.ID, NhomKinhID: &root.ID,
		TrangThai: content.TrangThaiXuatBan, ThuTu: 2,
		MucCons: []content.MucConInput{{Loai: content.LoaiToanVan, Ten: "Toàn văn", Doan: []content.DoanInput{{NoiDung: "Toàn văn B."}}}},
	}); err != nil {
		t.Fatalf("tạo Kinh Nam tông B: %v", err)
	}

	// Router tùy chỉnh có authSvc riêng để kiểm tra cookie resume.
	issuer, err := auth.NewTokenIssuer(auth.TokenIssuerConfig{
		Secret: []byte("sutraapp-public-kinh-http-test-secret-32b!"), Issuer: "sutraapp", Audience: "sutraapp-web", TTL: 15 * time.Minute,
	})
	if err != nil {
		t.Fatalf("NewTokenIssuer: %v", err)
	}
	authSvc := auth.NewAuthService(db, issuer, q)
	if err := authSvc.EnsureIndexes(ctx); err != nil {
		t.Fatalf("EnsureIndexes auth: %v", err)
	}
	r, err := app.NewRouter(app.Deps{
		DB: db, Queue: q, AllowedOrigins: []string{"https://app.test"}, AuthService: authSvc,
	})
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}

	// 1) /bo và /bo/{slug}
	rec := publicDo(t, r, http.MethodGet, "/api/v1/bo")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /bo = %d: %s", rec.Code, rec.Body.String())
	}
	var boList struct {
		Items []content.PublicBoSummary `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &boList); err != nil {
		t.Fatalf("decode /bo: %v", err)
	}
	if len(boList.Items) != 2 {
		t.Fatalf("GET /bo phải trả 2 Bộ có Kinh Xuất bản: %+v", boList.Items)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/bo?hePhai=NamTong")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "trung-bo-kinh") || strings.Contains(rec.Body.String(), "kinh-dai-thua") {
		t.Fatalf("GET /bo?hePhai=NamTong sai: code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/bo?hePhai=Sai")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GET /bo hePhai sai = %d, muốn 400: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, details := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" || detailField(details, 0) != "hePhai" {
		t.Fatalf("lỗi hePhai sai: code=%q details=%v", code, details)
	}

	rec = publicDo(t, r, http.MethodGet, "/api/v1/bo/kinh-dai-thua")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /bo/kinh-dai-thua = %d: %s", rec.Code, rec.Body.String())
	}
	var boDetail content.PublicBoDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &boDetail); err != nil {
		t.Fatalf("decode BoDetail: %v", err)
	}
	if boDetail.Bo.Slug != "kinh-dai-thua" || boDetail.MauTrinhBay != content.MauDaiThua || boDetail.DanhSachKinh.Total != 1 {
		t.Fatalf("BoDetail Đại thừa sai: %+v", boDetail)
	}
	if boDetail.DanhSachKinh.Items[0].Slug != "kinh-mau" || boDetail.DanhSachKinh.Items[0].SoPham != 2 {
		t.Fatalf("KinhSummary Đại thừa sai: %+v", boDetail.DanhSachKinh.Items[0])
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/bo/trung-bo-kinh?tag=khong-co")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /bo/trung-bo-kinh = %d: %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &boDetail); err != nil {
		t.Fatalf("decode BoDetail Nam tông: %v", err)
	}
	if len(boDetail.CayNhomKinh) != 0 {
		t.Fatalf("lọc tag không khớp phải trả cây Nhóm kinh rỗng: %+v", boDetail.CayNhomKinh)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/bo/khong-co")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /bo lạ = %d, muốn 404", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "NOT_FOUND" {
		t.Fatalf("mã 404 Bo lạ = %q", code)
	}

	// 2) /kinh list filters, validation, pagination clamp.
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /kinh = %d: %s", rec.Code, rec.Body.String())
	}
	var list content.PublicKinhList
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode KinhList: %v", err)
	}
	if list.Total != 3 || len(list.Items) != 3 || list.Page != 1 || list.PageSize != 20 {
		t.Fatalf("GET /kinh mặc định sai: %+v", list)
	}
	for _, item := range list.Items {
		if item.Slug == "kinh-nhap" || item.Slug == "kinh-luu-tru" {
			t.Fatalf("nội dung không Xuất bản lọt vào /kinh: %+v", item)
		}
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh?hePhai=DaiThua&bo=kinh-dai-thua&tag=bat-nha")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /kinh lọc = %d: %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if list.Total != 1 || list.Items[0].Slug != "kinh-mau" {
		t.Fatalf("GET /kinh lọc tổ hợp sai: %+v", list)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh?pageSize=100")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /kinh pageSize=100 = %d: %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if list.PageSize != 50 {
		t.Fatalf("pageSize công khai phải clamp 50, got %d", list.PageSize)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh?page=0")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GET /kinh page=0 = %d, muốn 400", rec.Code)
	}
	if _, code, _, details := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" || detailField(details, 0) != "page" {
		t.Fatalf("lỗi page sai: code=%q details=%v", code, details)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh?hePhai=KhongCo")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("GET /kinh hePhai sai = %d, muốn 400", rec.Code)
	}

	// 3) Reader + mục con + 404.
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh/kinh-mau")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /kinh/kinh-mau = %d: %s", rec.Code, rec.Body.String())
	}
	var reader content.PublicKinhReader
	if err := json.Unmarshal(rec.Body.Bytes(), &reader); err != nil {
		t.Fatalf("decode reader: %v", err)
	}
	if !reader.Khach || reader.Kinh.Slug != "kinh-mau" || reader.MucConHienTai.MucCon.Ten != "Phẩm Tựa" || reader.MucConKe == nil {
		t.Fatalf("reader mặc định sai: %+v", reader)
	}
	if len(reader.MucCons) != 2 || reader.MucCons[0].Slug == nil || reader.MucCons[1].Slug == nil {
		t.Fatalf("mucCons reader sai: %+v", reader.MucCons)
	}
	slug2 := *reader.MucCons[1].Slug
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh/kinh-mau/"+slug2)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /kinh/kinh-mau/%s = %d: %s", slug2, rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &reader); err != nil {
		t.Fatalf("decode reader mục 2: %v", err)
	}
	if reader.MucConHienTai.MucCon.Ten != "Phẩm Phổ Môn" || reader.MucConTruoc == nil || reader.MucConKe != nil {
		t.Fatalf("reader mục 2 sai: %+v", reader)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh/kinh-mau/khong-co")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET mucSlug lạ = %d, muốn 404", rec.Code)
	}
	for _, slug := range []string{"kinh-nhap", "kinh-luu-tru", "khong-co"} {
		rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh/"+slug)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET /kinh/%s = %d, muốn 404", slug, rec.Code)
		}
		if _, code, _, _ := decodeErrEnvelope(t, rec); code != "NOT_FOUND" {
			t.Fatalf("mã 404 /kinh/%s = %q", slug, code)
		}
	}

	// 4) Khôi phục đọc của Người dùng qua cookie access (tiến độ trỏ Phẩm 2).
	reg, err := authSvc.Register(ctx, auth.RegisterInput{Email: "docgia@example.com", Password: "MatKhau2026", TenHienThi: "Độc Giả"})
	if err != nil {
		t.Fatalf("Register user đọc: %v", err)
	}
	muc2ObjID, _ := bson.ObjectIDFromHex(reader.MucConHienTai.MucCon.ID)
	if _, err := db.Collection("tien_do_doc").InsertOne(ctx, bson.M{
		"nguoiDungId": reg.User.ID, "kinhId": kinhMau.ID, "mucConId": muc2ObjID,
		"doanId": reader.MucConHienTai.Doan[0].ID, "mucConDaXong": []bson.M{},
	}); err != nil {
		t.Fatalf("seed tiến độ: %v", err)
	}
	accessCookie := &http.Cookie{Name: auth.CookieAccess, Value: reg.AccessToken}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh/kinh-mau", accessCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET reader có cookie = %d: %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &reader); err != nil {
		t.Fatalf("decode reader cookie: %v", err)
	}
	if reader.Khach || reader.MucConHienTai.MucCon.ID != muc2ObjID.Hex() {
		t.Fatalf("cookie resume sai: khach=%v muc=%s", reader.Khach, reader.MucConHienTai.MucCon.ID)
	}

	// 5) Redirect 301 khi slug cũ của Kinh Xuất bản; giữ sub-path mucSlug.
	current, err := kinhSvc.GetDetail(ctx, kinhMau.ID)
	if err != nil {
		t.Fatalf("đọc Kinh trước đổi slug: %v", err)
	}
	mucInputs := make([]content.MucConInput, 0, len(current.MucCons))
	for _, mc := range current.MucCons {
		doans := make([]content.DoanInput, 0, len(mc.Doan))
		for _, d := range mc.Doan {
			doans = append(doans, content.DoanInput{ID: d.ID, NoiDung: d.NoiDung})
		}
		mucInputs = append(mucInputs, content.MucConInput{
			ID: mc.ID, Loai: mc.Loai, Ten: mc.Ten, NhanGhiDe: mc.NhanGhiDe, ThuTu: mc.ThuTu, Doan: doans,
		})
	}
	if _, err := kinhSvc.Update(ctx, kinhMau.ID, content.KinhInput{
		Ten: current.Ten, Slug: "kinh-mau-moi", BoID: current.BoID, TagIDs: current.TagIDs,
		TrangThai: current.TrangThai, ThuTu: current.ThuTu, PhienBan: current.PhienBan, MucCons: mucInputs,
	}); err != nil {
		t.Fatalf("đổi slug Kinh: %v", err)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh/kinh-mau")
	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("slug cũ = %d, muốn 301: %s", rec.Code, rec.Body.String())
	}
	if loc := rec.Header().Get("Location"); loc != "/api/v1/kinh/kinh-mau-moi" {
		t.Fatalf("Location slug cũ = %q", loc)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh/kinh-mau/"+slug2)
	if rec.Code != http.StatusMovedPermanently {
		t.Fatalf("slug cũ + mucSlug = %d, muốn 301: %s", rec.Code, rec.Body.String())
	}
	if loc := rec.Header().Get("Location"); loc != "/api/v1/kinh/kinh-mau-moi/"+slug2 {
		t.Fatalf("Location slug cũ + mucSlug = %q", loc)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh/kinh-mau-moi")
	if rec.Code != http.StatusOK {
		t.Fatalf("slug mới = %d: %s", rec.Code, rec.Body.String())
	}
	// Lưu trữ Kinh đích → slug cũ không redirect nữa mà 404.
	if err := statusSvc.SetTrangThai(ctx, "Kinh", kinhMau.ID, content.TrangThaiLuuTru); err != nil {
		t.Fatalf("Lưu trữ Kinh mẫu: %v", err)
	}
	rec = publicDo(t, r, http.MethodGet, "/api/v1/kinh/kinh-mau")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("slug cũ của Kinh Lưu trữ = %d, muốn 404", rec.Code)
	}
	_ = kinhNTA
}
