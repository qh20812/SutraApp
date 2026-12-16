# 01 — Meilisearch và tiếng Việt cho SutraApp

> **Ngày điều tra:** 2026-12-17.
> **Phiên bản nguồn tại thời điểm điều tra:** Meilisearch **v1.60.1** (công bố 2026-12-10, [GitHub Releases](https://github.com/meilisearch/meilisearch/releases/tag/v1.60.1)); tài liệu Meilisearch hiện hành, OpenAPI ghi `version: 1.60.1`; `meilisearch-go` **v0.37.0** (2026-11-10, [GitHub Releases](https://github.com/meilisearch/meilisearch-go/releases/tag/v0.37.0), [Go module proxy](https://proxy.golang.org/github.com/meilisearch/meilisearch-go/@latest)); `charabia` nhánh `main` (Cargo `0.10.0`, [Cargo.toml](https://github.com/meilisearch/charabia/blob/main/charabia/Cargo.toml)); `golang.org/x/text` **v0.45.0** (2026-12-09, [Go module proxy](https://proxy.golang.org/golang.org/x/text/@latest)).
> **Nguyên tắc nguồn:** chỉ dùng tài liệu chính thức, mã nguồn và module chính thức. Chỗ nào chưa kiểm chứng được bằng nguồn sơ cấp hoặc chưa chạy thử thì ghi rõ **“Chưa xác minh”**.

---

## 1. Ràng buộc liên quan từ ADR và GLOSSARY

Các ràng buộc dưới đây là đầu vào bắt buộc cho thiết kế tìm kiếm; không đề xuất nào trong tài liệu này được phép mâu thuẫn với chúng.

- **ADR 0001 — chỉ tiếng Việt:** mỗi Kinh là một văn bản tiếng Việt duy nhất; không có thực thể Bản dịch, không có trường ngôn ngữ, không thêm tên Pali/Hán vào nội dung hay đầu đề; chuẩn hoá bỏ dấu chỉ cần xử lý tiếng Việt. Không cần bẻ từ chữ Hán hay xử lý dấu Pali. ([ADR 0001](../adr/0001-chi-tieng-viet-khong-tang-ban-dich.md))
- **ADR 0002 — Meilisearch sidecar:** MongoDB là nguồn sự thật; đồng bộ **một chiều** sang Meilisearch chạy chung Docker Compose; index là dữ liệu phái sinh có thể rebuild từ MongoDB, không cần backup riêng; **chỉ nội dung Xuất bản** được index; chuẩn hoá bỏ dấu + viết thường **cả khi index lẫn trước khi truy vấn**; khi Meilisearch lỗi, tìm kiếm báo lỗi thân thiện còn phần đọc vẫn chạy; integration test phải kiểm cả đồng bộ Meilisearch; đồng bộ khi Admin xuất bản, lưu trữ, xoá, sửa nội dung (Kinh, Phẩm, Đoạn, Truyện — và theo ADR 0003 là cả Thần chú) và khi index trống lúc khởi động. ([ADR 0002](../adr/0002-meilisearch-ngoai-mongodb.md))
- **ADR 0003 — ba loại nội dung:** Kinh, Truyện, Thần chú. Thần chú không chia Phẩm/Đoạn, không có Tiến độ đọc/Highlight/Ghi chú, nhưng là đối tượng của tìm kiếm; kết quả tìm kiếm gom **3 nhóm Kinh / Truyện / Thần chú**, chỉ gồm nội dung Xuất bản. ([ADR 0003](../adr/0003-than-chu-la-loai-noi-dung-rieng.md))
- **ADR 0006 — Hệ phái và bố cục Nam tông:** Hệ phái gắn cho Bộ, Kinh thừa hưởng; Truyện và Thần chú không mang Hệ phái. Ba mẫu trình bày: Đại thừa (`Bộ → Kinh → Phẩm → Đoạn`), Nam tông — Kinh rời (cây **Nhóm kinh** nhiều cấp tùy chọn giữa Bộ và Kinh; trong Kinh có **Tụng phẩm** tùy chọn hoặc một mục **Toàn văn** ẩn nhãn; **Nhãn số kinh** có thể ghi đè), Nam tông — Tiểu Bộ (như Đại thừa, thêm dòng “TIỂU BỘ KINH”). URL `/kinh/{slug}` và `/kinh/{slug}/{muc-slug}` (`muc-slug` là Phẩm hoặc Tụng phẩm). Tìm kiếm vẫn trả **kết quả phẳng theo Kinh** kèm ngữ cảnh `Bộ • nhóm… • Nhãn số kinh` và trích đoạn tô đậm. ([ADR 0006](../adr/0006-he-phai-va-bo-cuc-kinh-dien-nam-tong.md))
- **ADR 0004 / ADR 0005 — Đoạn và định dạng:** thân bài lưu Markdown nhẹ (đậm/nghiêng/trích dẫn), không HTML tự do; mỗi Đoạn tách bằng dòng trống; thao tác “tìm kiếm/mục lục mở đúng trang chứa Đoạn”, hoạt động ở cả chế độ Cuộn và Sách. ([ADR 0004](../adr/0004-trinh-doc-hai-che-do-cuon-va-sach-lat-trang.md), [ADR 0005](../adr/0005-dinh-dang-trang-doc-tu-form-cau-truc.md))
- **ADR 0007 — Hỏi SutraApp giai đoạn 2:** vector embedding lưu trong MongoDB, không phụ thuộc Meilisearch; Meilisearch phục vụ tìm kiếm từ khoá ở MVP. ([ADR 0007](../adr/0007-tro-ly-ai-hoi-sutraapp-rag.md))
- **Thuật ngữ (GLOSSARY):** dùng đúng **Hệ phái**, **Bộ**, **Nhóm kinh**, **Kinh**, **Phẩm**, **Tụng phẩm**, **Toàn văn**, **Nhãn số phẩm**, **Nhãn số kinh**, **Đoạn**, **Truyện**, **Chủ đề** (chỉ Truyện), **Tag** (chỉ Kinh/Thần chú), **Thần chú**, **Loại chú** (Thần chú, Đà-la-ni, Chân ngôn), **Lời chú**, **Số lần gợi ý**, **Nháp**, **Xuất bản**, **Lưu trữ**, **Admin**. Không gọi Phẩm/Tụng phẩm là “chương”, không gọi Đoạn là “câu”, không gọi Thần chú là “mantra/mật chú”. ([GLOSSARY](../../GLOSSARY.md))

---

## 2. Phát hiện chính (có trích dẫn nguồn sơ cấp)

### 2.1. Phiên bản hiện hành và tương thích

- Meilisearch bản ổn định mới nhất tại ngày điều tra là **v1.60.1** (2026-12-10), phát hành sau v1.60.0 (2026-12-07). ([GitHub Releases](https://github.com/meilisearch/meilisearch/releases/tag/v1.60.1))
- SDK Go chính thức `github.com/meilisearch/meilisearch-go` mới nhất là **v0.37.0** (2026-11-10); SDK đã chuyển sang API có `context.Context` (ví dụ `client.Index("movies").AddDocuments(ctx, docs, opts)`, `client.WaitForTask(ctx, taskUID, interval)`) và dùng hàm khởi tạo `meilisearch.New(host, meilisearch.WithAPIKey(...))`. ([README v0.37.0](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/README.md), [meilisearch.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/meilisearch.go), [index_interface.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/index_interface.go), [quick start Go](https://www.meilisearch.com/docs/getting_started/sdks/go))
- Go module `golang.org/x/text` mới nhất là **v0.45.0** (2026-12-09). ([Go module proxy](https://proxy.golang.org/golang.org/x/text/@latest))

### 2.2. Meilisearch xử lý dấu tiếng Việt và chữ hoa thế nào?

**Trả lời ngắn: có, Meilisearch tự bỏ dấu và viết thường đối với chữ Latin (trong đó có tiếng Việt) ở cả lúc index lẫn lúc truy vấn, không cần cấu hình thêm.**

Bằng chứng từ tài liệu và mã nguồn:

1. **Tài liệu chính thức — Language:** bảng ngôn ngữ ghi rõ nhóm **Latin** (English, French, Spanish, Italian, Portuguese, etc.) có bước normalisation: *“Decomposition, lowercase, nonspacing-marks removal”*. Ngôn ngữ không có trong bảng vẫn dùng pipeline Latin mặc định nếu dùng khoảng trắng ngăn từ — tiếng Việt thuộc trường hợp này. ([Language](https://www.meilisearch.com/docs/resources/help/language))
2. **Tài liệu chính thức — Tokenization:** Meilisearch dùng `charabia` để bẻ từ; pipeline mặc định dành cho ngôn ngữ tách từ bằng khoảng trắng. ([Tokenization](https://www.meilisearch.com/docs/capabilities/indexing/advanced/tokenization))
3. **Tài liệu API Search (v1.60.1):** mô tả tham số `q`: *“Meilisearch only considers the first ten words; terms are normalized (lowercase, accents ignored).”* Nghĩa là phía truy vấn cũng được chuẩn hoá viết thường và bỏ dấu, và **chỉ 10 từ đầu của truy vấn được xét**. ([Search with POST](https://www.meilisearch.com/docs/reference/api/search/search-with-post))
4. **Tài liệu typo tolerance:** bảng *Language-aware tokenization* ghi *“All Latin scripts — Lowercase, decompose accents, remove diacritics — `café` and `cafe` are the same token”*, và giải thích ưu điểm là không tốn ngân sách typo cho khác biệt dấu. ([Typo tolerance vs fuzzy search](https://www.meilisearch.com/docs/resources/internals/typo_tolerance))
5. **Mã nguồn `charabia` (thư viện tokenizer của Meilisearch):**
   - `NORMALIZERS` (không mất mát) chạy `CompatibilityDecompositionNormalizer` (Unicode **NFKD**) và `Classifier`; `LOSSY_NORMALIZERS` chạy `LowercaseNormalizer`, `NonspacingMarkNormalizer`, `VietnameseNormalizer` (khi bật feature `vietnamese`). ([normalizer/mod.rs](https://github.com/meilisearch/charabia/blob/main/charabia/src/normalizer/mod.rs))
   - `CompatibilityDecompositionNormalizer` dùng Unicode Normalization Form KD (NFKD). ([compatibility_decomposition.rs](https://github.com/meilisearch/charabia/blob/main/charabia/src/normalizer/compatibility_decomposition.rs))
   - `LowercaseNormalizer` chuyển chữ hoa thành chữ thường cho Latin/Cyrillic/Greek/Georgian/Armenian. ([lowercase.rs](https://github.com/meilisearch/charabia/blob/main/charabia/src/normalizer/lowercase.rs))
   - `NonspacingMarkNormalizer` xoá các ký tự nonspacing mark (`Mn`, tức dấu kết hợp sau NFKD) với Hebrew/Thai/Arabic/Latin/Greek. ([nonspacing_mark.rs](https://github.com/meilisearch/charabia/blob/main/charabia/src/normalizer/nonspacing_mark.rs))
   - `VietnameseNormalizer` ánh xạ `'Ð' | 'Đ' | 'đ' | 'ð'` → `"d"` vì NFKD không tách được chữ `đ`. ([vietnamese.rs](https://github.com/meilisearch/charabia/blob/main/charabia/src/normalizer/vietnamese.rs))
   - `TokenizerBuilder::default()` dùng `DEFAULT_NORMALIZER_OPTION` với `lossy: true`, nghĩa là mặc định chuỗi được chuẩn hoá mất mát (bỏ dấu) khi tokenize. ([tokenizer.rs](https://github.com/meilisearch/charabia/blob/main/charabia/src/tokenizer.rs), [normalizer/mod.rs](https://github.com/meilisearch/charabia/blob/main/charabia/src/normalizer/mod.rs))
6. **Bản build chính thức có bật pipeline tiếng Việt:** `crates/meilisearch/Cargo.toml` có feature mặc định `meilisearch-types/all-tokenizations`; `crates/meilisearch-types/Cargo.toml` ánh xạ `all-tokenizations = ["milli/all-tokenizations"]`; `crates/milli/Cargo.toml` ánh xạ `all-tokenizations = ["charabia/default"]`; `charabia/Cargo.toml` đặt `default` gồm `"vietnamese"`. Vì vậy binary/Docker image chính thức bật `VietnameseNormalizer` và bỏ dấu Latin. ([meilisearch/Cargo.toml](https://github.com/meilisearch/meilisearch/blob/main/crates/meilisearch/Cargo.toml), [meilisearch-types/Cargo.toml](https://github.com/meilisearch/meilisearch/blob/main/crates/meilisearch-types/Cargo.toml), [milli/Cargo.toml](https://github.com/meilisearch/meilisearch/blob/main/crates/milli/Cargo.toml), [charabia/Cargo.toml](https://github.com/meilisearch/charabia/blob/main/charabia/Cargo.toml))

Hệ quả thực tế cho tiếng Việt:

- “Kinh Pháp Hoa”, “kinh phap hoa”, “KINH PHÁP HOA” đều token hoá thành các token `kinh`, `phap`, `hoa`.
- “Đại Bát Niết Bàn” → `dai`, `bat`, `niet`, `ban` (chữ `Đ` được `VietnameseNormalizer` đổi thành `d`).
- Vì NFKD tách các chữ có dấu thành chữ gốc + dấu kết hợp trước khi `NonspacingMarkNormalizer` xoá dấu, cả dạng NFC (dựng sẵn, `ế` = U+1EBF) lẫn NFD (tách sẵn, `e` + U+0302 + U+0301) đều cho cùng token. Điều này được suy ra trực tiếp từ thứ tự `CompatibilityDecompositionNormalizer` → `LowercaseNormalizer` → `NonspacingMarkNormalizer` trong mã nguồn charabia. **Chưa xác minh** bằng test chạy thực tế trên v1.60.1 trong môi trường này.
- **Không có chế độ “phân biệt dấu” trong Settings v1.60.1:** schema `Settings` của OpenAPI v1.60.1 không có thiết lập nào bật/tắt bỏ dấu hay chọn strict/loose; tài liệu API khẳng định truy vấn được chuẩn hoá bỏ dấu. ([Update all settings](https://www.meilisearch.com/docs/reference/api/settings/update-all-settings), [Search with POST](https://www.meilisearch.com/docs/reference/api/search/search-with-post))
- **Hệ quả ngôn ngữ:** vì bỏ dấu, các từ chỉ khác dấu (ví dụ `ma`/`má`/`mà`/`mả`/`mã`/`mạ`) trở thành cùng một token; Meilisearch không phân biệt được nghĩa theo dấu và không phạt điểm khác dấu. Đây là đánh đổi cố hữu của “tìm không dấu khớp có dấu”, phù hợp với ADR 0002 nhưng cần ghi nhận trong tài liệu sản phẩm/plan. Nếu sau này cần “tìm đúng dấu”, Meilisearch v1.60.1 không đáp ứng bằng thiết lập cấu hình; phải xử lý ở tầng ứng dụng hoặc đổi công cụ (ngoài phạm vi MVP).

**Rủi ro phụ thuộc phiên bản:** hành vi bỏ dấu nằm trong `charabia` do Meilisearch nhúng; bản build không bật feature mặc định (`all-tokenizations`/`vietnamese`) có thể khác. Vì vậy phải pin phiên bản Meilisearch trong Docker Compose, ưu tiên image/binary chính thức, và có integration test tiếng Việt chạy lại mỗi lần nâng cấp.

### 2.3. Đánh giá ràng buộc ADR 0002: “chuẩn hoá bỏ dấu + viết thường cả khi index lẫn truy vấn”

- **Mục tiêu của ADR 0002** (“gõ không dấu vẫn khớp nội dung có dấu”) **đã được Meilisearch đáp ứng sẵn** cho tiếng Việt nhờ pipeline Charabia ở cả lúc index và lúc truy vấn (§2.2). Việc tự bỏ dấu nội dung rồi mới index **không còn cần thiết để khớp**, và nếu lưu chuỗi đã bỏ dấu làm nội dung chính thì sẽ **mất dấu khi hiển thị trích đoạn/tô đậm**, trái tinh thần trang đọc của ADR 0005/0006.
- **Nếu tự chuẩn hoá ở Go phía truy vấn** (viết thường, bỏ dấu, `đ → d`) thì vẫn **an toàn cho khớp** vì Meilisearch chuẩn hoá lại lần nữa; kết quả token cuối cùng giống nhau, miễn Go không biến đổi ký tự nào khác thành chữ Latin khác nghĩa. Tuy nhiên cần lưu ý một khác biệt tinh tế: Meilisearch chuẩn hoá **trước khi** so khớp stop words/synonyms/prefix; xem §2.7.
- **Đề xuất cách hiểu ADR 0002 cho MVP:** giữ nguyên mục tiêu nhưng **không gửi nội dung đã bỏ dấu vào trường hiển thị/index chính**. Index văn bản gốc có dấu; để Meilisearch tự chuẩn hoá lossy khi index và khi nhận `q`. Go vẫn có thể có hàm chuẩn hoá (dùng để chuẩn hoá `q` cho đúng chữ tinh thần ADR và cho các nhu cầu so khớp phụ), nhưng không ghi đè nội dung gốc. Nếu chọn hướng này, theo quy tắc `AGENTS.md` cần **ADR mới (0008)** làm rõ thay đổi chi tiết kỹ thuật của ADR 0002 (“không tự bỏ dấu trước khi index; dựa vào Charabia của Meilisearch, có kiểm chứng bằng integration test”); **không sửa** ADR 0002.

### 2.4. `_formatted`, crop, highlight khi người dùng gõ không dấu

**Kết luận: dùng `attributesToHighlight` + `attributesToCrop` trên trường văn bản gốc là cách đơn giản nhất và vẫn giữ nguyên dấu tiếng Việt trong `_formatted`.**

Bằng chứng:

- Tài liệu Highlight/Crop: `attributesToHighlight` bọc các từ khớp trong tag (mặc định `<em>…</em>`, đổi bằng `highlightPreTag`/`highlightPostTag`); `attributesToCrop` cắt gọn trường dài quanh từ khớp (mặc định `cropLength` 10 từ, `cropMarker` `"..."`; `_formatted` xuất trường đã crop; hỗ trợ `attribute:length` cho từng trường). ([Highlight search results](https://www.meilisearch.com/docs/capabilities/full_text_search/how_to/highlight_search_results), [Search with snippets](https://www.meilisearch.com/docs/capabilities/full_text_search/getting_started/search_with_snippets), [Search with POST](https://www.meilisearch.com/docs/reference/api/search/search-with-post))
- Tài liệu lưu ý `attributesToHighlight` **có tác dụng cả với trường không nằm trong `searchableAttributes`**, nhưng chỉ tô các từ khớp “verbatim” nếu trường đó không được tìm; muốn tô đầy đủ theo truy vấn thì trường phải được tìm (hoặc nằm trong `attributesToSearchOn`). Highlighting cũng áp dụng cho synonyms và stop words. ([Search with POST](https://www.meilisearch.com/docs/reference/api/search/search-with-post))
- `showMatchesPosition: true` trả `_matchesPosition` với byte offset (`start`, `length`) của từng từ khớp trong **thuộc tính gốc** (kể cả thuộc tính không searchable); hữu ích nếu muốn tự dựng snippet phía Go. ([Search with POST](https://www.meilisearch.com/docs/reference/api/search/search-with-post))
- Trong mã nguồn `milli`, `Matcher::format` trích xuất chuỗi kết quả bằng cách cắt trên chính `self.text` (văn bản gốc trong tài liệu) theo `byte_start`/`byte_end` của token rồi chèn `highlight_prefix`/`highlight_suffix` quanh đoạn gốc đó; token được phân tích bằng tokenizer đã chuẩn hoá nên từ khớp so sánh theo lemma đã bỏ dấu, còn chuỗi xuất ra lấy từ văn bản gốc. ([matches/mod.rs](https://github.com/meilisearch/meilisearch/blob/main/crates/milli/src/search/new/matches/mod.rs))
- **Suy luận có cơ sở (cần integration test xác nhận trên v1.60.1):** index “Kinh Pháp Hoa” (có dấu), truy vấn `kinh phap hoa` → token truy vấn `kinh/phap/hoa` khớp token tài liệu, `_formatted` cắt từ chuỗi gốc nên trả `<em>Kinh</em> <em>Pháp</em> <em>Hoa</em>` (giữ dấu). **Chưa xác minh** bằng chạy thử trong môi trường này; tài liệu chính thức không có ví dụ tiếng Việt cụ thể, nhưng code `Matcher::format` là nguồn sơ cấp rõ ràng.
- **Cảnh báo an toàn:** `highlightPreTag`/`highlightPostTag` được chèn thẳng vào chuỗi `_formatted`; nếu render HTML, phải tránh XSS. Cách an toàn: đặt tag là ký tự gửi đặc biệt khó xuất hiện (ví dụ `\uE000`/`\uE001`), rồi phía Go tách theo sentinel, `html.EscapeString` từng phần văn bản và bọc phần khớp bằng `<mark>`. Có thể dùng `showMatchesPosition` để tự dựng highlight/snippet nếu cần kiểm soát hoàn toàn.

### 2.5. Chuẩn hoá tiếng Việt trong Go

Nếu cần một hàm chuẩn hoá ở Go (cho `q` hoặc các so khớp phụ), nó phải mô phỏng đúng pipeline Charabia cho tiếng Việt: viết thường → NFKD/NFD tách dấu → bỏ nonspacing mark (`unicode.Mn`) → `đ/Đ/ð` thành `d`.

- Tài liệu chính thức `golang.org/x/text/unicode/norm` cung cấp `NFD`, `NFKD`, `NFC`, `NFKC`; gói `unicode` cung cấp `unicode.Mn`, `unicode.Is`. ([norm docs](https://pkg.go.dev/golang.org/x/text/unicode/norm), [unicode.Is docs](https://pkg.go.dev/unicode#Is))
- Chữ `đ` (U+0111) và `Đ` (U+0110) **không có ánh xạ phân rã chuẩn (canonical decomposition)** nên NFD/NFKD giữ nguyên; vì vậy **bắt buộc thay tay** `đ → d`. Điều này khớp với `VietnameseNormalizer` của Charabia ([vietnamese.rs](https://github.com/meilisearch/charabia/blob/main/charabia/src/normalizer/vietnamese.rs)).
- `strings.ToLower` xử lý đúng ánh xạ đơn giản của các chữ hoa tiếng Việt (ví dụ `Đ` U+0110 → `đ` U+0111) trước khi thay `đ → d`.

Ví dụ Go (đặt trong package dùng chung của server; không tạo file trong repo ở bước research này):

```go
package searchutil

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// ChuanHoaTiengViet mo phong pipeline lossy cua Charabia cho chu Latin tieng Viet:
// lowercase -> NFKD (tach dau) -> bo nonspacing marks (Mn) -> đ/ð -> d.
func ChuanHoaTiengViet(s string) string {
	s = strings.ToLower(s) // "Đại" -> "đại"
	s = norm.NFKD.String(s) // "á" -> "a" + U+0301; "ế" -> "e" + U+0302 + U+0301
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Mn, r):
			continue
		case r == 'đ' || r == 'ð':
			b.WriteByte('d') // NFKD khong tach duoc đ (U+0111) va ð (U+00F0)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ChuanHoaTruyVan: chuan hoa + gop khoang trang + gioi han 10 tu dau (Meilisearch chi xet 10 tu).
func ChuanHoaTruyVan(q string) string {
	q = ChuanHoaTiengViet(strings.TrimSpace(q))
	fields := strings.Fields(q)
	if len(fields) > 10 {
		fields = fields[:10]
	}
	return strings.Join(fields, " ")
}
```

Lưu ý: `norm.NFKD` dùng cho khớp đúng Charabia; với tiếng Việt `norm.NFD` cho cùng kết quả sau khi xoá `Mn` (khác biệt chỉ ở ký tự tương thích như fullwidth). Không dùng `norm.NFC` rồi cố thay thế bảng chữ có dấu — dễ sót; tách rồi xoá `Mn` an toàn hơn. Không cần bỏ dấu câu: Meilisearch mặc định coi dấu câu là separator ([Tokenization](https://www.meilisearch.com/docs/capabilities/indexing/advanced/tokenization)).

### 2.6. So sánh các cách index/highlight để giữ dấu nguyên gốc

| Cách | Cơ chế | Ưu điểm | Nhược điểm / đánh đổi |
|---|---|---|---|
| **A. Chỉ index văn bản gốc có dấu** (khuyến nghị) | Index `title`, `sectionTitle`, `content`… bằng chuỗi gốc; Meilisearch/Charabia tự bỏ dấu + lowercase khi index và khi nhận `q`; dùng `attributesToHighlight`/`attributesToCrop` + `cropMarker` | Không nhân đôi dữ liệu; `_formatted` giữ nguyên dấu, cắt quanh từ khớp; ít mã nhất; `showMatchesPosition` trả byte offset trong văn bản gốc | Phụ thuộc hành vi Charabia (phải pin version + integration test); không thể phân biệt dấu; nếu sau này cần strict diacritics thì không đáp ứng |
| **B. Index cả trường gốc + trường đã chuẩn hoá** | `content` (gốc) + `contentNorm` (Go bỏ dấu); tìm trên `contentNorm` (qua `searchableAttributes` hoặc `attributesToSearchOn`) | Khớp không phụ thuộc Charabia; có thể dùng `contentNorm` cho mục đích khác | Tốn gấp đôi dung lượng index; nếu chỉ tìm trên `contentNorm` thì tài liệu chú thích của Meilisearch nói trường không được tìm chỉ được tô khi từ khớp **verbatim**, nên highlight trên `content` có dấu có thể không đầy đủ; nếu để cả hai trường searchable thì nhân đôi match/điểm attribute; vẫn không tạo được snippet crop trên `content` theo vị trí khớp của `contentNorm` trừ khi tự dựng |
| **C. Tự dựng snippet/highlight phía Go** | Index chuẩn hoá hoặc gốc; dùng `showMatchesPosition` (byte offset) hoặc tự so token để cắt chuỗi gốc | Kiểm soát hoàn toàn format, an toàn XSS, có thể áp quy tắc riêng | Phải tự xử lý Unicode/byte offset, từ ghép, dấu, casing; mất lợi ích crop/highlight sẵn có của Meilisearch; nhiều test hơn |
| **D. Synonyms cho biến thể không dấu** | Thêm cặp synonym `kinh phap hoa ↔ Kinh Pháp Hoa` | Không cần đổi index | Không khả thi vì số biến thể vô hạn; synonyms bị chuẩn hoá theo settings nên bản thân chúng cũng bỏ dấu (tài liệu ví dụ `Résumé`/`cv` khớp không phân biệt dấu/hoa thường), tức không giải quyết gì thêm |

- Tài liệu Synonyms xác nhận synonym được xử lý qua tokenizer/settings và search `cv` khớp `Résumé`, `resume` “unaffected by case or accent marks”; giới hạn: tối đa 50 synonym cho một từ, tổng từ của synonym nhiều từ không quá 100, chỉ áp dụng cho từ khoá dài 1–3 từ. ([Synonyms](https://www.meilisearch.com/docs/capabilities/full_text_search/relevancy/synonyms))
- `attributesToSearchOn` chỉ là tập con của `searchableAttributes` tại thời điểm truy vấn; tài liệu cảnh báo nó **âm thầm loại** tài liệu chỉ khớp ở trường khác, không báo lỗi. ([Configure searchable attributes](https://www.meilisearch.com/docs/capabilities/full_text_search/how_to/configure_searchable_attributes))
- Lưu ý trường hợp chỉ khớp ở `title`/`sectionTitle` (metadata) mà không khớp `content`: với cách A, `_formatted.title`/`sectionTitle` được tô đậm còn `_formatted.content` là đoạn crop không tô (vì không chứa từ khớp). Giao diện cần hiển thị nổi bật tên trường khớp, không phụ thuộc duy nhất vào snippet. (Suy ra từ cơ chế crop/highlight; cần test giao diện.)

### 2.7. Settings: mặc định và cơ chế thay đổi

Từ schema OpenAPI v1.60.1 ([Update all settings](https://www.meilisearch.com/docs/reference/api/settings/update-all-settings)) và tài liệu liên quan:

- `searchableAttributes`: mặc định `["*"]` (mọi trường, theo thứ tự xuất hiện); **thứ tự trong mảng quyết định thứ hạng attribute**; trường không có trong danh sách khi đã cập nhật tay sẽ không tự thêm khi index tài liệu mới; cập nhật `searchableAttributes` **kích hoạt re-index toàn bộ tài liệu** (tác vụ bất đồng bộ). ([Configure searchable attributes](https://www.meilisearch.com/docs/capabilities/full_text_search/how_to/configure_searchable_attributes))
- `filterableAttributes`: mặc định `[]`; cần cho `filter`, `facets`, `distinct` và xoá theo filter. String filter `=`/`!=` **không phân biệt hoa thường**, nhưng tài liệu không nói bỏ dấu cho filter — nên dùng giá trị enum ASCII cho filter (`kinh`, `truyen`, `than_chu`, `dai_thua`, `nam_tong`, `than_chu`, `da_la_ni`, `chan_ngon`) và để nhãn tiếng Việt ở trường hiển thị riêng. ([Filter expression syntax](https://www.meilisearch.com/docs/capabilities/filtering_sorting_faceting/advanced/filter_expression_syntax))
- `sortableAttributes`: mặc định `[]`; chỉ trường trong danh sách mới dùng được `sort`.
- `displayedAttributes`: mặc định `["*"]`; trường không nằm trong danh sách vẫn lưu và vẫn searchable nhưng không trả trong kết quả; `attributesToRetrieve` có thể thu hẹp tiếp theo từng truy vấn. ([Configure displayed attributes](https://www.meilisearch.com/docs/capabilities/full_text_search/how_to/configure_displayed_attributes))
- `rankingRules`: mặc định v1.60.1 là `["words", "typo", "proximity", "attributeRank", "sort", "wordPosition", "exactness"]`. `attributeRank`/`wordPosition` là tên mới; `attribute` cũ không dùng chung được với hai rule mới. Tài liệu xếp `sort` sau nhóm `words/typo/proximity` và trước nhóm tinh chỉnh; không truyền `sort` thì rule `sort` bị bỏ qua. `words` xếp theo số từ khớp và xét **từ phải sang trái**. ([Ranking rules](https://www.meilisearch.com/docs/capabilities/full_text_search/relevancy/ranking_rules))
- `typoTolerance`: mặc định `enabled: true`, `minWordSizeForTypos: {oneTypo: 5, twoTypos: 9}`, `disableOnWords: []`, `disableOnAttributes: []`, `disableOnNumbers: false`. Tối đa 2 typo/từ; typo ở ký tự đầu tính là 2 typo; từ 1–4 ký tự không được typo; tài liệu khuyên `oneTypo` trong 2–8, `twoTypos` trong 4–14. Cập nhật typo tolerance cũng gây re-index tài liệu. ([Typo tolerance](https://www.meilisearch.com/docs/capabilities/full_text_search/relevancy/typo_tolerance_settings))
- `stopWords`: mặc định `[]`; **tài liệu ghi rõ stop words phân biệt hoa/thường** (“Adding `the` is not equivalent to adding `The`”); cập nhật stop words gây re-index; stop words làm mất từ khỏi index nên đổi cần re-index; stop words ảnh hưởng phrase search. ([Configure stop words](https://www.meilisearch.com/docs/capabilities/full_text_search/how_to/configure_stop_words))
  - Trong mã Charabia, `Classifier` chạy ở nhóm normalizer **không lossy** (trước lowercase/bỏ dấu) và so khớp FST `stop_words` trực tiếp với lemma tại thời điểm đó ([classify.rs](https://github.com/meilisearch/charabia/blob/main/charabia/src/normalizer/classify.rs), [normalizer/mod.rs](https://github.com/meilisearch/charabia/blob/main/charabia/src/normalizer/mod.rs)). **Chưa xác minh** cách Meilisearch chuẩn hoá danh sách stop words do người dùng gửi lên trước khi dựng FST (có thể đã tokenize/normalize theo pipeline riêng). Vì rủi ro lệch hoa/thường + dấu tiếng Việt, **không nên bật stop words tiếng Việt ở MVP khi chưa có integration test xác nhận**.
- `synonyms`: mặc định `{}`; synonym được chuẩn hoá theo settings index; tránh dùng ký tự là separator token; hỗ trợ một chiều/hai chiều, multi-word; giới hạn 50 synonym/từ và 100 từ tổng cộng cho synonym nhiều từ. ([Synonyms](https://www.meilisearch.com/docs/capabilities/full_text_search/relevancy/synonyms))
- `pagination.maxTotalHits`: mặc định **1000**; `limit`/`offset` không vượt quá giá trị này; tài liệu cảnh báo tăng cao ảnh hưởng hiệu năng, trên 20000 có thể mất vài giây; `page`/`hitsPerPage` cho tổng chính xác nhưng tốn tài nguyên hơn `offset`/`limit` + `estimatedTotalHits`. ([Paginate search results](https://www.meilisearch.com/docs/capabilities/full_text_search/how_to/paginate_search_results), [Update all settings](https://www.meilisearch.com/docs/reference/api/settings/update-all-settings))
- `searchCutoffMs`: schema ghi nhận khi `null` dùng 1500 ms; đặt giá trị nguyên mili giây để giới hạn thời gian tìm kiếm. ([Update all settings](https://www.meilisearch.com/docs/reference/api/settings/update-all-settings))
- `prefixSearch`: mặc định `indexingTime` (prefix search cho kết quả khi gõ dở; schema v1.60.1); giữ mặc định cho tìm kiếm tức thì. ([Update all settings](https://www.meilisearch.com/docs/reference/api/settings/update-all-settings))
- `localizedAttributes`: có thể gán locale theo pattern trường, nhưng tiếng Việt không có pipeline riêng ngoài pipeline Latin mặc định + `VietnameseNormalizer`; tài liệu nói ngôn ngữ không có trong bảng vẫn dùng pipeline Latin mặc định. Không cần cho MVP; `locales: ["vi"]` có trong enum của query `locales` nhưng chỉ nên dùng khi auto-detect sai. ([Language](https://www.meilisearch.com/docs/resources/help/language), [Search with POST](https://www.meilisearch.com/docs/reference/api/search/search-with-post))
- `distinctAttribute`: chỉ 1 distinct attribute/index; cập nhật gây re-index; `distinct` lúc search ghi đè và **cần thuộc tính nằm trong `filterableAttributes`**; trả 1 tài liệu xếp hạng cao nhất cho mỗi giá trị. ([Configure distinct attribute](https://www.meilisearch.com/docs/capabilities/full_text_search/how_to/configure_distinct_attribute))

**Tạo/cập nhật index và đổi settings:**

- Tạo index: `POST /indexes` với `{uid, primaryKey}`; nếu không có `primaryKey`, Meilisearch suy ra từ batch tài liệu đầu; retry tạo index an toàn vì request thứ hai lỗi `index_already_exists`. Hoặc `PATCH /indexes/{uid}/settings` **tự tạo index nếu chưa tồn tại**, nhưng để chủ động chọn primary key nên `CreateIndex` trước với `primaryKey: "id"`. ([Create index](https://www.meilisearch.com/docs/reference/api/indexes/create-index), [Update all settings](https://www.meilisearch.com/docs/reference/api/settings/update-all-settings))
- Tài liệu khuyến nghị **cấu hình settings trước, chờ task settings xong rồi mới thêm tài liệu**, vì đổi settings sau khi có dữ liệu sẽ re-index toàn bộ và tốn gấp đôi công. ([Import large datasets](https://www.meilisearch.com/docs/capabilities/indexing/how_to/import_large_datasets))
- Đổi settings trả `202` + `taskUid` (bất đồng bộ); chờ task bằng API task/`WaitForTask`. ([Async operations](https://www.meilisearch.com/docs/capabilities/indexing/tasks_and_batches/async_operations))

**Swap index khi rebuild:**

- `POST /swap-indexes` nhận mảng các cặp `{indexes: [a, b]}`; hoán đổi **toàn bộ tài liệu, primary key, settings, lịch sử task**; thao tác **nguyên tử** cho tất cả cặp trong một request; task loại `indexSwap` là global task. ([Swap indexes](https://www.meilisearch.com/docs/reference/api/indexes/swap-indexes))
- Cảnh báo nguồn: **không retry mù** vì request thứ hai sẽ swap ngược lại; sau kết quả không chắc chắn phải kiểm tra task bằng `GET /tasks` trước; với `rename: true` (không dùng ở đây) task thứ hai lỗi. ([Swap indexes](https://www.meilisearch.com/docs/reference/api/indexes/swap-indexes))
- Quy trình zero-downtime kinh điển với swap: tạo index tạm có settings → nạp dữ liệu → chờ task → kiểm tra → swap với index đang phục vụ → xoá index tạm (giờ chứa dữ liệu cũ). Chú ý: index tạm và index sống phải cùng tồn tại trước khi swap; sau swap tên `sutraapp` trỏ sang dữ liệu mới còn tên tạm trỏ dữ liệu cũ.

### 2.8. Đồng bộ một chiều MongoDB → Meilisearch, SDK Go, outbox/retry và rebuild

**Task bất đồng bộ & SDK Go v0.37.0**

- Mọi thao tác ghi (tạo/cập nhật/xoá index, settings, thêm/sửa/xoá tài liệu, swap…) đều trả HTTP `202` kèm `taskUid` và xếp hàng; trạng thái task: `enqueued`, `processing`, `succeeded`, `failed`, `canceled`; task được xử lý **tuần tự** (một hàng đợi), auto-batch các task cùng index/cùng loại/cùng content type; task `failed` không thay đổi dữ liệu. ([Async operations](https://www.meilisearch.com/docs/capabilities/indexing/tasks_and_batches/async_operations))
- Nguồn OpenAPI cảnh báo: *“Requests that answer 202 enqueue a task and return its taskUid. Retrying such a request enqueues another task, so after an uncertain result, check GET /tasks before retrying.”* Riêng swap thì retry sẽ swap ngược. ([Update all settings](https://www.meilisearch.com/docs/reference/api/settings/update-all-settings), [Swap indexes](https://www.meilisearch.com/docs/reference/api/indexes/swap-indexes))
- SDK Go v0.37.0:
  - Khởi tạo `meilisearch.New(host, meilisearch.WithAPIKey(key))`; `Health(ctx)`; `WaitForTask(ctx, taskUID, interval)`; `CreateIndex(ctx, &meilisearch.IndexConfig{Uid, PrimaryKey})`; `DeleteIndex(ctx, uid)`; `SwapIndexes(ctx, []*meilisearch.SwapIndexesParams{{Indexes: []string{a, b}}})`. ([meilisearch.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/meilisearch.go), [meilisearch_interface.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/meilisearch_interface.go))
  - `client.Index(uid)` trả `IndexManager` với các phương thức nhận `ctx`: `AddDocuments(ctx, docs, opts)`, `DeleteDocumentsByFilter(ctx, filter, opts)`, `UpdateSettings(ctx, *Settings)`, `UpdateSearchableAttributes`, `UpdateFilterableAttributes`, `UpdateTypoTolerance`, `UpdatePagination`, `Search(ctx, q, *SearchRequest)`, `WaitForTask`… ([index_interface.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/index_interface.go), [index_document.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/index_document.go), [index_settings.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/index_settings.go), [index_search.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/index_search.go))
  - **Mặc định retry của SDK:** `retryOnStatus: 502, 503, 504`, `maxRetries: 3`, backoff tuyến tính `1s * attempt`; có `DisableRetries()` và `WithCustomRetries(statuses []int, maxRetries uint8)`; `Connect()` gọi `Health` và trả `ErrMeilisearchNotAvailable` nếu không `available`. ([options.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/options.go), [client.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/client.go), [meilisearch.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/meilisearch.go), [error.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/error.go))
  - **Bẫy kiểu dữ liệu trong SDK Go:** `TypoTolerance.Enabled`, `MinWordSizeForTypos`, `DisableOnWords`, `DisableOnAttributes`, `DisableOnNumbers` đều là giá trị (không con trỏ) và **không có `omitempty`**; `Pagination.MaxTotalHits` cũng không có `omitempty`. Nếu gọi `UpdateTypoTolerance` với struct thiếu `Enabled: true` thì sẽ gửi `"enabled": false` (tắt typo tolerance ngoài ý muốn) và các trường mảng zero có thể thành `null`. Vì vậy phải điền đủ mọi trường của `TypoTolerance` (hoặc dùng `UpdateSettings` với `Settings` và vẫn điền đủ bên trong `TypoTolerance`). ([models_settings.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/models_settings.go))
  - `Settings.StopWords`/`Synonyms` có `omitempty`: muốn xoá về rỗng sau khi đã set phải gọi `ResetStopWords`/`ResetSynonyms` (hoặc `UpdateStopWords` với danh sách rỗng — **Chưa xác minh** hành vi rỗng của SDK có gửi `[]` không vì `omitempty`; dùng hàm reset là chắc chắn). ([models_settings.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/models_settings.go), [index_interface.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/index_interface.go))

**Outbox/retry khi Meilisearch không khả dụng**

- Vì MongoDB là nguồn sự thật và index chỉ là dữ liệu phái sinh, chiến lược bền vững là **outbox trong MongoDB** + worker đồng bộ bất đồng bộ, thay vì gọi Meilisearch trực tiếp trong request Admin:
  - Khi Admin xuất bản/lưu trữ/xoá/sửa nội dung hoặc đổi metadata ảnh hưởng nội dung đã Xuất bản, ghi một bản ghi outbox (khóa theo loại + id nội dung cha, ví dụ `kinh:<id>`, `truyen:<id>`, `than_chu:<id>`).
  - Worker đọc bản ghi outbox, **đọc lại trạng thái chuẩn từ MongoDB** tại thời điểm xử lý (reconcile-style): nếu nội dung/cha ở trạng thái Xuất bản thì dựng tài liệu và `AddDocuments` (replace theo primary key); nếu không còn Xuất bản hoặc đã bị xoá thì xoá mọi tài liệu có `parentId` tương ứng (`DeleteDocumentsByFilter` — cần `parentId` filterable). Cách “đọc trạng thái mới nhất” này tự động gộp nhiều sửa đổi liên tiếp, idempotent và tránh xung đột thứ tự giữa upsert cũ/delete mới.
  - Sau khi gửi lệnh, **chờ task** (`WaitForTask`); task `failed` hoặc lỗi mạng được coi là thất bại; retry với backoff + jitter; ghi `attempts`, `lastError`, `nextAttemptAt`; sau N lần đưa sang trạng thái dead-letter + cảnh báo/Admin rebuild.
  - Bổ sung **đối soát định kỳ** (so `updatedAt`/phiên bản tài liệu MongoDB với mốc đồng bộ gần nhất, hoặc đếm số tài liệu Xuất bản so với `stats.numberOfDocuments`) để bắt trường hợp crash giữa lúc ghi MongoDB và ghi outbox — đặc biệt quan trọng nếu MongoDB chạy standalone không có multi-document transaction. Nếu dùng replica set, ghi nội dung + outbox trong cùng transaction.
- **Rebuild từ MongoDB:** dùng index tạm + settings trước + nạp theo batch + swap. Kích hoạt khi index trống lúc khởi động (ADR 0002), khi Admin bấm rebuild, hoặc sau nâng cấp Meilisearch. ([Import large datasets](https://www.meilisearch.com/docs/capabilities/indexing/how_to/import_large_datasets), [Swap indexes](https://www.meilisearch.com/docs/reference/api/indexes/swap-indexes))
  - Kích thước batch: tài liệu khuyến nghị dưới 100K tài liệu có thể gửi một lần; 100K–1M dùng 50K–100K/batch; với tài liệu dài nên batch nhỏ hơn; payload mặc định tối đa 100 MB; không gửi batch mới khi task trước chưa xong. Với quy mô SutraApp, batch vài trăm–vài nghìn Đoạn/batch là an toàn, có thể dùng `AddDocumentsInBatches` của SDK hoặc tự vòng lặp `AddDocuments` + `WaitForTask`. ([Import large datasets](https://www.meilisearch.com/docs/capabilities/indexing/how_to/import_large_datasets), [index_interface.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/index_interface.go))
  - Ghi chú đồng thời: nội dung Xuất bản thay đổi trong lúc rebuild. Cần cơ chế khóa/lease (ví dụ document lock trong MongoDB nếu có nhiều instance) hoặc mốc watermark outbox: build xong từ snapshot, xử lý nốt các thay đổi sau mốc vào index tạm, rồi swap, rồi tiếp tục xử lý outbox trên index sống. **Chưa có cơ chế khóa phân tán sẵn trong Meilisearch**; đây là phần phải thiết kế trong plan.
  - Sau swap: kiểm tra `stats` (số tài liệu) + smoke query tiếng Việt không dấu, rồi `DeleteIndex` index tạm (đang giữ dữ liệu cũ) và chờ task. Nếu swap không chắc chắn, kiểm tra lịch sử task trước khi quyết định retry.

### 2.9. Khi Meilisearch không khả dụng

- Endpoint `GET /health` trả `200 {"status":"available"}` hoặc `500 {"status":"mustRestart"}` (ví dụ sau thao tác compact task queue cần khởi động lại). SDK Go `Health(ctx)` chỉ chấp nhận `200`, còn `Connect()` đổi trạng thái khác `available` thành `ErrMeilisearchNotAvailable`. ([Get health](https://www.meilisearch.com/docs/reference/api/health/get-health), [meilisearch.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/meilisearch.go))
- Lỗi API Meilisearch có JSON chuẩn `{message, code, type, link}`; tài liệu khuyên **branch theo `code`** chứ không theo `message`; các `type`: `invalid_request` (4xx), `internal` (5xx), `auth` (4xx), `system` (5xx). Mã liên quan: `index_not_found`, `invalid_document_id`, `invalid_search_*`, `internal`, `no_space_left_on_device`, `too_many_search_requests`… ([Errors](https://www.meilisearch.com/docs/reference/errors))
- Mã `invalid_document_id`: id tài liệu phải là số nguyên hoặc chuỗi chỉ gồm chữ/số `a-z A-Z 0-9`, gạch nối `-`, gạch dưới `_`. ([Errors](https://www.meilisearch.com/docs/reference/errors))
- Thiết kế lỗi cho SutraApp: mọi lỗi từ tầng gọi Meilisearch (timeout, connection refused, SDK error, task failed) được bọc thành lỗi miền thống nhất (ví dụ `ErrSearchUnavailable`) để handler tìm kiếm trả thông báo thân thiện “Tìm kiếm tạm thời không khả dụng…” (HTTP 503 hoặc trang kết quả rỗng kèm thông báo — chọn trong plan), **không trả kết quả sai/rỗng im lặng**. Các trang đọc Kinh/Truyện/Thần chú, tài khoản không gọi Meilisearch nên vẫn chạy khi Meilisearch chết (ADR 0002).
- Vì SDK mặc định retry 3 lần với backoff 1s, 2s, 3s trên 502/503/504, tìm kiếm tương tác nên dùng client `DisableRetries()` + `context.WithTimeout` ngắn (ví dụ 1–1,5 giây, khớp `searchCutoffMs`) để báo lỗi nhanh; worker đồng bộ dùng client/chiến lược retry riêng ở tầng outbox (không retry mù các thao tác không idempotent như swap). ([options.go](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/options.go))
- Hàng đợi task: khi đầy (~10 GiB) Meilisearch trả `no_space_left_on_device` cho tới khi xoá bớt task; Meilisearch giữ tối đa 1 triệu task và tự xoá 100K task cũ đã xong khi vượt ngưỡng. Không cần xử lý ở MVP nhưng nên biết khi vận hành lâu dài. ([Async operations](https://www.meilisearch.com/docs/capabilities/indexing/tasks_and_batches/async_operations))

### 2.10. Index gì cho 3 loại nội dung (Kinh, Truyện, Thần chú)

**Khuyến nghị: một index dùng chung (`sutraapp`), mỗi tài liệu = một Đoạn của Kinh, một Đoạn của Truyện, hoặc một Thần chú.**

Lý do và đánh đổi:

- **Một tài liệu/Đoạn** (thay vì một tài liệu/Kinh chứa toàn bộ Phẩm/Đoạn):
  - Cho phép `attributesToCrop` cắt đúng quanh Đoạn khớp, trả `doanId` để deep link `#doan-…` đúng Đoạn theo ADR 0004/0005.
  - Tránh tài liệu quá lớn (Kinh dài, nhiều Đoạn) và tránh giới hạn vị trí từ trong một trường searchable; cũng khớp cách ADR 0007 sẽ chia embedding theo Đoạn ở giai đoạn 2.
  - `parentId` (id Kinh/Truyện/Thần chú) + `distinctAttribute: "parentId"` giúp Meilisearch trả **tối đa một kết quả cho mỗi Kinh/Truyện/Thần chú** (tài liệu xếp hạng cao nhất trong các Đoạn), đúng tinh thần “kết quả phẳng theo Kinh” của ADR 0006 và gom 3 nhóm của ADR 0003. Có thể bỏ distinct nếu sau này muốn hiện nhiều Đoạn/Phẩm của cùng một Kinh.
  - Hệ quả của distinct: một Kinh/Truyện chỉ xuất hiện 1 lần với Đoạn khớp tốt nhất; nếu admin sửa Tên Phẩm/Nhãn số phải cập nhật lại các tài liệu Đoạn con (outbox theo parentId sẽ làm việc này).
- **Một index chung** so với 3 index riêng:
  - Ưu: một request search trả đủ 3 loại; lọc theo `type`; có thể lấy số lượng theo nhóm bằng `facetDistribution` (nếu bật `facets: ["type"]`) hoặc gọi 3 truy vấn lọc `type`; chỉ cần một bộ settings, một quy trình swap/rebuild; khớp ADR 0002 (“một index”/sidecar) và ADR 0003 (gom 3 nhóm).
  - Nhược: các loại dùng chung `searchableAttributes` (có thể có trường chỉ tồn tại ở một loại); trường vắng mặt ở tài liệu khác được bỏ qua khi search/highlight; cần test cẩn thận. Phương án 3 index riêng + multi-search/federated search phức tạp hơn (3 bộ settings, 3 lần swap, 3 lần chờ task) — không cần cho MVP.
- **Thần chú:** đúng một tài liệu/Thần chú (không chia Đoạn/Phẩm); `parentId` chính là id Thần chú; `distinctAttribute` không làm mất. Trường tìm kiếm: `title`, `loiChu`, `yNghia`; `loaiChu` là enum ASCII filterable; `tags` chung kho Tag với Kinh; `lienKetKinh` chỉ để hiển thị/lọc tùy chọn.

**Mô hình trường tài liệu đề xuất (JSON):**

```json
// 1) Kinh — Đại thừa / Tiểu Bộ (mẫu Đại thừa), mỗi Đoạn là một document
{
  "id": "kinh_<doanObjectIdHex>",
  "type": "kinh",
  "parentId": "<kinhObjectIdHex>",
  "title": "Kinh Pháp Hoa",
  "sectionTitle": "Phẩm Phương Tiện",
  "sectionKind": "pham",
  "nhanSoPham": "Phẩm Thứ Hai",
  "bo": "Kinh",
  "hePhai": "dai_thua",
  "nhomKinh": [],
  "nhanSoKinh": "",
  "content": "Văn bản Đoạn gốc còn dấu, đã bỏ cú pháp Markdown nhẹ...",
  "tags": ["Pháp Hoa"],
  "slug": "kinh-phap-hoa",
  "mucSlug": "pham-phuong-tien",
  "doanId": "<doanObjectIdHex>",
  "doanIndex": 2,
  "capNhatLuc": 1765432100
}
```

```json
// 2) Kinh — Nam tông Kinh rời có Tụng phẩm và Nhóm kinh
{
  "id": "kinh_<doanObjectIdHex>",
  "type": "kinh",
  "parentId": "<kinhObjectIdHex>",
  "title": "Kinh Đại Bát Niết Bàn",
  "sectionTitle": "Tụng phẩm I",
  "sectionKind": "tung_pham",
  "nhanSoPham": "",
  "bo": "Trường Bộ Kinh",
  "hePhai": "nam_tong",
  "nhomKinh": ["Phần Căn Bản"],
  "nhanSoKinh": "Kinh số 16",
  "content": "Văn bản Đoạn gốc còn dấu...",
  "tags": ["Niết Bàn"],
  "slug": "kinh-dai-bat-niet-ban",
  "mucSlug": "tung-pham-i",
  "doanId": "<doanObjectIdHex>",
  "doanIndex": 0,
  "capNhatLuc": 1765432100
}
```

```json
// 3) Kinh — Nam tông không chia Tụng phẩm (mục Toàn văn ẩn nhãn)
{
  "id": "kinh_<doanObjectIdHex>",
  "type": "kinh",
  "parentId": "<kinhObjectIdHex>",
  "title": "Kinh Niệm Xứ",
  "sectionKind": "toan_van",
  "bo": "Trung Bộ Kinh",
  "hePhai": "nam_tong",
  "nhomKinh": ["Phần Căn Bản", "Phẩm Pháp Môn Căn Bản"],
  "nhanSoKinh": "Kinh số 10",
  "content": "Văn bản Đoạn gốc còn dấu...",
  "slug": "kinh-niem-xu",
  "mucSlug": "",
  "doanId": "<doanObjectIdHex>",
  "doanIndex": 0,
  "capNhatLuc": 1765432100
}
```

(`sectionTitle`, `nhanSoPham` vắng mặt hoặc rỗng với Toàn văn; UI dùng `title` + `nhanSoKinh`; với Phẩm/Tụng phẩm, `mucSlug` có giá trị để dựng `/kinh/{slug}/{muc-slug}`.)

```json
// 4) Truyện — mỗi Đoạn là một document
{
  "id": "truyen_<doanObjectIdHex>",
  "type": "truyen",
  "parentId": "<truyenObjectIdHex>",
  "title": "Tên Truyện",
  "content": "Văn bản Đoạn gốc còn dấu...",
  "chuDe": ["Nhân quả"],
  "nguon": "Nguồn/trích dẫn (hiển thị, không searchable)",
  "slug": "ten-truyen",
  "doanId": "<doanObjectIdHex>",
  "doanIndex": 0,
  "capNhatLuc": 1765432100
}
```

```json
// 5) Thần chú — một document duy nhất
{
  "id": "thanchu_<thanChuObjectIdHex>",
  "type": "than_chu",
  "parentId": "<thanChuObjectIdHex>",
  "title": "Tên Thần chú",
  "loaiChu": "than_chu",
  "loiChu": "Lời chú gốc còn dấu, giữ nguyên xuống dòng...",
  "yNghia": "Ý nghĩa/công dụng...",
  "tags": ["Bát Nhã"],
  "slug": "ten-than-chu",
  "lienKetKinhSlug": "kinh-phap-hoa",
  "capNhatLuc": 1765432100
}
```

Ghi chú mô hình:

- `loaiChu` dùng slug ASCII: `than_chu` | `da_la_ni` | `chan_ngon`; nhãn tiếng Việt (`Thần chú`, `Đà-la-ni`, `Chân ngôn`) map trong Go/UI, tránh phụ thuộc filter có dấu.
- `hePhai` dùng slug ASCII: `dai_thua` | `nam_tong`; nhãn hiển thị là “Đại thừa” / “Nam tông”. Chỉ tài liệu `type = kinh` có `hePhai`.
- `chuDe` chỉ có ở Truyện; `tags` chỉ có ở Kinh và Thần chú; `loaiChu` chỉ có ở Thần chú.
- `content` là văn bản thuần của Đoạn (bỏ cú pháp Markdown nhẹ `**`, `*`, `>` để snippet/highlight sạch); không lưu HTML. Có thể thêm `url` dựng sẵn nếu muốn nhưng các mảnh `slug`/`mucSlug`/`doanId` đủ để Go dựng route và anchor.
- `parentId` phải nằm trong `filterableAttributes` để dùng `distinctAttribute` và `DeleteDocumentsByFilter`.
- **Chưa xác minh:** hiệu ứng chính xác của `distinctAttribute: "parentId"` lên `estimatedTotalHits`/`facetDistribution` và lên payload khi `content` bị loại khỏi `attributesToRetrieve` (nhưng vẫn `attributesToCrop`). Cần integration test trước khi chốt chi tiết UI phân trang.

---

## 3. Cấu hình và ví dụ đề xuất

### 3.1. Settings JSON (index `sutraapp`)

```json
{
  "searchableAttributes": [
    "title",
    "sectionTitle",
    "content",
    "yNghia",
    "loiChu",
    "tags",
    "chuDe"
  ],
  "filterableAttributes": [
    "type",
    "parentId",
    "hePhai",
    "bo",
    "nhomKinh",
    "tags",
    "chuDe",
    "loaiChu"
  ],
  "sortableAttributes": ["capNhatLuc"],
  "displayedAttributes": [
    "id",
    "type",
    "parentId",
    "title",
    "sectionTitle",
    "sectionKind",
    "nhanSoPham",
    "bo",
    "hePhai",
    "nhomKinh",
    "nhanSoKinh",
    "content",
    "loiChu",
    "yNghia",
    "tags",
    "chuDe",
    "loaiChu",
    "slug",
    "mucSlug",
    "doanId",
    "doanIndex",
    "capNhatLuc"
  ],
  "rankingRules": [
    "words",
    "typo",
    "proximity",
    "attributeRank",
    "sort",
    "wordPosition",
    "exactness"
  ],
  "distinctAttribute": "parentId",
  "typoTolerance": {
    "enabled": true,
    "minWordSizeForTypos": {
      "oneTypo": 5,
      "twoTypos": 9
    },
    "disableOnWords": [],
    "disableOnAttributes": [],
    "disableOnNumbers": false
  },
  "stopWords": [],
  "synonyms": {},
  "pagination": {
    "maxTotalHits": 1000
  },
  "searchCutoffMs": 1500,
  "prefixSearch": "indexingTime"
}
```

Giải thích nhanh các quyết định:

- **Không đưa `bo`, `hePhai`, `nhomKinh`, `nhanSoKinh`, `nhanSoPham`, `slug` vào `searchableAttributes`:** tránh việc gõ tên Bộ/Nhóm kinh làm mọi Kinh trong Bộ khớp ồ ạt; các chiều này lọc bằng filter/facet (`bo`, `hePhai`, `nhomKinh`). Nếu người dùng cần tìm theo tên Bộ, UI dùng bộ lọc thay vì full-text; có thể bổ sung sau nếu integration test cho thấy hữu ích.
- **`distinctAttribute: "parentId"`:** một Kinh/Truyện chỉ trả một kèm Đoạn khớp nhất; với Thần chú `parentId` là duy nhất nên không ảnh hưởng.
- **`typoTolerance` giữ mặc định 5/9:** tiếng Việt sau bỏ dấu có nhiều âm tiết ngắn 2–4 ký tự (`kinh`, `phap`, `hoa`, `niet`, `ban`); hạ `oneTypo` xuống 4 giúp bắt lỗi gõ ở âm tiết 4 ký tự nhưng tăng false positive do bỏ dấu gộp nhiều từ khác nghĩa (`ma`/`má`…). Cân nhắc thử `oneTypo: 4` sau khi có bộ test chất lượng; **Chưa xác minh** hiệu quả thực tế trên dữ liệu Kinh điển.
- **`stopWords: []`:** để trống ở MVP vì tài liệu ghi phân biệt hoa/thường và cơ chế Classifier chạy trước lossy normalizer tiếng Việt (**Chưa xác minh** end-to-end). Nếu sau này thêm, phải viết integration test với từ có dấu/không dấu/hoa/thường và chặn highlight stop words ngoài ý muốn (`attributesToHighlight` có tô cả stop words theo tài liệu [Search with POST](https://www.meilisearch.com/docs/reference/api/search/search-with-post)).
- **`synonyms: {}`:** để Admin cấu hình dần nếu cần (ví dụ tên gọi khác của cùng một Kinh/Thần chú); nhớ synonym cũng bị bỏ dấu và có giới hạn. Không dùng synonyms làm cơ chế chính cho tiếng Việt không dấu.
- **`pagination.maxTotalHits: 1000`:** mặc định; đủ cho MVP; nếu sau này tổng số Đoạn khớp vượt 1000 và cần phân trang sâu hơn, nâng có kiểm soát (tài liệu cảnh báo >20000 rất chậm).
- **`displayedAttributes`:** liệt kê tường minh các trường cần cho UI để tránh lộ trường nội bộ; `content` vẫn nằm trong displayed để crop chắc chắn hoạt động. Muốn giảm payload, thử `attributesToRetrieve` bỏ `content` ở truy vấn và kiểm `_formatted.content` bằng integration test trước khi chốt (**Chưa xác minh**).

### 3.2. Tạo index, đặt settings và chờ task bằng Go SDK v0.37.0

```go
import (
	"context"
	"time"

	"github.com/meilisearch/meilisearch-go"
)

const indexUID = "sutraapp"

func EnsureIndex(ctx context.Context, client meilisearch.ServiceManager) error {
	// Tạo index tường minh với primary key "id" (task async).
	task, err := client.CreateIndex(ctx, &meilisearch.IndexConfig{
		Uid:        indexUID,
		PrimaryKey: "id",
	})
	if err != nil {
		return err
	}
	if _, err = client.WaitForTask(ctx, task.TaskUID, 50*time.Millisecond); err != nil {
		// Nếu index đã tồn tại, Meilisearch trả task failed index_already_exists;
		// có thể bỏ qua lỗi này sau khi đọc trạng thái thực tế.
		return err
	}
	return nil
}

func ApplySettings(ctx context.Context, client meilisearch.ServiceManager) error {
	distinct := "parentId"
	task, err := client.Index(indexUID).UpdateSettings(ctx, &meilisearch.Settings{
		SearchableAttributes: []string{"title", "sectionTitle", "content", "yNghia", "loiChu", "tags", "chuDe"},
		FilterableAttributes: []string{"type", "parentId", "hePhai", "bo", "nhomKinh", "tags", "chuDe", "loaiChu"},
		SortableAttributes:   []string{"capNhatLuc"},
		DistinctAttribute:    &distinct,
		RankingRules:         []string{"words", "typo", "proximity", "attributeRank", "sort", "wordPosition", "exactness"},
		TypoTolerance: &meilisearch.TypoTolerance{
			Enabled: true,
			MinWordSizeForTypos: meilisearch.MinWordSizeForTypos{
				OneTypo:  5,
				TwoTypos: 9,
			},
			DisableOnWords:      []string{},
			DisableOnAttributes: []string{},
			DisableOnNumbers:    false,
		},
		Pagination:    &meilisearch.Pagination{MaxTotalHits: 1000},
		SearchCutoffMs: 1500,
		// StopWords/Synonyms rỗng: bỏ trống để dùng mặc định ([] / {});
		// nếu index đã từng set khác, gọi ResetStopWords/ResetSynonyms.
	})
	if err != nil {
		return err
	}
	_, err = client.WaitForTask(ctx, task.TaskUID, 50*time.Millisecond)
	return err
}
```

Lưu ý: `EnsureIndex` gọi `CreateIndex` khi index đã tồn tại sẽ sinh task `failed` với `index_already_exists`; trong code thật nên kiểm tra bằng `FetchInfo`/`GET /indexes/{uid}` trước, hoặc chấp nhận idempotent bằng cách kiểm tra lỗi. Trình tự chuẩn: tạo index → áp settings → chờ `settingsUpdate` succeeded → mới nạp tài liệu (tài liệu khuyến nghị cấu hình trước khi import). ([Create index](https://www.meilisearch.com/docs/reference/api/indexes/create-index), [Import large datasets](https://www.meilisearch.com/docs/capabilities/indexing/how_to/import_large_datasets))

### 3.3. Truy vấn tìm kiếm đề xuất (Go)

```go
func Search(ctx context.Context, client meilisearch.ServiceManager, q string, limit, offset int64) (*meilisearch.SearchResponse, error) {
	q = ChuanHoaTruyVan(q) // tùy chọn: viết thường, bỏ dấu, đ -> d, tối đa 10 từ
	if q == "" {
		return nil, ErrEmptyQuery // không gửi q rỗng để tránh placeholder search trả mọi tài liệu
	}
	ctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancel()

	return client.Index(indexUID).Search(ctx, q, &meilisearch.SearchRequest{
		Limit:  limit,
		Offset: offset,
		// Distinct đã đặt ở index setting; không cần truyền lại.
		AttributesToHighlight: []string{"title", "sectionTitle", "content", "yNghia", "loiChu"},
		AttributesToCrop:      []string{"content:40", "yNghia:30"},
		CropLength:            40, // mặc định chung nếu không ghi :length
		CropMarker:            "…",
		HighlightPreTag:       "\uE000", // sentinel an toàn; Go escape phần còn lại rồi bọc <mark>
		HighlightPostTag:      "\uE001",
		// Locales: []string{"vi"}, // không bắt buộc; chỉ dùng nếu auto-detect sai (Chưa xác minh cần thiết cho tiếng Việt)
	})
}
```

Gợi ý UI tiếng Việt:

- `highlightPreTag`/`highlightPostTag` dùng sentinel, sau đó Go tách chuỗi, `html.EscapeString` mọi phần văn bản và bọc phần khớp bằng `<mark>…</mark>`.
- Với từng nhóm kết quả: gọi 3 truy vấn lọc `type = "kinh"`, `type = "truyen"`, `type = "than_chu"` (hoặc 1 truy vấn + `facets: ["type"]` nếu chỉ cần đếm) để nhóm 3 nhóm theo ADR 0003; hoặc một truy vấn rồi phân nhóm trong Go theo `hit.Type`. Tài liệu filter dùng `filter: "type = 'kinh'"`.
- Với Kinh Nam tông, hiển thị ngữ cảnh từ `bo` + `nhomKinh` + `nhanSoKinh` + `nhanSoPham` (nếu có); liên kết `/kinh/{slug}/{mucSlug}#doan-{doanId}` (hoặc `/kinh/{slug}#doan-{doanId}` khi `sectionKind = toan_van`).
- `matchingStrategy` mặc định `last`: trả tài liệu chứa đủ từ trước, thiếu kết quả mới bỏ dần từ cuối; nếu muốn chỉ kết quả chứa tất cả từ thì đặt `all` (chặt hơn, ít kết quả hơn). ([Search with POST](https://www.meilisearch.com/docs/reference/api/search/search-with-post))
- `q` rỗng: không gọi search; hiển thị gợi ý hoặc danh sách mặc định (nếu muốn placeholder search phải chủ động thiết kế, vì `q` rỗng trả mọi tài liệu searchable theo ranking rules).

### 3.4. Xử lý lỗi tìm kiếm thân thiện (khung)

```go
type SearchError struct{ Cause error }
func (e *SearchError) Error() string { return "search unavailable" }

var ErrSearchUnavailable = &SearchError{}
```

- Trong tầng service: mọi `err != nil` từ `Index.Search` → log chi tiết (không lộ ra UI), trả `ErrSearchUnavailable`.
- Handler tìm kiếm: `errors.Is(err, ErrSearchUnavailable)` → trang/khối thông báo thân thiện (“Tìm kiếm tạm thời không khả dụng. Bạn vẫn có thể đọc Kinh, Truyện và Thần chú.”) + HTTP 503; các route đọc không gọi Meilisearch nên không bị ảnh hưởng.
- Phân biệt lỗi do request hỏng (`invalid_search_*`) và lỗi hạ tầng (`internal`, network, timeout): cả hai đều không nên hiện thông tin kỹ thuật; request hỏng log mức error để sửa code. Branch theo `code` khi cần (`errors.As` với kiểu lỗi API của SDK / `APIErrCode`); SDK v0.37.0 có bảng hằng `APIErrCode...` trong `error.go`. ([error.go v0.37.0](https://github.com/meilisearch/meilisearch-go/blob/v0.37.0/error.go), [Errors](https://www.meilisearch.com/docs/reference/errors))

### 3.5. Outbox & worker đề xuất (mô tả, sẽ chốt trong plan)

- Collection `search_outbox`: `{_id, entityType: "kinh"|"truyen"|"than_chu", entityId, status: "pending"|"processing"|"done"|"failed", attempts, nextAttemptAt, lastError, createdAt, updatedAt}`; unique index trên `(entityType, entityId)` cho bản ghi đang chờ để gộp thay đổi (upsert outbox).
- Bảng `search_sync_state` (hoặc trường trên tài liệu): `lastSyncedAt`/`indexedVersion`, `lastRebuildAt`.
- Khi Admin thay đổi nội dung/metadata đã Xuất bản (hoặc chuyển trạng thái bất kỳ → ngoài Xuất bản): ghi outbox cho nội dung cha và (nếu metadata Kinh/Bộ/Nhóm kinh đổi) các Kinh bị ảnh hưởng. Với thao tác xoá/lưu trữ, outbox vẫn dùng `parentId`; worker xoá bằng filter `parentId = '<id>'`.
- Worker (chạy trong tiến trình Go server hoặc lệnh riêng; MVP một worker):
  1. Lấy batch outbox `pending` đến hạn.
  2. Với mỗi mục: đọc trạng thái mới nhất Mongo; nếu nội dung/cha còn Xuất bản → dựng tài liệu và `AddDocuments` (replace theo `id`); nếu không → `DeleteDocumentsByFilter(ctx, "parentId = '"+id+"'", nil)`; chờ `WaitForTask`; thành công đánh dấu `done`; thất bại tăng `attempts`, đặt `nextAttemptAt` backoff (ví dụ 2^n giây + jitter, tối đa 5 phút), sau N lần → `failed` + cảnh báo.
  3. Định kỳ (ví dụ mỗi 10 phút hoặc khi khởi động) đối soát nhanh: nếu index thiếu/trống hoặc `lastSyncedAt` cũ hơn `updatedAt` nhiều nhất của nội dung Xuất bản → enqueue/rebuild.
- Rebuild: khóa rebuild (lease trong MongoDB) → tạo `sutraapp_rebuild_<unix>` → settings → nạp batch từ MongoDB (chỉ Xuất bản) → chờ task → kiểm tra `stats` + smoke test → xử lý nốt outbox phát sinh sau mốc snapshot vào index tạm (hoặc dừng worker ngắn bằng lease) → swap → chờ task → xoá index tạm → nhả khóa.

---

## 4. Rủi ro và lưu ý

1. **Phụ thuộc hành vi Charabia theo phiên bản:** việc bỏ dấu/`đ→d` nằm trong nhân Meilisearch. Pin image Meilisearch (ví dụ thẻ phiên bản cố định trong Docker Compose), ghi lại phiên bản đã test, chạy lại integration test tiếng Việt khi nâng cấp. Không build Meilisearch từ nguồn với `default-features = false` thiếu `all-tokenizations`/`vietnamese`.
2. **Không thể phân biệt dấu:** `ma`/`má`/`mà`… cùng token; Meilisearch v1.60.1 không có thiết lập strict diacritics. Đây là đánh đổi đã chấp nhận theo ADR 0002; nếu UX cần “tìm đúng dấu” phải thiết kế thêm ngoài Meilisearch (không làm ở MVP).
3. **Chỉ 10 từ đầu của truy vấn:** tài liệu API nói rõ; Go nên cắt/chặn trước khi gửi để hành vi nhất quán và hiển thị gợi ý nếu người dùng nhập câu dài.
4. **Từ khớp chỉ ở metadata:** khi chỉ khớp `title`/`sectionTitle`, snippet `content` sẽ không tô; UI cần hiển thị phần tên được tô.
5. **`_formatted` có chèn tag highlight:** phải escape phần văn bản còn lại khi render HTML để tránh XSS; ưu tiên sentinel + tự bọc `<mark>`.
6. **Stop words tiếng Việt:** tài liệu nói phân biệt hoa/thường; mã Classifier chạy trước bước lowercase/bỏ dấu; **Chưa xác minh** cách Meilisearch chuẩn hoá danh sách stop words gửi lên. Để trống ở MVP; nếu bật phải integration test kỹ (gồm highlight stop words).
7. **SDK Go `TypoTolerance` thiếu `omitempty`:** dễ vô tình gửi `enabled: false` hoặc mảng `null`; luôn điền đủ trường. `Settings.StopWords`/`Synonyms` có `omitempty`: xoá bằng hàm reset. Retry mặc định của SDK (3 lần, 502/503/504, backoff tuyến tính) có thể làm tìm kiếm chậm tới ~6 giây khi Meilisearch lỗi; dùng `DisableRetries()` cho client tìm kiếm tương tác.
8. **Retry các request trả 202:** retry có thể enqueue thêm task; với upsert/delete/settings thì idempotent (tuy tốn hàng đợi), nhưng **swap thì không idempotent** (retry lần hai swap ngược). Kiểm tra task/lịch sử trước khi retry thao tác không chắc chắn; tốt nhất không tự retry swap.
9. **Distinct + hiển thị:** `distinctAttribute` làm mỗi Kinh/Truyện chỉ còn một Đoạn khớp nhất; nếu yêu cầu sản phẩm muốn liệt kê nhiều Phẩm/Đoạn khớp trong cùng Kinh thì phải bỏ distinct và tự gộp ở Go. **Chưa xác minh** ảnh hưởng chính xác của distinct tới `estimatedTotalHits`, `facetDistribution` và payload crop khi `attributesToRetrieve` bỏ `content`.
10. **Filter có dấu:** tài liệu chỉ khẳng định filter chuỗi không phân biệt hoa/thường, không nói bỏ dấu; dùng slug ASCII cho `type`, `hePhai`, `loaiChu`, còn `bo`/`nhomKinh`/`tags`/`chuDe` nên test filter với dữ liệu có dấu thật (hoặc lưu thêm slug filter nếu cần).
11. **Đồng thời khi rebuild:** thay đổi Xuất bản trong lúc rebuild có thể bị mất sau swap nếu không có cờ/watermark; cần khóa rebuild (lease trong MongoDB) và đối soát sau swap. **Chưa có cơ chế khóa phân tán sẵn trong Meilisearch.**
12. **Giới hạn kích thước/hàng đợi:** payload mặc định 100 MB; hàng đợi task ~10 GiB thì báo `no_space_left_on_device`; tối đa 1 triệu task (tự xoá 100K task cũ đã xong khi vượt). Ở quy mô SutraApp ít rủi ro nhưng nên giám sát `stats`/task queue và tránh tạo task vụn không cần thiết (gộp outbox theo `parentId`).
13. **Chưa xác minh / cần test thực tế trên v1.60.1:**
    - `_formatted` giữ nguyên dấu tiếng Việt khi truy vấn không dấu (suy ra từ mã nguồn `Matcher::format`, chưa chạy thử).
    - NFD/NFC đầu vào khác nhau và chữ `đ`/`Đ` khớp đúng sau pipeline; `showMatchesPosition` trả byte offset đúng trong chuỗi có dấu.
    - Hành vi stop words tiếng Việt có dấu/hoa thường; hành vi highlight stop words/synonyms.
    - `distinctAttribute: "parentId"` với nhiều Đoạn cùng Kinh/Truyện; `estimatedTotalHits`/`facetDistribution`; crop khi `content` không nằm trong `attributesToRetrieve`.
    - `attributesToHighlight`/`attributesToCrop` liệt kê trường không tồn tại ở một số loại tài liệu (ví dụ `yNghia` vắng ở Kinh, `content` vắng ở Thần chú) có gây lỗi `invalid_search_attributes_*` hay bị bỏ qua (nên test trước khi dùng chung request cho cả 3 loại, hoặc tách request theo nhóm).

---

## Khuyến nghị cho SutraApp

1. **Không tự bỏ dấu nội dung trước khi index.** Index văn bản gốc còn dấu (`title`, `sectionTitle`, `content`, `loiChu`, `yNghia`, `tags`, `chuDe`); để Meilisearch/Charabia tự viết thường + bỏ dấu + `đ→d` ở cả index và truy vấn. Giữ hàm `ChuanHoaTiengViet`/`ChuanHoaTruyVan` trong Go cho chuẩn hoá `q` (tinh thần ADR 0002), so khớp phụ và cắt 10 từ; **không** dùng chuỗi đã bỏ dấu làm trường hiển thị/index chính. Đề xuất thêm **ADR 0008** làm rõ thay đổi chi tiết này của ADR 0002 (không sửa ADR 0002).
2. **Dùng cách A (index gốc + `attributesToHighlight`/`attributesToCrop`)**, không nhân đôi trường `Norm`, không tự dựng snippet ở MVP; dùng sentinel tag + escape HTML phía render.
3. **Pin Meilisearch v1.60.1** trong Docker Compose (image chính thức), **`meilisearch-go v0.37.0`**, **`golang.org/x/text v0.45.0`**; ghi nhận yêu cầu Go tối thiểu theo README SDK (>= 1.21; quick start ghi Go 1.16+ là tài liệu cũ hơn — làm rõ trong plan khi chọn phiên bản Go của repo).
4. **Một index `sutraapp`, một tài liệu cho mỗi Đoạn (Kinh/Truyện) và một tài liệu cho mỗi Thần chú**, với `parentId` filterable + `distinctAttribute: "parentId"` để kết quả phẳng theo Kinh/Truyện/Thần chú; lọc nhóm bằng `type` (slug ASCII) và phân nhóm ở Go/facet; dùng slug ASCII cho `hePhai`, `loaiChu`, `type`.
5. **Settings:** dùng đúng payload ở §3.1 (thứ tự `searchableAttributes`, `filterableAttributes` tối thiểu, `rankingRules` mặc định v1.60.1, typo 5/9, `stopWords: []`, `synonyms: {}`, `maxTotalHits: 1000`, `searchCutoffMs: 1500`, `prefixSearch: "indexingTime"`). Tạo index + settings trước khi nạp dữ liệu; mọi thay đổi settings chờ task.
6. **Đồng bộ bằng outbox trong MongoDB** theo khóa cha (`kinh`/`truyen`/`than_chu`), worker đọc lại trạng thái mới nhất khi xử lý, upsert replace theo `id` ổn định (`kinh_<doanId>`, `truyen_<doanId>`, `thanchu_<id>`), xoá bằng `DeleteDocumentsByFilter("parentId = '<id>'")`; gộp thay đổi, retry backoff, dead-letter, đối soát định kỳ. Khi Meilisearch chết, Admin vẫn lưu MongoDB và outbox chờ; khi Meilisearch sống lại worker đồng bộ tiếp; nếu index trống lúc khởi động → rebuild từ MongoDB.
7. **Rebuild bằng index tạm + swap:** tạo `sutraapp_rebuild_<ts>` → settings → nạp batch chỉ nội dung Xuất bản → chờ task → đối soát + smoke query → khóa/watermark xử lý outbox tồn → `SwapIndexes` (chờ task, không retry mù) → `DeleteIndex` index tạm. Đóng gói thành lệnh/thao tác Admin.
8. **Lỗi & khả dụng:** client tìm kiếm `DisableRetries()` + timeout ~1,5 giây; bọc lỗi thành `ErrSearchUnavailable` → thông báo thân thiện, HTTP 503; mọi trang đọc Kinh/Truyện/Thần chú và tài khoản không phụ thuộc Meilisearch; health/readiness tách “đọc” và “tìm kiếm”. Worker dùng client riêng và retry ở tầng outbox, không retry swap.
9. **Integration test bắt buộc (ADR 0002):** dùng Meilisearch thật (Docker/testcontainers, pin v1.60.1) kiểm: truy vấn không dấu `kinh phap hoa` khớp “Kinh Pháp Hoa”/“Đại Bát Niết Bàn”; `_formatted` giữ dấu và chèn sentinel đúng; chỉ nội dung Xuất bản xuất hiện; xuất bản/sửa/lưu trữ/xoá/đổi metadata đồng bộ đúng; rebuild + swap; khi Meilisearch dừng, tìm kiếm báo lỗi thân thiện và trang đọc vẫn 200; `distinct` và payload/hit fields như mong đợi; `go test` với các ca `ma`/`má`… ghi nhận đánh đổi bỏ dấu.

---

## Điểm cần đưa vào /speckit.plan

- [ ] **ADR 0008 (đề xuất):** làm rõ ADR 0002 — Meilisearch/Charabia tự chuẩn hoá lossy (lowercase, bỏ dấu, `đ→d`) ở index và truy vấn; không lưu/không index bản đã bỏ dấu làm nội dung chính; Go chỉ chuẩn hoá `q` (và tiện ích phụ); ghi rõ giới hạn không phân biệt dấu và việc pin phiên bản Meilisearch + test khi nâng cấp.
- [ ] **Stack/phiên bản:** chốt Go version (theo README SDK >= 1.21), `github.com/meilisearch/meilisearch-go v0.37.0`, `golang.org/x/text v0.45.0`, image Meilisearch `v1.60.1` trong Docker Compose; cấu hình healthcheck container và API key chỉ ở server (không lộ ra client).
- [ ] **Tầng Go:** interface `SearchService`/`SearchClient` bọc SDK; hàm `ChuanHoaTiengViet`/`ChuanHoaTruyVan` (NFKD + `unicode.Mn` + `đ→d` + cắt 10 từ + gộp khoảng trắng); `DisableRetries()` + context timeout cho tìm kiếm; mapping lỗi → `ErrSearchUnavailable` + thông báo tiếng Việt thân thiện; không gọi Meilisearch khi `q` rỗng.
- [ ] **Settings khởi tạo:** `CreateIndex(primaryKey: "id")` + `UpdateSettings` đúng payload §3.1; luôn điền đủ `TypoTolerance`; dùng `ResetStopWords`/`ResetSynonyms` nếu cần xoá; chờ task `succeeded` trước khi nạp dữ liệu; kiểm tra `index_already_exists` khi khởi động.
- [ ] **Mô hình tài liệu & mapping 3 loại:** `kinh_<doanId>` / `truyen_<doanId>` / `thanchu_<id>`; trường chung + trường riêng; `parentId`, `type`, `hePhai`, `loaiChu` dùng slug ASCII; `nhomKinh` mảng tên theo thứ tự; `nhanSoKinh`/`nhanSoPham` là nhãn hiển thị; `doanId`, `doanIndex`, `slug`, `mucSlug` cho deep link; `content` đã bỏ cú pháp Markdown nhẹ; `capNhatLuc` số nguyên cho sort.
- [ ] **Outbox & worker:** collection + unique index gộp theo `(entityType, entityId)`; điểm ghi outbox tại mọi thao tác Admin (xuất bản, lưu trữ, xoá, sửa nội dung, sửa metadata cha/con); worker reconcile-style (đọc Mongo lúc xử lý, upsert hoặc `DeleteDocumentsByFilter parentId`), `WaitForTask`, backoff + jitter, dead-letter, đối soát định kỳ; xử lý trường hợp không có Mongo transaction (standalone) hoặc dùng transaction khi replica set.
- [ ] **Rebuild + swap:** lệnh/thao tác Admin rebuild; index tạm, nạp batch, kiểm tra `stats` + smoke query; cơ chế khóa/lease + watermark outbox khi rebuild; `SwapIndexes` không retry mù (kiểm tra task); xoá index tạm; tự rebuild khi khởi động nếu index thiếu/trống mà MongoDB có nội dung Xuất bản.
- [ ] **Truy vấn & hiển thị:** request search mẫu (highlight/crop/sentinel + escape); nhóm 3 nhóm Kinh/Truyện/Thần chú (3 truy vấn `type=...` hoặc 1 truy vấn + facet); hiển thị ngữ cảnh `Bộ • nhóm kinh… • Nhãn số kinh`, `Nhãn số phẩm`; deep link tới Đoạn; xử lý trường hợp chỉ khớp metadata; ghi chú `matchingStrategy` (`last` mặc định, `all` chặt hơn) trong tài liệu thiết kế UI.
- [ ] **Kiểm thử (bắt buộc theo ADR 0002):** integration test với Meilisearch thật kiểm các mục §Khuyến nghị mục 9; test unit cho hàm chuẩn hoá Go (NFC/NFD, `Đ`/`đ`/`ð`, chữ hoa, dấu câu, >10 từ); test lỗi khi Meilisearch tắt (tìm kiếm 503 thân thiện, đọc vẫn 200); test rebuild/swap và outbox retry; test `distinct`/`estimatedTotalHits`/crop với `content` không nằm trong `attributesToRetrieve` để chốt payload.
- [ ] **Vận hành/giám sát:** log lỗi SDK có `code` (không log API key/content nhạy cảm), metric số tài liệu Xuất bản vs `stats.numberOfDocuments`, cảnh báo task failed/outbox dead-letter; tài liệu pin phiên bản + quy trình nâng cấp Meilisearch (chạy lại test tiếng Việt, rebuild nếu cần).
- [ ] **Việc phải thử trước khi chốt chi tiết UI/API:** xác nhận `_formatted` giữ dấu khi `q` không dấu; xác nhận `attributesToHighlight`/`AttributesToCrop` với trường không tồn tại ở một số loại tài liệu (tách request theo loại nếu lỗi); nếu cần bật stop words/synonyms tiếng Việt thì test riêng (mặc định MVP để trống).
