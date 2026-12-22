//go:build integration

package httpapi_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/app"
	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
	"sutraapp/server/test/testutil"
)

type authHTTPEnv struct {
	db     *database.DB
	queue  *outbox.Queue
	svc    *auth.AuthService
	issuer *auth.TokenIssuer
	router *gin.Engine
	now    time.Time
	secure bool
}

func newAuthHTTPEnv(t *testing.T, configure func(*app.Deps)) *authHTTPEnv {
	t.Helper()
	db := testutil.NewTestDB(t)
	setupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	q := outbox.NewQueue(db)
	if err := q.EnsureIndexes(setupCtx); err != nil {
		t.Fatalf("EnsureIndexes outbox lỗi: %v", err)
	}
	env := &authHTTPEnv{
		db:     db,
		queue:  q,
		now:    time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC),
		secure: true,
	}
	issuer, err := auth.NewTokenIssuer(auth.TokenIssuerConfig{
		Secret:   []byte("sutraapp-http-auth-test-secret-32bytes!"),
		Issuer:   "sutraapp",
		Audience: "sutraapp-web",
		TTL:      15 * time.Minute,
		Now:      func() time.Time { return env.now },
	})
	if err != nil {
		t.Fatalf("NewTokenIssuer lỗi: %v", err)
	}
	env.issuer = issuer
	env.svc = auth.NewAuthService(db, issuer, q,
		auth.WithAuthClock(func() time.Time { return env.now }),
		auth.WithRefreshTTL(30*24*time.Hour),
		auth.WithRefreshGrace(15*time.Second),
	)
	if err := env.svc.EnsureIndexes(setupCtx); err != nil {
		t.Fatalf("EnsureIndexes auth lỗi: %v", err)
	}
	rateOn := true
	deps := app.Deps{
		DB:               db,
		Queue:            q,
		AllowedOrigins:   []string{"https://app.test"},
		AuthService:      env.svc,
		CookieSecure:     &env.secure,
		RateLimitEnabled: &rateOn,
	}
	if configure != nil {
		configure(&deps)
	}
	r, err := app.NewRouter(deps)
	if err != nil {
		t.Fatalf("NewRouter lỗi: %v", err)
	}
	env.router = r
	return env
}

func authDo(t *testing.T, r http.Handler, method, path string, body any, cookie string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body lỗi: %v", err)
		}
		reader = strings.NewReader(string(raw))
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, reader)
	if method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Origin", "https://app.test")
		req.Header.Set("X-Requested-With", "sutraapp-web")
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func responseCookies(rec *httptest.ResponseRecorder) map[string]*http.Cookie {
	out := map[string]*http.Cookie{}
	for _, c := range rec.Result().Cookies() {
		out[c.Name] = c
	}
	return out
}

func cookieHeader(cookies map[string]*http.Cookie, names ...string) string {
	parts := make([]string, 0, len(names))
	for _, name := range names {
		if c, ok := cookies[name]; ok && c.Value != "" {
			parts = append(parts, c.Name+"="+c.Value)
		}
	}
	return strings.Join(parts, "; ")
}

