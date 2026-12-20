package content

import (
	"html"
	"regexp"
	"strings"
)

var (
	blankLineSplitter = regexp.MustCompile(`\n(?:[ \t]*\n)+`)
	boldPattern       = regexp.MustCompile(`\*\*([^*\n]+)\*\*`)
	italicPattern     = regexp.MustCompile(`\*([^*\n]+)\*`)
)

// SplitDoan tách văn bản thành các Đoạn theo dòng trống, trim và bỏ Đoạn rỗng.
func SplitDoan(text string) []string {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	parts := blankLineSplitter.Split(normalized, -1)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func renderInline(raw string) string {
	// Escape toàn bộ HTML trước khi áp cú pháp Markdown nhẹ để không bao giờ có thẻ lạ.
	escaped := html.EscapeString(raw)
	escaped = boldPattern.ReplaceAllString(escaped, "<strong>$1</strong>")
	escaped = italicPattern.ReplaceAllString(escaped, "<em>$1</em>")
	return escaped
}

func isQuoteLine(line string) bool {
	return strings.HasPrefix(strings.TrimLeft(line, " \t"), ">")
}

func quoteContent(line string) string {
	trimmed := strings.TrimLeft(line, " \t")
	trimmed = strings.TrimPrefix(trimmed, ">")
	if strings.HasPrefix(trimmed, " ") {
		trimmed = trimmed[1:]
	}
	return strings.TrimSpace(trimmed)
}

// RenderMarkdown render Markdown nhẹ an toàn: chỉ **đậm**, *nghiêng*, dòng bắt đầu "> "
// (trích dẫn); mọi HTML/Word-paste bị escape thành chữ, không có link/ảnh/thẻ thô.
func RenderMarkdown(text string) string {
	blocks := SplitDoan(text)
	if len(blocks) == 0 {
		return ""
	}
	renderedBlocks := make([]string, 0, len(blocks))
	for _, block := range blocks {
		lines := strings.Split(block, "\n")
		var pieces []string
		var para []string
		var quote []string

		flushPara := func() {
			if len(para) == 0 {
				return
			}
			pieces = append(pieces, "<p>"+strings.Join(para, "<br>")+"</p>")
			para = para[:0]
		}
		flushQuote := func() {
			if len(quote) == 0 {
				return
			}
			pieces = append(pieces, "<blockquote>"+strings.Join(quote, "<br>")+"</blockquote>")
			quote = quote[:0]
		}

		for _, line := range lines {
			if isQuoteLine(line) {
				flushPara()
				quote = append(quote, renderInline(quoteContent(line)))
			} else {
				flushQuote()
				para = append(para, renderInline(line))
			}
		}
		flushPara()
		flushQuote()
		if len(pieces) > 0 {
			renderedBlocks = append(renderedBlocks, strings.Join(pieces, "\n"))
		}
	}
	return strings.Join(renderedBlocks, "\n")
}
