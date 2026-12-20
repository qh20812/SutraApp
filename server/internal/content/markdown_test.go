package content_test

import (
	"reflect"
	"strings"
	"testing"

	"sutraapp/server/internal/content"
)

func TestSplitDoan(t *testing.T) {
	input := "  Đoạn một.\n\nĐoạn hai.\r\n\r\n\r\n  Đoạn ba.\n  "
	got := content.SplitDoan(input)
	want := []string{"Đoạn một.", "Đoạn hai.", "Đoạn ba."}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SplitDoan = %#v, muốn %#v", got, want)
	}

	// Dòng đơn trong cùng Đoạn giữ nguyên (không tách theo \n).
	got = content.SplitDoan("dòng 1\ndòng 2\n\n\n")
	if !reflect.DeepEqual(got, []string{"dòng 1\ndòng 2"}) {
		t.Fatalf("SplitDoan dòng đơn = %#v", got)
	}
	for _, empty := range []string{"", "   \n\t\n  ", "\r\n\r\n"} {
		if got := content.SplitDoan(empty); len(got) != 0 {
			t.Errorf("SplitDoan(%q) = %#v, muốn rỗng", empty, got)
		}
	}
}

func TestRenderMarkdownBoldItalicAndQuote(t *testing.T) {
	got := content.RenderMarkdown("**đậm** và *nghiêng*")
	want := "<p><strong>đậm</strong> và <em>nghiêng</em></p>"
	if got != want {
		t.Fatalf("RenderMarkdown = %q, muốn %q", got, want)
	}

	got = content.RenderMarkdown("> Lời dạy một\n> dòng hai")
	want = "<blockquote>Lời dạy một<br>dòng hai</blockquote>"
	if got != want {
		t.Fatalf("RenderMarkdown quote = %q, muốn %q", got, want)
	}

	got = content.RenderMarkdown("Đoạn một\n\nĐoạn hai\nvới xuống dòng")
	want = "<p>Đoạn một</p>\n<p>Đoạn hai<br>với xuống dòng</p>"
	if got != want {
		t.Fatalf("RenderMarkdown nhiều đoạn = %q, muốn %q", got, want)
	}

	got = content.RenderMarkdown("Trước\n> Trích dẫn\nSau")
	want = "<p>Trước</p>\n<blockquote>Trích dẫn</blockquote>\n<p>Sau</p>"
	if got != want {
		t.Fatalf("RenderMarkdown trích giữa = %q, muốn %q", got, want)
	}
}

func TestRenderMarkdownEscapesHTMLAndWordPaste(t *testing.T) {
	cases := []struct {
		name        string
		input       string
		mustHave    []string
		mustNotHave []string
	}{
		{
			name:        "script bị escape",
			input:       `<script>alert("x")</script>`,
			mustHave:    []string{"&lt;script&gt;", "alert(&#34;x&#34;)", "&lt;/script&gt;"},
			mustNotHave: []string{"<script>", "</script>"},
		},
		{
			name:        "thẻ HTML trong đậm bị escape",
			input:       `**<b onclick="evil()">đậm</b>**`,
			mustHave:    []string{"<strong>&lt;b onclick=&#34;evil()&#34;&gt;đậm&lt;/b&gt;</strong>"},
			mustNotHave: []string{"<b ", "<b>", "onclick=\"evil()\""},
		},
		{
			name:        "dán từ Word giữ nguyên dạng chữ escape",
			input:       `<span style="color:red;font-weight:bold">Chữ dán</span>`,
			mustHave:    []string{"&lt;span style=", "&gt;Chữ dán&lt;/span&gt;"},
			mustNotHave: []string{"<span", "<style"},
		},
		{
			name:        "ký tự đặc biệt",
			input:       `5 < 6 & 7 > 3`,
			mustHave:    []string{"5 &lt; 6 &amp; 7 &gt; 3"},
			mustNotHave: []string{"< 6", "> 3"},
		},
		{
			name:        "link và ảnh markdown không được chuyển thành thẻ",
			input:       `[bấm](https://evil.example) ![ảnh](x.png)`,
			mustHave:    []string{"[bấm](https://evil.example)", "![ảnh](x.png)"},
			mustNotHave: []string{"<a ", "<img", "href=", "src="},
		},
		{
			name:        "bold giả trong thuộc tính bị escape",
			input:       `<img src=x onerror=alert(1)> *nghiêng*`,
			mustHave:    []string{"&lt;img src=x onerror=alert(1)&gt;", "<em>nghiêng</em>"},
			mustNotHave: []string{"<img "},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := content.RenderMarkdown(tc.input)
			if !strings.HasPrefix(got, "<p>") || !strings.HasSuffix(got, "</p>") {
				t.Errorf("kết quả phải là đoạn <p>: %q", got)
			}
			for _, s := range tc.mustHave {
				if !strings.Contains(got, s) {
					t.Errorf("thiếu %q trong %q", s, got)
				}
			}
			for _, s := range tc.mustNotHave {
				if strings.Contains(got, s) {
					t.Errorf("không được chứa %q trong %q", s, got)
				}
			}
			// Chỉ cho phép các thẻ do code sinh ra.
			allowed := strings.NewReplacer("<p>", "", "</p>", "", "<br>", "", "<blockquote>", "", "</blockquote>", "", "<strong>", "", "</strong>", "", "<em>", "", "</em>", "")
			if strings.Contains(allowed.Replace(got), "<") {
				t.Errorf("còn thẻ lạ trong kết quả: %q", got)
			}
		})
	}
}

func TestRenderMarkdownEmpty(t *testing.T) {
	if got := content.RenderMarkdown(""); got != "" {
		t.Fatalf("RenderMarkdown rỗng = %q", got)
	}
	if got := content.RenderMarkdown("   \n\n "); got != "" {
		t.Fatalf("RenderMarkdown toàn khoảng trắng = %q", got)
	}
}
