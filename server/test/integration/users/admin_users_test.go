//go:build integration

package users_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/app"
	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/content"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
	"sutraapp/server/test/testutil"
)

type usersEnv struct {
	db     *database.DB
	ctx    context.Context
	cancel context.CancelFunc
	q      *outbox.Queue
	svc    *auth.AuthService
	repo   *auth.Repository
	router *gin.Engine
}

func newUsersEnv(t *testing.T, actorID bson.ObjectID) *usersEnv {
	t.Helper()
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	q := outbox.NewQueue(db)
	if err := q.EnsureIndexes(ctx); err != nil {
		cancel()
		t.Fatalf("EnsureIndexes outbox: %v", err)
	}
	issuer, err := auth.NewTokenIssuer(auth.TokenIssuerConfig{
		Secret:   []byte("sutraapp-users-integration-secret-32bytes!"),
		Issuer:   "sutraapp",
		Audience: "sutraapp-web",
		TTL:      15 * time.Minute,
		Now:      time.Now,
	})
	if err != nil {
		cancel()
		t.Fatalf("NewTokenIssuer: %v", err)
	}
	authSvc := auth.NewAuthService(db, issuer, q)
	if err := authSvc.EnsureIndexes(ctx); err != nil {
		cancel()
		t.Fatalf("EnsureIndexes auth: %v", err)
	}
	actor := auth.Principal{
		NguoiDungID: actorID,
		PhienID:     bson.NewObjectID(),
		VaiTro:      auth.VaiTroAdmin,
	}
	router, err := app.NewRouter(app.Deps{
		DB:             db,
		Queue:          q,
		AllowedOrigins: []string{"https://app.test"},
		AuthService:    authSvc,
	}, app.WithPrincipalMiddleware(testutil.InjectPrincipal(actor)))
	if err != nil {
		cancel()
		t.Fatalf("NewRouter: %v", err)
	}
	env := &usersEnv{db: db, ctx: ctx, cancel: cancel, q: q, svc: authSvc, repo: auth.NewRepository(db), router: router}
	t.Cleanup(cancel)
	return env
}

func (e *usersEnv) seedUser(t *testing.T, email, ten, vaiTro string, biKhoa bool, createdAt time.Time) auth.NguoiDung {
	t.Helper()
	hash, err := auth.HashPassword("MatKhau2026")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	u := auth.NguoiDung{
		ID:             bson.NewObjectID(),
		Email:          email,
		MatKhauHash:    hash,
		VaiTro:         vaiTro,
		BiKhoa:         biKhoa,
		EmailDaXacMinh: true,
		TenHienThi:     ten,
		MuiGio:         auth.MuiGioMacDinh,
		CreatedAt:      createdAt,
		UpdatedAt:      createdAt,
	}
	if err := e.repo.InsertUser(e.ctx, u); err != nil {
		t.Fatalf("InsertUser %s: %v", email, err)
	}
	return u
}

