package content

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound        = errors.New("không tìm thấy nội dung")
	ErrSlugTaken       = errors.New("slug đã được sử dụng")
	ErrConflict        = errors.New("xung đột dữ liệu")
	ErrInUse           = errors.New("nội dung đang được tham chiếu")
	ErrLimitExceeded   = errors.New("vượt giới hạn cho phép")
	ErrContentTooLarge = errors.New("vượt giới hạn nội dung")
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

func validationErrors(fields ...FieldError) error {
	if len(fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: fields}
}

func fieldErr(field, code, format string, args ...any) FieldError {
	return FieldError{Field: field, Code: code, Message: fmt.Sprintf(format, args...)}
}
