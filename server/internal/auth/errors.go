package auth

import (
	"errors"
	"fmt"
	"strings"
)

type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ValidationError lỗi dữ liệu vào theo trường; handler map thành 400 VALIDATION_ERROR/details.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	if len(e.Fields) == 0 {
		return "dữ liệu không hợp lệ"
	}
	parts := make([]string, 0, len(e.Fields))
	for _, f := range e.Fields {
		parts = append(parts, f.Field+": "+f.Message)
	}
	return "dữ liệu không hợp lệ (" + strings.Join(parts, "; ") + ")"
}

func validationErr(field, code, message string) error {
	return &ValidationError{Fields: []FieldError{{Field: field, Code: code, Message: message}}}
}

var (
	ErrInvalidPasswordHash   = errors.New("mật khẩu: hash không hợp lệ")
	ErrTokenInvalid          = errors.New("xác thực: token không hợp lệ hoặc đã hết hạn")
	ErrInvalidCredentials    = errors.New("xác thực: email hoặc mật khẩu không đúng")
	ErrEmailTaken            = errors.New("xác thực: email đã được sử dụng")
	ErrAccountLocked         = errors.New("xác thực: tài khoản đã bị tạm khoá")
	ErrRefreshInvalid        = errors.New("xác thực: refresh token không hợp lệ")
	ErrRefreshReuse          = errors.New("xác thực: phát hiện dùng lại refresh token")
	ErrNotFound              = errors.New("xác thực: không tìm thấy")
	ErrNoPassword            = errors.New("xác thực: tài khoản không có mật khẩu")
	ErrGoogleEmailUnverified = errors.New("xác thực: email Google chưa được xác minh")
	ErrGoogleConflict        = errors.New("xác thực: tài khoản đã liên kết Google khác")
	ErrGoogleUnavailable     = errors.New("xác thực: Google OAuth tạm thời không khả dụng")
	ErrOAuthStateInvalid     = errors.New("xác thực: state OAuth không hợp lệ")
	ErrOAuthCancelled        = errors.New("xác thực: người dùng huỷ đăng nhập Google")
	ErrGoogleIDTokenInvalid  = errors.New("xác thực: ID token Google không hợp lệ")
	ErrOAuthExchangeFailed   = errors.New("xác thực: đổi mã OAuth Google thất bại")
)

func wrapField(err error, field string) error {
	var ve *ValidationError
	if !errors.As(err, &ve) {
		return err
	}
	fields := make([]FieldError, len(ve.Fields))
	for i, f := range ve.Fields {
		f.Field = field
		fields[i] = f
	}
	return &ValidationError{Fields: fields}
}

func validationMsg(field, message string) error {
	return validationErr(field, "INVALID", message)
}

func invalidTokenError() error {
	return fmt.Errorf("%w", ErrTokenInvalid)
}
