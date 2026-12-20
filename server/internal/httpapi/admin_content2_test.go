//go:build integration

package httpapi_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/app"
	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
	"sutraapp/server/internal/storage"
	"sutraapp/server/test/testutil"
)

func setupPhase4DB(t *testing.T) (*database.DB, context.Context, context.CancelFunc, *outbox.Queue) {
	t.Helper()
	db, ctx, cancel, q := setupAdminDB(t)
	for name, fn := range map[string]func(context.Context) error{
		"chu_de":   content.NewChuDeService(db, q).EnsureIndexes,
		"tag":      content.NewTagService(db, q).EnsureIndexes,
		"truyen":   content.NewTruyenService(db, q).EnsureIndexes,
		"than_chu": content.NewThanChuService(db, q).EnsureIndexes,
	} {
		if err := fn(ctx); err != nil {
			cancel()
			t.Fatalf("EnsureIndexes %s lỗi: %v", name, err)
		}
	}
	return db, ctx, cancel, q
}

func newAdminEngineWithStorage(t *testing.T, db *database.DB, q *outbox.Queue, p *auth.Principal, st storage.Storage) *gin.Engine {
	t.Helper()
	opts := []app.RouterOption{}
	if p != nil {
		opts = append(opts, app.WithPrincipalMiddleware(testutil.InjectPrincipal(*p)))
	}
	r, err := app.NewRouter(app.Deps{
		DB:             db,
		Queue:          q,
		AllowedOrigins: []string{"https://app.test"},
		Storage:        st,
	}, opts...)
	if err != nil {
		t.Fatalf("NewRouter lỗi: %v", err)
	}
	return r
}