func decodeAuthResponse(t *testing.T, rec *httptest.ResponseRecorder) struct {
	User    auth.UserView `json:"user"`
	Message string        `json:"message"`
} {
	t.Helper()
	var out struct {
		User    auth.UserView `json:"user"`
		Message string        `json:"message"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode AuthResponse lỗi: %v; body=%s", err, rec.Body.String())
	}
	return out
}

func errorField(t *testing.T, rec *httptest.ResponseRecorder) (status int, code string, field string) {
	t.Helper()
	status, code, _, details := decodeErrEnvelope(t, rec)
	if len(details) > 0 {
		if m, ok := details[0].(map[string]any); ok {
			field, _ = m["field"].(string)
		}
	}
	return status, code, field
}

func assertCookieAttrs(t *testing.T, c *http.Cookie, name string, maxAge int) {
	t.Helper()
	if c == nil {
		t.Fatalf("thiếu cookie %s", name)
	}
	if c.Name != name || c.Path != "/" || c.Domain != "" || !c.Secure || !c.HttpOnly ||
		c.SameSite != http.SameSiteLaxMode || c.MaxAge != maxAge || c.Value == "" {
		t.Errorf("cookie %s sai thuộc tính: name=%q path=%q domain=%q secure=%v httpOnly=%v sameSite=%v maxAge=%d",
			name, c.Name, c.Path, c.Domain, c.Secure, c.HttpOnly, c.SameSite, c.MaxAge)
	}
}

func hasSetCookieClearing(rec *httptest.ResponseRecorder, name string) bool {
	for _, raw := range rec.Header().Values("Set-Cookie") {
		if strings.HasPrefix(raw, name+"=;") && strings.Contains(raw, "Max-Age=0") &&
			strings.Contains(raw, "Path=/") && strings.Contains(raw, "HttpOnly") &&
			strings.Contains(raw, "Secure") && strings.Contains(raw, "SameSite=Lax") &&
			!strings.Contains(raw, "Domain=") {
			return true
		}
	}
	return false
}

func insertHTTPAuthToken(t *testing.T, env *authHTTPEnv, userID bson.ObjectID, loai string, expires time.Time) string {
	t.Helper()
	raw, hash, err := auth.GenerateTokenHash()
	if err != nil {
		t.Fatalf("GenerateTokenHash lỗi: %v", err)
	}
	if _, err := env.db.Collection(auth.CollectionTokenXacThuc).InsertOne(context.Background(), auth.TokenXacThuc{
		ID: bson.NewObjectID(), NguoiDungID: userID, Loai: loai, TokenHash: hash, HetHan: expires, CreatedAt: env.now,
	}); err != nil {
		t.Fatalf("chèn token HTTP test lỗi: %v", err)
	}
	return raw
}

func TestAuthHTTPRegisterLoginRefreshLogoutCookiesAndCSRF(t *testing.T) {
	env := newAuthHTTPEnv(t, nil)

	rec := authDo(t, env.router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "  HTTP.User@Example.com ", "password": "MatKhau2026", "tenHienThi": "HTTP User",
	}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("register = %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control register = %q, muốn no-store", rec.Header().Get("Cache-Control"))
	}
	regBody := decodeAuthResponse(t, rec)
	if regBody.User.ID == "" || regBody.User.Email != "http.user@example.com" || regBody.User.VaiTro != auth.VaiTroUser ||
		regBody.User.MuiGio != auth.MuiGioMacDinh || regBody.User.EmailDaXacMinh || !regBody.User.CoMatKhau || regBody.User.CoGoogle {
		t.Fatalf("user register sai: %+v", regBody.User)
	}
	if regBody.Message == "" {
		t.Error("register nên có message nhắc xác minh email")
	}
	regCookies := responseCookies(rec)
	assertCookieAttrs(t, regCookies[auth.CookieAccess], auth.CookieAccess, 900)
	assertCookieAttrs(t, regCookies[auth.CookieRefresh], auth.CookieRefresh, 30*24*3600)
	accessCookie := cookieHeader(regCookies, auth.CookieAccess)
	refreshCookie := cookieHeader(regCookies, auth.CookieRefresh)
	userID, _ := bson.ObjectIDFromHex(regBody.User.ID)

	// Trùng email → 409 CONFLICT; validation → 400 VALIDATION_ERROR.
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "http.user@example.com", "password": "MatKhau2026",
	}, "")
	if status, code, _ := errorField(t, rec); status != http.StatusConflict || code != "CONFLICT" {
		t.Errorf("register trùng email = (%d,%q), muốn (409,CONFLICT)", status, code)
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "khong-phai-email", "password": "MatKhau2026",
	}, "")
	if status, code, field := errorField(t, rec); status != 400 || code != "VALIDATION_ERROR" || field != "email" {
		t.Errorf("register email sai = (%d,%q,%q)", status, code, field)
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "khac@example.com", "password": "12345678",
	}, "")
	if status, code, field := errorField(t, rec); status != 400 || code != "VALIDATION_ERROR" || field != "password" {
		t.Errorf("register password yếu = (%d,%q,%q)", status, code, field)
	}

	// CSRF/Origin: thiếu Origin/header JSON → 403 FORBIDDEN.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"http.user@example.com","password":"MatKhau2026"}`))
	req.Header.Set("Content-Type", "application/json")
	csrfRec := httptest.NewRecorder()
	env.router.ServeHTTP(csrfRec, req)
	if csrfRec.Code != http.StatusForbidden {
		t.Fatalf("login thiếu Origin/CSRF = %d, muốn 403", csrfRec.Code)
	}
	if _, code, _, _ := decodeErrEnvelope(t, csrfRec); code != "FORBIDDEN" {
		t.Errorf("mã lỗi CSRF = %q, muốn FORBIDDEN", code)
	}

	// /auth/me thật cần access cookie hợp lệ.
	rec = authDo(t, env.router, http.MethodGet, "/api/v1/auth/me", nil, accessCookie)
	if rec.Code != 200 {
		t.Fatalf("GET /auth/me = %d: %s", rec.Code, rec.Body.String())
	}
	var me auth.UserView
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil || me.ID != regBody.User.ID || me.Email != "http.user@example.com" {
		t.Fatalf("GET /auth/me body sai: %+v err=%v", me, err)
	}
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/auth/me", nil, ""); rec.Code != 401 {
		t.Errorf("GET /auth/me thiếu cookie = %d, muốn 401", rec.Code)
	} else if _, code, _, _ := decodeErrEnvelope(t, rec); code != "UNAUTHENTICATED" {
		t.Errorf("mã lỗi /auth/me thiếu cookie = %q", code)
	}
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/auth/me", nil, auth.CookieAccess+"=rác"); rec.Code != 401 {
		t.Errorf("GET /auth/me cookie rác = %d, muốn 401", rec.Code)
	}

	// Login đúng/sai.
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": "http.user@example.com", "password": "SaiMatKhau1",
	}, "")
	if status, code, _ := errorField(t, rec); status != 401 || code != "INVALID_CREDENTIALS" {
		t.Errorf("login sai = (%d,%q), muốn (401,INVALID_CREDENTIALS)", status, code)
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/login", map[string]any{
		"email": "http.user@example.com", "password": "MatKhau2026",
	}, "")
	if rec.Code != 200 {
		t.Fatalf("login = %d: %s", rec.Code, rec.Body.String())
	}
	loginCookies := responseCookies(rec)
	assertCookieAttrs(t, loginCookies[auth.CookieAccess], auth.CookieAccess, 900)
	assertCookieAttrs(t, loginCookies[auth.CookieRefresh], auth.CookieRefresh, 30*24*3600)

	// Refresh xoay vòng; access cũ bị thu hồi; trả cookie mới.
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/refresh", map[string]any{}, refreshCookie)
	if rec.Code != 200 {
		t.Fatalf("refresh = %d: %s", rec.Code, rec.Body.String())
	}
	refreshCookies := responseCookies(rec)
	assertCookieAttrs(t, refreshCookies[auth.CookieAccess], auth.CookieAccess, 900)
	assertCookieAttrs(t, refreshCookies[auth.CookieRefresh], auth.CookieRefresh, 30*24*3600)
	if refreshCookies[auth.CookieRefresh].Value == regCookies[auth.CookieRefresh].Value {
		t.Error("refresh phải xoay vòng refresh token mới")
	}
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/auth/me", nil, accessCookie); rec.Code != 401 {
		t.Errorf("access cũ sau refresh = %d, muốn 401 (thu hồi ngay)", rec.Code)
	}
	newAccess := cookieHeader(refreshCookies, auth.CookieAccess)
	newRefresh := cookieHeader(refreshCookies, auth.CookieRefresh)
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/auth/me", nil, newAccess); rec.Code != 200 {
		t.Errorf("access mới sau refresh = %d, muốn 200", rec.Code)
	}

	// Refresh thiếu cookie / sai token → 401 và xoá cookie.
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/refresh", map[string]any{}, "")
	if status, code, _, _ := decodeErrEnvelope(t, rec); status != 401 || code != "UNAUTHENTICATED" {
		t.Errorf("refresh thiếu cookie = (%d,%q), muốn (401,UNAUTHENTICATED)", status, code)
	}
	if !hasSetCookieClearing(rec, auth.CookieAccess) || !hasSetCookieClearing(rec, auth.CookieRefresh) {
		t.Errorf("refresh lỗi phải xoá cả hai cookie: %v", rec.Header().Values("Set-Cookie"))
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/refresh", map[string]any{}, auth.CookieRefresh+"=khong-hop-le")
	if rec.Code != 401 {
		t.Errorf("refresh token rác = %d, muốn 401", rec.Code)
	}

	// Logout thu hồi phiên hiện tại và xoá cookie.
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/logout", map[string]any{}, newAccess)
	if rec.Code != 200 {
		t.Fatalf("logout = %d: %s", rec.Code, rec.Body.String())
	}
	if !hasSetCookieClearing(rec, auth.CookieAccess) || !hasSetCookieClearing(rec, auth.CookieRefresh) {
		t.Errorf("logout phải xoá cả hai cookie: %v", rec.Header().Values("Set-Cookie"))
	}
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/auth/me", nil, newAccess); rec.Code != 401 {
		t.Errorf("access sau logout = %d, muốn 401", rec.Code)
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/refresh", map[string]any{}, newRefresh)
	if rec.Code != 401 {
		t.Errorf("refresh sau logout = %d, muốn 401", rec.Code)
	}
	if rec := authDo(t, env.router, http.MethodPost, "/api/v1/auth/logout", map[string]any{}, ""); rec.Code != 401 {
		t.Errorf("logout thiếu phiên = %d, muốn 401", rec.Code)
	}

	// Đăng ký user khác để chắc chắn cookie/phiên cô lập theo người dùng.
	userCount, _ := env.db.Collection(auth.CollectionNguoiDung).CountDocuments(context.Background(), bson.M{"_id": userID})
	if userCount != 1 {
		t.Errorf("user register phải tồn tại trong DB: %d", userCount)
	}
}

