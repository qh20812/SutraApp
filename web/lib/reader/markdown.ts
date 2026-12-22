function escapeHtml(raw: string): string {
  return raw
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function renderInline(raw: string): string {
  const escaped = escapeHtml(raw);
  return escaped
    .replace(/\*\*([^*\n]+)\*\*/g, "<strong>$1</strong>")
    .replace(/\*([^*\n]+)\*/g, "<em>$1</em>");
}

/**
 * Render Markdown nhẹ an toàn (cùng quy ước server): **đậm**, *nghiêng*, dòng "> " trích dẫn.
 * Mọi HTML bị escape trước khi áp cú pháp, không bao giờ chèn thẻ thô từ nội dung.
 */
export function renderMarkdownLight(text: string): string {
  const normalized = text.replace(/\r\n/g, "\n").replace(/\r/g, "\n");
  const blocks = normalized.split(/\n[ \t]*\n+/).filter((b) => b.trim() !== "");
  const rendered: string[] = [];
  for (const rawBlock of blocks) {
    // Giữ khoảng trắng đầu/cuối (cần khi Đoạn dài được cắt thành nhiều phần) — chỉ bỏ dòng trống.
    const block = rawBlock.replace(/^\n+|\n+$/g, "");
    const lines = block.split("\n");
    const parts: string[] = [];
    let para: string[] = [];
    let quote: string[] = [];
    const flushPara = () => {
      if (para.length === 0) return;
      parts.push(`<p>${para.map(renderInline).join("<br>")}</p>`);
      para = [];
    };
    const flushQuote = () => {
      if (quote.length === 0) return;
      parts.push(`<blockquote><p>${quote.map((l) => renderInline(l)).join("<br>")}</p></blockquote>`);
      quote = [];
    };
    for (const line of lines) {
      const left = line.replace(/^[ \t]+/, "");
      if (left.startsWith(">")) {
        flushPara();
        let quoted = left.slice(1);
        if (quoted.startsWith(" ")) quoted = quoted.slice(1);
        quote.push(quoted.trim());
      } else {
        flushQuote();
        para.push(line);
      }
    }
    flushPara();
    flushQuote();
    if (parts.length > 0) rendered.push(parts.join(""));
  }
  return rendered.join("");
}

export function plainTextFromMarkdown(text: string): string {
  const normalized = text.replace(/\r\n/g, "\n").replace(/\r/g, "\n");
  return normalized
    .split(/\n[ \t]*\n+/)
    .map((block) =>
      block
        .split("\n")
        .map((line) => line.replace(/^[ \t]*>[ \t]?/, ""))
        .join(" ")
    )
    .join(" ")
    .replace(/\*\*([^*]+)\*\*/g, "$1")
    .replace(/\*([^*]+)\*/g, "$1")
    .replace(/\s+/g, " ")
    .trim();
}