func adminMultipartDo(t *testing.T, r http.Handler, path, fieldName, fileName string, data []byte, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if fieldName != "" {
		part, err := mw.CreateFormFile(fieldName, fileName)
		if err != nil {
			t.Fatalf("tạo multipart part lỗi: %v", err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatalf("ghi multipart part lỗi: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("đóng multipart lỗi: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Origin", "https://app.test")
	req.Header.Set("X-Requested-With", "sutraapp-web")
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func decodeJSON[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode JSON lỗi: %v; body=%s", err, rec.Body.String())
	}
	return out
}

func detailField(details []any, index int) string {
	if index >= len(details) {
		return ""
	}
	m, ok := details[index].(map[string]any)
	if !ok {
		return ""
	}
	s, _ := m["field"].(string)
	return s
}

func TestAdminTaxonomyChuDeTagHandlers(t *testing.T) {
	db, _, cancel, q := setupPhase4DB(t)
	defer cancel()
	admin := testutil.AdminPrincipal()
	r := newAdminEngine(t, db, q, &admin)

	rec := adminDo(t, r, http.MethodPost, "/api/v1/admin/chu-de", map[string]any{"ten": "Nhân quả", "thuTu": 1})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /admin/chu-de = %d: %s", rec.Code, rec.Body.String())
	}
	chuDe := decodeJSON[content.ChuDe](t, rec)
	if chuDe.ID.IsZero() || chuDe.Slug != "nhan-qua" || chuDe.Ten != "Nhân quả" || chuDe.ThuTu != 1 {
		t.Fatalf("Chủ đề trả về sai: %+v", chuDe)
	}
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/chu-de", map[string]any{"ten": "Khác", "slug": "nhan-qua"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("trùng slug Chủ đề = %d, muốn 409", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "SLUG_TAKEN" {
		t.Errorf("mã lỗi trùng slug = %q", code)
	}
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/chu-de", map[string]any{"ten": " "})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("thiếu tên Chủ đề = %d, muốn 400", rec.Code)
	}
	rec = adminDo(t, r, http.MethodGet, "/api/v1/admin/chu-de", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /admin/chu-de = %d", rec.Code)
	}
	cdList := decodeJSON[struct {
		Items []content.ChuDe `json:"items"`
	}](t, rec)
	if len(cdList.Items) != 1 || cdList.Items[0].ID != chuDe.ID {
		t.Fatalf("list Chủ đề sai: %+v", cdList)
	}
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/chu-de/"+chuDe.ID.Hex(), map[string]any{
		"ten": "Nhân quả báo", "slug": "nhan-qua-moi", "thuTu": 2,
	})
	if rec.Code != 200 {
		t.Fatalf("PUT /admin/chu-de = %d: %s", rec.Code, rec.Body.String())
	}
	updatedCD := decodeJSON[content.ChuDe](t, rec)
	if updatedCD.Slug != "nhan-qua-moi" || updatedCD.Ten != "Nhân quả báo" || updatedCD.ThuTu != 2 {
		t.Errorf("update Chủ đề sai: %+v", updatedCD)
	}
	if rec := adminDo(t, r, http.MethodPut, "/api/v1/admin/chu-de/not-id", map[string]any{"ten": "x"}); rec.Code != 400 {
		t.Errorf("PUT id sai = %d, muốn 400", rec.Code)
	}
	if rec := adminDo(t, r, http.MethodPut, "/api/v1/admin/chu-de/"+bson.NewObjectID().Hex(), map[string]any{"ten": "x"}); rec.Code != 404 {
		t.Errorf("PUT id không tồn tại = %d, muốn 404", rec.Code)
	}

	// Tag CRUD.
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/tag", map[string]any{"ten": "Bát Nhã"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /admin/tag = %d: %s", rec.Code, rec.Body.String())
	}
	tag := decodeJSON[content.Tag](t, rec)
	if tag.ID.IsZero() || tag.Slug != "bat-nha" {
		t.Fatalf("Tag trả về sai: %+v", tag)
	}
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/tag/"+tag.ID.Hex(), map[string]any{"ten": "Bát Nhã Trí Tuệ", "slug": "bat-nha-tri-tue"})
	if rec.Code != 200 {
		t.Fatalf("PUT /admin/tag = %d: %s", rec.Code, rec.Body.String())
	}
	rec = adminDo(t, r, http.MethodGet, "/api/v1/admin/tag", nil)
	tagList := decodeJSON[struct {
		Items []content.Tag `json:"items"`
	}](t, rec)
	if rec.Code != 200 || len(tagList.Items) != 1 || tagList.Items[0].Ten != "Bát Nhã Trí Tuệ" {
		t.Fatalf("list Tag sai: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Tạo Truyện tham chiếu Chủ đề → xoá Chủ đề IN_USE; xoá Tag chưa dùng OK.
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/truyen", map[string]any{
		"ten": "Truyện Nhân Quả", "chuDe": []string{"nhan-qua-moi"},
		"doan": []any{map[string]any{"noiDung": "Đoạn mở đầu."}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /admin/truyen = %d: %s", rec.Code, rec.Body.String())
	}
	rec = adminDo(t, r, http.MethodDelete, "/api/v1/admin/chu-de/"+chuDe.ID.Hex(), nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("DELETE Chủ đề đang dùng = %d, muốn 409", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "IN_USE" {
		t.Errorf("mã lỗi xoá Chủ đề = %q, muốn IN_USE", code)
	}
	// Tạo Tag thứ hai không dùng để xoá được.
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/tag", map[string]any{"ten": "Tạm"})
	if rec.Code != 201 {
		t.Fatalf("tạo Tag tạm = %d", rec.Code)
	}
	tagTam := decodeJSON[content.Tag](t, rec)
	if rec := adminDo(t, r, http.MethodDelete, "/api/v1/admin/tag/"+tagTam.ID.Hex(), nil); rec.Code != 200 {
		t.Fatalf("DELETE Tag không dùng = %d: %s", rec.Code, rec.Body.String())
	}
	// Tạo Thần chú gắn Tag → xoá Tag IN_USE.
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/than-chu", map[string]any{
		"ten": "Thần Chú Bát Nhã", "loiChu": "Gate gate", "soLanGoiY": 21, "tagIds": []string{tag.ID.Hex()},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /admin/than-chu = %d: %s", rec.Code, rec.Body.String())
	}
	rec = adminDo(t, r, http.MethodDelete, "/api/v1/admin/tag/"+tag.ID.Hex(), nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("DELETE Tag đang dùng = %d, muốn 409", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "IN_USE" {
		t.Errorf("mã lỗi xoá Tag = %q, muốn IN_USE", code)
	}
	rec = adminDo(t, r, http.MethodDelete, "/api/v1/admin/chu-de/"+bson.NewObjectID().Hex(), nil)
	if rec.Code != 404 {
		t.Errorf("DELETE Chủ đề không tồn tại = %d, muốn 404", rec.Code)
	}

	// Guard: khách 401, Người dùng 403.
	guestRouter := newAdminEngine(t, db, q, nil)
	if rec := adminDo(t, guestRouter, http.MethodGet, "/api/v1/admin/chu-de", nil); rec.Code != 401 {
		t.Errorf("khách GET /admin/chu-de = %d, muốn 401", rec.Code)
	}
	user := testutil.UserPrincipal()
	userRouter := newAdminEngine(t, db, q, &user)
	if rec := adminDo(t, userRouter, http.MethodGet, "/api/v1/admin/tag", nil); rec.Code != 403 {
		t.Errorf("Người dùng GET /admin/tag = %d, muốn 403", rec.Code)
	}
}

func TestAdminTruyenHandlersCRUDConflictLimitsValidation(t *testing.T) {
	db, _, cancel, q := setupPhase4DB(t)
	defer cancel()
	admin := testutil.AdminPrincipal()
	r := newAdminEngine(t, db, q, &admin)

	rec := adminDo(t, r, http.MethodPost, "/api/v1/admin/chu-de", map[string]any{"ten": "Thiền", "thuTu": 1})
	chuDe := decodeJSON[content.ChuDe](t, rec)

	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/truyen", map[string]any{
		"ten": "Truyện Thiền Sư", "nguonTrichDan": "Thiền uyển tập anh", "chuDe": []string{chuDe.Slug},
		"trangThai": "Nhap", "thuTu": 1,
		"doan": []any{map[string]any{"noiDung": "Đoạn một."}, map[string]any{"noiDung": "**Đoạn hai**."}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /admin/truyen = %d: %s", rec.Code, rec.Body.String())
	}
	detail := decodeJSON[content.TruyenDetail](t, rec)
	if detail.ID.IsZero() || detail.Slug != "truyen-thien-su" || detail.PhienBan != 1 || detail.TrangThai != content.TrangThaiNhap {
		t.Fatalf("Truyện tạo mới sai: %+v", detail.Truyen)
	}
	if len(detail.ChuDe) != 1 || detail.ChuDe[0] != chuDe.Slug || len(detail.Doan) != 2 || detail.Doan[0].ID == "" {
		t.Fatalf("Chủ đề/Đoạn Truyện sai: %+v", detail)
	}
	doan0ID := detail.Doan[0].ID

	// Validation & slug trùng.
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/truyen", map[string]any{
		"ten": "Sai Chủ đề", "chuDe": []string{"khong-ton-tai"}, "doan": []any{map[string]any{"noiDung": "x"}},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Chủ đề sai = %d, muốn 400", rec.Code)
	}
	if _, code, _, details := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" || detailField(details, 0) != "chuDe" {
		t.Errorf("lỗi Chủ đề sai: code=%q details=%v", code, details)
	}
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/truyen", map[string]any{
		"ten": "Trùng", "slug": detail.Slug, "doan": []any{map[string]any{"noiDung": "x"}},
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("trùng slug Truyện = %d, muốn 409", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "SLUG_TAKEN" {
		t.Errorf("mã lỗi trùng slug Truyện = %q", code)
	}
	// >500 Đoạn → 422 CONTENT_LIMIT_EXCEEDED.
	manyDoan := make([]any, 501)
	for i := range manyDoan {
		manyDoan[i] = map[string]any{"noiDung": "x"}
	}
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/truyen", map[string]any{"ten": "Quá nhiều", "doan": manyDoan})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("501 Đoạn = %d, muốn 422: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "CONTENT_LIMIT_EXCEEDED" {
		t.Errorf("mã lỗi quá giới hạn = %q", code)
	}

	// List có lọc/tìm kiếm/phân trang.
	rec = adminDo(t, r, http.MethodGet, "/api/v1/admin/truyen?q=thiền&chuDe=thien&trangThai=Nhap&page=1&pageSize=10", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /admin/truyen = %d: %s", rec.Code, rec.Body.String())
	}
	list := decodeJSON[struct {
		Items    []content.TruyenListItem `json:"items"`
		Total    int64                    `json:"total"`
		Page     int                      `json:"page"`
		PageSize int                      `json:"pageSize"`
	}](t, rec)
	if list.Total != 1 || len(list.Items) != 1 || list.Items[0].SoDoan != 2 || list.Items[0].ID != detail.ID {
		t.Fatalf("list Truyện sai: %+v", list)
	}
	if rec := adminDo(t, r, http.MethodGet, "/api/v1/admin/truyen?page=abc", nil); rec.Code != 400 {
		t.Errorf("page sai = %d, muốn 400", rec.Code)
	}
	if rec := adminDo(t, r, http.MethodGet, "/api/v1/admin/truyen/"+detail.ID.Hex(), nil); rec.Code != 200 {
		t.Fatalf("GET /admin/truyen/{id} = %d", rec.Code)
	}

	// PUT Xuất bản + giữ ID Đoạn; stale phienBan 409; chuyển lùi 400.
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/truyen/"+detail.ID.Hex(), map[string]any{
		"ten": "Truyện Thiền Sư", "slug": detail.Slug, "nguonTrichDan": detail.NguonTrichDan,
		"chuDe": []string{chuDe.Slug}, "trangThai": "XuatBan", "thuTu": 2, "phienBan": detail.PhienBan,
		"doan": []any{
			map[string]any{"id": doan0ID, "noiDung": "Đoạn một đã sửa."},
			map[string]any{"noiDung": "Đoạn mới."},
		},
	})
	if rec.Code != 200 {
		t.Fatalf("PUT /admin/truyen = %d: %s", rec.Code, rec.Body.String())
	}
	updated := decodeJSON[content.TruyenDetail](t, rec)
	if updated.PhienBan != 2 || updated.TrangThai != content.TrangThaiXuatBan || updated.XuatBanLuc == nil || updated.Doan[0].ID != doan0ID {
		t.Fatalf("update Truyện sai: %+v", updated)
	}
	newDoanID := updated.Doan[1].ID
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/truyen/"+detail.ID.Hex(), map[string]any{
		"ten": updated.Ten, "slug": updated.Slug, "trangThai": "XuatBan", "phienBan": 1,
		"doan": []any{map[string]any{"id": doan0ID, "noiDung": "x"}},
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("stale phienBan Truyện = %d, muốn 409", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "CONFLICT" {
		t.Errorf("mã lỗi stale = %q, muốn CONFLICT", code)
	}
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/truyen/"+detail.ID.Hex(), map[string]any{
		"ten": updated.Ten, "slug": updated.Slug, "trangThai": "Nhap", "phienBan": updated.PhienBan,
		"doan": []any{map[string]any{"id": doan0ID, "noiDung": "x"}},
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("chuyển Xuất bản → Nháp = %d, muốn 400", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" {
		t.Errorf("mã lỗi chuyển lùi = %q", code)
	}

	// Xoá mềm Truyện + tombstone Đoạn.
	if rec := adminDo(t, r, http.MethodDelete, "/api/v1/admin/truyen/"+detail.ID.Hex(), nil); rec.Code != 200 {
		t.Fatalf("DELETE /admin/truyen = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := adminDo(t, r, http.MethodGet, "/api/v1/admin/truyen/"+detail.ID.Hex(), nil); rec.Code != 404 {
		t.Errorf("GET sau xoá = %d, muốn 404", rec.Code)
	}
	var tomb struct {
		DaXoa bool `bson:"daXoa"`
	}
	if err := db.Collection(content.CollectionDoan).FindOne(context.Background(), bson.M{"_id": newDoanID}).Decode(&tomb); err != nil || !tomb.DaXoa {
		t.Errorf("Đoạn Truyện sau xoá phải tombstone: %+v err=%v", tomb, err)
	}
	if rec := adminDo(t, r, http.MethodPut, "/api/v1/admin/truyen/"+detail.ID.Hex(), map[string]any{"ten": "x", "phienBan": updated.PhienBan, "doan": []any{map[string]any{"noiDung": "x"}}}); rec.Code != 404 {
		t.Errorf("PUT sau xoá = %d, muốn 404", rec.Code)
	}
}

func TestAdminThanChuHandlersCRUDValidationLimitsLinkedKinh(t *testing.T) {
	db, _, cancel, q := setupPhase4DB(t)
	defer cancel()
	admin := testutil.AdminPrincipal()
	r := newAdminEngine(t, db, q, &admin)

	// Tạo Bộ + Kinh liên quan (Nháp) + Tag qua API.
	rec := adminDo(t, r, http.MethodPost, "/api/v1/admin/bo", map[string]any{"ten": "Kinh Đại Thừa", "hePhai": "DaiThua"})
	bo := decodeJSON[content.Bo](t, rec)
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/kinh", map[string]any{
		"ten": "Kinh Dược Sư", "boId": bo.ID.Hex(), "trangThai": "Nhap",
		"mucCons": []any{map[string]any{"loai": "Pham", "ten": "Phẩm Tựa", "thuTu": 1, "doan": []any{map[string]any{"noiDung": "Mở đầu."}}}},
	})
	if rec.Code != 201 {
		t.Fatalf("POST /admin/kinh = %d: %s", rec.Code, rec.Body.String())
	}
	kinh := decodeJSON[content.KinhDetail](t, rec)
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/tag", map[string]any{"ten": "Dược Sư"})
	tag := decodeJSON[content.Tag](t, rec)

	loiChu := "Nam mô Dược Sư Lưu Ly Quang Vương Phật\nTụng 21 lần."
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/than-chu", map[string]any{
		"ten": "Thần Chú Dược Sư", "loiChu": loiChu, "yNghiaCongDung": "Cầu an lành.",
		"cachTung": "Tụng mỗi ngày.", "soLanGoiY": 21, "nguon": "Kinh Dược Sư",
		"kinhLienQuanId": kinh.ID.Hex(), "tagIds": []string{tag.ID.Hex()}, "trangThai": "Nhap", "thuTu": 1,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /admin/than-chu = %d: %s", rec.Code, rec.Body.String())
	}
	detail := decodeJSON[content.ThanChuDetail](t, rec)
	if detail.ID.IsZero() || detail.Slug != "than-chu-duoc-su" || detail.LoaiChu != content.LoaiChuThanChu ||
		detail.LoiChu != loiChu || detail.SoLanGoiY != 21 || detail.PhienBan != 1 {
		t.Fatalf("Thần chú tạo mới sai: %+v", detail.ThanChu)
	}
	if detail.KinhLienQuan != nil {
		t.Errorf("Kinh liên quan Nháp không được trả về: %+v", detail.KinhLienQuan)
	}
	if detail.KinhLienQuanID == nil || *detail.KinhLienQuanID != kinh.ID || len(detail.TagIDs) != 1 || detail.TagIDs[0] != tag.ID {
		t.Errorf("tham chiếu Thần chú sai: %+v", detail.ThanChu)
	}

	// Validation: enum, số lần gợi ý, ID kinh sai, văn bản quá dài, slug trùng.
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/than-chu", map[string]any{
		"ten": "Sai loại", "loaiChu": "Mantra", "loiChu": "x", "soLanGoiY": 1,
	})
	if rec.Code != 400 {
		t.Fatalf("loaiChu sai = %d, muốn 400", rec.Code)
	}
	if _, code, _, details := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" || detailField(details, 0) != "loaiChu" {
		t.Errorf("lỗi loaiChu sai: code=%q details=%v", code, details)
	}
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/than-chu", map[string]any{
		"ten": "Số 0", "loiChu": "x", "soLanGoiY": 0,
	})
	if rec.Code != 400 {
		t.Fatalf("soLanGoiY 0 = %d, muốn 400", rec.Code)
	}
	if _, _, _, details := decodeErrEnvelope(t, rec); detailField(details, 0) != "soLanGoiY" {
		t.Errorf("lỗi soLanGoiY details=%v", details)
	}
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/than-chu", map[string]any{
		"ten": "ID sai", "loiChu": "x", "soLanGoiY": 1, "kinhLienQuanId": "khong-phai-id",
	})
	if rec.Code != 400 {
		t.Fatalf("kinhLienQuanId sai = %d, muốn 400", rec.Code)
	}
	if _, code, _, details := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" || detailField(details, 0) != "kinhLienQuanId" {
		t.Errorf("lỗi kinhLienQuanId sai: code=%q details=%v", code, details)
	}
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/than-chu", map[string]any{
		"ten": "Lời chú dài", "loiChu": strings.Repeat("a", 20001), "soLanGoiY": 1,
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("Lời chú > 20k = %d, muốn 422: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "CONTENT_LIMIT_EXCEEDED" {
		t.Errorf("mã lỗi quá dài = %q", code)
	}
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/than-chu", map[string]any{
		"ten": "Trùng", "slug": detail.Slug, "loiChu": "x", "soLanGoiY": 1,
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("trùng slug Thần chú = %d, muốn 409", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "SLUG_TAKEN" {
		t.Errorf("mã lỗi trùng slug = %q", code)
	}

	// List lọc Q/Loại chú/Tag/Trạng thái.
	rec = adminDo(t, r, http.MethodGet, "/api/v1/admin/than-chu?q=dược&loaiChu=ThanChu&tag=duoc-su&trangThai=Nhap&page=1&pageSize=10", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /admin/than-chu = %d: %s", rec.Code, rec.Body.String())
	}
	list := decodeJSON[struct {
		Items    []content.ThanChu `json:"items"`
		Total    int64             `json:"total"`
		Page     int               `json:"page"`
		PageSize int               `json:"pageSize"`
	}](t, rec)
	if list.Total != 1 || len(list.Items) != 1 || list.Items[0].ID != detail.ID {
		t.Fatalf("list Thần chú sai: %+v", list)
	}

	// Xuất bản Kinh liên quan → GET detail trả kinhLienQuan.
	status := content.NewStatusService(db, q)
	if err := status.SetTrangThai(context.Background(), "Kinh", kinh.ID, content.TrangThaiXuatBan); err != nil {
		t.Fatalf("Xuất bản Kinh liên quan lỗi: %v", err)
	}
	rec = adminDo(t, r, http.MethodGet, "/api/v1/admin/than-chu/"+detail.ID.Hex(), nil)
	if rec.Code != 200 {
		t.Fatalf("GET /admin/than-chu/{id} = %d", rec.Code)
	}
	gotDetail := decodeJSON[content.ThanChuDetail](t, rec)
	if gotDetail.KinhLienQuan == nil || gotDetail.KinhLienQuan.ID != kinh.ID || gotDetail.KinhLienQuan.Slug != "kinh-duoc-su" {
		t.Fatalf("kinhLienQuan phải xuất hiện khi Kinh Xuất bản: %+v", gotDetail.KinhLienQuan)
	}

	// PUT Xuất bản, giữ Lời chú xuống dòng; stale phienBan 409.
	newLoiChu := "Nam mô A Di Đà Phật\nVãng sinh Tịnh Độ"
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/than-chu/"+detail.ID.Hex(), map[string]any{
		"ten": detail.Ten, "slug": detail.Slug, "loaiChu": detail.LoaiChu, "loiChu": newLoiChu,
		"yNghiaCongDung": detail.YNghiaCongDung, "cachTung": detail.CachTung, "soLanGoiY": 108,
		"nguon": detail.Nguon, "kinhLienQuanId": kinh.ID.Hex(), "tagIds": []string{tag.ID.Hex()},
		"trangThai": "XuatBan", "thuTu": 2, "phienBan": detail.PhienBan,
	})
	if rec.Code != 200 {
		t.Fatalf("PUT /admin/than-chu = %d: %s", rec.Code, rec.Body.String())
	}
	upd := decodeJSON[content.ThanChuDetail](t, rec)
	if upd.PhienBan != 2 || upd.TrangThai != content.TrangThaiXuatBan || upd.SoLanGoiY != 108 || upd.LoiChu != newLoiChu || upd.XuatBanLuc == nil {
		t.Fatalf("update Thần chú sai: %+v", upd.ThanChu)
	}
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/than-chu/"+detail.ID.Hex(), map[string]any{
		"ten": upd.Ten, "slug": upd.Slug, "loiChu": upd.LoiChu, "soLanGoiY": 108, "phienBan": 1,
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("stale phienBan Thần chú = %d, muốn 409", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "CONFLICT" {
		t.Errorf("mã lỗi stale Thần chú = %q", code)
	}

	// Xoá mềm.
	if rec := adminDo(t, r, http.MethodDelete, "/api/v1/admin/than-chu/"+detail.ID.Hex(), nil); rec.Code != 200 {
		t.Fatalf("DELETE /admin/than-chu = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := adminDo(t, r, http.MethodGet, "/api/v1/admin/than-chu/"+detail.ID.Hex(), nil); rec.Code != 404 {
		t.Errorf("GET sau xoá Thần chú = %d, muốn 404", rec.Code)
	}
}

func encodeTestPNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode lỗi: %v", err)
	}
	return buf.Bytes()
}