func TestAuthHTTPVerifyEmailForgotResetProfileAndChangePassword(t *testing.T) {
	env := newAuthHTTPEnv(t, nil)
	rec := authDo(t, env.router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "flows@example.com", "password": "MatKhau2026", "tenHienThi": "Flows",
	}, "")
	if rec.Code != 201 {
		t.Fatalf("register = %d: %s", rec.Code, rec.Body.String())
	}
	body := decodeAuthResponse(t, rec)
	userID, _ := bson.ObjectIDFromHex(body.User.ID)
	cookies := responseCookies(rec)
	access := cookieHeader(cookies, auth.CookieAccess)
	refresh := cookieHeader(cookies, auth.CookieRefresh)

	// Xác minh email POST tiêu thụ token một lần; GET không làm gì (không có route GET).
	verifyToken := insertHTTPAuthToken(t, env, userID, auth.LoaiTokenXacMinhEmail, env.now.Add(24*time.Hour))
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/verify-email", map[string]any{"token": verifyToken}, "")
	if rec.Code != 200 {
		t.Fatalf("verify-email = %d: %s", rec.Code, rec.Body.String())
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/verify-email", map[string]any{"token": verifyToken}, "")
	if status, code, _, _ := decodeErrEnvelope(t, rec); status != 400 || code != "INVALID_TOKEN" {
		t.Errorf("verify-email dùng lại = (%d,%q), muốn (400,INVALID_TOKEN)", status, code)
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/verify-email", map[string]any{"token": "rác"}, "")
	if status, code, _, _ := decodeErrEnvelope(t, rec); status != 400 || code != "INVALID_TOKEN" {
		t.Errorf("verify-email token rác = (%d,%q), muốn (400,INVALID_TOKEN)", status, code)
	}
	// Resend cần đăng nhập; email đã xác minh vẫn 202 (idempotent, không tiết lộ).
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/verify-email/resend", map[string]any{}, "")
	if rec.Code != 401 {
		t.Errorf("resend không đăng nhập = %d, muốn 401", rec.Code)
	}
	if rec := authDo(t, env.router, http.MethodPost, "/api/v1/auth/verify-email/resend", map[string]any{}, access); rec.Code != 202 {
		t.Errorf("resend có đăng nhập = %d, muốn 202: %s", rec.Code, rec.Body.String())
	}

	// Forgot password: luôn 202 cùng message cho email tồn tại/không tồn tại.
	recUnknown := authDo(t, env.router, http.MethodPost, "/api/v1/auth/forgot-password", map[string]any{"email": "khong-ton-tai@example.com"}, "")
	recKnown := authDo(t, env.router, http.MethodPost, "/api/v1/auth/forgot-password", map[string]any{"email": "flows@example.com"}, "")
	if recUnknown.Code != 202 || recKnown.Code != 202 || recUnknown.Body.String() != recKnown.Body.String() {
		t.Fatalf("forgot-password phải cùng 202/message: unknown=%d %s known=%d %s",
			recUnknown.Code, recUnknown.Body.String(), recKnown.Code, recKnown.Body.String())
	}
	var forgotMsg struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(recKnown.Body.Bytes(), &forgotMsg)
	if !strings.Contains(forgotMsg.Message, "Nếu email này có tài khoản") {
		t.Errorf("message forgot sai: %q", forgotMsg.Message)
	}

	// Reset password: validation lỗi, thành công không tự đăng nhập, thu hồi phiên cũ.
	resetToken := insertHTTPAuthToken(t, env, userID, auth.LoaiTokenDatLaiMatKhau, env.now.Add(time.Hour))
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/reset-password", map[string]any{
		"token": resetToken, "newPassword": "abc",
	}, "")
	if status, code, field := errorField(t, rec); status != 400 || code != "VALIDATION_ERROR" || field != "newPassword" {
		t.Errorf("reset mật khẩu yếu = (%d,%q,%q)", status, code, field)
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/reset-password", map[string]any{
		"token": resetToken, "newPassword": "MatKhauMoi2026",
	}, "")
	if rec.Code != 200 {
		t.Fatalf("reset-password = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/auth/me", nil, access); rec.Code != 401 {
		t.Errorf("access cũ sau reset = %d, muốn 401", rec.Code)
	}
	if rec := authDo(t, env.router, http.MethodPost, "/api/v1/auth/refresh", map[string]any{}, refresh); rec.Code != 401 {
		t.Errorf("refresh cũ sau reset = %d, muốn 401", rec.Code)
	}
	if rec := authDo(t, env.router, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "flows@example.com", "password": "MatKhau2026"}, ""); rec.Code != 401 {
		t.Errorf("login mật khẩu cũ sau reset = %d, muốn 401", rec.Code)
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "flows@example.com", "password": "MatKhauMoi2026"}, "")
	if rec.Code != 200 {
		t.Fatalf("login mật khẩu mới = %d: %s", rec.Code, rec.Body.String())
	}
	session1 := responseCookies(rec)
	access1 := cookieHeader(session1, auth.CookieAccess)

	// Hồ sơ PATCH: cập nhật tên + múi giờ; validation inline.
	rec = authDo(t, env.router, http.MethodPatch, "/api/v1/me/profile", map[string]any{
		"tenHienThi": "Tên Hồ Sơ", "muiGio": "Asia/Tokyo",
	}, access1)
	if rec.Code != 200 {
		t.Fatalf("PATCH /me/profile = %d: %s", rec.Code, rec.Body.String())
	}
	var profile auth.UserView
	_ = json.Unmarshal(rec.Body.Bytes(), &profile)
	if profile.TenHienThi == nil || *profile.TenHienThi != "Tên Hồ Sơ" || profile.MuiGio != "Asia/Tokyo" || profile.Email != "flows@example.com" {
		t.Errorf("profile sau PATCH sai: %+v", profile)
	}
	rec = authDo(t, env.router, http.MethodPatch, "/api/v1/me/profile", map[string]any{"muiGio": "Sai/MuiGio"}, access1)
	if status, code, field := errorField(t, rec); status != 400 || code != "VALIDATION_ERROR" || field != "muiGio" {
		t.Errorf("PATCH profile múi giờ sai = (%d,%q,%q)", status, code, field)
	}
	if rec := authDo(t, env.router, http.MethodPatch, "/api/v1/me/profile", map[string]any{"tenHienThi": "X"}, ""); rec.Code != 401 {
		t.Errorf("PATCH profile thiếu cookie = %d, muốn 401", rec.Code)
	}

	// Đổi mật khẩu: sai hiện tại, yếu mới, thành công thu hồi phiên khác giữ phiên hiện tại.
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "flows@example.com", "password": "MatKhauMoi2026"}, "")
	if rec.Code != 200 {
		t.Fatalf("login phiên 2 = %d", rec.Code)
	}
	session2 := responseCookies(rec)
	access2 := cookieHeader(session2, auth.CookieAccess)
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/me/change-password", map[string]any{
		"currentPassword": "SaiHienTai1", "newPassword": "MatKhauMoi2027",
	}, access1)
	if status, code, field := errorField(t, rec); status != 400 || code != "VALIDATION_ERROR" || field != "currentPassword" {
		t.Errorf("change-password sai hiện tại = (%d,%q,%q)", status, code, field)
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/me/change-password", map[string]any{
		"currentPassword": "MatKhauMoi2026", "newPassword": "ngan",
	}, access1)
	if status, code, field := errorField(t, rec); status != 400 || code != "VALIDATION_ERROR" || field != "newPassword" {
		t.Errorf("change-password mới yếu = (%d,%q,%q)", status, code, field)
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/me/change-password", map[string]any{
		"currentPassword": "MatKhauMoi2026", "newPassword": "MatKhauMoi2027",
	}, access1)
	if rec.Code != 200 {
		t.Fatalf("change-password = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/auth/me", nil, access2); rec.Code != 401 {
		t.Errorf("phiên khác sau đổi mật khẩu = %d, muốn 401", rec.Code)
	}
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/auth/me", nil, access1); rec.Code != 200 {
		t.Errorf("phiên hiện tại sau đổi mật khẩu = %d, muốn 200", rec.Code)
	}
}

