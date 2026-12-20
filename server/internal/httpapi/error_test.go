package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"sutraapp/server/internal/httpapi"
)

func init() { gin.SetMode(gin.TestMode) }

func TestWriteErrorEnvelopeWithDetailsAndRequestID(t *testing.T) {
	r := gin.New()
	r.Use(httpapi.RequestIDMiddleware())
	r.GET("/test", func(c *gin.Context) {
		httpapi.WriteError(c, http.StatusBadRequest, httpapi.CodeValidationError, "Dữ liệu không hợp lệ.", []httpapi.FieldError{
			{Field: "email", Code: "INVALID_EMAIL", Message: "Email không hợp lệ."},
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Request-ID", "req_test_123")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, muốn 400", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", ct)
	}
	var env httpapi.ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("body không phải JSON envelope: %v; %s", err, rec.Body.String())
	}
	if env.Error.Code != "VALIDATION_ERROR" || env.Error.Message != "Dữ liệu không hợp lệ." || env.Error.RequestID != "req_test_123" {
		t.Fatalf("envelope sai: %+v", env.Error)
	}
	details, ok := env.Error.Details.([]any)
	if !ok || len(details) != 1 {
		t.Fatalf("details = %#v", env.Error.Details)
	}
	first := details[0].(map[string]any)
	if first["field"] != "email" || first["code"] != "INVALID_EMAIL" || first["message"] != "Email không hợp lệ." {
		t.Fatalf("details[0] = %#v", first)
	}
}

func TestWriteErrorOmitsEmptyDetails(t *testing.T) {
	r := gin.New()
	r.Use(httpapi.RequestIDMiddleware())
	r.GET("/err", func(c *gin.Context) {
		httpapi.WriteError(c, http.StatusUnauthorized, httpapi.CodeUnauthenticated, "Bạn cần đăng nhập.")
	})
	req := httptest.NewRequest(http.MethodGet, "/err", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	var raw map[string]map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("JSON lỗi: %v", err)
	}
	if _, has := raw["error"]["details"]; has {
		t.Fatalf("details phải bị lược khi rỗng: %s", rec.Body.String())
	}
	if raw["error"]["requestId"] == "" {
		t.Fatalf("requestId phải có: %s", rec.Body.String())
	}
}
