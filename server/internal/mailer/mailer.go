package mailer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
)

type Message struct {
	To      []string
	Subject string
	Text    string
	HTML    string
	ReplyTo string
}

type Mailer interface {
	Send(ctx context.Context, msg Message) error
}

var (
	ErrInvalidMessage  = errors.New("email: nội dung không hợp lệ")
	ErrHeaderInjection = errors.New("email: header chứa ký tự xuống dòng")
)

// ValidateMessage kiểm tra tối thiểu trước khi gửi: người nhận/tiêu đề hợp lệ và
// không chứa CR/LF trong header (chống header injection), không rỗng cả text lẫn HTML.
func ValidateMessage(msg Message) error {
	if len(msg.To) == 0 {
		return fmt.Errorf("%w: thiếu người nhận", ErrInvalidMessage)
	}
	for _, raw := range msg.To {
		if strings.ContainsAny(raw, "\r\n") {
			return fmt.Errorf("%w: người nhận chứa xuống dòng", ErrHeaderInjection)
		}
		addr, err := mail.ParseAddress(raw)
		if err != nil || addr.Address == "" {
			return fmt.Errorf("%w: người nhận không phải email hợp lệ", ErrInvalidMessage)
		}
	}
	if strings.ContainsAny(msg.Subject, "\r\n") {
		return fmt.Errorf("%w: tiêu đề chứa xuống dòng", ErrHeaderInjection)
	}
	if strings.TrimSpace(msg.Subject) == "" {
		return fmt.Errorf("%w: thiếu tiêu đề", ErrInvalidMessage)
	}
	if msg.ReplyTo != "" {
		if strings.ContainsAny(msg.ReplyTo, "\r\n") {
			return fmt.Errorf("%w: Reply-To chứa xuống dòng", ErrHeaderInjection)
		}
		if addr, err := mail.ParseAddress(msg.ReplyTo); err != nil || addr.Address == "" {
			return fmt.Errorf("%w: Reply-To không phải email hợp lệ", ErrInvalidMessage)
		}
	}
	if strings.TrimSpace(msg.Text) == "" && strings.TrimSpace(msg.HTML) == "" {
		return fmt.Errorf("%w: thiếu nội dung text/HTML", ErrInvalidMessage)
	}
	return nil
}

// LogMailer ghi metadata (không ghi thân/token) cho môi trường dev/test.
type LogMailer struct {
	logger *slog.Logger
}

func NewLogMailer(logger *slog.Logger) *LogMailer {
	if logger == nil {
		logger = slog.Default()
	}
	return &LogMailer{logger: logger}
}

func (l *LogMailer) Send(ctx context.Context, msg Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := ValidateMessage(msg); err != nil {
		return err
	}
	l.logger.Info("email giả lập (LogMailer)",
		"to", strings.Join(msg.To, ","),
		"subject", msg.Subject,
	)
	return nil
}

var _ Mailer = (*LogMailer)(nil)
