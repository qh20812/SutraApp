//go:build integration

package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/app"
	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
	"sutraapp/server/test/testutil"
)

func setupAdminDB(t *testing.T) (*database.DB, context.Context, context.CancelFunc, *outbox.Queue) {
	t.Helper()
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	q := outbox.NewQueue(db)
	if err := q.EnsureIndexes(ctx); err != nil {
		cancel()
		t.Fatalf("EnsureIndexes outbox: %v", err)
	}
	if err := content.NewBoService(db).EnsureIndexes(ctx); err != nil {
		cancel()
		t.Fatalf("EnsureIndexes bo: %v", err)
	}
	if err := content.NewNhomKinhService(db).EnsureIndexes(ctx); err != nil {
		cancel()
		t.Fatalf("EnsureIndexes nhom_kinh: %v", err)
	}
	if err := content.NewKinhService(db, q).EnsureIndexes(ctx); err != nil {
		cancel()
		t.Fatalf("EnsureIndexes kinh: %v", err)
	}
	return db, ctx, cancel, q
}

func newAdminEngine(t *testing.T, db *database.DB, q *outbox.Queue, p *auth.Principal) *gin.Engine {
	t.Helper()
	opts := []app.RouterOption{}
	if p != nil {
		opts = append(opts, app.WithPrincipalMiddleware(testutil.InjectPrincipal(*p)))
	}
	r, err := app.NewRouter(app.Deps{
		DB:             db,
		Queue:          q,
		AllowedOrigins: []string{"https://app.test"},
		Logger:         nil,
	}, opts...)
	if err != nil {
		t.Fatalf("NewRouter lỗi: %v", err)
	}
	return r
}

