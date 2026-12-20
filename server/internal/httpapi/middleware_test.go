package httpapi_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/httpapi"
	"sutraapp/server/internal/ratelimit"
)

func TestRequestIDMiddleware(t *testing.T) {
	r := gin.New()
	r.Use(httpapi.RequestIDMiddleware())
	r.GET("/id", func(c *gin.Context) {
		c.String(http.StatusOK, httpapi.GetRequestID(c))
	})

	// Không có header → tự sinh req_<ULID> và trả lại header.
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/id", nil))
	generated := rec.Body.String()
	if !strings.HasPrefix(generated, "req_") || len(generated) != len("req_")+26 {
		t.Fatalf("request id tự sinh = %q", generated)
	}
	if rec.Header().Get("X-Request-ID") != generated {
		t.Fatalf("X-Request-ID header = %q, muốn %q", rec.Header().Get("X-Request-ID"), generated)
	}

	// Header hợp lệ được giữ nguyên.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/id", nil)
	req.Header.Set("X-Request-ID", "req_client-1.2")
	r.ServeHTTP(rec, req)
	if rec.Body.String() != "req_client-1.2" {
		t.Fatalf("request id từ client = %q", rec.Body.String())
	}

	// Header có ký tự xuống dòng bị bỏ và sinh mới.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/id", nil)
	req.Header["X-Request-ID"] = []string{"bad\nvalue"}
	r.ServeHTTP(rec, req)
	if strings.Contains(rec.Body.String(), "bad") || !strings.HasPrefix(rec.Body.String(), "req_") {
		t.Fatalf("header xấu phải bị thay: %q", rec.Body.String())
	}
}

func TestRecoveryMiddlewareReturnsInternalErrorEnvelope(t *testing.T) {
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	r := gin.New()
	r.Use(httpapi.RequestIDMiddleware(), httpapi.RecoveryMiddleware(logger))
	r.GET("/panic", func(c *gin.Context) {
		panic("bí-mật-stack-trace-123")
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, muốn 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "bí-mật-stack-trace-123") {
		t.Fatalf("response làm lộ panic: %s", rec.Body.String())
	}
	var env httpapi.ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("body không phải envelope: %v; %s", err, rec.Body.String())
	}
	if env.Error.Code != httpapi.CodeInternalError || env.Error.RequestID == "" {
		t.Fatalf("envelope sai: %+v", env.Error)
	}
	if !strings.Contains(logBuf.String(), "bí-mật-stack-trace-123") {
		t.Fatalf("log nội bộ phải ghi panic/stack để vận hành: %s", logBuf.String())
	}
}

func TestLoggerMiddlewareLogsMetadata(t *testing.T) {
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	r := gin.New()
	r.Use(httpapi.RequestIDMiddleware(), httpapi.LoggerMiddleware(logger))
	r.POST("/items", func(c *gin.Context) {
		c.Status(http.StatusCreated)
	})

	req := httptest.NewRequest(http.MethodPost, "/items?x=1", strings.NewReader(`{"a":1}`))
	req.Header.Set("X-Request-ID", "req_log_1")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	var line map[string]any
	if err := json.Unmarshal(logBuf.Bytes(), &line); err != nil {
		t.Fatalf("log không phải JSON: %v; %s", err, logBuf.String())
	}
	if line["method"] != "POST" || line["path"] != "/items" || line["status"] != float64(201) || line["requestId"] != "req_log_1" {
		t.Fatalf("log thiếu trường bắt buộc: %s", logBuf.String())
	}
	if _, ok := line["latencyMs"]; !ok {
		t.Fatalf("log thiếu latencyMs: %s", logBuf.String())
	}
}

func TestSecurityHeadersMiddleware(t *testing.T) {
	r := gin.New()
	r.Use(httpapi.SecurityHeaders())
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))

	want := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}
	for h, v := range want {
		if got := rec.Header().Get(h); got != v {
			t.Errorf("header %s = %q, muốn %q", h, got, v)
		}
	}
	if pp := rec.Header().Get("Permissions-Policy"); !strings.Contains(pp, "camera=()") || !strings.Contains(pp, "microphone=()") {
		t.Errorf("Permissions-Policy = %q", pp)
	}
	if csp := rec.Header().Get("Content-Security-Policy"); csp != "" {
		t.Errorf("API không được set CSP: %q", csp)
	}
}

