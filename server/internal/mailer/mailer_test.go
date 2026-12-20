package mailer_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"sutraapp/server/internal/mailer"
)

func TestValidateMessage(t *testing.T) {
	valid := mailer.Message{
		To:      []string{"nguoidung@example.com"},
		Subject: "Xác minh email SutraApp",
		Text:    "Nội dung thuần",
		HTML:    "<p>Nội dung HTML</p>",
	}
	if err := mailer.ValidateMessage(valid); err != nil {
		t.Fatalf("message hợp lệ bị từ chối: %v", err)
	}

	cases := []struct {
		name    string
		mutate  func(*mailer.Message)
		wantErr error
	}{
		{name: "không có người nhận", mutate: func(m *mailer.Message) { m.To = nil }, wantErr: mailer.ErrInvalidMessage},
		{name: "email người nhận sai", mutate: func(m *mailer.Message) { m.To = []string{"not-an-email"} }, wantErr: mailer.ErrInvalidMessage},
		{name: "thiếu tiêu đề", mutate: func(m *mailer.Message) { m.Subject = "   " }, wantErr: mailer.ErrInvalidMessage},
		{name: "tiêu đề xuống dòng", mutate: func(m *mailer.Message) { m.Subject = "Xác minh\r\nBcc: evil@example.com" }, wantErr: mailer.ErrHeaderInjection},
		{name: "người nhận xuống dòng", mutate: func(m *mailer.Message) { m.To = []string{"a@example.com\r\nBcc: evil@example.com"} }, wantErr: mailer.ErrHeaderInjection},
		{name: "reply-to xuống dòng", mutate: func(m *mailer.Message) { m.ReplyTo = "admin@example.com\nBcc: evil@example.com" }, wantErr: mailer.ErrHeaderInjection},
		{name: "reply-to sai", mutate: func(m *mailer.Message) { m.ReplyTo = "sai-email" }, wantErr: mailer.ErrInvalidMessage},
		{name: "rỗng cả text lẫn html", mutate: func(m *mailer.Message) { m.Text = ""; m.HTML = "" }, wantErr: mailer.ErrInvalidMessage},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := valid
			msg.To = append([]string(nil), valid.To...)
			tc.mutate(&msg)
			err := mailer.ValidateMessage(msg)
			if err == nil {
				t.Fatal("ValidateMessage phải trả lỗi")
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, muốn errors.Is(%v)", err, tc.wantErr)
			}
		})
	}
}

func TestLogMailerMasksBodyAndLogsMetadata(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	m := mailer.NewLogMailer(logger)

	msg := mailer.Message{
		To:      []string{"nguoidung@example.com"},
		Subject: "Xác minh email SutraApp",
		Text:    "Mã bí mật raw-token-123456",
		HTML:    "<p>raw-token-123456</p>",
	}
	if err := m.Send(context.Background(), msg); err != nil {
		t.Fatalf("LogMailer.Send lỗi: %v", err)
	}
	logged := buf.String()
	if !strings.Contains(logged, "nguoidung@example.com") || !strings.Contains(logged, "Xác minh email SutraApp") {
		t.Fatalf("log thiếu metadata người nhận/tiêu đề: %s", logged)
	}
	if strings.Contains(logged, "raw-token-123456") {
		t.Fatalf("LogMailer không được log nội dung/token: %s", logged)
	}
}

func TestSMTPMailerConfigValidation(t *testing.T) {
	valid := mailer.SMTPConfig{
		Host:    "127.0.0.1",
		Port:    1,
		From:    "SutraApp <no-reply@sutraapp.local>",
		TLSMode: "none",
		Timeout: 200 * time.Millisecond,
	}
	if _, err := mailer.NewSMTPMailer(valid); err != nil {
		t.Fatalf("config hợp lệ bị từ chối: %v", err)
	}
	for _, tls := range []string{"starttls", "tls"} {
		cfg := valid
		cfg.TLSMode = tls
		if _, err := mailer.NewSMTPMailer(cfg); err != nil {
			t.Errorf("TLS mode %q bị từ chối: %v", tls, err)
		}
	}

	cases := []struct {
		name   string
		mutate func(*mailer.SMTPConfig)
	}{
		{name: "thiếu host", mutate: func(c *mailer.SMTPConfig) { c.Host = "" }},
		{name: "port sai", mutate: func(c *mailer.SMTPConfig) { c.Port = 70000 }},
		{name: "thiếu from", mutate: func(c *mailer.SMTPConfig) { c.From = "" }},
		{name: "from sai", mutate: func(c *mailer.SMTPConfig) { c.From = "bad" }},
		{name: "from xuống dòng", mutate: func(c *mailer.SMTPConfig) { c.From = "a@b.c\r\nX: y" }},
		{name: "tls mode sai", mutate: func(c *mailer.SMTPConfig) { c.TLSMode = "ssl" }},
		{name: "timeout âm", mutate: func(c *mailer.SMTPConfig) { c.Timeout = -time.Second }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := valid
			tc.mutate(&cfg)
			if _, err := mailer.NewSMTPMailer(cfg); err == nil {
				t.Fatal("NewSMTPMailer phải trả lỗi")
			}
		})
	}
}