func usersDo(t *testing.T, r http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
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

type usersListResponse struct {
	Items    []auth.NguoiDung `json:"items"`
	Total    int              `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
}

type errDetail struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errEnvelope struct {
	Error struct {
		Code    string      `json:"code"`
		Message string      `json:"message"`
		Details []errDetail `json:"details"`
	} `json:"error"`
}

func decodeUsersErr(t *testing.T, rec *httptest.ResponseRecorder) (int, errEnvelope) {
	t.Helper()
	var env errEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode error envelope: %v; body=%s", err, rec.Body.String())
	}
	return rec.Code, env
}

func TestAdminUsersListLockUnlockAndSessionRevocation(t *testing.T) {
	base := time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)
	// Dùng ID tạm để dựng env, sau đó principal trỏ Admin1 thực trong DB.
	env := newUsersEnv(t, bson.NewObjectID())
	admin1 := env.seedUser(t, "admin1@example.com", "Quản Trị Một", auth.VaiTroAdmin, false, base)
	_ = env.seedUser(t, "admin2@example.com", "Quản Trị Hai", auth.VaiTroAdmin, false, base.Add(time.Minute))
	user1 := env.seedUser(t, "user1@example.com", "Người Dùng Một", auth.VaiTroUser, false, base.Add(2*time.Minute))
	_ = env.seedUser(t, "user2@example.com", "Người Dùng Hai", auth.VaiTroUser, false, base.Add(3*time.Minute))

	// Dựng lại router với principal là Admin1 trong DB (hợp lệ cho guard admin).
	actor := auth.Principal{NguoiDungID: admin1.ID, PhienID: bson.NewObjectID(), VaiTro: auth.VaiTroAdmin}
	router, err := app.NewRouter(app.Deps{
		DB: env.db, Queue: env.q, AllowedOrigins: []string{"https://app.test"}, AuthService: env.svc,
	}, app.WithPrincipalMiddleware(testutil.InjectPrincipal(actor)))
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	r := router

	rec := usersDo(t, r, http.MethodGet, "/api/v1/admin/nguoi-dung", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET list = %d: %s", rec.Code, rec.Body.String())
	}
	var list usersListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if list.Total != 4 || len(list.Items) != 4 || list.Page != 1 || list.PageSize != 20 {
		t.Fatalf("list mặc định sai: %+v", list)
	}
	for _, item := range list.Items {
		if item.MatKhauHash != "" || item.GoogleID != "" {
			t.Fatalf("list không được lộ hash/googleId: %+v", item)
		}
	}

	// Lọc vai trò, tìm kiếm theo email/tên, lọc trạng thái khoá và phân trang.
	rec = usersDo(t, r, http.MethodGet, "/api/v1/admin/nguoi-dung?vaiTro=admin", nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if rec.Code != http.StatusOK || list.Total != 2 {
		t.Fatalf("lọc vaiTro=admin sai: code=%d list=%+v", rec.Code, list)
	}
	rec = usersDo(t, r, http.MethodGet, "/api/v1/admin/nguoi-dung?q=user1%40example", nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if rec.Code != http.StatusOK || list.Total != 1 || list.Items[0].Email != "user1@example.com" {
		t.Fatalf("tìm theo email sai: code=%d list=%+v", rec.Code, list)
	}
	rec = usersDo(t, r, http.MethodGet, "/api/v1/admin/nguoi-dung?q=Ng%C6%B0%E1%BB%9Di%20D%C3%B9ng%20Hai", nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if rec.Code != http.StatusOK || list.Total != 1 || list.Items[0].Email != "user2@example.com" {
		t.Fatalf("tìm theo tên sai: code=%d list=%+v", rec.Code, list)
	}
	rec = usersDo(t, r, http.MethodGet, "/api/v1/admin/nguoi-dung?page=2&pageSize=2", nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if rec.Code != http.StatusOK || list.Total != 4 || list.Page != 2 || list.PageSize != 2 || len(list.Items) != 2 {
		t.Fatalf("phân trang sai: code=%d list=%+v", rec.Code, list)
	}

	// Đăng nhập user1 để có phiên thật trước khi bị khoá.
	loginRes, err := env.svc.Login(env.ctx, "user1@example.com", "MatKhau2026")
	if err != nil {
		t.Fatalf("Login user1: %v", err)
	}
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+user1.ID.Hex()+"/khoa", map[string]any{"biKhoa": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("khoá user1 = %d: %s", rec.Code, rec.Body.String())
	}
	var locked auth.NguoiDung
	if err := json.Unmarshal(rec.Body.Bytes(), &locked); err != nil {
		t.Fatalf("decode user khoá: %v", err)
	}
	if !locked.BiKhoa || locked.ID != user1.ID {
		t.Fatalf("khoá trả về sai: %+v", locked)
	}
	// Phiên bị thu hồi ngay, refresh/login bị chặn.
	nActive, _ := env.db.Collection(auth.CollectionPhien).CountDocuments(env.ctx, bson.M{"nguoiDungId": user1.ID, "daThuHoi": false})
	nRevoked, _ := env.db.Collection(auth.CollectionPhien).CountDocuments(env.ctx, bson.M{"nguoiDungId": user1.ID, "daThuHoi": true})
	if nActive != 0 || nRevoked < 1 {
		t.Fatalf("phiên chưa bị thu hồi: active=%d revoked=%d", nActive, nRevoked)
	}
	if _, err := env.svc.Refresh(env.ctx, loginRes.RefreshToken); !errors.Is(err, auth.ErrAccountLocked) {
		t.Fatalf("Refresh khi bị khoá = %v, muốn ErrAccountLocked", err)
	}
	if _, err := env.svc.Login(env.ctx, "user1@example.com", "MatKhau2026"); !errors.Is(err, auth.ErrAccountLocked) {
		t.Fatalf("Login khi bị khoá = %v, muốn ErrAccountLocked", err)
	}
	if _, _, err := env.svc.Authenticate(env.ctx, loginRes.AccessToken); err == nil {
		t.Fatalf("Authenticate access token của user bị khoá phải bị từ chối")
	}

	// Lọc biKhoa=true / false.
	rec = usersDo(t, r, http.MethodGet, "/api/v1/admin/nguoi-dung?biKhoa=true", nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if rec.Code != http.StatusOK || list.Total != 1 || list.Items[0].ID != user1.ID {
		t.Fatalf("lọc biKhoa=true sai: code=%d list=%+v", rec.Code, list)
	}
	rec = usersDo(t, r, http.MethodGet, "/api/v1/admin/nguoi-dung?biKhoa=false", nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if rec.Code != http.StatusOK || list.Total != 3 {
		t.Fatalf("lọc biKhoa=false sai: code=%d total=%d", rec.Code, list.Total)
	}

	// Mở khoá: đăng nhập lại được, dữ liệu giữ nguyên; refresh token cũ vẫn bị thu hồi.
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+user1.ID.Hex()+"/khoa", map[string]any{"biKhoa": false})
	if rec.Code != http.StatusOK {
		t.Fatalf("mở khoá user1 = %d: %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &locked); err != nil || locked.BiKhoa {
		t.Fatalf("mở khoá trả về sai: err=%v user=%+v", err, locked)
	}
	if _, err := env.svc.Login(env.ctx, "user1@example.com", "MatKhau2026"); err != nil {
		t.Fatalf("Login sau mở khoá: %v", err)
	}
	if _, err := env.svc.Refresh(env.ctx, loginRes.RefreshToken); !errors.Is(err, auth.ErrRefreshInvalid) {
		t.Fatalf("refresh token cũ sau mở khoá = %v, muốn ErrRefreshInvalid", err)
	}

	// Thiếu biKhoa → 400 VALIDATION_ERROR kèm field; id không tồn tại → 404.
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+user1.ID.Hex()+"/khoa", map[string]any{})
	code, envErr := decodeUsersErr(t, rec)
	if code != http.StatusBadRequest || envErr.Error.Code != "VALIDATION_ERROR" || len(envErr.Error.Details) == 0 || envErr.Error.Details[0].Field != "biKhoa" {
		t.Fatalf("thiếu biKhoa sai: code=%d env=%+v", code, envErr)
	}
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+bson.NewObjectID().Hex()+"/khoa", map[string]any{"biKhoa": true})
	code, envErr = decodeUsersErr(t, rec)
	if code != http.StatusNotFound || envErr.Error.Code != "NOT_FOUND" {
		t.Fatalf("khoá user không tồn tại sai: code=%d env=%+v", code, envErr)
	}
}

func TestAdminUsersRoleChangeAndLastAdminProtection(t *testing.T) {
	base := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	tmp := bson.NewObjectID()
	env := newUsersEnv(t, tmp)
	admin1 := env.seedUser(t, "admin1@example.com", "Quản Trị Một", auth.VaiTroAdmin, false, base)
	admin2 := env.seedUser(t, "admin2@example.com", "Quản Trị Hai", auth.VaiTroAdmin, false, base.Add(time.Minute))
	user1 := env.seedUser(t, "user1@example.com", "Người Dùng Một", auth.VaiTroUser, false, base.Add(2*time.Minute))

	actor := auth.Principal{NguoiDungID: admin1.ID, PhienID: bson.NewObjectID(), VaiTro: auth.VaiTroAdmin}
	r, err := app.NewRouter(app.Deps{
		DB: env.db, Queue: env.q, AllowedOrigins: []string{"https://app.test"}, AuthService: env.svc,
	}, app.WithPrincipalMiddleware(testutil.InjectPrincipal(actor)))
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}

	// Thăng vai trò user → admin rồi hạ lại khi còn nhiều Admin.
	rec := usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+user1.ID.Hex()+"/vai-tro", map[string]any{"vaiTro": auth.VaiTroAdmin})
	if rec.Code != http.StatusOK {
		t.Fatalf("thăng vai trò = %d: %s", rec.Code, rec.Body.String())
	}
	var updated auth.NguoiDung
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if updated.VaiTro != auth.VaiTroAdmin || updated.ID != user1.ID {
		t.Fatalf("thăng vai trò sai: %+v", updated)
	}
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+user1.ID.Hex()+"/vai-tro", map[string]any{"vaiTro": auth.VaiTroUser})
	if rec.Code != http.StatusOK {
		t.Fatalf("hạ vai trò user1 = %d: %s", rec.Code, rec.Body.String())
	}
	// Hạ Admin2 → còn Admin1 là Admin hoạt động cuối cùng.
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+admin2.ID.Hex()+"/vai-tro", map[string]any{"vaiTro": auth.VaiTroUser})
	if rec.Code != http.StatusOK {
		t.Fatalf("hạ Admin2 = %d: %s", rec.Code, rec.Body.String())
	}

	// Tự hạ quyền Admin cuối cùng → 409 LAST_ADMIN_PROTECTED, DB không đổi.
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+admin1.ID.Hex()+"/vai-tro", map[string]any{"vaiTro": auth.VaiTroUser})
	code, envErr := decodeUsersErr(t, rec)
	if code != http.StatusConflict || envErr.Error.Code != "LAST_ADMIN_PROTECTED" {
		t.Fatalf("tự hạ Admin cuối sai: code=%d env=%+v", code, envErr)
	}
	// Tự khoá Admin cuối cùng → 409 LAST_ADMIN_PROTECTED.
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+admin1.ID.Hex()+"/khoa", map[string]any{"biKhoa": true})
	code, envErr = decodeUsersErr(t, rec)
	if code != http.StatusConflict || envErr.Error.Code != "LAST_ADMIN_PROTECTED" {
		t.Fatalf("tự khoá Admin cuối sai: code=%d env=%+v", code, envErr)
	}
	var stored auth.NguoiDung
	stored, err = env.repo.FindUserByID(env.ctx, admin1.ID)
	if err != nil {
		t.Fatalf("đọc Admin1: %v", err)
	}
	if stored.VaiTro != auth.VaiTroAdmin || stored.BiKhoa {
		t.Fatalf("Admin cuối bị thay đổi dù bị chặn: %+v", stored)
	}

	// Có Admin2 hoạt động trở lại → khoá Admin1 được phép.
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+admin2.ID.Hex()+"/vai-tro", map[string]any{"vaiTro": auth.VaiTroAdmin})
	if rec.Code != http.StatusOK {
		t.Fatalf("thăng lại Admin2 = %d: %s", rec.Code, rec.Body.String())
	}
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+admin1.ID.Hex()+"/khoa", map[string]any{"biKhoa": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("khoá Admin1 khi còn Admin2 = %d: %s", rec.Code, rec.Body.String())
	}
	stored, _ = env.repo.FindUserByID(env.ctx, admin1.ID)
	if !stored.BiKhoa {
		t.Fatalf("Admin1 phải bị khoá")
	}

	// Enum vai trò sai / thiếu → 400 VALIDATION_ERROR kèm field vaiTro.
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+user1.ID.Hex()+"/vai-tro", map[string]any{"vaiTro": "superuser"})
	code, envErr = decodeUsersErr(t, rec)
	if code != http.StatusBadRequest || envErr.Error.Code != "VALIDATION_ERROR" || len(envErr.Error.Details) == 0 || envErr.Error.Details[0].Field != "vaiTro" {
		t.Fatalf("vaiTro sai sai: code=%d env=%+v", code, envErr)
	}
	rec = usersDo(t, r, http.MethodPatch, "/api/v1/admin/nguoi-dung/"+user1.ID.Hex()+"/vai-tro", map[string]any{})
	code, envErr = decodeUsersErr(t, rec)
	if code != http.StatusBadRequest || envErr.Error.Code != "VALIDATION_ERROR" || len(envErr.Error.Details) == 0 || envErr.Error.Details[0].Field != "vaiTro" {
		t.Fatalf("thiếu vaiTro sai: code=%d env=%+v", code, envErr)
	}
}

func TestAdminUsersNoHardDeleteAndListValidation(t *testing.T) {
	base := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	env := newUsersEnv(t, bson.NewObjectID())
	admin1 := env.seedUser(t, "admin1@example.com", "Quản Trị Một", auth.VaiTroAdmin, false, base)
	user1 := env.seedUser(t, "user1@example.com", "Người Dùng Một", auth.VaiTroUser, false, base.Add(time.Minute))
	actor := auth.Principal{NguoiDungID: admin1.ID, PhienID: bson.NewObjectID(), VaiTro: auth.VaiTroAdmin}
	r, err := app.NewRouter(app.Deps{
		DB: env.db, Queue: env.q, AllowedOrigins: []string{"https://app.test"}, AuthService: env.svc,
	}, app.WithPrincipalMiddleware(testutil.InjectPrincipal(actor)))
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}

	// Không có endpoint xoá cứng Người dùng.
	rec := usersDo(t, r, http.MethodDelete, "/api/v1/admin/nguoi-dung/"+user1.ID.Hex(), nil)
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE người dùng = %d, muốn 404/405: %s", rec.Code, rec.Body.String())
	}
	if _, err := env.repo.FindUserByID(env.ctx, user1.ID); err != nil {
		t.Fatalf("Người dùng không được bị xoá: %v", err)
	}

	// Bộ lọc không hợp lệ → 400 VALIDATION_ERROR kèm field.
	rec = usersDo(t, r, http.MethodGet, "/api/v1/admin/nguoi-dung?vaiTro=root", nil)
	code, envErr := decodeUsersErr(t, rec)
	if code != http.StatusBadRequest || envErr.Error.Code != "VALIDATION_ERROR" || len(envErr.Error.Details) == 0 || envErr.Error.Details[0].Field != "vaiTro" {
		t.Fatalf("lọc vaiTro sai: code=%d env=%+v", code, envErr)
	}
	rec = usersDo(t, r, http.MethodGet, "/api/v1/admin/nguoi-dung?biKhoa=maybe", nil)
	code, envErr = decodeUsersErr(t, rec)
	if code != http.StatusBadRequest || envErr.Error.Code != "VALIDATION_ERROR" || len(envErr.Error.Details) == 0 || envErr.Error.Details[0].Field != "biKhoa" {
		t.Fatalf("lọc biKhoa sai: code=%d env=%+v", code, envErr)
	}
	rec = usersDo(t, r, http.MethodGet, "/api/v1/admin/nguoi-dung?page=0", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("page=0 = %d, muốn 400", rec.Code)
	}
}

type overviewCounts struct {
	Tong    int `json:"tong"`
	Nhap    int `json:"nhap"`
	XuatBan int `json:"xuatBan"`
	LuuTru  int `json:"luuTru"`
}

type usersOverviewResponse struct {
	Kinh      overviewCounts `json:"kinh"`
	Truyen    overviewCounts `json:"truyen"`
	ThanChu   overviewCounts `json:"thanChu"`
	NguoiDung struct {
		Tong         int `json:"tong"`
		DangHoatDong int `json:"dangHoatDong"`
		BiKhoa       int `json:"biKhoa"`
	} `json:"nguoiDung"`
}

func TestAdminOverviewCounts(t *testing.T) {
	base := time.Date(2026, 12, 20, 11, 0, 0, 0, time.UTC)
	env := newUsersEnv(t, bson.NewObjectID())
	admin1 := env.seedUser(t, "admin1@example.com", "Quản Trị Một", auth.VaiTroAdmin, false, base)
	_ = env.seedUser(t, "admin2@example.com", "Quản Trị Hai", auth.VaiTroAdmin, false, base.Add(time.Minute))
	_ = env.seedUser(t, "user1@example.com", "Người Dùng Một", auth.VaiTroUser, false, base.Add(2*time.Minute))
	_ = env.seedUser(t, "user2@example.com", "Người Dùng Hai", auth.VaiTroUser, true, base.Add(3*time.Minute))

	insertStatus := func(coll, trangThai string, daXoa bool, n int) {
		for i := 0; i < n; i++ {
			if _, err := env.db.Collection(coll).InsertOne(env.ctx, bson.M{
				"slug": "doc-" + bson.NewObjectID().Hex(), "ten": "Tài liệu", "trangThai": trangThai, "daXoa": daXoa,
			}); err != nil {
				t.Fatalf("insert %s: %v", coll, err)
			}
		}
	}
	insertStatus(content.CollectionKinh, content.TrangThaiNhap, false, 2)
	insertStatus(content.CollectionKinh, content.TrangThaiXuatBan, false, 1)
	insertStatus(content.CollectionKinh, content.TrangThaiLuuTru, false, 1)
	insertStatus(content.CollectionKinh, content.TrangThaiXuatBan, true, 1)
	insertStatus(content.CollectionTruyen, content.TrangThaiNhap, false, 1)
	insertStatus(content.CollectionTruyen, content.TrangThaiXuatBan, false, 1)
	insertStatus(content.CollectionTruyen, content.TrangThaiLuuTru, true, 1)
	insertStatus(content.CollectionThanChu, content.TrangThaiNhap, false, 1)
	insertStatus(content.CollectionThanChu, content.TrangThaiXuatBan, false, 1)
	insertStatus(content.CollectionThanChu, content.TrangThaiLuuTru, false, 1)

	actor := auth.Principal{NguoiDungID: admin1.ID, PhienID: bson.NewObjectID(), VaiTro: auth.VaiTroAdmin}
	r, err := app.NewRouter(app.Deps{
		DB: env.db, Queue: env.q, AllowedOrigins: []string{"https://app.test"}, AuthService: env.svc,
	}, app.WithPrincipalMiddleware(testutil.InjectPrincipal(actor)))
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	rec := usersDo(t, r, http.MethodGet, "/api/v1/admin/tong-quan", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET tong-quan = %d: %s", rec.Code, rec.Body.String())
	}
	var ov usersOverviewResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &ov); err != nil {
		t.Fatalf("decode overview: %v; body=%s", err, rec.Body.String())
	}
	wantKinh := overviewCounts{Tong: 4, Nhap: 2, XuatBan: 1, LuuTru: 1}
	wantTruyen := overviewCounts{Tong: 2, Nhap: 1, XuatBan: 1, LuuTru: 0}
	wantThanChu := overviewCounts{Tong: 3, Nhap: 1, XuatBan: 1, LuuTru: 1}
	if ov.Kinh != wantKinh || ov.Truyen != wantTruyen || ov.ThanChu != wantThanChu {
		t.Fatalf("số liệu nội dung sai: %+v", ov)
	}
	if ov.NguoiDung.Tong != 4 || ov.NguoiDung.DangHoatDong != 3 || ov.NguoiDung.BiKhoa != 1 {
		t.Fatalf("số liệu người dùng sai: %+v", ov.NguoiDung)
	}
}