func TestAuthHTTPRateLimitLockedAccountAndRealAdminGuard(t *testing.T) {
	env := newAuthHTTPEnv(t, nil)

	// Rate-limit verify-email theo IP: 10 request đầu được xử lý (400 token rác), request 11 → 429 + Retry-After.
	for i := 0; i < 10; i++ {
		rec := authDo(t, env.router, http.MethodPost, "/api/v1/auth/verify-email", map[string]any{"token": fmt.Sprintf("rác-%d", i)}, "")
		if rec.Code != 400 {
			t.Fatalf("verify-email lần %d = %d, muốn 400 (chưa vượt limit)", i+1, rec.Code)
		}
	}
	rec := authDo(t, env.router, http.MethodPost, "/api/v1/auth/verify-email", map[string]any{"token": "rác-11"}, "")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("verify-email lần 11 = %d, muốn 429: %s", rec.Code, rec.Body.String())
	}
	if _, code, _, _ := decodeErrEnvelope(t, rec); code != "RATE_LIMITED" {
		t.Errorf("mã lỗi rate limit = %q, muốn RATE_LIMITED", code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("429 phải có Retry-After")
	}

	// Tạo user thường + admin thật trong DB.
	reg := authDo(t, env.router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email": "locked@example.com", "password": "MatKhau2026",
	}, "")
	regBody := decodeAuthResponse(t, reg)
	lockedID, _ := bson.ObjectIDFromHex(regBody.User.ID)
	userCookies := responseCookies(reg)
	userAccess := cookieHeader(userCookies, auth.CookieAccess)
	userRefresh := cookieHeader(userCookies, auth.CookieRefresh)
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/admin/bo", nil, userAccess); rec.Code != http.StatusForbidden {
		t.Fatalf("Người dùng gọi /admin/bo = %d, muốn 403 FORBIDDEN", rec.Code)
	} else if _, code, _, _ := decodeErrEnvelope(t, rec); code != "FORBIDDEN" {
		t.Errorf("mã lỗi user vào admin = %q", code)
	}
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/admin/bo", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("Khách gọi /admin/bo = %d, muốn 401 UNAUTHENTICATED", rec.Code)
	}
	// Admin thật: tạo user admin với mật khẩu hash, đăng nhập qua HTTP.
	adminHash, err := auth.HashPassword("AdminPass2026")
	if err != nil {
		t.Fatalf("HashPassword admin lỗi: %v", err)
	}
	if _, err := env.db.Collection(auth.CollectionNguoiDung).InsertOne(context.Background(), auth.NguoiDung{
		ID: bson.NewObjectID(), Email: "admin@example.com", MatKhauHash: adminHash,
		VaiTro: auth.VaiTroAdmin, EmailDaXacMinh: true, MuiGio: auth.MuiGioMacDinh,
		CreatedAt: env.now, UpdatedAt: env.now,
	}); err != nil {
		t.Fatalf("chèn admin lỗi: %v", err)
	}
	adminLogin := authDo(t, env.router, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "admin@example.com", "password": "AdminPass2026"}, "")
	if adminLogin.Code != 200 {
		t.Fatalf("admin login = %d: %s", adminLogin.Code, adminLogin.Body.String())
	}
	adminAccess := cookieHeader(responseCookies(adminLogin), auth.CookieAccess)
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/admin/bo", nil, adminAccess); rec.Code != 200 {
		t.Fatalf("Admin thật gọi /admin/bo = %d: %s", rec.Code, rec.Body.String())
	}

	// Khoá tài khoản: mọi request xác thực kế tiếp + refresh + login bị chặn ngay.
	if _, err := env.db.Collection(auth.CollectionNguoiDung).UpdateOne(context.Background(),
		bson.M{"_id": lockedID}, bson.M{"$set": bson.M{"biKhoa": true}}); err != nil {
		t.Fatalf("khoá user lỗi: %v", err)
	}
	if rec := authDo(t, env.router, http.MethodGet, "/api/v1/auth/me", nil, userAccess); rec.Code != http.StatusForbidden {
		t.Errorf("/auth/me user bị khoá = %d, muốn 403", rec.Code)
	} else if _, code, _, _ := decodeErrEnvelope(t, rec); code != "ACCOUNT_LOCKED" {
		t.Errorf("mã lỗi user bị khoá = %q, muốn ACCOUNT_LOCKED", code)
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/refresh", map[string]any{}, userRefresh)
	if rec.Code != http.StatusForbidden {
		t.Errorf("refresh user bị khoá = %d, muốn 403", rec.Code)
	} else if _, code, _, _ := decodeErrEnvelope(t, rec); code != "ACCOUNT_LOCKED" {
		t.Errorf("mã lỗi refresh user bị khoá = %q", code)
	}
	rec = authDo(t, env.router, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "locked@example.com", "password": "MatKhau2026"}, "")
	if rec.Code != http.StatusForbidden {
		t.Errorf("login user bị khoá = %d, muốn 403", rec.Code)
	} else if _, code, _, _ := decodeErrEnvelope(t, rec); code != "ACCOUNT_LOCKED" {
		t.Errorf("mã lỗi login user bị khoá = %q", code)
	}
}