func encodeTestJPEG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 92}); err != nil {
		t.Fatalf("jpeg.Encode lỗi: %v", err)
	}
	return buf.Bytes()
}

func injectEXIFOrientationTest(t *testing.T, jpg []byte, orientation uint16) []byte {
	t.Helper()
	tiff := make([]byte, 0, 26)
	tiff = append(tiff, 'I', 'I', 0x2A, 0x00)
	tiff = binary.LittleEndian.AppendUint32(tiff, 8)
	tiff = binary.LittleEndian.AppendUint16(tiff, 1)
	tiff = binary.LittleEndian.AppendUint16(tiff, 0x0112)
	tiff = binary.LittleEndian.AppendUint16(tiff, 3)
	tiff = binary.LittleEndian.AppendUint32(tiff, 1)
	tiff = binary.LittleEndian.AppendUint16(tiff, orientation)
	tiff = binary.LittleEndian.AppendUint16(tiff, 0)
	tiff = binary.LittleEndian.AppendUint32(tiff, 0)
	payload := append([]byte("Exif\x00\x00"), tiff...)
	segment := make([]byte, 0, 4+len(payload))
	segment = append(segment, 0xFF, 0xE1)
	segment = binary.BigEndian.AppendUint16(segment, uint16(len(payload)+2))
	segment = append(segment, payload...)
	out := make([]byte, 0, len(jpg)+len(segment))
	out = append(out, jpg[:2]...)
	out = append(out, segment...)
	out = append(out, jpg[2:]...)
	return out
}

