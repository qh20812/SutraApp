package auth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/httpapi"
	"sutraapp/server/test/testutil"
)

func init() { gin.SetMode(gin.TestMode) }

func TestPrincipalContextRoundTrip(t *testing.T) {
	p := testutil.AdminPrincipal()
	ctx := auth.WithPrincipal(context.Background(), p)
	got, ok := auth.PrincipalFromContext(ctx)
	if !ok {
		t.Fatal("PrincipalFromContext không tìm thấy principal")
	}
	if got.NguoiDungID != p.NguoiDungID || got.PhienID != p.PhienID || got.VaiTro != p.VaiTro || got.BiKhoa != p.BiKhoa {
		t.Fatalf("principal khác: got=%+v want=%+v", got, p)
	}
	if _, ok := auth.PrincipalFromContext(context.Background()); ok {
		t.Fatal("context rỗng không được có principal")
	}
	var zero bson.ObjectID
	if zero.IsZero() == false {
		t.Fatal("zero ObjectID phải IsZero")
	}
}

func newProtectedRouter(principal *auth.Principal) *gin.Engine {
	r := gin.New()
	r.Use(httpapi.RequestIDMiddleware())
	if principal != nil {
		r.Use(testutil.InjectPrincipal(*principal))
	}
	r.GET("/me", auth.RequireAuth(), func(c *gin.Context) { c.String(http.StatusOK, "me-ok") })
	r.GET("/admin", auth.RequireAdmin(), func(c *gin.Context) { c.String(http.StatusOK, "admin-ok") })
	return r
}

func parseErrorCode(t *testing.T, rec *httptest.ResponseRecorder) (status int, code, requestID string) {
	t.Helper()
	status = rec.Code
	var env struct {
		Error struct {
			Code      string `json:"code"`
			Message   string `json:"message"`
			RequestID string `json:"requestId"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("body không phải error envelope: %v; %s", err, rec.Body.String())
	}
	return status, env.Error.Code, env.Error.RequestID
}

func TestRequireAuthDefaultDeny(t *testing.T) {
	r := newProtectedRouter(nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("X-Request-ID", "req_guard_1")
	r.ServeHTTP(rec, req)

	status, code, rid := parseErrorCode(t, rec)
	if status != http.StatusUnauthorized || code != "UNAUTHENTICATED" {
		t.Fatalf("status=%d code=%q, muốn 401 UNAUTHENTICATED", status, code)
	}
	if rid != "req_guard_1" {
		t.Fatalf("requestId = %q, muốn req_guard_1", rid)
	}
	if rec.Header().Get("X-Request-ID") != "req_guard_1" {
		t.Fatalf("header X-Request-ID = %q", rec.Header().Get("X-Request-ID"))
	}
}

func TestRequireAuthAllowsValidUserAndRejectsLocked(t *testing.T) {
	user := testutil.UserPrincipal()
	r := newProtectedRouter(&user)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/me", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "me-ok" {
		t.Fatalf("user hợp lệ bị chặn: status=%d body=%s", rec.Code, rec.Body.String())
	}

	locked := testutil.UserPrincipal()
	locked.BiKhoa = true
	r = newProtectedRouter(&locked)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/me", nil))
	status, code, _ := parseErrorCode(t, rec)
	if status != http.StatusForbidden || code != "ACCOUNT_LOCKED" {
		t.Fatalf("locked: status=%d code=%q, muốn 403 ACCOUNT_LOCKED", status, code)
	}
}

func TestRequireAuthRejectsMalformedPrincipal(t *testing.T) {
	cases := []auth.Principal{
		{VaiTro: auth.VaiTroUser, NguoiDungID: bson.NewObjectID()}, // thiếu PhienID
		{NguoiDungID: bson.NewObjectID(), PhienID: bson.NewObjectID(), VaiTro: "superadmin"},
		{VaiTro: auth.VaiTroUser},
	}
	for _, p := range cases {
		r := newProtectedRouter(&p)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/me", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("principal %+v phải bị từ chối 401, được %d", p, rec.Code)
		}
	}
}

func TestRequireAdmin(t *testing.T) {
	// Khách → 401.
	r := newProtectedRouter(nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("khách vào /admin status=%d, muốn 401", rec.Code)
	}

	// Người dùng thường → 403 FORBIDDEN.
	user := testutil.UserPrincipal()
	r = newProtectedRouter(&user)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin", nil))
	status, code, _ := parseErrorCode(t, rec)
	if status != http.StatusForbidden || code != "FORBIDDEN" {
		t.Fatalf("user vào /admin: status=%d code=%q, muốn 403 FORBIDDEN", status, code)
	}

	// Admin bị khoá → 403 ACCOUNT_LOCKED.
	lockedAdmin := testutil.AdminPrincipal()
	lockedAdmin.BiKhoa = true
	r = newProtectedRouter(&lockedAdmin)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin", nil))
	status, code, _ = parseErrorCode(t, rec)
	if status != http.StatusForbidden || code != "ACCOUNT_LOCKED" {
		t.Fatalf("admin bị khoá: status=%d code=%q", status, code)
	}

	// Admin hợp lệ → 200.
	admin := testutil.AdminPrincipal()
	r = newProtectedRouter(&admin)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "admin-ok" {
		t.Fatalf("admin hợp lệ bị chặn: status=%d body=%s", rec.Code, rec.Body.String())
	}
}
