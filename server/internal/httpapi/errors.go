package httpapi

import (
	"reflect"

	"github.com/gin-gonic/gin"
)

const requestIDKey = "requestId"

// Mã lỗi theo contracts/error-catalog.md.
const (
	CodeValidationError     = "VALIDATION_ERROR"
	CodeInvalidToken        = "INVALID_TOKEN"
	CodeInvalidOAuthState   = "INVALID_OAUTH_STATE"
	CodeUnauthenticated     = "UNAUTHENTICATED"
	CodeInvalidCredentials  = "INVALID_CREDENTIALS"
	CodeRefreshReuse        = "REFRESH_REUSE_DETECTED"
	CodeAccountLocked       = "ACCOUNT_LOCKED"
	CodeForbidden           = "FORBIDDEN"
	CodeNotFound            = "NOT_FOUND"
	CodeMethodNotAllowed    = "METHOD_NOT_ALLOWED"
	CodeSlugTaken           = "SLUG_TAKEN"
	CodeConflict            = "CONFLICT"
	CodeLastAdminProtected  = "LAST_ADMIN_PROTECTED"
	CodeInUse               = "IN_USE"
	CodeImportConflict      = "IMPORT_CONFLICT_UNRESOLVED"
	CodeImportStalePreview  = "IMPORT_STALE_PREVIEW"
	CodePayloadTooLarge     = "PAYLOAD_TOO_LARGE"
	CodeUnsupportedMedia    = "UNSUPPORTED_MEDIA_TYPE"
	CodeContentLimit        = "CONTENT_LIMIT_EXCEEDED"
	CodeLimitExceeded       = "LIMIT_EXCEEDED"
	CodeImportValidation    = "IMPORT_VALIDATION_FAILED"
	CodeRateLimited         = "RATE_LIMITED"
	CodeSearchUnavailable   = "SEARCH_UNAVAILABLE"
	CodeServiceUnavailable  = "SERVICE_UNAVAILABLE"
	CodeImportPartialFailed = "IMPORT_PARTIAL_FAILURE"
	CodeInternalError       = "INTERNAL_ERROR"
)

type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Details   any    `json:"details,omitempty"`
	RequestID string `json:"requestId"`
}

type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

func isEmptyValue(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Map, reflect.Pointer, reflect.Interface:
		return rv.IsNil() || (rv.Kind() == reflect.Slice && rv.Len() == 0) || (rv.Kind() == reflect.Map && rv.Len() == 0)
	}
	return false
}

// WriteError ghi JSON lỗi chuẩn (error envelope) kèm requestId hiện tại và abort chain.
func WriteError(c *gin.Context, status int, code, message string, details ...any) {
	body := ErrorBody{
		Code:      code,
		Message:   message,
		RequestID: GetRequestID(c),
	}
	if len(details) > 0 && !isEmptyValue(details[0]) {
		body.Details = details[0]
	}
	c.AbortWithStatusJSON(status, ErrorEnvelope{Error: body})
}
