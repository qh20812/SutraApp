package mailer

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
)

// BaseTemplateData là dữ liệu cho khung email giao dịch tiếng Việt dùng chung.
type BaseTemplateData struct {
	TieuDe      string
	LoiChao     string
	NoiDung     string
	LienKet     string
	NhanLienKet string
	GhiChu      string
}

var baseHTMLTemplate = template.Must(template.New("base_email").Parse(`<!doctype html>
<html lang="vi">
<head><meta charset="utf-8"><title>{{.TieuDe}}</title></head>
<body style="margin:0;padding:24px;background:#F1E8D8;color:#231A12;font-family:Arial,Helvetica,sans-serif;">
  <div style="max-width:560px;margin:0 auto;padding:28px;background:#F7F1E3;border-radius:20px;">
    <h1 style="margin:0 0 16px;font-size:22px;line-height:1.3;color:#231A12;">{{.TieuDe}}</h1>
    {{if .LoiChao}}<p style="margin:0 0 12px;font-size:16px;line-height:1.6;">{{.LoiChao}}</p>{{end}}
    <p style="margin:0 0 20px;font-size:16px;line-height:1.65;white-space:pre-line;">{{.NoiDung}}</p>
    {{if .LienKet}}<p style="margin:0 0 20px;"><a href="{{.LienKet}}" style="display:inline-block;padding:12px 20px;border-radius:12px;background:#7A4A16;color:#F7F1E3;text-decoration:none;font-weight:bold;">{{.NhanLienKet}}</a></p>{{end}}
    {{if .GhiChu}}<p style="margin:0 0 20px;font-size:14px;line-height:1.6;color:#5A4A3A;">{{.GhiChu}}</p>{{end}}
    <hr style="border:none;border-top:1px solid #D8C8AE;margin:24px 0 12px;">
    <p style="margin:0;font-size:13px;color:#5A4A3A;">SutraApp</p>
  </div>
</body>
</html>`))

// RenderBaseTemplate trả (text thuần, HTML đã escape an toàn) cho email tiếng Việt.
func RenderBaseTemplate(data BaseTemplateData) (string, string, error) {
	data.TieuDe = strings.TrimSpace(data.TieuDe)
	data.LoiChao = strings.TrimSpace(data.LoiChao)
	data.NhanLienKet = strings.TrimSpace(data.NhanLienKet)
	data.LienKet = strings.TrimSpace(data.LienKet)

	if data.TieuDe == "" {
		return "", "", fmt.Errorf("%w: thiếu tiêu đề template", ErrInvalidMessage)
	}
	if strings.ContainsAny(data.TieuDe, "\r\n") {
		return "", "", fmt.Errorf("%w: tiêu đề template chứa xuống dòng", ErrHeaderInjection)
	}
	if (data.LienKet == "") != (data.NhanLienKet == "") {
		return "", "", fmt.Errorf("%w: cần cả liên kết và nhãn liên kết", ErrInvalidMessage)
	}
	if strings.ContainsAny(data.LienKet, "\r\n") || strings.ContainsAny(data.NhanLienKet, "\r\n") {
		return "", "", fmt.Errorf("%w: liên kết template chứa xuống dòng", ErrHeaderInjection)
	}
	if strings.ContainsAny(data.LoiChao, "\r\n") {
		return "", "", fmt.Errorf("%w: lời chào chứa xuống dòng", ErrHeaderInjection)
	}

	var text strings.Builder
	text.WriteString(data.TieuDe)
	text.WriteString("\n\n")
	if data.LoiChao != "" {
		text.WriteString(data.LoiChao)
		text.WriteString("\n\n")
	}
	text.WriteString(strings.TrimSpace(data.NoiDung))
	text.WriteString("\n")
	if data.LienKet != "" {
		text.WriteString("\n")
		text.WriteString(data.NhanLienKet)
		text.WriteString(": ")
		text.WriteString(data.LienKet)
		text.WriteString("\n")
	}
	if ghiChu := strings.TrimSpace(data.GhiChu); ghiChu != "" {
		text.WriteString("\n")
		text.WriteString(ghiChu)
		text.WriteString("\n")
	}
	text.WriteString("\nTrân trọng,\nSutraApp\n")

	view := struct {
		TieuDe      string
		LoiChao     string
		NoiDung     string
		LienKet     string
		NhanLienKet string
		GhiChu      string
	}{
		TieuDe:      data.TieuDe,
		LoiChao:     data.LoiChao,
		NoiDung:     strings.TrimSpace(data.NoiDung),
		LienKet:     data.LienKet,
		NhanLienKet: data.NhanLienKet,
		GhiChu:      strings.TrimSpace(data.GhiChu),
	}
	var htmlBuf bytes.Buffer
	if err := baseHTMLTemplate.Execute(&htmlBuf, view); err != nil {
		return "", "", fmt.Errorf("render HTML email: %w", err)
	}
	return text.String(), htmlBuf.String(), nil
}
