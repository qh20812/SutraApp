package mailer_test

import (
	"errors"
	"net/url"
	"strings"
	"testing"

	"sutraapp/server/internal/mailer"
)

func extractTokenFromText(t *testing.T, text, marker string) string {
	t.Helper()
	idx := strings.Index(text, marker)
	if idx < 0 {
		t.Fatalf("text không chứa %q: %s", marker, text)
	}
	rest := text[idx+len(marker):]
	end := strings.IndexAny(rest, "\r\n \t\"<")
	if end >= 0 {
		rest = rest[:end]
	}
	return rest
}

func TestRenderAuthEmailTemplatesAndEscaping(t *testing.T) {
	// 1. Xác minh email: link đúng, nội dung tiếng Việt, escape tên người dùng trong HTML.
	token := "raw_token-abc_123"
	msg, err := mailer.RenderXacMinhEmail(mailer.AuthEmailData{
		AppBaseURL: "https://app.test/",
		Token:      token,
		TenHienThi: "Nguyễn <script>alert(1)</script>",
	})
	if err != nil {
		t.Fatalf("RenderXacMinhEmail lỗi: %v", err)
	}
	if msg.Subject == "" || !strings.Contains(msg.Subject, "SutraApp") {
		t.Errorf("subject xác minh = %q", msg.Subject)
	}
	wantLink := "https://app.test/xac-minh-email?token=" + url.QueryEscape(token)
	if !strings.Contains(msg.Text, wantLink) {
		t.Errorf("text xác minh thiếu link đúng: %s", msg.Text)
	}
	if !strings.Contains(msg.Text, "24 giờ") || !strings.Contains(msg.Text, "Xin chào Nguyễn") {
		t.Errorf("text xác minh thiếu nội dung/lời chào: %s", msg.Text)
	}
	if !strings.Contains(msg.HTML, `href="`+wantLink+`"`) {
		t.Errorf("HTML xác minh thiếu link: %s", msg.HTML)
	}
	if strings.Contains(msg.HTML, "<script>") || !strings.Contains(msg.HTML, "&lt;script&gt;") {
		t.Errorf("HTML phải escape tên người dùng: %s", msg.HTML)
	}
	msg.To = []string{"nguoidung@example.com"}
	if err := mailer.ValidateMessage(msg); err != nil {
		t.Errorf("message xác minh không hợp lệ: %v", err)
	}

	// 2. Đặt lại mật khẩu: link đúng, nêu hạn 1 giờ và dùng một lần; token có ký tự đặc biệt được URL-encode.
	resetToken := "a&b c"
	resetMsg, err := mailer.RenderDatLaiMatKhauEmail(mailer.AuthEmailData{
		AppBaseURL: "https://app.test",
		Token:      resetToken,
		TenHienThi: "  Trần   An  ",
	})
	if err != nil {
		t.Fatalf("RenderDatLaiMatKhauEmail lỗi: %v", err)
	}
	resetLink := "https://app.test/dat-lai-mat-khau?token=" + url.QueryEscape(resetToken)
	if !strings.Contains(resetMsg.Text, resetLink) || !strings.Contains(resetMsg.HTML, "token=a%26b") || strings.Contains(resetMsg.HTML, "token=a&b") {
		t.Errorf("link reset sai/không escape: text=%s html=%s", resetMsg.Text, resetMsg.HTML)
	}
	if !strings.Contains(resetMsg.Text, "1 giờ") || !strings.Contains(resetMsg.Text, "một lần") {
		t.Errorf("text reset thiếu hạn/một lần: %s", resetMsg.Text)
	}
	if strings.ContainsAny(resetMsg.Subject, "\r\n") || !strings.Contains(resetMsg.Subject, "mật khẩu") {
		t.Errorf("subject reset sai: %q", resetMsg.Subject)
	}
	resetMsg.To = []string{"nguoidung@example.com"}
	if err := mailer.ValidateMessage(resetMsg); err != nil {
		t.Errorf("message reset không hợp lệ: %v", err)
	}

	// 3. Thông báo liên kết Google: không cần link/token, có email và cảnh báo; escape HTML.
	notifyMsg, err := mailer.RenderThongBaoLienKetGoogleEmail(mailer.AuthEmailData{
		TenHienThi: "Minh <b>",
		Email:      "lienket@example.com",
	})
	if err != nil {
		t.Fatalf("RenderThongBaoLienKetGoogleEmail lỗi: %v", err)
	}
	if !strings.Contains(notifyMsg.Subject, "Google") {
		t.Errorf("subject thông báo Google = %q", notifyMsg.Subject)
	}
	if !strings.Contains(notifyMsg.Text, "lienket@example.com") || !strings.Contains(notifyMsg.Text, "thu hồi") {
		t.Errorf("text thông báo thiếu email/cảnh báo: %s", notifyMsg.Text)
	}
	if strings.Contains(notifyMsg.HTML, "<b>") || !strings.Contains(notifyMsg.HTML, "&lt;b&gt;") {
		t.Errorf("HTML thông báo phải escape tên: %s", notifyMsg.HTML)
	}
	if strings.Contains(notifyMsg.Text, "http") || strings.Contains(notifyMsg.HTML, "href=") {
		t.Errorf("thông báo liên kết Google không cần link: %s", notifyMsg.Text)
	}
	notifyMsg.To = []string{"lienket@example.com"}
	if err := mailer.ValidateMessage(notifyMsg); err != nil {
		t.Errorf("message thông báo không hợp lệ: %v", err)
	}
}

func TestRenderAuthEmailRejectsInvalidInputs(t *testing.T) {
	if _, err := mailer.RenderXacMinhEmail(mailer.AuthEmailData{AppBaseURL: "https://app.test", Token: " "}); err == nil {
		t.Error("thiếu token xác minh phải lỗi")
	}
	if _, err := mailer.RenderDatLaiMatKhauEmail(mailer.AuthEmailData{AppBaseURL: "", Token: "tok"}); err == nil {
		t.Error("thiếu AppBaseURL reset phải lỗi")
	}
	if _, err := mailer.RenderXacMinhEmail(mailer.AuthEmailData{AppBaseURL: "https://app.test\r\nBcc: evil@example.com", Token: "tok"}); err == nil {
		t.Error("AppBaseURL chứa CRLF phải bị từ chối")
	}
	if _, err := mailer.RenderXacMinhEmail(mailer.AuthEmailData{AppBaseURL: "javascript:alert(1)", Token: "tok"}); err == nil {
		t.Error("AppBaseURL không phải http/https phải bị từ chối")
	}
	if _, err := mailer.RenderDatLaiMatKhauEmail(mailer.AuthEmailData{AppBaseURL: "https://app.test", Token: "tok\nBcc: x@y.com"}); err != nil {
		// Token có xuống dòng được escape thành %0A trong query, không chèn header.
		// Nếu implementation từ chối cũng chấp nhận; nếu render thành công phải không chứa raw newline trong link.
		if !errors.Is(err, mailer.ErrHeaderInjection) && !errors.Is(err, mailer.ErrInvalidMessage) {
			t.Errorf("token xuống dòng err lạ: %v", err)
		}
	}
}