func adminDo(t *testing.T, r http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body lỗi: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	if method != http.MethodGet {
		req.Header.Set("Origin", "https://app.test")
		req.Header.Set("X-Requested-With", "sutraapp-web")
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func decodeErrEnvelope(t *testing.T, rec *httptest.ResponseRecorder) (status int, code, requestID string, details []any) {
	t.Helper()
	var env struct {
		Error struct {
			Code      string `json:"code"`
			Message   string `json:"message"`
			RequestID string `json:"requestId"`
			Details   []any  `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("body không phải error envelope: %v; %s", err, rec.Body.String())
	}
	return rec.Code, env.Error.Code, env.Error.RequestID, env.Error.Details
}

func TestAdminBoNhomKinhCRUDAndValidation(t *testing.T) {
	db, ctx, cancel, q := setupAdminDB(t)
	defer cancel()
	admin := testutil.AdminPrincipal()
	r := newAdminEngine(t, db, q, &admin)

	// Tạo Bộ.
	rec := adminDo(t, r, http.MethodPost, "/api/v1/admin/bo", map[string]any{
		"ten": "Kinh Đại Thừa", "hePhai": "DaiThua", "thuTu": 1,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /admin/bo = %d: %s", rec.Code, rec.Body.String())
	}
	var bo content.Bo
	if err := json.Unmarshal(rec.Body.Bytes(), &bo); err != nil {
		t.Fatalf("decode Bo lỗi: %v", err)
	}
	if bo.ID.IsZero() || bo.Slug != "kinh-dai-thua" || bo.MauTrinhBay != content.MauDaiThua {
		t.Fatalf("Bo trả về sai: %+v", bo)
	}

	// Trùng slug → 409 SLUG_TAKEN.
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/bo", map[string]any{
		"ten": "Trùng", "slug": "kinh-dai-thua", "hePhai": "DaiThua",
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("POST trùng slug = %d, muốn 409", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "SLUG_TAKEN" {
		t.Errorf("mã lỗi = %q, muốn SLUG_TAKEN", code)
	}

	// Thiếu tên → 400 VALIDATION_ERROR kèm details field ten.
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/bo", map[string]any{"hePhai": "DaiThua"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("POST thiếu ten = %d, muốn 400", rec.Code)
	}
	if _, code, _, details := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" || len(details) == 0 {
		t.Errorf("lỗi validation sai: code=%q details=%v", code, details)
	}

	// GET list / GET id / PUT / id lỗi.
	rec = adminDo(t, r, http.MethodGet, "/api/v1/admin/bo", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /admin/bo = %d", rec.Code)
	}
	var boList struct {
		Items []content.Bo `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &boList); err != nil || len(boList.Items) != 1 {
		t.Fatalf("list Bo sai: %+v err=%v", boList, err)
	}
	rec = adminDo(t, r, http.MethodGet, "/api/v1/admin/bo/"+bo.ID.Hex(), nil)
	if rec.Code != 200 {
		t.Fatalf("GET /admin/bo/{id} = %d", rec.Code)
	}
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/bo/"+bo.ID.Hex(), map[string]any{
		"ten": "Kinh Đại Thừa", "slug": "dai-thua", "hePhai": "DaiThua", "thuTu": 2,
	})
	if rec.Code != 200 {
		t.Fatalf("PUT /admin/bo/{id} = %d: %s", rec.Code, rec.Body.String())
	}
	var updatedBo content.Bo
	_ = json.Unmarshal(rec.Body.Bytes(), &updatedBo)
	if updatedBo.Slug != "dai-thua" || updatedBo.ThuTu != 2 {
		t.Errorf("update Bo sai: %+v", updatedBo)
	}
	if rec := adminDo(t, r, http.MethodGet, "/api/v1/admin/bo/not-an-id", nil); rec.Code != 400 {
		t.Errorf("GET id sai = %d, muốn 400", rec.Code)
	}
	if rec := adminDo(t, r, http.MethodGet, "/api/v1/admin/bo/"+bsonNewID(), nil); rec.Code != 404 {
		t.Errorf("GET id không tồn tại = %d, muốn 404", rec.Code)
	}

	// Bộ Nam tông + cây Nhóm kinh.
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/bo", map[string]any{"ten": "Trung Bộ Kinh", "hePhai": "NamTong", "thuTu": 2})
	if rec.Code != 201 {
		t.Fatalf("tạo Bộ Nam tông = %d: %s", rec.Code, rec.Body.String())
	}
	var boNamTong content.Bo
	_ = json.Unmarshal(rec.Body.Bytes(), &boNamTong)
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/bo", map[string]any{"ten": "Trường Bộ Kinh", "hePhai": "NamTong", "thuTu": 3})
	var boKhac content.Bo
	_ = json.Unmarshal(rec.Body.Bytes(), &boKhac)

	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/nhom-kinh", map[string]any{
		"boId": boNamTong.ID.Hex(), "ten": "Phần Căn Bản", "thuTu": 1,
	})
	if rec.Code != 201 {
		t.Fatalf("POST /admin/nhom-kinh = %d: %s", rec.Code, rec.Body.String())
	}
	var rootNhom content.NhomKinh
	_ = json.Unmarshal(rec.Body.Bytes(), &rootNhom)
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/nhom-kinh", map[string]any{
		"boId": boNamTong.ID.Hex(), "chaId": rootNhom.ID.Hex(), "ten": "Phẩm Pháp Môn Căn Bản", "thuTu": 1,
	})
	if rec.Code != 201 {
		t.Fatalf("POST nhóm con = %d: %s", rec.Code, rec.Body.String())
	}
	var childNhom content.NhomKinh
	_ = json.Unmarshal(rec.Body.Bytes(), &childNhom)

	// GET cây Nhóm kinh.
	rec = adminDo(t, r, http.MethodGet, "/api/v1/admin/nhom-kinh?boId="+boNamTong.ID.Hex(), nil)
	if rec.Code != 200 {
		t.Fatalf("GET /admin/nhom-kinh = %d: %s", rec.Code, rec.Body.String())
	}
	var treeResp struct {
		Items []content.NhomKinhNode `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &treeResp); err != nil || len(treeResp.Items) != 1 || len(treeResp.Items[0].Children) != 1 {
		t.Fatalf("cây Nhóm kinh sai: %+v err=%v", treeResp, err)
	}
	if rec := adminDo(t, r, http.MethodGet, "/api/v1/admin/nhom-kinh", nil); rec.Code != 400 {
		t.Errorf("thiếu boId = %d, muốn 400", rec.Code)
	}

	// Cross-Bộ → 400; cycle → 400; xoá còn con → 409 IN_USE; xoá lá → 200.
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/nhom-kinh", map[string]any{
		"boId": boKhac.ID.Hex(), "chaId": rootNhom.ID.Hex(), "ten": "Sai Bộ",
	})
	if rec.Code != 400 {
		t.Errorf("cross-Bộ = %d, muốn 400", rec.Code)
	}
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/nhom-kinh/"+rootNhom.ID.Hex(), map[string]any{
		"boId": boNamTong.ID.Hex(), "chaId": childNhom.ID.Hex(), "ten": rootNhom.Ten,
	})
	if rec.Code != 400 {
		t.Errorf("cycle = %d, muốn 400", rec.Code)
	}
	rec = adminDo(t, r, http.MethodDelete, "/api/v1/admin/nhom-kinh/"+rootNhom.ID.Hex(), nil)
	if rec.Code != 409 {
		t.Fatalf("xoá nhóm còn con = %d, muốn 409", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "IN_USE" {
		t.Errorf("mã lỗi = %q, muốn IN_USE", code)
	}
	rec = adminDo(t, r, http.MethodDelete, "/api/v1/admin/nhom-kinh/"+childNhom.ID.Hex(), nil)
	if rec.Code != 200 {
		t.Errorf("xoá nhóm lá = %d: %s", rec.Code, rec.Body.String())
	}
	_ = ctx
}

func TestAdminKinhCRUDConflictShapeLimitsAndGuard(t *testing.T) {
	db, ctx, cancel, q := setupAdminDB(t)
	defer cancel()
	admin := testutil.AdminPrincipal()
	r := newAdminEngine(t, db, q, &admin)

	rec := adminDo(t, r, http.MethodPost, "/api/v1/admin/bo", map[string]any{"ten": "Kinh Đại Thừa", "hePhai": "DaiThua"})
	var bo content.Bo
	_ = json.Unmarshal(rec.Body.Bytes(), &bo)

	kinhBody := map[string]any{
		"ten": "Kinh Pháp Hoa", "boId": bo.ID.Hex(), "trangThai": "Nhap", "thuTu": 1,
		"mucCons": []any{
			map[string]any{
				"loai": "Pham", "ten": "Phẩm Tựa", "thuTu": 1,
				"doan": []any{map[string]any{"noiDung": "Đoạn 1."}, map[string]any{"noiDung": "Đoạn 2."}},
			},
		},
	}
	rec = adminDo(t, r, http.MethodPost, "/api/v1/admin/kinh", kinhBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /admin/kinh = %d: %s", rec.Code, rec.Body.String())
	}
	var detail content.KinhDetail
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatalf("decode KinhDetail lỗi: %v; %s", err, rec.Body.String())
	}
	if detail.ID.IsZero() || detail.Slug != "kinh-phap-hoa" || detail.PhienBan != 1 || len(detail.MucCons) != 1 || len(detail.MucCons[0].Doan) != 2 {
		t.Fatalf("Kinh tạo mới sai: %+v", detail)
	}
	mucID := detail.MucCons[0].ID.Hex()
	doanID := detail.MucCons[0].Doan[0].ID

	// Trùng slug → 409.
	dupBody := map[string]any{
		"ten": "Khác", "slug": "kinh-phap-hoa", "boId": bo.ID.Hex(),
		"mucCons": []any{map[string]any{"loai": "Pham", "ten": "Phẩm 1", "thuTu": 1}},
	}
	if rec := adminDo(t, r, http.MethodPost, "/api/v1/admin/kinh", dupBody); rec.Code != 409 {
		t.Errorf("trùng slug = %d, muốn 409", rec.Code)
	}

	// GET list có lọc.
	rec = adminDo(t, r, http.MethodGet, "/api/v1/admin/kinh?q=phap&hePhai=DaiThua&bo=kinh-dai-thua&trangThai=Nhap", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /admin/kinh = %d: %s", rec.Code, rec.Body.String())
	}
	var list struct {
		Items    []content.KinhListItem `json:"items"`
		Total    int64                  `json:"total"`
		Page     int                    `json:"page"`
		PageSize int                    `json:"pageSize"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || list.Total != 1 || len(list.Items) != 1 || list.Items[0].BoTen != "Kinh Đại Thừa" || list.Items[0].SoMucCon != 1 {
		t.Fatalf("list Kinh sai: %+v err=%v", list, err)
	}
	if rec := adminDo(t, r, http.MethodGet, "/api/v1/admin/kinh?page=abc", nil); rec.Code != 400 {
		t.Errorf("page sai = %d, muốn 400", rec.Code)
	}

	// GET detail.
	rec = adminDo(t, r, http.MethodGet, "/api/v1/admin/kinh/"+detail.ID.Hex(), nil)
	if rec.Code != 200 {
		t.Fatalf("GET /admin/kinh/{id} = %d", rec.Code)
	}

	// PUT update giữ ID, phienBan increment.
	updateBody := map[string]any{
		"ten": "Kinh Pháp Hoa Sửa", "slug": detail.Slug, "boId": bo.ID.Hex(), "trangThai": "Nhap", "phienBan": detail.PhienBan,
		"mucCons": []any{
			map[string]any{
				"id": mucID, "loai": "Pham", "ten": "Phẩm Tựa", "slug": *detail.MucCons[0].Slug, "thuTu": 1,
				"doan": []any{map[string]any{"id": doanID, "noiDung": "Đoạn 1 đã sửa."}},
			},
		},
	}
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/kinh/"+detail.ID.Hex(), updateBody)
	if rec.Code != 200 {
		t.Fatalf("PUT /admin/kinh/{id} = %d: %s", rec.Code, rec.Body.String())
	}
	var updated content.KinhDetail
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if updated.PhienBan != 2 || updated.Ten != "Kinh Pháp Hoa Sửa" || updated.MucCons[0].Doan[0].ID != doanID {
		t.Fatalf("update Kinh sai: %+v", updated)
	}

	// Stale phienBan → 409 CONFLICT.
	staleBody := map[string]any{
		"ten": "Ghi đè", "slug": updated.Slug, "boId": bo.ID.Hex(), "phienBan": 1,
		"mucCons": []any{map[string]any{"id": mucID, "loai": "Pham", "ten": "Phẩm Tựa", "slug": *updated.MucCons[0].Slug, "thuTu": 1, "doan": []any{map[string]any{"id": doanID, "noiDung": "x"}}}},
	}
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/kinh/"+detail.ID.Hex(), staleBody)
	if rec.Code != 409 {
		t.Fatalf("stale phienBan = %d, muốn 409", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "CONFLICT" {
		t.Errorf("mã lỗi = %q, muốn CONFLICT", code)
	}

	// Shape sai (Tụng phẩm trong mẫu Đại thừa) → 400 VALIDATION_ERROR.
	badShape := map[string]any{
		"ten": updated.Ten, "slug": updated.Slug, "boId": bo.ID.Hex(), "phienBan": updated.PhienBan,
		"mucCons": []any{map[string]any{"loai": "TungPham", "ten": "Tụng phẩm", "thuTu": 1}},
	}
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/kinh/"+detail.ID.Hex(), badShape)
	if rec.Code != 400 {
		t.Fatalf("shape sai = %d, muốn 400", rec.Code)
	}
	if _, code, _, details := decodeErrEnvelope(t, rec); code != "VALIDATION_ERROR" || len(details) == 0 {
		t.Errorf("shape lỗi sai: code=%q details=%v", code, details)
	}

	// Vượt giới hạn ký tự Đoạn → 422 CONTENT_LIMIT_EXCEEDED.
	tooLong := map[string]any{
		"ten": updated.Ten, "slug": updated.Slug, "boId": bo.ID.Hex(), "phienBan": updated.PhienBan,
		"mucCons": []any{map[string]any{"id": mucID, "loai": "Pham", "ten": "Phẩm Tựa", "slug": *updated.MucCons[0].Slug, "thuTu": 1,
			"doan": []any{map[string]any{"noiDung": strings.Repeat("a", 20001)}}}},
	}
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/kinh/"+detail.ID.Hex(), tooLong)
	if rec.Code != 422 {
		t.Fatalf("quá giới hạn = %d, muốn 422: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "CONTENT_LIMIT_EXCEEDED" {
		t.Errorf("mã lỗi = %q, muốn CONTENT_LIMIT_EXCEEDED", code)
	}

	// Xuất bản qua PUT rồi filter/list, sau đó DELETE mềm.
	pubBody := map[string]any{
		"ten": updated.Ten, "slug": updated.Slug, "boId": bo.ID.Hex(), "trangThai": "XuatBan", "phienBan": updated.PhienBan,
		"mucCons": []any{map[string]any{"id": mucID, "loai": "Pham", "ten": "Phẩm Tựa", "slug": *updated.MucCons[0].Slug, "thuTu": 1,
			"doan": []any{map[string]any{"id": doanID, "noiDung": "Đoạn 1 đã sửa."}}}},
	}
	rec = adminDo(t, r, http.MethodPut, "/api/v1/admin/kinh/"+detail.ID.Hex(), pubBody)
	if rec.Code != 200 {
		t.Fatalf("Xuất bản qua PUT = %d: %s", rec.Code, rec.Body.String())
	}
	rec = adminDo(t, r, http.MethodGet, "/api/v1/admin/kinh?trangThai=XuatBan", nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if list.Total != 1 {
		t.Errorf("list Xuất bản total = %d, muốn 1", list.Total)
	}
	if rec := adminDo(t, r, http.MethodDelete, "/api/v1/admin/kinh/"+detail.ID.Hex(), nil); rec.Code != 200 {
		t.Errorf("DELETE Kinh = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := adminDo(t, r, http.MethodGet, "/api/v1/admin/kinh/"+detail.ID.Hex(), nil); rec.Code != 404 {
		t.Errorf("GET sau xoá = %d, muốn 404", rec.Code)
	}

	// Guard: khách → 401; Người dùng thường → 403 trong envelope.
	guestRouter := newAdminEngine(t, db, q, nil)
	rec = adminDo(t, guestRouter, http.MethodGet, "/api/v1/admin/bo", nil)
	if rec.Code != 401 {
		t.Fatalf("khách GET /admin/bo = %d, muốn 401", rec.Code)
	}
	if _, code, rid, _ := decodeErrEnvelope(t, rec); code != "UNAUTHENTICATED" || rid == "" {
		t.Errorf("guard guest envelope sai: code=%q rid=%q", code, rid)
	}
	user := testutil.UserPrincipal()
	userRouter := newAdminEngine(t, db, q, &user)
	rec = adminDo(t, userRouter, http.MethodGet, "/api/v1/admin/bo", nil)
	if rec.Code != 403 {
		t.Fatalf("Người dùng GET /admin/bo = %d, muốn 403", rec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "FORBIDDEN" {
		t.Errorf("guard user code = %q, muốn FORBIDDEN", code)
	}
	// Admin mutation thiếu header CSRF → 403.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/bo", strings.NewReader(`{"ten":"X","hePhai":"DaiThua"}`))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Errorf("thiếu Origin/X-Requested-With = %d, muốn 403", rec.Code)
	}
	_ = ctx
}

func bsonNewID() string {
	// ObjectId hex ngẫu nhiên hợp lệ cho test 404.
	return "65f000000000000000000001"
}