func TestSMTPMailerRejectsHeaderInjectionBeforeDial(t *testing.T) {
	m, err := mailer.NewSMTPMailer(mailer.SMTPConfig{
		Host:    "127.0.0.1",
		Port:    1,
		From:    "SutraApp <no-reply@sutraapp.local>",
		TLSMode: "none",
		Timeout: 200 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewSMTPMailer lỗi: %v", err)
	}
	err = m.Send(context.Background(), mailer.Message{
		To:      []string{"nguoidung@example.com"},
		Subject: "Chủ đề\r\nBcc: evil@example.com",
		Text:    "x",
	})
	if !errors.Is(err, mailer.ErrHeaderInjection) {
		t.Fatalf("err = %v, muốn ErrHeaderInjection", err)
	}
}

func TestSMTPMailerSendUnreachableHostReturnsError(t *testing.T) {
	m, err := mailer.NewSMTPMailer(mailer.SMTPConfig{
		Host:    "127.0.0.1",
		Port:    1,
		From:    "SutraApp <no-reply@sutraapp.local>",
		TLSMode: "none",
		Timeout: 300 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewSMTPMailer lỗi: %v", err)
	}
	err = m.Send(context.Background(), mailer.Message{
		To:      []string{"nguoidung@example.com"},
		Subject: "Xác minh email",
		Text:    "Nội dung",
		HTML:    "<p>Nội dung</p>",
	})
	if err == nil {
		t.Fatal("Send tới host không kết nối được phải trả lỗi")
	}
	if errors.Is(err, mailer.ErrHeaderInjection) || errors.Is(err, mailer.ErrInvalidMessage) {
		t.Fatalf("lỗi mạng không được là lỗi validate: %v", err)
	}
}

func TestRenderBaseTemplate(t *testing.T) {
	data := mailer.BaseTemplateData{
		TieuDe:      "Xác minh email <SutraApp>",
		LoiChao:     "Xin chào bạn,",
		NoiDung:     "Nhấn vào liên kết bên dưới để xác minh email của bạn.",
		LienKet:     "https://sutraapp.local/xac-minh-email?token=abc&next=1",
		NhanLienKet: "Xác minh email",
		GhiChu:      "Liên kết hết hạn sau 24 giờ.",
	}
	text, html, err := mailer.RenderBaseTemplate(data)
	if err != nil {
		t.Fatalf("RenderBaseTemplate lỗi: %v", err)
	}
	for _, want := range []string{data.TieuDe, data.LoiChao, data.NoiDung, data.LienKet, data.NhanLienKet, data.GhiChu, "SutraApp"} {
		if !strings.Contains(text, want) {
			t.Errorf("text thiếu %q:\n%s", want, text)
		}
	}
	if !strings.Contains(html, "Xác minh email &lt;SutraApp&gt;") {
		t.Errorf("HTML phải escape tiêu đề: %s", html)
	}
	if strings.Contains(html, "<SutraApp>") {
		t.Errorf("HTML không được chứa thẻ thô: %s", html)
	}
	if !strings.Contains(html, `href="https://sutraapp.local/xac-minh-email?token=abc&amp;next=1"`) {
		t.Errorf("HTML phải escape URL trong href: %s", html)
	}
	if !strings.Contains(html, "Xác minh email") || !strings.Contains(html, "Liên kết hết hạn sau 24 giờ.") {
		t.Errorf("HTML thiếu nội dung: %s", html)
	}

	bad := data
	bad.TieuDe = ""
	if _, _, err := mailer.RenderBaseTemplate(bad); err == nil {
		t.Error("thiếu TieuDe phải lỗi")
	}
	bad = data
	bad.LienKet = ""
	if _, _, err := mailer.RenderBaseTemplate(bad); err == nil {
		t.Error("thiếu LienKet khi có NhanLienKet phải lỗi")
	}
	bad = data
	bad.LienKet = "https://x\r\nBcc: e@x.y"
	if _, _, err := mailer.RenderBaseTemplate(bad); err == nil {
		t.Error("LienKet chứa CRLF phải lỗi")
	}
}
