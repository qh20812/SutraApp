//go:build integration

package httpapi_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/content"
	"sutraapp/server/internal/httpapi"
	"sutraapp/server/internal/importer"
	"sutraapp/server/test/testutil"
)

func adminImportMultipart(t *testing.T, r http.Handler, path string, fields map[string]string, fileName string, fileData []byte) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatalf("ghi field %s lỗi: %v", k, err)
		}
	}
	if fileData != nil {
		if fileName == "" {
			fileName = "import.json"
		}
		part, err := mw.CreateFormFile("file", fileName)
		if err != nil {
			t.Fatalf("tạo multipart file lỗi: %v", err)
		}
		if _, err := part.Write(fileData); err != nil {
			t.Fatalf("ghi multipart file lỗi: %v", err)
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

func decodeImportPreview(t *testing.T, rec *httptest.ResponseRecorder) importer.Preview {
	t.Helper()
	var wrap struct {
		Preview importer.Preview `json:"preview"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &wrap); err != nil {
		t.Fatalf("decode preview lỗi: %v; body=%s", err, rec.Body.String())
	}
	return wrap.Preview
}

func TestAdminImportPreviewCommitAndErrors(t *testing.T) {
	db, ctx, cancel, q := setupPhase4DB(t)
	defer cancel()
	if _, err := content.NewBoService(db).Create(ctx, content.BoInput{
		Ten: "Kinh Đại Thừa", Slug: "kinh-dai-thua", HePhai: content.HePhaiDaiThua,
	}); err != nil {
		t.Fatalf("tạo Bộ: %v", err)
	}
	admin := testutil.AdminPrincipal()
	r := newAdminEngine(t, db, q, &admin)

	kinhBody := []byte(`{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"slug":"kinh-http","ten":"Kinh HTTP","bo":"kinh-dai-thua","mucCons":[{"loai":"pham","ten":"Phẩm Một","doan":[{"noiDung":"Đoạn một."}]}]}]}`)

	// Preview hợp lệ → 200 { preview } và không ghi DB.
	rec := adminImportMultipart(t, r, "/api/v1/admin/import/preview", map[string]string{"loaiNoiDung": "kinh"}, "kinh.json", kinhBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("preview = %d: %s", rec.Code, rec.Body.String())
	}
	p := decodeImportPreview(t, rec)
	if !p.CoTheGhi || p.DinhDang != importer.DinhDangJSON || p.LoaiNoiDung != importer.LoaiKinh || len(p.Items) != 1 || p.Items[0].HanhDong != importer.HanhDongTaoMoi {
		t.Fatalf("preview trả về sai: %+v", p)
	}
	if n, _ := db.Collection(content.CollectionKinh).CountDocuments(ctx, map[string]any{"slug": "kinh-http"}); n != 0 {
		t.Fatalf("preview không được ghi DB")
	}

	// Thiếu file → 400 VALIDATION_ERROR.
	rec = adminImportMultipart(t, r, "/api/v1/admin/import/preview", nil, "", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("thiếu file = %d, muốn 400: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" {
		t.Fatalf("mã thiếu file = %q", code)
	}

	// Không phải multipart → 415 UNSUPPORTED_MEDIA_TYPE.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/import/preview", strings.NewReader(`{}`))
	req.Header.Set("Origin", "https://app.test")
	req.Header.Set("X-Requested-With", "sutraapp-web")
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("sai content-type = %d, muốn 415: %s", rec.Code, rec.Body.String())
	}

	// Tệp > 5 MB → 413 PAYLOAD_TOO_LARGE.
	big := bytes.Repeat([]byte("a"), importer.MaxFileBytes+10)
	rec = adminImportMultipart(t, r, "/api/v1/admin/import/preview", nil, "big.json", big)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("tệp > 5MB = %d, muốn 413: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "PAYLOAD_TOO_LARGE" {
		t.Fatalf("mã quá dung lượng = %q", code)
	}

	// Commit hợp lệ với expectedVersions dạng mảng JSON.
	expected := `[{"slug":"kinh-http","phienBan":null}]`
	rec = adminImportMultipart(t, r, "/api/v1/admin/import/commit", map[string]string{
		"loaiNoiDung": "kinh", "expectedVersions": expected,
	}, "kinh.json", kinhBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("commit = %d: %s", rec.Code, rec.Body.String())
	}
	var result importer.CommitResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode commit lỗi: %v; body=%s", err, rec.Body.String())
	}
	if result.Created != 1 || result.Updated != 0 || result.Skipped != 0 || len(result.Items) != 1 || result.Items[0].Slug != "kinh-http" {
		t.Fatalf("kết quả commit sai: %+v", result)
	}

	// Preview lại để lấy id/phienBan xung đột; commit dùng resolutions/expectedVersions dạng object JSON.
	rec = adminImportMultipart(t, r, "/api/v1/admin/import/preview", nil, "kinh.json", kinhBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("preview 2 = %d: %s", rec.Code, rec.Body.String())
	}
	p2 := decodeImportPreview(t, rec)
	if len(p2.XungDot) != 1 || p2.CoTheGhi || p2.Items[0].ID == nil || p2.Items[0].PhienBan == nil {
		t.Fatalf("preview xung đột sai: %+v", p2)
	}
	resObj := `{"resolutions":[{"slug":"kinh-http","hanhDong":"cap_nhat"}]}`
	expObjBytes, _ := json.Marshal(map[string]any{
		"expectedVersions": []map[string]any{
			{"id": *p2.Items[0].ID, "slug": "kinh-http", "phienBan": *p2.Items[0].PhienBan},
		},
	})
	rec = adminImportMultipart(t, r, "/api/v1/admin/import/commit", map[string]string{
		"resolutions": resObj, "expectedVersions": string(expObjBytes),
	}, "kinh.json", kinhBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("commit cap_nhat = %d: %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode commit 2 lỗi: %v", err)
	}
	if result.Updated != 1 || result.Created != 0 || result.Items[0].PhienBan != 2 {
		t.Fatalf("kết quả cap_nhat sai: %+v", result)
	}

	// Xung đột chưa xử lý → 409 IMPORT_CONFLICT_UNRESOLVED.
	rec = adminImportMultipart(t, r, "/api/v1/admin/import/commit", map[string]string{
		"expectedVersions": string(expObjBytes),
	}, "kinh.json", kinhBody)
	if rec.Code != http.StatusConflict {
		t.Fatalf("commit conflict = %d, muốn 409: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "IMPORT_CONFLICT_UNRESOLVED" {
		t.Fatalf("mã conflict = %q", code)
	}

	// expectedVersions cũ (phienBan 1 sau khi đã lên 2) → 409 IMPORT_STALE_PREVIEW.
	oldExpected := `[{"id":"` + *p2.Items[0].ID + `","slug":"kinh-http","phienBan":1}]`
	rec = adminImportMultipart(t, r, "/api/v1/admin/import/commit", map[string]string{
		"resolutions": resObj, "expectedVersions": oldExpected,
	}, "kinh.json", kinhBody)
	if rec.Code != http.StatusConflict {
		t.Fatalf("commit stale = %d, muốn 409: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "IMPORT_STALE_PREVIEW" {
		t.Fatalf("mã stale = %q", code)
	}

	// Lỗi chặn (UNKNOWN_BO) → 422 IMPORT_VALIDATION_FAILED kèm details.
	badBody := []byte(`{"schemaVersion":1,"loaiNoiDung":"kinh","items":[{"slug":"kinh-loi","ten":"Kinh Lỗi","bo":"khong-co","mucCons":[{"loai":"pham","ten":"P","doan":[{"noiDung":"x"}]}]}]}`)
	rec = adminImportMultipart(t, r, "/api/v1/admin/import/commit", map[string]string{
		"expectedVersions": `[{"slug":"kinh-loi","phienBan":null}]`,
	}, "loi.json", badBody)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("commit validation = %d, muốn 422: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, details := decodeErrEnvelope(t, rec); code != "IMPORT_VALIDATION_FAILED" || len(details) == 0 {
		t.Fatalf("lỗi 422 sai: code=%q details=%v", code, details)
	}

	// JSON string resolutions/expectedVersions hỏng → 400 VALIDATION_ERROR theo field.
	rec = adminImportMultipart(t, r, "/api/v1/admin/import/commit", map[string]string{
		"resolutions": "{bad", "expectedVersions": expected,
	}, "kinh.json", kinhBody)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("resolutions hỏng = %d, muốn 400: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, details := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" || len(details) == 0 || detailField(details, 0) != "resolutions" {
		t.Fatalf("lỗi resolutions sai: code=%q details=%v", code, details)
	}
	rec = adminImportMultipart(t, r, "/api/v1/admin/import/commit", map[string]string{
		"expectedVersions": "nope",
	}, "kinh.json", kinhBody)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expectedVersions hỏng = %d, muốn 400: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, details := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" || len(details) == 0 || detailField(details, 0) != "expectedVersions" {
		t.Fatalf("lỗi expectedVersions sai: code=%q details=%v", code, details)
	}

	// loaiNoiDung khác tệp → preview vẫn 200 với lỗi VALIDATION_ERROR trong preview.
	rec = adminImportMultipart(t, r, "/api/v1/admin/import/preview", map[string]string{"loaiNoiDung": "truyen"}, "kinh.json", kinhBody)
	if rec.Code != http.StatusOK {
		t.Fatalf("preview lệch loại = %d: %s", rec.Code, rec.Body.String())
	}
	pMismatch := decodeImportPreview(t, rec)
	if pMismatch.CoTheGhi || len(pMismatch.Loi) == 0 {
		t.Fatalf("preview lệch loại phải có lỗi: %+v", pMismatch)
	}
}

func TestAdminImportCommitPartialFailureHandler(t *testing.T) {
	db, _, cancel, q := setupPhase4DB(t)
	defer cancel()
	// Đảm bảo index Truyện tồn tại (setupPhase4DB đã tạo).
	svc := importer.NewService(db, q, importer.WithBeforeWriteHook(func(recordIndex int) error {
		if recordIndex == 1 {
			return errors.New("lỗi DB giả lập")
		}
		return nil
	}))
	engine := gin.New()
	group := engine.Group("/api/v1/admin")
	httpapi.NewAdminImportHandlerWithService(svc).RegisterRoutes(group)

	body := []byte(`{"schemaVersion":1,"loaiNoiDung":"truyen","items":[{"slug":"truyen-a","ten":"Truyện A","doan":[{"noiDung":"x"}]},{"slug":"truyen-b","ten":"Truyện B","doan":[{"noiDung":"y"}]}]}`)
	expected := `[{"slug":"truyen-a","phienBan":null},{"slug":"truyen-b","phienBan":null}]`
	rec := adminImportMultipart(t, engine, "/api/v1/admin/import/commit", map[string]string{
		"expectedVersions": expected,
	}, "truyen.json", body)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("commit partial = %d, muốn 500: %s", rec.Code, rec.Body.String())
	}
	status, code, _, details := decodeErrEnvelope(t, rec)
	if status != 500 || code != "IMPORT_PARTIAL_FAILURE" || len(details) != 1 {
		t.Fatalf("lỗi partial sai: status=%d code=%q details=%v", status, code, details)
	}
	m, ok := details[0].(map[string]any)
	if !ok {
		t.Fatalf("details[0] không phải object: %#v", details[0])
	}
	daGhi, _ := m["daGhi"].([]any)
	chuaGhi, _ := m["chuaGhi"].([]any)
	if len(daGhi) != 1 || len(chuaGhi) != 1 {
		t.Fatalf("daGhi/chuaGhi sai: %v", details[0])
	}
}