func TestAdminUploadCoverEXIFAlphaValidationAndGuards(t *testing.T) {
	db, _, cancel, q := setupPhase4DB(t)
	defer cancel()
	st, err := storage.NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalStorage lỗi: %v", err)
	}
	admin := testutil.AdminPrincipal()
	r := newAdminEngineWithStorage(t, db, q, &admin, st)

	// Thiếu field file → 400.
	rec := adminMultipartDo(t, r, "/api/v1/admin/uploads/anh-bia", "", "", nil, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("upload thiếu file = %d, muốn 400: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" {
		t.Errorf("mã lỗi thiếu file = %q", code)
	}

	// PNG có alpha: nửa trái trong suốt, nửa phải xanh → 201, lưu JPEG nền trắng.
	alphaImg := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			if x < 160 {
				alphaImg.SetNRGBA(x, y, color.NRGBA{0, 0, 0, 0})
			} else {
				alphaImg.SetNRGBA(x, y, color.NRGBA{0, 0, 255, 255})
			}
		}
	}
	rec = adminMultipartDo(t, r, "/api/v1/admin/uploads/anh-bia", "file", "cover.png", encodeTestPNG(t, alphaImg), "image/png")
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload PNG = %d: %s", rec.Code, rec.Body.String())
	}
	up := decodeJSON[struct {
		URL    string `json:"url"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	}](t, rec)
	if up.Width != 320 || up.Height != 180 || !strings.HasPrefix(up.URL, "/media/anh-bia/") || !strings.HasSuffix(up.URL, ".jpg") {
		t.Fatalf("response upload PNG sai: %+v", up)
	}
	key := strings.TrimPrefix(up.URL, "/media/")
	raw, err := os.ReadFile(filepath.Join(st.Root(), filepath.FromSlash(key)))
	if err != nil {
		t.Fatalf("không đọc được ảnh đã lưu: %v", err)
	}
	decoded, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("ảnh lưu không phải JPEG: %v", err)
	}
	r0, g0, b0, _ := decoded.At(30, 90).RGBA()
	if r0>>8 < 235 || g0>>8 < 235 || b0>>8 < 235 {
		t.Errorf("alpha chưa làm phẳng nền trắng: (%d,%d,%d)", r0>>8, g0>>8, b0>>8)
	}
	r1, g1, b1, _ := decoded.At(290, 90).RGBA()
	if g1>>8 > 60 || b1>>8 < 190 {
		t.Errorf("vùng đục phải giữ xanh: (%d,%d,%d)", r1>>8, g1>>8, b1>>8)
	}

	// EXIF orientation 6 xoay 160x100 → 100x56 sau cắt 16:9.
	base := image.NewNRGBA(image.Rect(0, 0, 160, 100))
	for i := range base.Pix {
		base.Pix[i] = 90
	}
	exifJPG := injectEXIFOrientationTest(t, encodeTestJPEG(t, base), 6)
	rec = adminMultipartDo(t, r, "/api/v1/admin/uploads/anh-bia", "file", "exif.jpg", exifJPG, "image/jpeg")
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload EXIF = %d: %s", rec.Code, rec.Body.String())
	}
	upExif := decodeJSON[struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	}](t, rec)
	if upExif.Width != 100 || upExif.Height != 56 {
		t.Errorf("EXIF orientation phải cho 100x56, được %dx%d", upExif.Width, upExif.Height)
	}

	// Ảnh nhỏ <64×64 → 400; ảnh hỏng → 400; GIF/SVG → 415; quá 5 MB → 413.
	small := image.NewNRGBA(image.Rect(0, 0, 63, 100))
	rec = adminMultipartDo(t, r, "/api/v1/admin/uploads/anh-bia", "file", "small.png", encodeTestPNG(t, small), "image/png")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ảnh nhỏ = %d, muốn 400: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" {
		t.Errorf("mã lỗi ảnh nhỏ = %q", code)
	}
	corrupt := append([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, []byte("garbage-not-a-real-png")...)
	rec = adminMultipartDo(t, r, "/api/v1/admin/uploads/anh-bia", "file", "corrupt.png", corrupt, "image/png")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("ảnh hỏng = %d, muốn 400: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" {
		t.Errorf("mã lỗi ảnh hỏng = %q", code)
	}
	gifBytes := []byte("GIF89a\x01\x00\x01\x00\x80\x00\x00\x00\x00\x00\xff\xff\xff!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;")
	rec = adminMultipartDo(t, r, "/api/v1/admin/uploads/anh-bia", "file", "x.gif", gifBytes, "image/gif")
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("GIF = %d, muốn 415: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "UNSUPPORTED_MEDIA_TYPE" {
		t.Errorf("mã lỗi GIF = %q", code)
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100"><rect width="100" height="100"/></svg>`)
	rec = adminMultipartDo(t, r, "/api/v1/admin/uploads/anh-bia", "file", "x.svg", svg, "image/svg+xml")
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("SVG = %d, muốn 415: %s", rec.Code, rec.Body.String())
	}
	big := make([]byte, storage.MaxCoverBytes+1)
	copy(big, encodeTestPNG(t, image.NewNRGBA(image.Rect(0, 0, 64, 64))))
	rec = adminMultipartDo(t, r, "/api/v1/admin/uploads/anh-bia", "file", "big.png", big, "image/png")
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("ảnh > 5MB = %d, muốn 413: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "PAYLOAD_TOO_LARGE" {
		t.Errorf("mã lỗi quá dung lượng = %q", code)
	}

	// Guard: khách 401; Người dùng 403.
	validPNG := encodeTestPNG(t, image.NewNRGBA(image.Rect(0, 0, 100, 100)))
	guestRouter := newAdminEngineWithStorage(t, db, q, nil, st)
	if rec := adminMultipartDo(t, guestRouter, "/api/v1/admin/uploads/anh-bia", "file", "ok.png", validPNG, "image/png"); rec.Code != http.StatusUnauthorized {
		t.Errorf("khách upload = %d, muốn 401", rec.Code)
	}
	user := testutil.UserPrincipal()
	userRouter := newAdminEngineWithStorage(t, db, q, &user, st)
	if rec := adminMultipartDo(t, userRouter, "/api/v1/admin/uploads/anh-bia", "file", "ok.png", validPNG, "image/png"); rec.Code != http.StatusForbidden {
		t.Errorf("Người dùng upload = %d, muốn 403", rec.Code)
	}
}
