package mailer

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"

	gomail "github.com/wneessen/go-mail"
)

// SMTPConfig cấu hình kết nối SMTP (từ env SMTP_*).
type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	TLSMode  string // none | starttls | tls
	Timeout  time.Duration
}

// SMTPMailer gửi email qua go-mail.
type SMTPMailer struct {
	cfg    SMTPConfig
	client *gomail.Client
}

func NewSMTPMailer(cfg SMTPConfig) (*SMTPMailer, error) {
	cfg.Host = strings.TrimSpace(cfg.Host)
	if cfg.Host == "" {
		return nil, fmt.Errorf("%w: thiếu SMTP host", ErrInvalidMessage)
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return nil, fmt.Errorf("%w: SMTP port phải trong 1..65535", ErrInvalidMessage)
	}
	cfg.From = strings.TrimSpace(cfg.From)
	if cfg.From == "" {
		return nil, fmt.Errorf("%w: thiếu SMTP from", ErrInvalidMessage)
	}
	if strings.ContainsAny(cfg.From, "\r\n") {
		return nil, fmt.Errorf("%w: SMTP from chứa xuống dòng", ErrHeaderInjection)
	}
	if addr, err := mail.ParseAddress(cfg.From); err != nil || addr.Address == "" {
		return nil, fmt.Errorf("%w: SMTP from không phải email hợp lệ", ErrInvalidMessage)
	}
	cfg.TLSMode = strings.ToLower(strings.TrimSpace(cfg.TLSMode))
	if cfg.TLSMode == "" {
		cfg.TLSMode = "none"
	}
	if cfg.Timeout < 0 {
		return nil, fmt.Errorf("%w: SMTP timeout không hợp lệ", ErrInvalidMessage)
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}

	opts := []gomail.Option{
		gomail.WithPort(cfg.Port),
		gomail.WithTimeout(cfg.Timeout),
	}
	switch cfg.TLSMode {
	case "none":
		opts = append(opts, gomail.WithTLSPolicy(gomail.NoTLS))
	case "starttls":
		opts = append(opts, gomail.WithTLSPolicy(gomail.TLSMandatory))
	case "tls":
		opts = append(opts, gomail.WithSSL())
	default:
		return nil, fmt.Errorf("%w: SMTP_TLS_MODE phải là none, starttls hoặc tls", ErrInvalidMessage)
	}
	if cfg.Username != "" {
		auth := gomail.SMTPAuthPlain
		if cfg.TLSMode == "none" {
			auth = gomail.SMTPAuthPlainNoEnc
		}
		opts = append(opts,
			gomail.WithSMTPAuth(auth),
			gomail.WithUsername(cfg.Username),
			gomail.WithPassword(cfg.Password),
		)
	}

	client, err := gomail.NewClient(cfg.Host, opts...)
	if err != nil {
		return nil, fmt.Errorf("khởi tạo SMTP client: %w", err)
	}
	return &SMTPMailer{cfg: cfg, client: client}, nil
}

func (s *SMTPMailer) Send(ctx context.Context, msg Message) error {
	if err := ValidateMessage(msg); err != nil {
		return err
	}
	m := gomail.NewMsg()
	if err := m.From(s.cfg.From); err != nil {
		return fmt.Errorf("địa chỉ gửi không hợp lệ: %w", err)
	}
	for _, to := range msg.To {
		if err := m.AddTo(to); err != nil {
			return fmt.Errorf("địa chỉ người nhận không hợp lệ: %w", err)
		}
	}
	if msg.ReplyTo != "" {
		if err := m.ReplyTo(msg.ReplyTo); err != nil {
			return fmt.Errorf("Reply-To không hợp lệ: %w", err)
		}
	}
	m.Subject(msg.Subject)
	if strings.TrimSpace(msg.Text) != "" {
		m.SetBodyString(gomail.TypeTextPlain, msg.Text)
		if strings.TrimSpace(msg.HTML) != "" {
			m.AddAlternativeString(gomail.TypeTextHTML, msg.HTML)
		}
	} else {
		m.SetBodyString(gomail.TypeTextHTML, msg.HTML)
	}
	if err := s.client.DialAndSendWithContext(ctx, m); err != nil {
		return fmt.Errorf("gửi email qua SMTP: %w", err)
	}
	return nil
}

var _ Mailer = (*SMTPMailer)(nil)