// ---------- Google OAuth HTTP mock ----------

type httpGoogleOIDC struct {
	server   *httptest.Server
	issuer   string
	key      *rsa.PrivateKey
	kid      string
	clientID string
	secret   string
	redirect string
	now      time.Time

	mu                sync.Mutex
	expectedChallenge string
	nextIDToken       string
}

func newHTTPGoogleOIDC(t *testing.T) *httpGoogleOIDC {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("sinh RSA key lỗi: %v", err)
	}
	o := &httpGoogleOIDC{
		key: key, kid: "http-google-key", clientID: "http-google-client.apps.googleusercontent.com",
		secret: "http-google-secret", redirect: "https://app.test/api/v1/auth/google/callback",
		now: time.Now().UTC().Truncate(time.Second),
	}
	mux := http.NewServeMux()
	o.server = httptest.NewServer(mux)
	o.issuer = o.server.URL
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer": o.issuer, "authorization_endpoint": o.issuer + "/auth",
			"token_endpoint": o.issuer + "/token", "jwks_uri": o.issuer + "/jwks",
			"response_types_supported": []string{"code"}, "subject_types_supported": []string{"public"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
		})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]any{{
			"kty": "RSA", "use": "sig", "alg": "RS256", "kid": o.kid,
			"n": base64.RawURLEncoding.EncodeToString(o.key.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(o.key.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		o.mu.Lock()
		challenge := o.expectedChallenge
		idToken := o.nextIDToken
		o.mu.Unlock()
		verifier := r.PostForm.Get("code_verifier")
		sum := sha256.Sum256([]byte(verifier))
		if r.PostForm.Get("code") != "good-code" || verifier == "" || base64.RawURLEncoding.EncodeToString(sum[:]) != challenge {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "g-access", "token_type": "Bearer", "expires_in": 3600, "id_token": idToken,
		})
	})
	t.Cleanup(o.server.Close)
	return o
}