func TestConfigureTrustedProxies(t *testing.T) {
	r := gin.New()
	if err := httpapi.ConfigureTrustedProxies(r, "172.16.0.0/12, 127.0.0.1"); err != nil {
		t.Fatalf("ConfigureTrustedProxies lỗi: %v", err)
	}
	r.GET("/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })

	// Từ proxy tin cậy → tin X-Forwarded-For.
	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = "172.16.0.5:1234"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Body.String() != "203.0.113.9" {
		t.Fatalf("ClientIP từ trusted proxy = %q, muốn 203.0.113.9", rec.Body.String())
	}

	// Từ IP không tin cậy → bỏ qua X-Forwarded-For.
	req = httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = "198.51.100.7:1234"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Body.String() != "198.51.100.7" {
		t.Fatalf("ClientIP từ IP lạ = %q, muốn 198.51.100.7", rec.Body.String())
	}

	// Invalid CIDR báo lỗi.
	r2 := gin.New()
	for _, bad := range []string{"not-an-ip", "172.16.0.0/99", "10.0.0.1, bad"} {
		if err := httpapi.ConfigureTrustedProxies(r2, bad); err == nil {
			t.Errorf("ConfigureTrustedProxies(%q) phải lỗi", bad)
		}
	}
}

func TestOriginCSRFMiddleware(t *testing.T) {
	allowed := []string{"https://app.example", "https://localhost:8443"}
	newRouter := func() *gin.Engine {
		r := gin.New()
		r.Use(httpapi.RequestIDMiddleware(), httpapi.OriginCSRF(allowed))
		r.POST("/mutate", func(c *gin.Context) { c.Status(http.StatusOK) })
		r.GET("/read", func(c *gin.Context) { c.Status(http.StatusOK) })
		return r
	}

	cases := []struct {
		name       string
		method     string
		origin     string
		referer    string
		fetchSite  string
		contentTyp string
		xrw        string
		wantStatus int
	}{
		{name: "GET bỏ qua", method: http.MethodGet, contentTyp: "", wantStatus: 200},
		{name: "JSON Origin hợp lệ", method: http.MethodPost, origin: "https://app.example", contentTyp: "application/json", xrw: "sutraapp-web", wantStatus: 200},
		{name: "JSON charset", method: http.MethodPost, origin: "https://localhost:8443", contentTyp: "application/json; charset=utf-8", xrw: "sutraapp-web", wantStatus: 200},
		{name: "multipart hợp lệ", method: http.MethodPost, origin: "https://app.example", contentTyp: "multipart/form-data; boundary=xxx", xrw: "sutraapp-web", wantStatus: 200},
		{name: "Origin lạ", method: http.MethodPost, origin: "https://evil.example", contentTyp: "application/json", xrw: "sutraapp-web", wantStatus: 403},
		{name: "sec-fetch-site same-origin", method: http.MethodPost, fetchSite: "same-origin", contentTyp: "application/json", xrw: "sutraapp-web", wantStatus: 200},
		{name: "Sec-Fetch-Site cross-site", method: http.MethodPost, fetchSite: "cross-site", contentTyp: "application/json", xrw: "sutraapp-web", wantStatus: 403},
		{name: "Referer hợp lệ", method: http.MethodPost, referer: "https://app.example/kinh?x=1", contentTyp: "application/json", xrw: "sutraapp-web", wantStatus: 200},
		{name: "Referer lạ", method: http.MethodPost, referer: "https://evil.example/x", contentTyp: "application/json", xrw: "sutraapp-web", wantStatus: 403},
		{name: "thiếu origin/referer/SFS", method: http.MethodPost, contentTyp: "application/json", xrw: "sutraapp-web", wantStatus: 403},
		{name: "thiếu X-Requested-With", method: http.MethodPost, origin: "https://app.example", contentTyp: "application/json", wantStatus: 403},
		{name: "content-type form bị cấm", method: http.MethodPost, origin: "https://app.example", contentTyp: "application/x-www-form-urlencoded", xrw: "sutraapp-web", wantStatus: 403},
		{name: "content-type text/plain bị cấm", method: http.MethodPost, origin: "https://app.example", contentTyp: "text/plain", xrw: "sutraapp-web", wantStatus: 403},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRouter()
			path := "/mutate"
			if tc.method == http.MethodGet {
				path = "/read"
			}
			req := httptest.NewRequest(tc.method, path, strings.NewReader(`{}`))
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.referer != "" {
				req.Header.Set("Referer", tc.referer)
			}
			if tc.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			}
			if tc.contentTyp != "" {
				req.Header.Set("Content-Type", tc.contentTyp)
			}
			if tc.xrw != "" {
				req.Header.Set("X-Requested-With", tc.xrw)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, muốn %d; body=%s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if tc.wantStatus == 403 {
				var env httpapi.ErrorEnvelope
				if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
					t.Fatalf("403 phải là envelope: %v; %s", err, rec.Body.String())
				}
				if env.Error.Code != httpapi.CodeForbidden || env.Error.RequestID == "" {
					t.Fatalf("envelope 403 sai: %+v", env.Error)
				}
			}
		})
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	limiter := ratelimit.New(1, time.Minute, ratelimit.WithClock(func() time.Time { return now }))
	r := gin.New()
	r.Use(httpapi.RequestIDMiddleware(), httpapi.RateLimit(limiter, true, func(c *gin.Context) string {
		return c.GetHeader("X-Test-Key")
	}))
	r.GET("/limited", func(c *gin.Context) { c.Status(http.StatusOK) })

	call := func(key string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/limited", nil)
		req.Header.Set("X-Test-Key", key)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	if rec := call("a"); rec.Code != 200 {
		t.Fatalf("lần 1 status = %d", rec.Code)
	}
	rec := call("a")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("lần 2 status = %d, muốn 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") != "60" {
		t.Fatalf("Retry-After = %q, muốn 60", rec.Header().Get("Retry-After"))
	}
	var env httpapi.ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("429 không phải envelope: %v; %s", err, rec.Body.String())
	}
	if env.Error.Code != httpapi.CodeRateLimited || env.Error.RequestID == "" {
		t.Fatalf("envelope 429 sai: %+v", env.Error)
	}
	if rec := call("b"); rec.Code != 200 {
		t.Fatalf("khóa khác phải độc lập: status=%d", rec.Code)
	}

	// Tắt limiter → không chặn.
	r2 := gin.New()
	r2.Use(httpapi.RateLimit(limiter, false, nil))
	r2.GET("/x", func(c *gin.Context) { c.Status(200) })
	for i := 0; i < 3; i++ {
		rec := httptest.NewRecorder()
		r2.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
		if rec.Code != 200 {
			t.Fatalf("khi tắt rate limit status = %d", rec.Code)
		}
	}
}
