package mailer

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	AuthEmailXacMinhEmail          = "XacMinhEmail"
	AuthEmailDatLaiMatKhau         = "DatLaiMatKhau"
	AuthEmailThongBaoLienKetGoogle = "ThongBaoLienKetGoogle"
)

type AuthEmailData struct {
	AppBaseURL string
	Token      string
	TenHienThi string
	Email      string
}

func sanitizeGreetingName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	if strings.ContainsAny(name, "\r\n") {
		return "", fmt.Errorf("%w: tên chứa xuống dòng", ErrHeaderInjection)
	}
	return name, nil
}

func greetingLine(name string) string {
	if strings.TrimSpace(name) == "" {
		return "Xin chào,"
	}
	return "Xin chào " + name + ","
}

func buildAuthLink(baseURL, path, token string) (string, error) {
	base := strings.TrimSpace(baseURL)
	if base == "" {
		return "", fmt.Errorf("%w: thiếu AppBaseURL", ErrInvalidMessage)
	}
	if strings.ContainsAny(base, "\r\n") {
		return "", fmt.Errorf("%w: AppBaseURL chứa xuống dòng", ErrHeaderInjection)
	}
	u, err := url.Parse(base)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("%w: AppBaseURL phải là URL http/https hợp lệ", ErrInvalidMessage)
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", fmt.Errorf("%w: thiếu token", ErrInvalidMessage)
	}
	link := strings.TrimRight(base, "/") + path
	return link + "?token=" + url.QueryEscape(token), nil
}

func RenderXacMinhEmail(data AuthEmailData) (Message, error) {
	link, err := buildAuthLink(data.AppBaseURL, "/xac-minh-email", data.Token)
	if err != nil {
		return Message{}, err
	}
	name, err := sanitizeGreetingName(data.TenHienThi)
	if err != nil {
		return Message{}, err
	}
	subject := "Xác minh email tài khoản SutraApp"
	text, html, err := RenderBaseTemplate(BaseTemplateData{
		TieuDe:      subject,
		LoiChao:     greetingLine(name),
		NoiDung:     "Cảm ơn bạn đã đăng ký SutraApp. Vui lòng xác minh email bằng liên kết dưới đây. Liên kết chỉ dùng một lần và hết hạn sau 24 giờ.",
		LienKet:     link,
		NhanLienKet: "Xác minh email",
		GhiChu:      "Nếu bạn không tạo tài khoản SutraApp, hãy bỏ qua email này.",
	})
	if err != nil {
		return Message{}, err
	}
	return Message{Subject: subject, Text: text, HTML: html}, nil
}

func RenderDatLaiMatKhauEmail(data AuthEmailData) (Message, error) {
	link, err := buildAuthLink(data.AppBaseURL, "/dat-lai-mat-khau", data.Token)
	if err != nil {
		return Message{}, err
	}
	name, err := sanitizeGreetingName(data.TenHienThi)
	if err != nil {
		return Message{}, err
	}
	subject := "Đặt lại mật khẩu SutraApp"
	text, html, err := RenderBaseTemplate(BaseTemplateData{
		TieuDe:      subject,
		LoiChao:     greetingLine(name),
		NoiDung:     "Chúng tôi nhận được yêu cầu đặt lại mật khẩu tài khoản SutraApp của bạn. Nhấn liên kết dưới đây để đặt mật khẩu mới. Liên kết chỉ dùng một lần và hết hạn sau 1 giờ.",
		LienKet:     link,
		NhanLienKet: "Đặt lại mật khẩu",
		GhiChu:      "Nếu bạn không yêu cầu đặt lại mật khẩu, hãy bỏ qua email này; mật khẩu hiện tại của bạn không thay đổi.",
	})
	if err != nil {
		return Message{}, err
	}
	return Message{Subject: subject, Text: text, HTML: html}, nil
}

func RenderThongBaoLienKetGoogleEmail(data AuthEmailData) (Message, error) {
	name, err := sanitizeGreetingName(data.TenHienThi)
	if err != nil {
		return Message{}, err
	}
	email := strings.TrimSpace(data.Email)
	if email == "" {
		return Message{}, fmt.Errorf("%w: thiếu email thông báo", ErrInvalidMessage)
	}
	subject := "Tài khoản SutraApp đã được liên kết với Google"
	noiDung := "Tài khoản SutraApp dùng email " + email + " vừa được liên kết đăng nhập bằng Google. Mật khẩu cũ (nếu có) đã được vô hiệu hoá và các phiên đăng nhập cũ đã được thu hồi."
	text, html, err := RenderBaseTemplate(BaseTemplateData{
		TieuDe:  subject,
		LoiChao: greetingLine(name),
		NoiDung: noiDung,
		GhiChu:  "Nếu đây không phải là bạn, hãy liên hệ Admin SutraApp ngay.",
	})
	if err != nil {
		return Message{}, err
	}
	return Message{Subject: subject, Text: text, HTML: html}, nil
}