func (o *httpGoogleOIDC) oauth(t *testing.T) *auth.GoogleOAuth {
	t.Helper()
	g, err := auth.NewGoogleOAuth(auth.GoogleConfig{
		ClientID: o.clientID, ClientSecret: o.secret, RedirectURL: o.redirect,
		Issuer: o.issuer, AuthURL: o.issuer + "/auth", TokenURL: o.issuer + "/token",
		Secret: []byte("sutraapp-http-google-test-secret-32bytes!"),
		Now:    func() time.Time { return o.now },
	})
	if err != nil {
		t.Fatalf("NewGoogleOAuth lỗi: %v", err)
	}
	return g
}

func (o *httpGoogleOIDC) signIDToken(t *testing.T, nonce, email string, emailVerified bool, sub string) string {
	t.Helper()
	claims := jwt.MapClaims{
		"iss": o.issuer, "aud": o.clientID, "azp": o.clientID, "sub": sub,
		"exp": o.now.Add(time.Hour).Unix(), "iat": o.now.Unix(), "nonce": nonce,
		"email": email, "email_verified": emailVerified, "name": "Google HTTP", "picture": "https://example.com/p.png",
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = o.kid
	raw, err := tok.SignedString(o.key)
	if err != nil {
		t.Fatalf("ký ID token lỗi: %v", err)
	}
	return raw
}

func startGoogleFlow(t *testing.T, env *authHTTPEnv, returnTo string) (state, nonce, challenge, stateCookie string) {
	t.Helper()
	rec := authDo(t, env.router, http.MethodGet, "/api/v1/auth/google?returnTo="+url.QueryEscape(returnTo), nil, "")
	if rec.Code != http.StatusFound {
		t.Fatalf("GET /auth/google = %d: %s", rec.Code, rec.Body.String())
	}
	loc := rec.Header().Get("Location")
	u, err := url.Parse(loc)
	if err != nil {
		t.Fatalf("parse Location lỗi: %v", err)
	}
	q := u.Query()
	state, nonce, challenge = q.Get("state"), q.Get("nonce"), q.Get("code_challenge")
	if state == "" || nonce == "" || challenge == "" || q.Get("code_challenge_method") != "S256" {
		t.Fatalf("Location OAuth thiếu state/nonce/PKCE: %s", loc)
	}
	stateCookieObj := responseCookies(rec)[auth.CookieOAuthState]
	assertCookieAttrs(t, stateCookieObj, auth.CookieOAuthState, 600)
	c := stateCookieObj
	return state, nonce, challenge, c.Name + "=" + c.Value
}

func TestAuthHTTPGoogleOAuthRoutesAndErrors(t *testing.T) {
	oidcSrv := newHTTPGoogleOIDC(t)
	g := oidcSrv.oauth(t)
	env := newAuthHTTPEnv(t, func(deps *app.Deps) {
		deps.GoogleOAuth = g
	})

	// Luồng thành công: tạo user Google, đặt cookie phiên, redirect returnTo nội bộ an toàn.
	state, nonce, challenge, stateCookie := startGoogleFlow(t, env, "/kinh/phap-hoa")
	oidcSrv.mu.Lock()
	oidcSrv.expectedChallenge = challenge
	oidcSrv.nextIDToken = oidcSrv.signIDToken(t, nonce, "google.http@example.com", true, "http-sub-1")
	oidcSrv.mu.Unlock()
	rec := authDo(t, env.router, http.MethodGet,
		"/api/v1/auth/google/callback?code=good-code&state="+url.QueryEscape(state), nil, stateCookie)
	if rec.Code != http.StatusFound {
		t.Fatalf("Google callback = %d: %s", rec.Code, rec.Body.String())
	}
	if loc := rec.Header().Get("Location"); loc != "/kinh/phap-hoa" {
		t.Errorf("callback Location = %q, muốn /kinh/phap-hoa", loc)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("callback Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
	if !hasSetCookieClearing(rec, auth.CookieOAuthState) {
		t.Errorf("callback phải xoá cookie OAuth state: %v", rec.Header().Values("Set-Cookie"))
	}
	cbCookies := responseCookies(rec)
	assertCookieAttrs(t, cbCookies[auth.CookieAccess], auth.CookieAccess, 900)
	assertCookieAttrs(t, cbCookies[auth.CookieRefresh], auth.CookieRefresh, 30*24*3600)
	access := cookieHeader(cbCookies, auth.CookieAccess)
	rec = authDo(t, env.router, http.MethodGet, "/api/v1/auth/me", nil, access)
	if rec.Code != 200 {
		t.Fatalf("GET /auth/me sau Google = %d: %s", rec.Code, rec.Body.String())
	}
	var me auth.UserView
	_ = json.Unmarshal(rec.Body.Bytes(), &me)
	if me.Email != "google.http@example.com" || me.VaiTro != auth.VaiTroUser || !me.EmailDaXacMinh || me.CoMatKhau || !me.CoGoogle {
		t.Errorf("user sau Google callback sai: %+v", me)
	}

	// Google error=access_denied với state hợp lệ → google_cancelled, xoá state cookie.
	state2, _, _, cookie2 := startGoogleFlow(t, env, "/")
	rec = authDo(t, env.router, http.MethodGet,
		"/api/v1/auth/google/callback?error=access_denied&state="+url.QueryEscape(state2), nil, cookie2)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/dang-nhap?error=google_cancelled" {
		t.Errorf("callback access_denied = %d Location=%q", rec.Code, rec.Header().Get("Location"))
	}
	if !hasSetCookieClearing(rec, auth.CookieOAuthState) {
		t.Error("callback access_denied phải xoá state cookie")
	}
	if c, ok := responseCookies(rec)[auth.CookieAccess]; ok && c.Value != "" {
		t.Error("callback lỗi không được cấp cookie phiên")
	}

	// State/cookie sai → google_state; thiếu cookie cũng vậy.
	state3, _, _, cookie3 := startGoogleFlow(t, env, "/")
	rec = authDo(t, env.router, http.MethodGet,
		"/api/v1/auth/google/callback?code=good-code&state=state-sai", nil, cookie3)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/dang-nhap?error=google_state" {
		t.Errorf("callback state sai = %d Location=%q", rec.Code, rec.Header().Get("Location"))
	}
	rec = authDo(t, env.router, http.MethodGet,
		"/api/v1/auth/google/callback?code=good-code&state="+url.QueryEscape(state3), nil, "")
	if rec.Header().Get("Location") != "/dang-nhap?error=google_state" {
		t.Errorf("callback thiếu cookie Location=%q", rec.Header().Get("Location"))
	}

	// Token email_verified=false → google_unverified, không tạo phiên/user.
	state4, nonce4, challenge4, cookie4 := startGoogleFlow(t, env, "/")
	oidcSrv.mu.Lock()
	oidcSrv.expectedChallenge = challenge4
	oidcSrv.nextIDToken = oidcSrv.signIDToken(t, nonce4, "chua-xac-minh-http@example.com", false, "http-sub-2")
	oidcSrv.mu.Unlock()
	rec = authDo(t, env.router, http.MethodGet,
		"/api/v1/auth/google/callback?code=good-code&state="+url.QueryEscape(state4), nil, cookie4)
	if rec.Header().Get("Location") != "/dang-nhap?error=google_unverified" {
		t.Errorf("callback email chưa xác minh Location=%q", rec.Header().Get("Location"))
	}
	if n, _ := env.db.Collection(auth.CollectionNguoiDung).CountDocuments(context.Background(), bson.M{"email": "chua-xac-minh-http@example.com"}); n != 0 {
		t.Errorf("email Google chưa xác minh không được tạo user: %d", n)
	}

	// Code sai/token exchange lỗi → google_failed.
	state5, nonce5, challenge5, cookie5 := startGoogleFlow(t, env, "/")
	oidcSrv.mu.Lock()
	oidcSrv.expectedChallenge = challenge5
	oidcSrv.nextIDToken = oidcSrv.signIDToken(t, nonce5, "that-bai@example.com", true, "http-sub-3")
	oidcSrv.mu.Unlock()
	rec = authDo(t, env.router, http.MethodGet,
		"/api/v1/auth/google/callback?code=bad-code&state="+url.QueryEscape(state5), nil, cookie5)
	if rec.Header().Get("Location") != "/dang-nhap?error=google_failed" {
		t.Errorf("callback code sai Location=%q", rec.Header().Get("Location"))
	}

	// returnTo không an toàn (open redirect) bị thay bằng "/".
	state6, nonce6, challenge6, cookie6 := startGoogleFlow(t, env, "//evil.example/phish")
	oidcSrv.mu.Lock()
	oidcSrv.expectedChallenge = challenge6
	oidcSrv.nextIDToken = oidcSrv.signIDToken(t, nonce6, "google.http@example.com", true, "http-sub-1")
	oidcSrv.mu.Unlock()
	rec = authDo(t, env.router, http.MethodGet,
		"/api/v1/auth/google/callback?code=good-code&state="+url.QueryEscape(state6), nil, cookie6)
	if loc := rec.Header().Get("Location"); loc != "/" {
		t.Errorf("returnTo không an toàn phải redirect /: %q", loc)
	}

	// Chưa cấu hình Google → redirect google_unavailable.
	envNoGoogle := newAuthHTTPEnv(t, nil)
	rec = authDo(t, envNoGoogle.router, http.MethodGet, "/api/v1/auth/google", nil, "")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/dang-nhap?error=google_unavailable" {
		t.Errorf("Google chưa cấu hình = %d Location=%q", rec.Code, rec.Header().Get("Location"))
	}
}
