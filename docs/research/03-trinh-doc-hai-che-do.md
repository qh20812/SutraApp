# Research 03 — Trình đọc hai chế độ Cuộn / Sách (lật trang) cho Kinh và Truyện

- Ngày: 2026-12-17
- Phạm vi: Kinh và Truyện (trang đọc); **không** áp dụng cho Thần chú và trang Admin.
- Nguồn: tài liệu sơ cấp (MDN, W3C/WAI, web.dev, Chrome/WebKit/CSS Transforms/CSSOM View, Next.js docs, Google Search Central). Mọi khẳng định kỹ thuật quan trọng đều kèm URL; mục không tìm được nguồn sơ cấp đủ chắc được đánh dấu **Chưa xác minh**.
- Lưu ý phiên bản: MDN/Next.js được truy cập ngày 2026-12-17; các mục "Baseline" ghi theo trang MDN tại thời điểm đọc.

---

## 1. Ràng buộc từ ADR và GLOSSARY

### 1.1 Từ ADR 0004 (trình đọc hai chế độ)

- Hai chế độ: **Cuộn** (mặc định) và **Sách — lật trang**; công tắc trên thanh công cụ, lựa chọn nhớ theo trình duyệt.
- Chế độ Sách:
  - Mobile: 1 trang. Desktop: 2 trang mở như sách, gáy giữa.
  - Trang đầu của Phẩm (hoặc Tụng phẩm, mục con) **để trống trang trái kiểu trang lót**, **trang lẻ nằm bên phải**.
  - Lật 3D CSS ~**350ms**, **không âm thanh**.
  - Cử chỉ: vuốt ngang, kéo mép trang, nhấn nút/chạm vùng mép, phím **← → / Space**.
  - `prefers-reduced-motion` hoặc máy yếu/không hỗ trợ 3D → chuyển trang **tức thì hoặc trượt nhẹ**.
  - Trang luôn chứa **trọn từng Đoạn** (chấp nhận khoảng trắng cuối trang); **chỉ cắt Đoạn khi bản thân Đoạn dài hơn một trang**.
  - Đo lại khi đổi cỡ chữ, kiểu chữ, xoay/kích thước màn hình và **giữ Đoạn đầu tiên đang xem**.
  - Số trang hiển thị tương đối ("Trang 3/…").
  - Lật hết trang cuối Phẩm **tự nối sang Phẩm kế** (lùi về Phẩm trước); URL đổi theo Phẩm `/kinh/{slug}/{pham-slug}`.
  - Tiến độ đọc vẫn lưu **mục con + Đoạn cuối cùng hiển thị**; nút "Đã đọc xong Phẩm" vẫn **thủ công** ở trang cuối Phẩm, không tự đánh dấu khi chỉ lật tới trang cuối.
  - Tìm kiếm/điều hướng mở đúng trang chứa Đoạn.
- Phân trang thực hiện **phía trình duyệt** sau khi tải font/đo DOM.
- **Toàn bộ nội dung của mọi trang vẫn render SSR đầy đủ trong HTML; trang không xem chỉ ẩn bằng CSS**, để SEO và deep link không phụ thuộc chế độ đọc.
- Animation **không bao giờ chặn thao tác**.
- Phạm vi: Kinh và Truyện đều có công tắc; Truyện không có Phẩm, trang chảy hết các Đoạn và dừng ở cuối truyện; Thần chú là trang giấy tĩnh một trang, không lật; trang Admin không áp dụng hiệu ứng sách.
- Test e2e tối thiểu: một cỡ mobile + một cỡ desktop, có/không `prefers-reduced-motion`.

### 1.2 Từ ADR 0005, 0006, 0007

- Định dạng do code kiểm soát từ **form cấu trúc**; thân bài là **Markdown nhẹ** (đậm/nghiêng/trích dẫn), không HTML tự do, không ảnh chèn tự do → nội dung từng Đoạn chủ yếu là văn bản + inline `strong`/`em`, có thể có `blockquote`. Điều này làm bài toán cắt Đoạn đơn giản hơn nhiều so với HTML tùy ý.
- Chế độ Sách: khối đầu đề đầy đủ (căn giữa) chỉ ở **trang đầu tiên của Phẩm/mục con**; các trang tiếp theo có **dải chạy mảnh** trên đầu trang (Tên Kinh / Tên Phẩm + "Trang x/…"). Trang Truyện: dải chạy là tên truyện + số trang.
- Ba mẫu trình bày (ADR 0006):
  - Đại thừa: đầu đề `Tên Kinh → Tên Phẩm → Nhãn số phẩm`; URL `/kinh/{slug}/{muc-slug}` với `muc-slug` là Phẩm.
  - Nam tông — Kinh rời: có Tụng phẩm tùy chọn hoặc một mục **Toàn văn** ẩn nhãn; đầu đề `BỘ • NHÓM KINH… → Tên Kinh → Nhãn số kinh`; dải chạy ghi Tên Kinh + Tụng phẩm (nếu có) + "Trang x/…"; Kinh chỉ có Toàn văn dùng Tên Kinh + "Trang x/…".
  - Nam tông — Tiểu Bộ: như Đại thừa, thêm dòng "TIỂU BỘ KINH".
  - URL: `/kinh/{slug}` cho Kinh (mở mục đầu tiên hoặc mục đọc gần nhất) và `/kinh/{slug}/{muc-slug}` cho Phẩm hoặc Tụng phẩm.
- Điểm mở rộng cho chế độ Sách từ ADR 0006: Kinh không chia Tụng phẩm dùng mục **Toàn văn** ẩn nhãn; nút đọc xong đổi nhãn ("Đã đọc xong Phẩm" / "Đã đọc xong Tụng phẩm" / "Đã đọc xong Kinh").
- ADR 0007 (Hỏi SutraApp, giai đoạn 2): trích dẫn câu trả lời phải là deep link tới Đoạn, hoạt động ở **cả chế độ Cuộn và Sách** → neo `id` Đoạn và cơ chế mở đúng trang là hợp đồng dùng chung, không chỉ cho tìm kiếm.

### 1.3 Từ GLOSSARY (bắt buộc dùng đúng thuật ngữ)

`Kinh` · `Truyện` · `Thần chú` · `Bộ` · `Nhóm kinh` · `Phẩm` · `Tụng phẩm` · `Toàn văn` · `Đoạn` · `mục con` (Phẩm/Tụng phẩm/Toàn văn) · `Hệ phái` · `Nhãn số phẩm` · `Nhãn số kinh` · `dải chạy mảnh` · `Highlight` · `Ghi chú` · `Tiến độ đọc` · `Xuất bản`. Không dùng "câu" cho Đoạn, không dùng "chương" cho Phẩm/Tụng phẩm, không dùng "mục lục/danh mục" cho Nhóm kinh.

---

## 2. Phát hiện chính (có trích dẫn)

### 2.1 Đo chữ, font và phân trang phía trình duyệt

1. **Chờ font xong rồi mới đo.** `document.fonts.ready` trả về Promise chỉ resolve khi tài liệu đã tải xong font, các thao tác layout hoàn tất và không cần tải thêm font ([MDN — FontFaceSet.ready](https://developer.mozilla.org/en-US/docs/Web/API/FontFaceSet/ready)). Vẫn nên nghe thêm sự kiện `loadingdone`/`loadingerror` của `FontFaceSet` cho trường hợp font được yêu cầu muộn (ví dụ sau khi đổi kiểu chữ), vì `ready` gắn với trạng thái tải font của tài liệu.
2. **FOUT/CLS do font thay thế.** web.dev giải thích font swap làm chữ đổi kích thước → layout shift, ảnh hưởng CLS; khuyến nghị `font-display: optional` cho thân bài nếu ưu tiên ổn định, hoặc `swap` nhưng phải tải font sớm; có thể dùng `size-adjust` để giảm chênh lệch metric giữa font fallback và font web ([web.dev — Best practices for fonts](https://web.dev/articles/font-best-practices)). Next.js (`next/font`) mặc định self-host, preload và sinh font fallback đã điều chỉnh metric, `display: swap` ([Next.js — How to prevent flash before hydration](https://nextjs.org/docs/app/guides/preventing-flash-before-hydration)).
3. **Đo theo dòng bằng Range API.** `Range.getClientRects()` trả danh sách `DOMRect` của vùng chữ trong Range, được tổng hợp từ `Element.getClientRects()` của các phần tử trong Range ([MDN — Range.getClientRects](https://developer.mozilla.org/en-US/docs/Web/API/Range/getClientRects)). Đây là cách chuẩn để lấy hình học các dòng của một Đoạn (kể cả khi Đoạn có `strong`/`em` xen kẽ) mà không phải tách chữ thành từng phần tử.
4. **Tìm vị trí ký tự theo tọa độ.** `document.caretPositionFromPoint(x, y)` (Baseline 2025, mới khả dụng) trả `CaretPosition` gồm node và offset ký tự tại điểm; bản không chuẩn `document.caretRangeFromPoint()` của WebKit có thể dùng làm fallback ([MDN — caretPositionFromPoint](https://developer.mozilla.org/en-US/docs/Web/API/Document/caretPositionFromPoint)). Có thể dùng để dò đầu dòng kế tiếp khi cắt Đoạn dài, nhưng cần fallback hai nhánh.
5. **Đo Đoạn bằng container đo ẩn (không `display:none`).** `display:none` làm phần tử không được render (không có layout để đo). Cách chuẩn là đặt một bản đo `position:absolute; visibility:hidden` (vẫn layout) cùng chiều rộng, cùng token typography (cỡ chữ, kiểu chữ, line-height, letter-spacing, padding) với trang thật. Bản đo này không nên nằm trong tổ tiên có `transform`/`perspective` để tránh lệch tọa độ.
   - **Không cần CSS multi-column để cắt trang:** `break-inside: avoid` chỉ ngăn ngắt giữa hộp, `break-after: column` có thể ép ngắt cột trong multi-column ([MDN — break-inside](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/break-inside)), nhưng nội dung trong một container multi-column nằm liền nhau, khó tách từng cột thành từng trang 3D riêng và khó neo `Highlight`/tap theo Đoạn. Khuyến nghị: **đo bằng DOM + Range API, tự dựng danh sách trang**, không dùng CSS columns để render sách.
6. **Nội dung dài và chi phí DOM.** Với Kinh rất dài, `content-visibility: auto` + `contain-intrinsic-size` cho phép bỏ qua việc render phần ngoài khung nhìn và giữ kích thước ước lượng; web.dev báo cáo cải thiện hiệu năng render lần đầu đáng kể trên trang chia khối ([web.dev — content-visibility](https://web.dev/articles/content-visibility), [MDN — content-visibility](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/content-visibility)). **Lưu ý:** `content-visibility` là giá trị `contain` gây paint containment, và theo MDN nó buộc `transform-style` của phần tử đó về `flat` nếu đặt trên chính phần tử `preserve-3d` ([MDN — transform-style](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/transform-style)). Vì vậy chỉ dùng `content-visibility` trên khối mục con/khối nội dung ngoài cùng (chế độ Cuộn hoặc trang ẩn), **không** đặt trên `.leaf`/`.spread` đang lật 3D.
7. **Markdown nhẹ giúp cắt Đoạn dài.** Vì thân bài chỉ có đậm/nghiêng/trích dẫn (ADR 0005), một Đoạn chỉ gồm các run inline (và có thể bọc trong `blockquote`). Khi cần cắt Đoạn dài hơn trang, có thể tách theo offset ký tự trên các text node; không cần xử lý ảnh, bảng, iframe hay HTML tự do.
8. **Điểm cắt phải rơi vào ranh giới dòng.** Cắt theo chiều cao trang tùy tiện sẽ cắt ngang dòng chữ. Phải xác định các dòng của Đoạn (từ `Range.getClientRects()` hoặc offset ký tự đầu mỗi dòng) rồi cắt tại đầu dòng kế tiếp không vừa trang.
9. **Giới hạn cần kiểm thử thực tế (Chưa xác minh đầy đủ):**
   - Chênh lệch giữa `getBoundingClientRect()` (hộp dòng, gồm khoảng leading của `line-height`) và `Range.getClientRects()` (hộp glyph) khi font có ascent/descent bất thường hoặc `line-height` lớn; nên suy ra bước dòng từ chiều cao khối / số dòng khi kiểu chữ đồng nhất, và test với font tiếng Việt có dấu thực tế.
   - Trường hợp cực đoan: một dòng cao hơn cả trang (cỡ chữ rất lớn trên màn hình rất thấp). ADR không quy định; cần fallback (giảm cỡ tối thiểu theo viewport, cho phép tràn/cuộn trong trang, hoặc gợi ý chuyển Cuộn).

### 2.2 Hai trang desktop, trang lót và ghép trang

- Theo quy ước sách in: trang **1** (trang đầu mục con) nằm bên **phải** (recto), trang trái là **trang lót trống**. Các spread theo thứ tự:
  - `S0 = [lót trống, p0]`
  - `S1 = [p1, p2]`
  - `S2 = [p3, p4]` …
  - Nếu tổng số trang chẵn, spread cuối có `[p_{n-1}, trống]` bên phải; khi nút "Trang sau" ở spread cuối Phẩm được bấm, chuyển sang `S0` của Phẩm kế (trang lót trở lại).
- **Số trang (1-based)** khớp vật lý sách: trang lẻ bên phải (`p0` = Trang 1), trang chẵn bên trái (`p1` = Trang 2, `p2` = Trang 3). Dải chạy mảnh hiển thị "Trang x/y" theo trang vật lý.
- **Mobile 1 trang:** không có trang lót; `p0` là trang đầu tiên; lật tuần tự `p0 → p1 → …`.
- **Truyện:** một luồng trang liên tục cho toàn bộ Truyện (đầu đề riêng ở trang đầu, không lặp theo mục con); nút "Trang sau" bị vô hiệu ở trang cuối; không tự nối sang đâu.
- **Kinh chỉ có Toàn văn:** toàn bộ Kinh là một mục con duy nhất; URL `/kinh/{slug}` (ADR 0006 không định nghĩa `muc-slug` cho Toàn văn ẩn nhãn). Có tự nối sang Kinh kế khi hết trang cuối Kinh không → **chưa quy định trong ADR**, cần chốt khi lập plan.
- **Một trang vật lý chỉ nên tồn tại một lần trong DOM** để tránh trùng `id` của Đoạn/Highlight khi đang lật. Khi lật, trang đang rời và trang sắp tới được tái sử dụng chính phần tử trang đó ở vai trò hai mặt của "lá lật"; sau animation mới gán lại slot tĩnh (xem §3.5).

### 2.3 Ổn định khi đo lại, hydration, chống nhảy vị trí

1. **Server không biết số trang.** Phân trang phụ thuộc font/cỡ chữ/kiểu chữ/kích thước màn hình nên chỉ tính được ở trình duyệt. Vì vậy cách diễn đạt "mọi trang vẫn render SSR đầy đủ trong HTML, trang không xem chỉ ẩn bằng CSS" (ADR 0004) cần hiểu thống nhất:
   - SSR render **toàn bộ Đoạn của tất cả mục con** trong một luồng đọc duy nhất, mặc định Cuộn; không cần JS vẫn đọc/SEO/deep link được.
   - Sau khi hydrate và đo, ở chế độ Sách client nhóm các Đoạn (hoặc phần cắt của Đoạn dài) thành các trang; **mọi trang đều tồn tại trong DOM**, trang không xem ẩn bằng CSS (và nên thêm `inert` khi ẩn).
   - Không có cách SSR chính xác "ranh giới trang" khi chưa biết kích thước/font của từng máy; nếu cố render sẵn mỗi Đoạn một trang thì sẽ sai yêu cầu "trang chứa trọn Đoạn" khi màn hình nhỏ/cỡ chữ lớn.
   - Cần đưa điểm diễn giải này vào phần làm rõ của kế hoạch để người sở hữu xác nhận.
2. **Hydration mismatch với lựa chọn lưu trong `localStorage`.**
   - `localStorage` lưu theo origin, tồn tại qua các phiên, không hết hạn; có thể ném `SecurityError` khi chính sách chặn lưu trữ hoặc origin không hợp lệ (ví dụ `file:`/`data:`) và tab ẩn danh xóa khi đóng tab cuối ([MDN — Window.localStorage](https://developer.mozilla.org/en-US/docs/Web/API/Window/localStorage)). Vì vậy mọi lần đọc/ghi phải bọc `try/catch`, lỗi thì rơi về Cuộn.
   - Next.js liệt kê "dùng `localStorage`/`window` trong logic render" là nguyên nhân hydration error điển hình; khuyến nghị render server và client giống nhau ở lần đầu, chỉ chuyển phần phụ thuộc trình duyệt sau khi hydrate hoặc xử lý bằng script chạy trước paint ([Next.js — Text content does not match server-rendered HTML](https://nextjs.org/docs/messages/react-hydration-error)).
3. **Script inline trong `<head>` + lazy initializer.** Next.js hướng dẫn cách chuẩn cho trạng thái client-only (theme, persisted UI): một `<script>` inline chạy đồng bộ khi HTML đang được parse, đọc `localStorage` và đặt attribute lên `<html>` **trước paint đầu tiên**; dùng `suppressHydrationWarning` trên `<html>`; state React khởi tạo lazy từ cùng nguồn để khớp DOM; script inline cần nonce nếu có CSP nghiêm ngặt; không nên đọc cookie ở root layout vì làm mất static prerender ([Next.js — How to prevent flash before hydration](https://nextjs.org/docs/app/guides/preventing-flash-before-hydration)).
   - **Đề xuất cho SutraApp:** `<html data-reader-mode="scroll">` mặc định; inline script chỉ đặt `data-reader-mode="book"` khi `localStorage["sutra:reader-mode"] === "book"`. CSS chỉ chuyển sang bố cục sách khi có thêm `data-paginated="true"` (do React đặt sau khi phân trang xong), để trước khi JS chạy người đọc vẫn thấy nội dung Cuộn đầy đủ, không bao giờ thấy trang trắng.
4. **`useLayoutEffect` để đo trước khi trình duyệt vẽ lại.** Theo React, `useLayoutEffect` chạy sau khi commit DOM và **trước khi trình duyệt repaint**; state update trong đó được xử lý trước paint, tránh nháy; nhưng nó **chặn paint**, chỉ chạy ở client, không chạy khi SSR, và React khuyến nghị chỉ dùng khi thực sự cần đo layout rồi render lại (nếu dùng `useEffect` có thể nháy layout như ví dụ tooltip) ([React — useLayoutEffect](https://react.dev/reference/react/useLayoutEffect)). Next.js nhấn mạnh thêm: `useLayoutEffect` chạy sau hydration, nên nó chặn được nháy *giữa hydration và paint*, không chặn được nháy *giữa lúc HTML tới và lúc React hydrate* ([Next.js — Preventing flash](https://nextjs.org/docs/app/guides/preventing-flash-before-hydration)). Kết hợp: inline script xử lý trước hydration; `useLayoutEffect` xử lý đo/phân trang/neo Đoạn sau hydration trước paint.
5. **ResizeObserver và vòng lặp.** `ResizeObserver` báo thay đổi kích thước content/border box; callback của spec được gọi **trước paint**; thay đổi kích thước gây thêm resize có thể sinh lỗi "ResizeObserver loop completed with undelivered notifications" và nháy layout nếu xử lý đồng bộ trong callback ([MDN — ResizeObserver](https://developer.mozilla.org/en-US/docs/Web/API/ResizeObserver)). Cách phòng: so sánh kích thước với giá trị mong đợi để bỏ qua không đổi, hoặc hoãn phần ghi DOM sang `requestAnimationFrame`; không ghi kích thước lên chính phần tử đang bị quan sát trong cùng callback.
6. **Chiều cao khung đọc trên mobile.** Thanh địa chỉ trình duyệt ẩn/hiện làm `100vh`/`100dvh` đổi liên tục; `svh` là viewport nhỏ (ổn định, thanh địa chỉ hiện), `lvh` là viewport lớn, `dvh` thay đổi động theo chrome ([web.dev — The large, small, and dynamic viewport units](https://web.dev/blog/viewport-units)). Nếu khung đọc dùng `100dvh` và phân trang theo chiều cao khung, mỗi lần cuộn/nhấp thanh địa chỉ có thể kích hoạt đo lại và nhảy trang. **Khuyến nghị:** dùng `100svh` (hoặc chiều cao cố định tính một lần từ `100svh`) cho `stage` chế độ Sách để tránh đo lại liên tục; chỉ đo lại khi chiều rộng đổi hoặc chiều cao đổi có ý nghĩa (xoay màn hình, đổi cỡ chữ/kiểu chữ).
7. **CLS và chống nhảy.** Layout shift tính khi phần tử đang hiển thị đổi vị trí giữa hai frame; thao tác người dùng trong 500ms gần nhất (tap/click/keypress rời rạc) được miễn, nhưng **scroll/kéo liên tục không được miễn**; dùng `transform`/`translate` để di chuyển thay vì `top/left/width/height`; tôn trọng `prefers-reduced-motion` ([web.dev — Cumulative Layout Shift](https://web.dev/articles/cls)). Vì vậy: mọi thay đổi trang sau lần đầu nên được tính xong trước paint (đo trong mirror ẩn rồi commit state một lần trong `useLayoutEffect`/rAF), không cập nhật từng trang trong khi người dùng đang thấy layout cũ; khi đổi cỡ chữ/kiểu chữ nên chặn thao tác lật trong lúc tính (rất ngắn) rồi áp kết quả một lần, neo về Đoạn đầu tiên.
8. **Giữ Đoạn đầu tiên đang xem.**
   - Trước khi đo lại: xác định `anchorDoanId` = Đoạn đầu tiên theo thứ tự đọc trong spread hiện tại (trang trái trước, rồi trang phải; nếu trang trái chỉ là phần tiếp của Đoạn bắt đầu từ trang trước thì vẫn là Đoạn đó).
   - Sau khi đo lại: tìm trang chứa **phần đầu tiên** (part 0) của `anchorDoanId`; đặt spread chứa trang đó (mobile: trang đó). Nếu `anchorDoanId` chưa được phân trang (Phân trang lười), phân trang mục con chứa nó trước.
   - Khi đổi Cuộn ↔ Sách: Cuộn → Sách mở trang chứa Đoạn đầu tiên đang ở đỉnh khung nhìn (hoặc Đoạn trong Tiến độ đọc nếu vừa mới vào); Sách → Cuộn cuộn `scrollIntoView` tới Đoạn đầu tiên của spread hiện tại. Cần điều này để "Đoạn đầu tiên đang xem" nhất quán giữa hai chế độ.
9. **Tiến độ đọc — không lưu số trang.** Mỗi lần spread/trang đổi (sau khi animation kết thúc hoặc ngay khi commit), cập nhật `Đoạn cuối cùng hiển thị` (Đoạn cuối trong trang phải của spread, hoặc trang hiện tại trên mobile) và `mục con`; debounce ghi mạng. Không ghi khi đang giữa animation; không tự bật "đã đọc xong" khi tới trang cuối.
10. **Số trang tương đối.** Sau khi phân trang một mục con, tổng số trang của mục con đã biết → hiện "Trang x/y". Với Kinh dài, nếu chỉ phân trang mục con hiện tại và mục kế (lười), trong lúc mục kế chưa tính xong có thể hiện "Trang x/…" đúng như ADR cho phép, hoặc chỉ hiện "Trang x" cho tới khi có tổng. Không bao giờ hiển thị tổng ước lượng sai.

### 2.4 Hiệu ứng lật 3D CSS, tương thích Safari/iOS và hiệu năng

1. **Kiến thức CSS 3D cốt lõi (MDN):**
   - `transform-style: preserve-3d` giữ con trong không gian 3D; **không kế thừa**, phải đặt trên phần tử có con cần 3D; mặc định `flat` ([MDN — transform-style](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/transform-style)).
   - Các giá trị "grouping property" buộc trình duyệt flatten con về `flat` dù đã đặt `preserve-3d`: `overflow` khác `visible`/`clip`; `opacity` < 1; `filter` khác `none`; `clip` khác `auto`; `clip-path` khác `none`; `isolation: isolate`; `mask-image`/`mask-border-source` khác `none`; `mix-blend-mode` khác `normal`; `contain: paint` (kể cả `content-visibility: hidden` và các giá trị gây paint containment) ([MDN — transform-style](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/transform-style)). WebKit cũng xác nhận `overflow: hidden` thay `preserve-3d` là **by design** vì phải flatten để clip ([WebKit Bug 48386](https://bugs.webkit.org/show_bug.cgi?id=48386)).
   - Hệ quả thực hành: **không** đặt `overflow: hidden`, `opacity` < 1, `filter`, `border-radius` + clip trực tiếp lên `.spread`/`.leaf` đang `preserve-3d`. Việc bo góc/clip/bóng phải nằm trên **mặt trang con** (`leaf-face`) hoặc pseudo-element của mặt trang.
   - `backface-visibility: hidden` ẩn mặt sau khi bị lật quay lưng; **không kế thừa** (mặc định `visible`); không có tác dụng với biến đổi 2D không phối cảnh ([MDN — backface-visibility](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/backface-visibility)). Ví dụ khối lập phương của MDN đặt `backface-visibility: inherit` trên từng `.face`; với lá lật nên đặt trực tiếp `backface-visibility: hidden` trên cả `.leaf-face--front` và `.leaf-face--back` (không chỉ trên `.leaf`).
   - `perspective` đặt trên khung chứa spread (ví dụ `perspective: 2000–2400px`, giá trị cụ thể là lựa chọn thẩm mỹ **Chưa xác minh**). `transform-origin` của lá lật phải là **gáy**: `left center` khi lật trang phải sang trái (tiến), `right center` khi lật trang trái sang phải (lùi). Mặt sau xoay sẵn `rotateY(180deg)` để khi lá lật đủ 180° thì mặt sau hiển thị đúng chiều.
2. **Mô hình lật một lá hai mặt (đề xuất):**
   - Spread hiển thị tĩnh: trang trái + trang phải. Khi lật tiến: trang phải hiện tại trở thành **mặt trước** của lá (đặt ở nửa phải, gốc `left center`), trang trái kế tiếp trở thành **mặt sau** (nội dung đã xoay `rotateY(180deg)`); `rotateY` của lá chạy `0 → -180deg` trong ~350ms. Khi lật lùi: đối xứng — trang trái hiện tại là mặt lật khỏi nửa trái, trang phải trước đó là mặt sau.
   - Sau khi animation xong (hoặc bị hủy vì người dùng bấm tiếp), gán lại slot: trang vừa lật thành trang tĩnh bên trái, trang kế thành trang tĩnh bên phải, trang cũ vào tập ẩn; gỡ class lật.
   - Chỉ 1 lá lật tồn tại tại một thời điểm; mọi trang chỉ có **một phần tử DOM** (tái sử dụng theo slot), tránh nhân đôi `id` Đoạn và tránh phải clone nội dung lớn.
3. **Hiệu năng animation (web.dev):**
   - Chỉ animate `transform` và `opacity` để giữ animation ở giai đoạn composite; tránh thuộc tính gây layout/paint; kiểm tra bằng Chrome DevTools (Performance: mục Rendering/Painting; FPS meter; Paint flashing) ([web.dev — High-performance CSS animations](https://web.dev/articles/animations-guide)).
   - `will-change: transform` tạo layer để repaint cục bộ, nhưng MDN cảnh báo: **chỉ dùng khi thực sự có vấn đề hiệu năng**, không đặt trên nhiều phần tử hoặc trên vùng lớn (tốn bộ nhớ, có thể làm chậm đi), nên bật bằng script trước khi animation và gỡ (`auto`) sau khi xong; `will-change` có thể tạo stacking context; MDN cũng ghi nhận trường hợp dùng `will-change` trong stylesheet cho trang lật như album/slide deck là hợp lý nhưng phải cẩn trọng ([MDN — will-change](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/will-change), [web.dev — animations-guide](https://web.dev/articles/animations-guide)).
   - Với SutraApp: chỉ đặt `will-change: transform` trên `.leaf` trong lúc lật (bật trước ~1 frame hoặc ngay khi bắt đầu kéo, tắt sau `transitionend`/`animationend`); không đặt lên toàn bộ `.stage`/`body`. Tránh `box-shadow` blur lớn chạy theo lá (web.dev lưu ý blur/shadow vẽ tốn kém); bóng gáy nên là gradient pseudo-element tĩnh hoặc animate nhẹ `opacity` trên mặt trang.
   - Mỗi frame 60Hz có ngân sách ~16,7ms (kiến thức phổ thông; chưa có URL sơ cấp cụ thể trong đợt khảo sát này — **Chưa xác minh bằng nguồn sơ cấp**). Trong lúc lật: không đọc layout (`getBoundingClientRect`, `offsetHeight`) trong handler `pointermove`; chỉ ghi transform qua rAF.
4. **Lưu ý Safari/iOS (một phần chưa xác minh):**
   - Flatten do `overflow: hidden`/`opacity`/`filter` trên tổ tiên `preserve-3d` là hành vi theo chuẩn/WebKit ([MDN — transform-style](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/transform-style), [WebKit Bug 48386](https://bugs.webkit.org/show_bug.cgi?id=48386)). Tránh các thuộc tính này trên `.leaf`/`.spread`; đặt clip/bo góc/đổ bóng trên `.leaf-face`.
   - `backface-visibility` không kế thừa → đặt trên từng mặt. Có báo lỗi trình duyệt/vấn đề thực tế khi mặt sau của phần tử cha bị lật vẫn lộ nội dung con hoặc khi animation transform làm hỏng `backface-visibility` của con (ví dụ [Chromium issue 41378697](https://issues.chromium.org/41378697) theo kết quả tìm kiếm). Cách giảm rủi ro: không đặt nội dung 3D lồng bên trong mặt phẳng trang; mỗi mặt đặt `backface-visibility: hidden` + `transform: translateZ(0)`/`rotateY(...)` riêng; có thể ẩn hẳn nội dung mặt không nhìn thấy ở gần 90° bằng cách đổi `visibility`/`opacity` tại thời điểm giữa animation nếu phát hiện lỗi trên thiết bị thật.
   - Z-index/stacking trong ngữ cảnh 3D và tương tác với `border-radius` + clip trên Safari: hành vi chi tiết theo phiên bản Safari/iOS **Chưa xác minh từ nguồn sơ cấp** — bắt buộc test trên Safari desktop + iOS thật (kể cả khi `prefers-reduced-motion` bật/tắt). Không dùng tiền tố `-webkit-backface-visibility` như cách xử lý mặc định vội vàng; chỉ thêm nếu test thực tế chứng minh cần và không gây lỗi (khuyến nghị cộng đồng, **Chưa xác minh**).
   - iOS Safari: Pointer Events đã được hỗ trợ (Baseline "widely available" theo MDN); vuốt mép màn hình có thể trùng cử chỉ back/forward của hệ điều hành → chỉ bắt đầu kéo mép trong vùng mép **của trang** (cách mép màn hình một khoảng an toàn hoặc dùng phần mép trong của trang), và test trên thiết bị thật. Hành vi cụ thể của cử chỉ hệ thống với vùng mép **Chưa xác minh**.
5. **Phát hiện máy yếu/không hỗ trợ 3D và chế độ thay thế:**
   - Không hỗ trợ 3D: kiểm tra bằng `CSS.supports('transform-style', 'preserve-3d')` và `CSS.supports('perspective', '1px')` ([MDN — CSS.supports()](https://developer.mozilla.org/en-US/docs/Web/API/CSS/supports_static)); nếu không có hoặc lỗi thời → chế độ "lật tức thì" hoặc "trượt nhẹ" (crossfade/translate 2D ngắn).
   - `prefers-reduced-motion: reduce`: theo MDN, người dùng bật thiết lập giảm chuyển động; nên bỏ hoặc thay animation gây khó chịu, có thể dùng chuyển cảnh nhẹ ([MDN — prefers-reduced-motion](https://developer.mozilla.org/en-US/docs/Web/CSS/@media/prefers-reduced-motion)). W3C WAI có tiêu chí 2.3.3 Animation from Interactions (AAA) và kỹ thuật C39/SCR40 dùng `prefers-reduced-motion` trong CSS và JavaScript ([WAI — Understanding SC 2.3.3](https://www.w3.org/WAI/WCAG22/Understanding/animation-from-interactions.html)). Trong JS: `matchMedia('(prefers-reduced-motion: reduce)')` và nghe `change`; ADR 0004 yêu cầu đã chốt: tức thì hoặc trượt nhẹ, không theo ngón tay 3D.
   - Máy yếu: không có API chuẩn cho "điểm hiệu năng". `navigator.deviceMemory` là API **không chuẩn** (đánh dấu "Limited availability" trên MDN), **chỉ có ở Chromium (Chrome/Edge/Opera/Android/WebView/Samsung), không có ở Firefox và Safari** ([MDN — Navigator.deviceMemory](https://developer.mozilla.org/en-US/docs/Web/API/Navigator/deviceMemory)); `navigator.hardwareConcurrency` được hỗ trợ rộng (Chrome 37+, Firefox 48+, Safari 15.4+) ([MDN — Navigator.hardwareConcurrency](https://developer.mozilla.org/en-US/docs/Web/API/Navigator/hardwareConcurrency)). **Khuyến nghị heuristic (ngưỡng cụ thể Chưa xác minh):** coi là yếu nếu `deviceMemory` có và < 2–4 GB, hoặc `hardwareConcurrency` ≤ 2, hoặc `matchMedia('(prefers-reduced-motion: reduce)')`, hoặc đang tiết kiệm dữ liệu; ngoài ra đo thời lượng animation đầu tiên và tự hạ cấp sang trượt nhẹ/tức thì nếu frame bị rớt kéo dài. Không dùng user-agent để đoán.
   - Chế độ thay thế vẫn phải đủ chức năng: chuyển trang tức thì hoặc trượt ngang 2D ngắn (ví dụ 120–150ms, chỉ `transform`/`opacity`), giữ nguyên bàn phím, nút, vùng chạm, thông báo `aria-live`; không phụ thuộc hiệu ứng để thông báo đổi trang.
6. **Danh sách việc để đạt 60fps (tóm tắt):**
   - Chỉ animate `transform` (và `opacity` cho bóng mờ), không animate `width/height/top/left/box-shadow/filter`.
   - `perspective` ở khung cha; `.spread`/`.leaf` `preserve-3d`; không `overflow/opacity/filter/contain` trên tổ tiên 3D; clip/bo góc/bóng trên `.leaf-face`.
   - `backface-visibility: hidden` trên từng mặt; nội dung tĩnh trong mặt, không lồng 3D.
   - `will-change: transform` bật bằng JS trước lúc lật, tắt sau khi xong; không rải khắp trang.
   - `pointermove` chỉ ghi nhận delta, cập nhật transform trong `requestAnimationFrame`; không đọc layout trong vòng kéo.
   - Khi animation chạy, trang ẩn dùng `display:none` + `inert`; chỉ 2–3 trang liên quan hiện trong DOM layout.
   - Nội dung trang đã được đo/phân trang sẵn; lật trang không kích hoạt đo lại hay render lại nội dung lớn (chỉ đổi slot/class, nội dung trang lật đã render sẵn).
   - `animationend`/`transitionend` là nguồn hoàn tất, nhưng có timeout an toàn (ví dụ 2× thời lượng) để không kẹt trạng thái nếu event không bắn (tab nền, trình duyệt tối giản).
   - Test trên Chrome Android tầm trung thật + Safari iOS thật với Performance/FPS; kiểm tra có/không reduced motion.

### 2.5 Cử chỉ, bàn phím và trợ năng

1. **Pointer Events là một mô hình thống nhất cho chuột/cảm ứng/bút.** Sự kiện chính: `pointerdown`, `pointermove`, `pointerup`, `pointercancel`; có `pointerId`, `pointerType`, `isPrimary`; nên xử lý pointer chính, bỏ qua multi-touch (ngón thứ hai) ([MDN — Pointer events](https://developer.mozilla.org/en-US/docs/Web/API/Pointer_events)).
2. **`setPointerCapture` và implicit capture.**
   - Trên touch, trình duyệt thường thực hiện implicit pointer capture ngay khi `pointerdown`; với chuột, gọi `setPointerCapture(pointerId)` khi đã xác định là kéo ngang để tiếp tục nhận `pointermove`/`pointerup` dù con trỏ ra ngoài phần tử ([MDN — Pointer events](https://developer.mozilla.org/en-US/docs/Web/API/Pointer_events)). Nếu cần di chuyển DOM phần tử capture thì gọi `setPointerCapture` sau khi di chuyển.
   - Không nên capture ngay lúc `pointerdown` trên mọi cú chạm, vì có thể làm thay đổi target của sự kiện `click`/compatibility mouse events và phá "tap Đoạn mở bong bóng". Thiết kế: bắt đầu theo dõi ở `pointerdown` (lưu `startX/startY/time/pointerId`); chỉ capture + bắt đầu kéo khi vượt ngưỡng ngang (ví dụ vượt 8–12px và rõ hướng ngang — ngưỡng là đề xuất, **Chưa xác minh**). Hủy khi `pointercancel` (trình duyệt quyết định cho cuộn/zoom) hoặc khi đang không ở chế độ Sách.
3. **`touch-action`.** `touch-action: pan-y` cho phép trình duyệt xử lý cuộn dọc tự nhiên, còn các thao tác ngang để JS xử lý; `none` tắt hoàn toàn hành vi cảm ứng mặc định của trình duyệt trên vùng đó; `manipulation` chỉ cho cuộn/zoom ([MDN — Pointer events, mục touch-action](https://developer.mozilla.org/en-US/docs/Web/API/Pointer_events)). Trong chế độ Sách (không có cuộn dọc) có thể dùng `touch-action: pan-y` trên khung đọc để tránh chặn cuộn dọc/overscroll và không phá pinch-zoom trợ năng; không đặt `touch-action: none` lên toàn trang. Không gọi `preventDefault` ở `pointerdown` vô điều kiện.
4. **Phân biệt tap Đoạn với vuốt/kéo mép:**
   - Chỉ coi là tap khi: một pointer chính, tổng di chuyển < ngưỡng (ví dụ 8–10px), thời gian ngắn (< ~500ms), không bị `pointercancel`, vùng chạm không nằm trong phần tử tương tác khác (`a`, `button`, `input`, `summary`…), và **không có bôi đen văn bản** (`window.getSelection()` đang rỗng/thu gọn). Tap mở bong bóng Highlight / Ghi chú / Sao chép cho đúng Đoạn đó (kể cả Đoạn bị cắt nhiều phần — mọi phần mang cùng `data-doan-id`).
   - Vuốt ngang: theo dõi delta X; khi kết thúc, nếu vượt ngưỡng khoảng cách hoặc vận tốc thì lật trang tương ứng; nếu không, đàn hồi về vị trí cũ. Trong chế độ Sách có thể cho lượt nhẹ theo ngón tay (nhưng tắt khi reduced motion/máy yếu).
   - Kéo mép trang: vùng bắt đầu kéo ở mép ngoài của trang (trái của trang trái = lật lùi; phải của trang phải = lật tiến) — không bắt đầu kéo mép nếu chạm từ giữa trang (tránh xung đột vuốt ngang không chủ đích); chỉ phần đã kéo hiện lá lật, còn lại là trang tĩnh; khi nhả quyết định hoàn tất/hủy theo ngưỡng tiến độ hoặc vận tốc.
   - Vùng chạm mép (tap) là phương án nhẹ: nút trong suốt ở mép trái/phải (không chặn thao tác chọn chữ/Đoạn ở giữa), có nhãn trợ năng ("Trang trước"/"Trang sau") và không hiện trên màn hình cảm ứng nếu không cần.
   - Trong lúc kéo, nếu có thao tác khác (bấm nút, phím) → animation hiện tại phải nhường: nhảy tới trạng thái cuối hoặc đảo hướng ngay, "animation không bao giờ chặn thao tác" (ADR 0004).
5. **Bàn phím:**
   - Phím cần hỗ trợ theo ADR: `ArrowLeft`, `ArrowRight`, `Space`; bổ sung tùy chọn `PageUp`, `PageDown`, `Home` (đầu mục con), `End` (cuối mục con) nếu không xung đột.
   - **Không cướp phím** khi focus đang ở phần tử nhập liệu/tương tác: kiểm tra `event.defaultPrevented`, có modifier (Ctrl/Alt/Meta — để trình duyệt Zoom/Ctrl+F hoạt động), và `event.target` là/ nằm trong `input`, `textarea`, `select`, `[contenteditable]` hoặc phần tử tương tác khác; với `Space`, đặc biệt không chặn khi focus đang trên `<button>`, `<a>`, `<summary>`, bong bóng Highlight/Ghi chú hoặc dialog (Space phải kích hoạt control đang focus theo hành vi native). Chỉ xử lý `ArrowLeft/ArrowRight` khi tiêu điểm nằm trong vùng trình đọc hoặc không ở control khác, và gọi `preventDefault()` khi thực sự chuyển trang để trình duyệt không cuộn ngang.
   - Nút chuyển trang là `<button type="button">` thật với nhãn rõ ("Trang trước", "Trang sau", hoặc "Phẩm trước"/"Phẩm sau" khi ở biên); có trạng thái `disabled` ở biên; focus ring rõ (`:focus-visible`); không bắt người dùng phải nhớ phím tắt (WCAG 2.1.1 — mọi thao tác có bằng bàn phím, và không tạo bẫy bàn phím; tham chiếu [WAI — Understanding SC 2.1.1](https://www.w3.org/WAI/WCAG22/Understanding/keyboard.html)).
   - Khi lật trang làm trang chứa focus bị ẩn: chuyển focus tới phần tử chứa hợp lý của trang mới (ví dụ container trang có `tabindex="-1"` hoặc nút "Trang sau") trước khi ẩn trang cũ, tránh focus mồ côi trong vùng `display:none`/`inert`.
6. **ARIA và screen reader:**
   - Không đặt `aria-hidden="true"` lên phần tử đang focus được; `aria-hidden="true"` xóa phần tử + con khỏi accessibility tree; phần tử đã ẩn bằng `display:none`/`visibility:hidden`/`hidden` thì đã ra khỏi accessibility tree nên **không cần** thêm `aria-hidden` ([MDN — ARIA: aria-hidden](https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Reference/Attributes/aria-hidden)).
   - `inert` (Baseline widely available): phần tử và con không nhận click, không focus, không chọn chữ, **không tìm thấy bằng find-in-page**, bị loại khỏi accessibility tree ([MDN — inert](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Global_attributes/inert)). Dùng `display:none` (CSS) cho trang không xem; nếu trong lúc lật một trang vẫn hiển thị nhưng không tương tác thì thêm `inert` + `aria-hidden="true"` (không có phần tử focusable bên trong).
   - Thông báo đổi trang: dùng một vùng live region rỗng `aria-live="polite"` (có thể thêm `aria-atomic="true"`), cập nhật nội dung ngắn như "Phẩm …, Trang 3, …" sau khi đổi trang; MDN lưu ý live region nên bắt đầu rỗng và được cập nhật bằng thông báo ngắn, `polite` không ngắt lời đang đọc, tránh `assertive` trừ khi thật khẩn cấp ([MDN — ARIA: aria-live](https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Reference/Attributes/aria-live)). Không đưa toàn bộ nội dung trang vào live region.
   - Trang hiển thị bình thường: heading Tên Phẩm/Tụng phẩm + các Đoạn là văn bản ngữ nghĩa (`<p>`, `<blockquote>`, `<strong>`, `<em>`), không cần ARIA đặc biệt cho từng Đoạn. Vùng trình đọc có thể là `<main>`/`role="region"` kèm `aria-label` (ví dụ "Nội dung Kinh …") và phím ← → chỉ hoạt động khi focus trong vùng đó hoặc toàn trang khi không ở control khác.
   - **Highlight trọn Đoạn không nên làm bằng CSS Custom Highlight API:** API này (Baseline 2025) tô theo `Range` nhưng không mang ngữ nghĩa cho trợ năng; MDN khuyến nghị dùng phần tử ngữ nghĩa như `<mark>` hoặc tín hiệu trợ năng bổ sung nếu cần ([MDN — CSS Custom Highlight API](https://developer.mozilla.org/en-US/docs/Web/API/CSS_Custom_Highlight_API)). Với Highlight theo Đoạn, dùng class/trạng thái trên wrapper Đoạn + tên/nhãn trạng thái trong bong bóng/nút là đủ và đọc được bởi trợ năng.
   - Bong bóng Highlight/Ghi chú/Sao chép: dùng `<dialog>`/popover có focus được quản lý, đóng bằng Escape, trả focus về Đoạn/nút đã mở; tap Đoạn chỉ là một cách mở — cần đường bàn phím/screen reader tương đương (ví dụ Đoạn có `tabindex="0"` + `role="button"`/`aria-haspopup="dialog"`, hoặc nút "Tùy chọn Đoạn" hiện khi hover/focus). Lưu ý thêm `tabindex` cho từng Đoạn làm tăng số điểm dừng Tab trên Kinh dài; cân nhắc nút menu theo Đoạn xuất hiện khi focus/hover hoặc chỉ mở bằng Enter khi focus trong Đoạn.
   - Hover/focus: có affordance hover nhẹ ở mép trang/Đoạn, nhưng chức năng không phụ thuộc hover; trên thiết bị cảm ứng không có hover vẫn đầy đủ; `:focus-visible` cho nút và vùng kéo; không ẩn outline mặc định.

### 2.6 SSR, SEO, ẩn trang và Ctrl+F

1. **Google cho phép nội dung ẩn để tăng trải nghiệm.** Chính sách spam của Google nêu rõ các mẫu "accordion hoặc tabbed content toggle ẩn/hiện nội dung", "slideshow/slider chuyển giữa các ảnh hoặc đoạn văn", tooltip… **không vi phạm** chính sách; vi phạm là ẩn nội dung chỉ để thao túng tìm kiếm (chữ trắng trên nền trắng, đặt off-screen, opacity/ font-size 0…) ([Google Search Central — Spam policies: Hidden text and link abuse](https://developers.google.com/search/docs/essentials/spam-policies#hidden-text-and-link-abuse)). Việc ẩn các trang không xem bằng CSS trong một trình đọc có điều hướng rõ ràng là mẫu UX được chấp nhận, miễn mọi nội dung thực sự đọc được bằng điều hướng.
   - Mức độ Google xử lý/đánh trọng số nội dung `display:none` so với nội dung hiển thị trong xếp hạng: **Chưa xác minh** từ tài liệu sơ cấp; thiết kế an toàn là SSR đầy đủ + mặc định Cuộn hiển thị toàn bộ nội dung cho crawler/người dùng không JS.
2. **SSR đầy đủ + ẩn bằng CSS:**
   - HTML server chứa toàn bộ khối đầu đề, các Đoạn theo thứ tự đọc, `id` neo Đoạn, liên kết nội bộ. Trang mặc định là Cuộn (toàn bộ hiển thị) → crawler, trình đọc màn hình không JS, Ctrl+F, in ấn đều có nội dung.
   - Khi chế độ Sách hoạt động, các "trang" là các container DOM chứa các Đoạn đã SSR (không xóa khỏi DOM khi ẩn); trang không xem ẩn bằng CSS (`display:none`) + `inert`; chỉ trang hiện tại (và 2 trang liên quan khi lật) hiển thị.
3. **Ảnh hưởng của cách ẩn:**
   - `display:none`: không hiển thị, không layout, bị loại khỏi accessibility tree ([MDN — aria-hidden](https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Reference/Attributes/aria-hidden)); tiết kiệm chi phí paint/layout của trang ẩn. Đổi lại, chữ trong trang ẩn không được trình duyệt bôi đen/Ctrl+F tìm thấy (đối với `inert` MDN khẳng định rõ không tìm thấy bằng find-in-page — [MDN — inert](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Global_attributes/inert); với `display:none` hành vi find-in-page cụ thể của từng trình duyệt **Chưa xác minh** và nên test e2e).
   - `visibility:hidden`: không hiển thị, không nhận tương tác, vẫn ra khỏi accessibility tree ([MDN — aria-hidden](https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Reference/Attributes/aria-hidden)); vẫn chiếm layout. Hành vi Ctrl+F với `visibility:hidden` khác nhau giữa trình duyệt (**Chưa xác minh**).
   - `aria-hidden="true"` một mình: không ẩn thị giác; xóa khỏi accessibility tree nhưng nội dung vẫn có thể focus nếu là control → nguy hiểm; không dùng cho trang ẩn ([MDN — aria-hidden](https://developer.mozilla.org/en-US/docs/Web/Accessibility/ARIA/Reference/Attributes/aria-hidden)).
   - `inert`: ẩn khỏi accessibility tree, chặn focus/click, không tìm thấy bằng find-in-page, nhưng **không** tự ẩn thị giác — cần kết hợp CSS ([MDN — inert](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Global_attributes/inert)).
   - `opacity: 0` + `pointer-events: none`: vẫn trong accessibility tree/find-in-page trừ khi thêm `aria-hidden`/`inert`; không khuyến nghị cho trang ẩn; ngoài ra `opacity` trên tổ tiên `preserve-3d` gây flatten ([MDN — transform-style](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/transform-style)).
   - **Đề xuất:** trang không xem = `display:none` (CSS) + `inert`; trang sắp lật/đang lật nhưng không phải trang hiện tại = không `display:none` trong lúc lật, nhưng `inert` + `aria-hidden="true"` (nội dung không có control focus). Không dùng `opacity:0` để ẩn trang.
4. **Ctrl+F và tìm trong sách:** ADR 0004 chấp nhận giới hạn Ctrl+F ở chế độ Sách vì mặc định là Cuộn; ở chế độ Sách có thể: (a) hiển thị gợi ý chuyển sang Cuộn để tìm toàn văn; (b) khi người dùng mở tìm kiếm nội bộ của trang web (nếu có) thì nhảy tới trang chứa Đoạn; (c) **không** cố làm mọi trang hiển thị để Ctrl+F tìm được vì sẽ phá hiệu ứng sách và a11y (screen reader sẽ đọc hết các trang). Hành vi `Ctrl+F` của trình duyệt trên trang Cuộn: mọi Đoạn đều hiển thị → hoạt động bình thường.
5. **Kích thước DOM với Kinh dài:**
   - Vì ADR đòi SSR đầy đủ và trang không xem chỉ ẩn bằng CSS, DOM chứa toàn bộ Đoạn ở cả hai chế độ; chi phí chính là layout/paint khi ẩn/hiện trang, không phải số node.
   - Ở chế độ Cuộn, có thể gom theo Phẩm/Tụng phẩm/khối và áp dụng `content-visibility: auto` + `contain-intrinsic-size` để giảm chi phí render ban đầu ([web.dev — content-visibility](https://web.dev/articles/content-visibility)); cẩn thận không đặt lên tổ tiên 3D ([MDN — transform-style](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/transform-style)).
   - Khi nào chỉ render trang hiện tại sau hydrate? Về nguyên tắc có thể (đo bằng mirror từ dữ liệu rồi chỉ mount trang hiện tại + lân cận), nhưng **trái cách diễn đạt của ADR "mọi trang vẫn render SSR đầy đủ, trang không xem chỉ ẩn bằng CSS"**. Khuyến nghị tuân thủ ADR: sau hydrate vẫn giữ mọi trang trong DOM và ẩn CSS; chỉ cân nhắc "chỉ mount trang gần" như tối ưu sau nếu đo thực tế trên Kinh dài chứng minh cần, khi đó phải xin ADR mới (ví dụ 0008) thay vì âm thầm làm khác. Nếu giữ ADR, `display:none` đã tránh layout/paint trang ẩn nên chi phí chủ yếu là bộ nhớ DOM — cần đo trên Kinh dài nhất thực tế.
   - Truyện dài cũng cùng cơ chế nhưng không chia mục con.

### 2.7 Deep link tới Đoạn, URL theo Phẩm và History API

1. **`id` ổn định cho từng Đoạn.** `id` phải duy nhất, không khoảng trắng, phân biệt hoa thường; nên dùng dạng ASCII `doan-{doanId}` (ví dụ ObjectId hoặc mã ổn định của Đoạn trong DB) chứ không dùng số thứ tự hiển thị nếu thứ tự có thể đổi. Fragment URL khớp `id` bằng `#doan-...`; các phần cắt của cùng một Đoạn khi Đoạn dài hơn trang dùng chung `data-doan-id`, chỉ phần đầu mang `id`, các phần sau có `id="doan-{id}-p2"`… để không trùng `id`. Không cần `id` cho Khối đầu đề, nhưng nên có id cho Phẩm/Tụng phẩm nếu muốn neo mục con.
2. **Hành vi hash mặc định và giới hạn:**
   - Khi mở trang có `#doan-...`, trình duyệt cố cuộn tới phần tử có `id` đó trước khi JS/hydration chạy xong. Ở chế độ Cuộn (SSR đầy đủ) việc này thường đúng, nhưng có thể lệch khi font web thay đổi chiều cao hoặc khi thanh công cụ sticky che đầu Đoạn. `scroll-padding-top` trên scroll container (hoặc `scroll-margin-top` trên phần tử đích) bù khoảng bị che bởi thanh cố định ([MDN — scroll-padding-top](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/scroll-padding-top)).
   - Ở chế độ Sách, trước khi client phân trang thì Đoạn chỉ nằm trong luồng Cuộn SSR; sau khi phân trang nó nằm trong một trang có thể đang `display:none`/chưa tồn tại container trang. Không thể dựa vào scroll mặc định — phải đọc hash, chờ phân trang mục con chứa Đoạn, rồi đặt spread chứa trang đó **không kèm animation** (hoặc animation tức thì theo reduced motion), sau đó bảo đảm phần tử đích đang hiển thị.
   - Xử lý cả `hashchange` (người dùng đổi hash, back/forward trong cùng mục con) và `popstate` (back/forward giữa các mục con/trang). Khi deep link mở đúng trang, nên cuộn đầu trang/spread lên đầu, đặt focus hợp lý (ví dụ focus vùng trình đọc) để screen reader biết vị trí, nhưng không cướp focus khỏi control người dùng vừa bấm.
3. **Đổi URL theo mục con khi lật trang:**
   - URL đổi theo **Phẩm/Tụng phẩm** (`/kinh/{slug}/{muc-slug}`), không đổi theo từng trang; vì vậy chỉ gọi `history.pushState` khi đi qua biên mục con (sang Phẩm kế/Phẩm trước), còn thay đổi trang trong cùng mục con chỉ dùng `replaceState` để cập nhật state (ví dụ trang hiện tại, Đoạn neo) nếu cần.
   - MDN cảnh báo `pushState()` ném `SecurityError` nếu gọi **quá thường xuyên** (cùng các lỗi URL khác origin/không hợp lệ), và `pushState()` **không** phát `hashchange`; `popstate` sẽ bắn khi quay lại entry ([MDN — History.pushState](https://developer.mozilla.org/en-US/docs/Web/API/History/pushState)). Vì vậy tuyệt đối không pushState mỗi lần lật trang (một Kinh dài có thể hàng trăm trang, người dùng lật nhanh) — chỉ push ở biên mục con như ADR yêu cầu.
   - Next.js App Router tích hợp native `window.history.pushState`/`replaceState` vào router: `usePathname`/`useSearchParams` cập nhật theo, `window.location` đổi đồng bộ còn router cập nhật trong một React Transition ([Next.js — Linking and Navigating, Native History API](https://nextjs.org/docs/app/getting-started/linking-and-navigating#native-history-api)). Cần bảo đảm trang mới của Phẩm kế đã có dữ liệu sẵn (cùng route Kinh, chỉ đổi `muc-slug`; dữ liệu mục con kế nên có sẵn hoặc tải trước khi lật qua biên) để không bị nháy/khựng khi URL đổi.
   - Khi nối sang Phẩm kế: nếu dữ liệu Phẩm kế chưa có, có thể hiện trạng thái chờ ngắn/rõ ràng rồi mới lật; nhưng ADR yêu cầu "tự nối" nên lý tưởng là nạp trước mục kế (prefetch) khi người đọc tới gần cuối mục hiện tại. Cơ chế cache dữ liệu mục con thuộc phạm vi plan, không thuộc research này.
   - Back/forward (`popstate`): khi người dùng bấm Back sau khi đã nối sang Phẩm kế, cần quay về Phẩm trước ở vị trí hợp lý (trang cuối Phẩm trước hoặc trang đã xem gần nhất lưu trong `history.state`), không tự động lật ngược hàng loạt. State lưu trong `history.state` phải serialize được ([MDN — History.pushState](https://developer.mozilla.org/en-US/docs/Web/API/History/pushState)); chỉ lưu `{mucSlug, doanId, pagePart?}` tối giản, **không** dùng số trang làm nguồn sự thật vì đổi cỡ chữ sẽ đổi số trang.
4. **Deep link dùng chung cho tìm kiếm, liên kết điều hướng, Hỏi SutraApp:** định dạng thống nhất `/kinh/{slug}/{muc-slug}#doan-{doanId}` (hoặc `/kinh/{slug}#doan-{doanId}` khi Toàn văn), `/truyen/{slug}#doan-{doanId}`. API/component nhận `doanId` phải:
   - Cuộn: tìm phần tử `[data-doan-id]` / `#doan-{id}`, `scrollIntoView` (không dùng `behavior: 'smooth'` khi reduced motion), tôn trọng `scroll-padding-top`/`scroll-margin-top`, nhấn mạnh tạm thời Đoạn đích (focus/highlight tạm) nếu cần.
   - Sách: chờ `paginateMuc(mucSlug)` hoàn tất, tìm `{mucSlug, pageIndex}` chứa Đoạn từ bản đồ `doanId → page`, đặt spread/trang; nếu Đoạn bị cắt nhiều phần thì ưu tiên trang chứa phần 0 (hoặc phần chứa đầu Đoạn); bảo đảm trang đích không bị ẩn; cập nhật Tiến độ đọc theo Đoạn cuối cùng hiển thị trên spread đó.
   - Không reload cả trang khi chỉ đổi hash; nếu đang ở Sách mà hash trỏ sang Đoạn thuộc mục con khác (ví dụ từ kết quả tìm kiếm/hỏi đáp) thì điều hướng sang mục con đó rồi mở trang tương ứng.

---

## 3. Thuật toán / pseudocode đề xuất

> Mã giả mang tính thiết kế; tên biến tiếng Anh cho dễ đọc, thuật ngữ tương ứng trong ngoặc khi cần.

### 3.1 Mô hình dữ liệu phía client

```ts
type Doan = {
  id: string;              // ổn định, duy nhất
  mocConId: string;        // Phẩm / Tụng phẩm / Toàn văn (Truyện: id truyện)
  runs: InlineRun[];       // văn bản + đậm/nghiêng + trích dẫn (từ Markdown nhẹ)
};

type DoanPart = {
  doanId: string;
  partIndex: number;       // 0 = phần đầu
  text: InlineRun[];       // đoạn văn đã cắt (nếu không cắt: toàn bộ)
  height: number;          // chiều cao phần này + khoảng cách dưới (nếu là phần cuối)
  blockquote?: boolean;    // nếu Đoạn là trích dẫn
};

type PageItem = { doanId: string; partIndex: number; height: number };

type Page = {
  mocConId: string;
  index: number;           // 0-based trong mục con
  items: PageItem[];
  hasTitleBlock: boolean;  // true chỉ với page 0 của mục con
  usedHeight: number;
  totalPages: number;      // cùng giá trị cho mọi page của mục con
};

type Spread = { left: Page | null; right: Page | null }; // null = trang lót trống
```

Bản đồ tra cứu: `doanToPart0Page: Map<doanId, {mucConId, pageIndex}>`, `mucConPages: Map<mocConId, Page[]>`.

### 3.2 Kích thước trang và vùng đo

```ts
// Kích thước khung đọc lấy từ stage, KHÔNG phụ thuộc address bar đổi liên tục
function readStageMetrics(stageEl) {
  const rect = stageEl.getBoundingClientRect();
  const isTwoPage = matchMedia('(min-width: 900px)').matches; // breakpoint là đề xuất, chưa chốt
  const pageW = isTwoPage ? (rect.width - gutter) / 2 : rect.width;
  const pageH = rect.height; // stage dùng 100svh/chiều cao ổn định
  const contentBox = { width: pageW - paddingLeft - paddingRight,
                       height: pageH - paddingTop - paddingBottom };
  return { isTwoPage, pageW, pageH, contentBox };
}

// Mirror đo: position:absolute; visibility:hidden; cùng width/typography; inert + aria-hidden; không id
async function ensureMeasureReady() {
  await document.fonts.ready;               // font + layout xong
  // nếu sau này có font tải muộn: nghe document.fonts 'loadingdone' -> scheduleRepaginate()
}
```

- Mirror đo render **cùng** token cỡ chữ/kiểu chữ/line-height/letter-spacing, `hyphens: none`, `text-align: left`, không `text-indent`; bỏ hết `id` để không trùng; `inert` + `aria-hidden="true"` để không lọt vào Ctrl+F/trợ năng.
- Đo chiều cao khối đầu đề (khối tiêu đề đầy đủ của mục con) và dải chạy mảnh trong mirror; `firstPageCapacity = contentBox.height - titleBlockHeight - runningHeaderHeight`; các trang sau `capacity = contentBox.height - runningHeaderHeight`. Nếu `firstPageCapacity` quá nhỏ (màn hình thấp, cỡ chữ lớn) → giảm chiều cao tiêu đề/cho tiêu đề co giãn hoặc giới hạn cỡ chữ tối thiểu để còn chỗ cho nội dung (ngưỡng cụ thể chưa chốt).

### 3.3 Cắt Đoạn dài hơn trang theo ranh giới dòng

```ts
// Gọi trên mirror với Đoạn đã set đúng width & typography; trả về các phần
function sliceDoan(doan: Doan, firstCap: number, stdCap: number, lineHeight: number): DoanPart[] {
  const el = renderDoanInMirror(doan);       // nội dung đầy đủ, chưa cắt
  const total = el.getBoundingClientRect().height;
  const fullCapacity = stdCap;                // (khi gọi, xét thêm firstCap cho trang đầu nếu Đoạn mở đầu mục con)
  if (total <= fullCapacity) {
    return [{ doanId: doan.id, partIndex: 0, text: doan.runs, height: total }];
  }

  // 1) Lấy các dòng: dùng Range trên toàn bộ nội dung Đoạn
  const range = document.createRange();
  range.selectNodeContents(el);
  const rects = Array.from(range.getClientRects())
    .filter(r => r.width > 0 && r.height > 0)
    .map(r => ({ top: r.top - elTop, bottom: r.bottom - elTop }));
  const lines = groupRectsIntoLines(rects);   // gộp rect cùng dòng theo chồng lấn dọc
  // Với Markdown nhẹ (một cỡ chữ), có thể dùng số dòng n và bước dòng = total / n
  // để có top/bottom hộp dòng; với blockquote, đo riêng phần nội dung trong padding.

  // 2) Xác định offset ký tự đầu mỗi dòng (0, c1, c2, ...)
  //    - Cách A: caretPositionFromPoint tại (x trong vùng chữ, y = giữa dòng k), fallback caretRangeFromPoint
  //    - Cách B: binary search offset trên các text node với Range; max offset có bottom <= line.bottom
  const lineStarts = findLineStartOffsets(el, lines); // [0, c1, c2, ..., totalLen]

  // 3) Chia dòng vào trang: trang đầu dùng phần capacity còn lại (firstCap), các trang sau stdCap
  const parts: DoanPart[] = [];
  let lineIdx = 0, partIndex = 0;
  while (lineIdx < lines.length) {
    const cap = (partIndex === 0 ? firstCap : stdCap);
    const pageTop = 0;                        // mỗi phần bắt đầu ở đỉnh trang (hoặc đỉnh vùng còn lại)
    let endLine = lineIdx;
    while (endLine < lines.length &&
           (lines[endLine].bottom - (lineIdx === 0 ? 0 : lines[lineIdx].top)) <= cap) {
      endLine++;
    }
    if (endLine === lineIdx) endLine = lineIdx + 1; // bảo hiểm: ít nhất 1 dòng (1 dòng > trang: xử lý fallback)
    const startOffset = lineStarts[lineIdx];
    const endOffset   = endLine < lines.length ? lineStarts[endLine] : totalLen;
    const text = sliceInlineRuns(doan.runs, startOffset, endOffset);
    const height = measurePartHeight(doan, text, partIndex); // gồm margin dưới nếu là phần cuối
    parts.push({ doanId: doan.id, partIndex, text, height });
    lineIdx = endLine; partIndex++;
  }
  return parts;
}
```

Lưu ý triển khai:
- `sliceInlineRuns` trên AST inline (đậm/nghiêng/trích dẫn) đơn giản và an toàn hơn `Range.cloneContents()`; nếu chọn split DOM bằng Range thì phải giữ `strong`/`em` đúng và không nhân đôi `id`.
- Mọi phần của cùng Đoạn mang `data-doan-id`, `data-part-index`; chỉ phần `partIndex === 0` mang `id="doan-{doanId}"`. Highlight/ tap/ Ghi chú áp theo `doanId` nên phần tiếp theo vẫn "Highlight trọn Đoạn" (cả hai phần cùng trạng thái). Sao chép Đoạn lấy toàn bộ văn bản từ dữ liệu Đoạn, không chỉ phần đang thấy.
- Trị tuyệt đối/`blockquote`: đo phần content box bên trong padding/border; nếu Blockquote có padding lớn làm phần đầu trang không đủ chỗ, có thể xử lý như Đoạn thường và đo từng phần trong mirror (chấp nhận mỗi phần là một `blockquote` riêng để giữ căn lề). **Chưa xác minh** chi tiết mỹ thuật khi một trích dẫn bị cắt nhiều trang — cần test.
- Trường hợp một dòng > trang: không cắt ngang dòng; fallback giảm cỡ chữ trong trang đó/cho phép cuộn dọc nội bộ trang đó, hoặc chuyển tạm sang Cuộn và báo người dùng; tránh cắt dòng không đọc được.

### 3.4 Ghép trang (greedy, giữ trọn Đoạn) và dựng spread

```ts
function paginateMucCon(mocCon, metrics, mirror): Page[] {
  const pages: Page[] = [];
  let cur = newPage(mocCon.id, 0, hasTitleBlock = true,
                    capacity = metrics.firstPageCapacity);
  for (const doan of mocCon.dsDoan) {
    const measured = measureDoan(mirror, doan, metrics.contentBox.width);
    const gap = paragraphGap; // khoảng cách giữa các Đoạn, cộng vào chiều cao
    if (measured.height + gap <= metrics.stdCapacity) {
      // Đoạn vừa trọn một trang đầy đủ -> nguyên tử, không bao giờ tách
      if (cur.usedHeight + measured.height + gap > cur.capacity && cur.items.length > 0) {
        pages.push(cur);
        cur = newPage(mocCon.id, pages.length, false, metrics.stdCapacity);
      }
      cur.items.push({ doanId: doan.id, partIndex: 0, height: measured.height + gap });
      cur.usedHeight += measured.height + gap;
      // ghi nhận doanToPart0Page khi cur được push (hoặc cập nhật sau)
    } else {
      // Đoạn dài hơn một trang -> cắt theo dòng
      const remainingFirst = cur.capacity - cur.usedHeight;
      const parts = sliceDoan(doan, remainingFirst, metrics.stdCapacity, measured.lineHeight);
      // Lựa chọn thẩm mỹ: nếu remainingFirst quá nhỏ (< ~2 dòng) thì đẩy Đoạn sang trang mới
      for (const part of parts) {
        if (cur.usedHeight + part.height > cur.capacity && cur.items.length > 0) {
          pages.push(cur);
          cur = newPage(mocCon.id, pages.length, false, metrics.stdCapacity);
        }
        cur.items.push({ doanId: doan.id, partIndex: part.partIndex, height: part.height });
        cur.usedHeight += part.height;
        recordPartPage(part, cur);
      }
    }
  }
  if (cur.items.length > 0 || pages.length === 0) pages.push(cur); // trang tiêu đề trống vẫn có 1 trang
  const total = pages.length;
  for (const p of pages) p.totalPages = total;
  return pages;
}

function buildSpreads(pages: Page[], isTwoPage: boolean): Spread[] {
  if (!isTwoPage) return pages.map(p => ({ left: null, right: p })); // mobile: 1 trang/lượt
  const spreads: Spread[] = [];
  spreads.push({ left: null, right: pages[0] ?? null });             // trang lót trống bên trái, trang 1 bên phải
  for (let i = 1; i < pages.length; i += 2) {
    spreads.push({ left: pages[i], right: pages[i + 1] ?? null });
  }
  return spreads;
}

function spreadIndexOfPage(pages, pageIndex, isTwoPage) {
  if (!isTwoPage) return pageIndex;
  return pageIndex === 0 ? 0 : Math.ceil(pageIndex / 2); // S1=[p1,p2], S2=[p3,p4]...
}
// Trang 1-based: pageIndex 0 -> Trang 1 (bên phải); pageIndex chẵn -> số lẻ bên phải; lẻ -> số chẵn bên trái.
```

- Kiểm tra bất biến sau phân trang (dev/test): không có Đoạn nào có chiều cao ≤ `stdCapacity` bị tách; mỗi Đoạn xuất hiện đúng một lần theo thứ tự; tổng `usedHeight` mỗi trang ≤ `capacity + epsilon làm tròn`; `doanToPart0Page` ánh xạ đủ mọi Đoạn; `totalPages` khớp độ dài.
- Dung sai làm tròn: chiều cao tính bằng số thực CSS px; cho phép `usedHeight <= capacity + 0.5` hoặc dùng đơn vị layout `offsetHeight`; tránh làm tròn xuống gây tràn/cắt dòng đè lên dải chạy.

### 3.5 Trạng thái lật trang, lá hai mặt và khóa thao tác

```ts
type FlipState =
  | { kind: 'idle' }
  | { kind: 'drag', dir: 'next'|'prev', progress: number, pointerId: number } // 0..1
  | { kind: 'animating', dir: 'next'|'prev', fromSpread: SpreadKey, toSpread: SpreadKey };

// Mỗi Page được React render đúng một lần (key = `${mucConId}:${pageIndex}`).
// Slot của từng page trong DOM do state quyết định: 'static-left' | 'static-right' | 'leaf-front' | 'leaf-back' | 'hidden'.
function slotsForFlip(cur: Spread, next: Spread, dir: 'next'|'prev', phase) {
  if (dir === 'next') {
    return {
      staticLeft: phase === 'done' ? next.left : cur.left,     // (được ẩn khi leaf che)
      leafFront: cur.right,                                    // trang phải hiện tại: mặt trước, gốc trái
      leafBack: next.left,                                     // trang trái kế: mặt sau xoay 180°
      staticRight: next.right,
    };
  }
  // dir === 'prev': đối xứng; leaf gốc phải, leafFront = cur.left, leafBack = prev.right,
  // staticLeft = prev.left, staticRight = cur.right
}

function go(dir: 'next'|'prev') {
  if (state.kind === 'animating') { finishAnimationImmediately(); } // không chặn thao tác
  const target = resolveTarget(curKey, dir);
  if (!target) return;                       // hết Kinh/Truyện
  if (target.mucConId !== curKey.mucConId) {
    // qua biên Phẩm/Tụng phẩm: bảo đảm mục kế đã phân trang (hoặc phân trang đồng bộ từ mirror) rồi pushState 1 lần
    ensurePaginated(target.mucConId);
    history.pushState({ mucSlug: target.mucSlug }, '', target.pathname + location.hash?);
  } else {
    // cùng mục con: không push thêm history; chỉ cập nhật state/trang
  }
  if (shouldAnimate3D()) startLeafFlip(dir);
  else if (shouldSlide()) startShortSlide(dir);
  else commitPageChangeInstant(dir);
}

// Kéo mép/vuốt ngang: progress 0..1 map sang rotateY = -180deg * progress (next)
// hoặc +180deg * (1 - progress) (prev); chỉ ghi transform trong rAF.
function onPointerMove(e: PointerEvent) {
  if (state.kind !== 'drag' || e.pointerId !== state.pointerId) return;
  pendingDx = e.clientX - startX;
  scheduleRaf(() => {
    const p = clamp(pendingDx / pageWidth * sensitivity, -1, 1);
    applyLeafRotation(nextRotYFor(p)); // ghi transform; không đọc layout
  });
}

function onPointerUp(e) {
  if (state.kind !== 'drag') return;
  const commit = progressPassedThresholdOrVelocity();
  state = { kind: 'animating', dir: state.dir, ... };
  animateLeafTo(commit ? endAngle : 0, durationMs(commit)); // 350ms bình thường; reduced motion: tức thì/trượt nhẹ
}
```

- Bật `will-change: transform` trên `.leaf` ngay trước khi thêm animation, gỡ ở `transitionend`/`animationend` + timeout an toàn.
- Bắt `pointercancel` và `lostpointercapture` → kết thúc drag về trạng thái idle/hoàn tác mềm.
- Trong lúc `animating`, lần lật mới kết thúc animation hiện tại ngay lập tức (commit trạng thái cuối) rồi bắt đầu lật mới; không xếp hàng chờ animation.
- Sau khi commit: cập nhật Tiến độ đọc (mục con + Đoạn cuối cùng hiển thị trên spread mới), thông báo live region ("Trang …, Phẩm …"), gỡ `inert` cho trang mới, thêm `inert`/`display:none` cho trang cũ, xử lý focus nếu focus đang ở trang cũ.
- Khi nối sang Phẩm kế: spread mới là `S0` của Phẩm kế (trang lót trống + trang 1 bên phải); khi lùi về Phẩm trước: nên đặt ở spread chứa trang cuối Phẩm trước (hoặc trang đã xem gần nhất trong `history.state`), không bắt đầu ở trang 1 gây mất ngữ cảnh.

### 3.6 Đo lại, giữ vị trí và chuyển chế độ

```ts
function anchorDoanIdOfSpread(spread: Spread): string {
  const firstPage = spread.left ?? spread.right; // trên desktop: trang trái trước; mobile: trang duy nhất
  return firstPage.items[0].doanId;
}
function lastDoanIdOfSpread(spread: Spread): string { // Tiến độ đọc: Đoạn cuối cùng hiển thị
  const lastPage = spread.right ?? spread.left;
  return lastPage.items[lastPage.items.length - 1].doanId;
}

async function repaginateKeepAnchor(reason: 'resize'|'font'|'fontSize'|'fontFamily'|'rotate') {
  const anchor = anchorDoanIdOfSpread(currentSpread);
  const metrics = readStageMetrics(stageEl);
  await ensureMeasureReady();
  // Tính lại trong mirror (không đụng DOM đang hiển thị)
  const newPagesByMuc = paginateAllLoaded(metrics);
  // Tìm trang chứa phần 0 của anchor; nếu Đoạn anchor chưa có trong mục đã phân trang, phân trang mục chứa nó trước
  const loc = findPart0Page(newPagesByMuc, anchor) ?? fallbackFirstPage(currentMuc);
  // Commit một lần trong cùng layout effect / trước paint (ẩn tạm bằng visibility nếu cần đo lại lần cuối)
  setBook({ pagesByMuc: newPagesByMuc, currentSpread: spreadOf(loc) });
}
```

- Lắng nghe: `ResizeObserver` trên `stageEl` (so sánh width/height với metric trước, bỏ qua thay đổi dưới ngưỡng/orientation không đổi, debounce ~100–150ms khi đang kéo cửa sổ); `document.fonts` `loadingdone`; `matchMedia('(prefers-reduced-motion: reduce)')` change (chỉ đổi kiểu animation, không cần phân trang lại nếu kích thước không đổi); thay đổi cỡ chữ/kiểu chữ từ thanh công cụ → chạy trong `useLayoutEffect`/`flushSync`-tương đương để đo xong trước paint, hoặc ẩn mờ nội dung trong lúc tính (< vài chục ms) rồi hiện.
- **Chống nháy lần đầu:** chỉ đặt `data-paginated="true"` sau khi phân trang xong; trước đó CSS để luồng Cuộn SSR hiển thị bình thường (không bao giờ trang trắng). Khi chuyển xong, neo theo Đoạn đã xác định (hash > Đoạn từ Tiến độ đọc/đang cuộn). Nếu dùng cách ẩn luồng Cuộn để tránh chuyển cảnh, phải có skeleton ổn định kích thước; cân nhắc LCP/CLS — khuyến nghị hiển thị luồng Cuộn cho tới khi sẵn sàng.
- **Đổi chế độ Cuộn ↔ Sách:** trước khi đổi, lấy Đoạn đầu tiên đang xem ở chế độ hiện tại (Cuộn: Đoạn đầu tiên giao với đỉnh vùng đọc, có thể dùng `IntersectionObserver` hoặc so tọa độ; Sách: `anchorDoanIdOfSpread`). Chuyển xong, neo sang Đoạn đó ở chế độ mới và cập nhật lại `localStorage` (trong `try/catch`). Inline script ở `<head>` đặt `data-reader-mode` từ `localStorage`, còn state React đọc cùng key để khớp DOM.

### 3.7 Mở deep link `#doan-...` và đồng bộ hash/history

```ts
async function openDeepLink(doanId, { animated = false } = {}) {
  if (mode === 'scroll') {
    await hydrationAndFontsReady();
    const el = document.querySelector(`[data-doan-id="${CSS.escape(doanId)}"]`);
    if (el) {
      el.scrollIntoView({ block: 'start', behavior: prefersReducedMotion() ? 'auto' : 'auto' });
      // behavior 'auto' (không smooth) để không gây chóng mặt/không phụ thuộc animation; padding bù bằng scroll-padding-top/scroll-margin-top
      flashFocusRing(el);
    }
  } else {
    const loc = await ensurePaginatedContaining(doanId); // { mucConId, pageIndex }
    if (!loc) return;
    if (loc.mucConId !== currentMucId) {
      // hash có thể trỏ sang mục con khác: điều hướng tới mục đó; có thể replaceState/pushState tùy nguồn (người dùng bấm link hay mở trang mới)
      navigateToMuc(loc.mucConId, { preserveHash: true });
    }
    commitSpreadInstant(spreadOf(loc), { focusTarget: true, announce: false }); // mở đúng trang, không lật animation
    updateReadingProgressFromSpread();
  }
}

window.addEventListener('hashchange', () => {
  const id = decodeURIComponent(location.hash.replace(/^#/, ''));
  if (id.startsWith('doan-')) openDeepLink(id.replace(/^doan-/, ''), { animated: false });
});
window.addEventListener('popstate', (e) => {
  // đọc e.state {mucSlug, doanId}; đồng bộ mục con + trang; không tự lật animation nếu là deep link
});
```

- Trước khi mở deep link, nếu Tiến độ đọc/khôi phục lịch sử tự động cố cuộn, cần ưu tiên hash thắng (trình duyệt tự cuộn hash lúc parse; sau hydration ta xử lý lại một lần sau khi font/layout ổn định để sửa lệch do font hoặc chế độ Sách).
- Khi người dùng lật qua biên mục con, URL đổi qua `pushState` (1 lần/biên); hash cũ (nếu có) nên được bỏ khi đã rời trang đích, hoặc giữ theo quy ước rõ ràng; không để hash cũ trỏ Đoạn ở Phẩm khác gây nhảy lại khi reload.

---

## 4. Rủi ro, lưu ý và các điểm "Chưa xác minh"

1. **Diễn giải "mọi trang render SSR đầy đủ":** như phân tích §2.3, server không biết ranh giới trang; cần chốt với người sở hữu rằng SSR đầy đủ = toàn bộ Đoạn trong HTML theo luồng Cuộn, còn container trang do client dựng sau hydrate và giữ toàn bộ trang trong DOM, ẩn bằng CSS. Nếu hiểu theo nghĩa "từng trang vật lý có sẵn trong HTML server" thì không khả thi chính xác tuyệt đối.
2. **Chi phí phân trang lần đầu với Kinh dài:** đo từng Đoạn trong mirror có thể gây layout thrash nếu đọc/ghi xen kẽ. Cần gom đọc trước–ghi sau, hạn chế số lần reflow, hoặc chỉ đo các Đoạn trong mục con hiện tại và đo lười mục kế (nhưng vẫn phải giữ DOM trang ẩn bằng CSS sau khi tạo). Hiệu năng thực tế trên điện thoại tầm trung với Kinh rất dài **Chưa xác minh** cho tới khi có số đo thử nghiệm.
3. **Phân trang lười + Tiến độ đọc + tìm kiếm:** nếu chỉ phân trang mục con hiện tại, deep link tới Đoạn ở mục khác phải chờ phân trang mục đó; nên hiển thị trạng thái chờ ngắn (không nháy sai trang). Cân nhắc cache kết quả phân trang theo khóa `(mucConId, width, height, fontSize, fontFamily, lineHeight)`; khóa không gồm số trang cố định vì bản thân số trang là kết quả.
4. **Đoạn dài + Highlight/Ghi chú/Sao chép/tap:** phải thống nhất theo `doanId` trên mọi phần; kiểm tra `id` duy nhất; kiểm tra chọn văn bản/tap không xung đột giữa các phần nằm ở hai trang liền nhau.
5. **Nối Phẩm kế và dữ liệu:** ADR 0004 yêu cầu tự nối sang Phẩm kế và URL đổi theo Phẩm; nếu dữ liệu Phẩm kế chưa tải, cần prefetch để không khựng; Next.js native `pushState` cập nhật `usePathname` trong Transition ([Next.js — Native History API](https://nextjs.org/docs/app/getting-started/linking-and-navigating#native-history-api)) — cần bảo đảm nội dung trang mới không bị nháy/không tải lại toàn bộ khi chỉ đổi `muc-slug`.
6. **PushState quá thường xuyên:** MDN ghi rõ `SecurityError` nếu gọi quá thường xuyên ([MDN — History.pushState](https://developer.mozilla.org/en-US/docs/Web/API/History/pushState)) → chỉ push khi đổi Phẩm/Tụng phẩm; trong cùng mục con không push mỗi trang. Kiểm tra giới hạn cụ thể của Safari/iOS bằng e2e (Chưa xác minh con số).
7. **Kinh chỉ có Toàn văn / hết Kinh:** ADR chưa nói có tự nối sang Kinh kế ở trang cuối Kinh không; chưa có `muc-slug` cho Toàn văn. Cần chốt trong plan (đề xuất: dừng ở cuối Kinh như Truyện dừng ở cuối truyện; URL `/kinh/{slug}` giữ nguyên).
8. **Safari/iOS:** flatten do `overflow/opacity/filter` là có cơ sở chuẩn/WebKit ([MDN](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/transform-style), [WebKit Bug 48386](https://bugs.webkit.org/show_bug.cgi?id=48386)); các lỗi lộ mặt sau/bo góc/z-index/backface lồng nhau và cử chỉ mép màn hình trên iOS cần test thiết bị thật — hiện **Chưa xác minh đầy đủ** bằng tài liệu sơ cấp cho từng phiên bản iOS.
9. **`prefers-reduced-motion` trong lúc đang dùng:** người dùng có thể đổi thiết lập hệ điều hành khi trang đang mở; nghe thay đổi bằng `matchMedia(...).addEventListener('change')` (hoặc `change` event) và tắt ngay hiệu ứng 3D/kéo theo tay cho lần lật sau (hành vi sự kiện cụ thể nên test).
10. **Đọc/ghi `localStorage`:** bọc `try/catch` (`SecurityError`, quota); tab ẩn danh xóa khi đóng tab cuối ([MDN — Window.localStorage](https://developer.mozilla.org/en-US/docs/Web/API/Window/localStorage)); lựa chọn mặc định khi lỗi là Cuộn. Script inline cần nonce nếu có CSP ([Next.js — Preventing flash](https://nextjs.org/docs/app/guides/preventing-flash-before-hydration)).
11. **Hydration:** không đọc `localStorage`/`matchMedia`/`window` trong lần render đầu theo cách làm lệch server; dùng inline script cho attribute `<html>` + lazy initializer cùng nguồn hoặc đồng bộ sau hydrate ([Next.js — Preventing flash](https://nextjs.org/docs/app/guides/preventing-flash-before-hydration), [Next.js — react-hydration-error](https://nextjs.org/docs/messages/react-hydration-error)).
12. **CLS khi đổi cỡ chữ/kiểu chữ:** thay đổi là do người dùng (trong 500ms có thể được miễn) nhưng nếu lật/đo nhiều lần sẽ thấy nhảy; cần commit một lần, neo Đoạn đầu tiên ([web.dev — CLS](https://web.dev/articles/cls)).
13. **Hiệu năng `content-visibility`:** `content-visibility: auto` + `contain-intrinsic-size` có ích cho trang dài, nhưng là paint containment → không đặt trên tổ tiên `preserve-3d`; đồng thời có thể ảnh hưởng find-in-page trong một số trình duyệt cũ (Chưa xác minh) → test.
14. **Ctrl+F khi trang ẩn:** `inert` không tìm thấy bằng find-in-page ([MDN — inert](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/inert)); hành vi với `display:none`/`visibility:hidden` khác nhau tùy trình duyệt (Chưa xác minh) → chấp nhận theo ADR (Cuộn mặc định), test e2e; không cố hiển thị mọi trang để Ctrl+F chạy.
15. **Một dòng cao hơn trang:** chưa có quy tắc trong ADR; cần fallback và test cỡ chữ lớn nhất × màn hình thấp nhất.
16. **Không chắc/không có nguồn sơ cấp ngưỡng:** ngưỡng vuốt/kéo, breakpoint mobile/desktop, thời lượng "trượt nhẹ", ngưỡng `deviceMemory`/`hardwareConcurrency`, giá trị `perspective` chỉ là đề xuất; cần thử nghiệm và ghi lại trong plan/ADR nếu muốn cố định.
17. **Không âm thanh:** ADR cấm âm thanh; không dùng Web Audio/`<audio>` cho hiệu ứng lật — chỉ CSS/transform. (Không cần nguồn ngoài; là ràng buộc sản phẩm.)

---

## Khuyến nghị cho SutraApp

1. **Giữ Cuộn là mặc định SSR hiển thị đầy đủ; Sách là lớp phân trang client.** SSR toàn bộ Đoạn theo thứ tự đọc với `id="doan-{doanId}"`; chế độ Sách chỉ được kích hoạt hiển thị sau khi client phân trang xong (`data-paginated="true"`), nhờ vậy không bao giờ có trang trắng trước hydrate và SEO/deep link không phụ thuộc chế độ.
2. **Nhớ chế độ bằng inline script trong `<head>` + `localStorage` (try/catch) + `suppressHydrationWarning` trên `<html>`**; state React khởi tạo lazy từ cùng nguồn; không dùng cookie ở root layout để tránh mất static prerender ([Next.js — Preventing flash](https://nextjs.org/docs/app/guides/preventing-flash-before-hydration)).
3. **Một bộ phân trang duy nhất dùng chung cho Kinh và Truyện:** chờ `document.fonts.ready`, đo trong mirror `visibility:hidden` + `inert`, gom Đoạn theo chiều cao (greedy, giữ trọn Đoạn), cắt Đoạn dài hơn trang theo ranh giới dòng bằng `Range.getClientRects()`/`caretPositionFromPoint`; lưu kết quả theo `doanId` chứ không lưu số trang. Chia theo mục con (Phẩm/Tụng phẩm/Toàn văn) để biết trang đầu có khối đầu đề, trang sau có dải chạy mảnh; Truyện là một luồng duy nhất.
4. **Mỗi trang vật lý là một phần tử DOM duy nhất, tái sử dụng làm mặt lá khi lật; trang không xem `display:none` + `inert`.** Desktop dựng spread `[lót trống, p0]`, `[p1,p2]`, `[p3,p4]`…; mobile một trang. Trang chứa trọn Đoạn trừ Đoạn dài hơn trang (chia phần `partIndex`, chỉ phần 0 mang `id`).
5. **3D CSS tối giản, an toàn Safari:** `perspective` trên khung cha; `.spread`/`.leaf` `preserve-3d`; không `overflow/opacity/filter/contain` trên tổ tiên 3D — clip/bo góc/bóng trên `.leaf-face`; `backface-visibility: hidden` trên từng mặt; chỉ animate `transform`/`opacity` 350ms; `will-change: transform` bật/tắt bằng JS quanh lần lật ([MDN — transform-style](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/transform-style), [web.dev — animations-guide](https://web.dev/articles/animations-guide)).
6. **Chế độ thay thế theo người dùng và thiết bị:** `prefers-reduced-motion: reduce` (CSS + JS) → tức thì hoặc trượt nhẹ 2D; không hỗ trợ 3D (`CSS.supports`) hoặc heuristic máy yếu → trượt nhẹ/tức thì; có nhánh dự phòng nếu animation bị kẹt (timeout). Không dùng âm thanh.
7. **Tương tác:** Pointer Events + ngưỡng phân biệt tap/vuốt/kéo mép; `touch-action: pan-y` trên khung đọc; tap Đoạn (không bôi đen, không trong control khác) mở bong bóng Highlight/Ghi chú/Sao chép theo `doanId`; nút chuyển trang thật, hỗ trợ ← → / Space (không cướp phím khi focus trong input/control/dialog; Space trên button để native xử lý); `aria-live="polite"` thông báo trang; `:focus-visible` rõ ràng.
8. **Deep link và lịch sử:** hash `#doan-{doanId}` xử lý ở cả hai chế độ (Cuộn: `scrollIntoView` + `scroll-padding-top`/`scroll-margin-top`; Sách: chờ phân trang rồi mở đúng trang/spread không animation); `pushState` **chỉ** khi qua biên Phẩm/Tụng phẩm (tránh `SecurityError` do gọi quá thường xuyên — [MDN — History.pushState](https://developer.mozilla.org/en-US/docs/Web/API/History/pushState)), `hashchange`/`popstate` đồng bộ lại; Next.js App Router tích hợp native history API ([Next.js — Linking and Navigating](https://nextjs.org/docs/app/getting-started/linking-and-navigating#native-history-api)).
9. **Ổn định khi đổi cỡ chữ/kiểu chữ/kích thước:** `ResizeObserver` có so sánh kích thước + rAF/debounce; `useLayoutEffect` đo và commit trước paint sau hydrate; khung Sách dùng `100svh` thay vì `100dvh` để tránh đo lại khi thanh địa chỉ mobile ẩn/hiện ([web.dev — viewport units](https://web.dev/blog/viewport-units)); luôn neo về Đoạn đầu tiên đang xem; chỉ cập nhật Tiến độ đọc bằng mục con + Đoạn.
10. **Test e2e tối thiểu (theo ADR 0004):** mobile + desktop; có/không `prefers-reduced-motion`; SSR không JS vẫn đọc đủ và có `id` Đoạn; tap Đoạn không lật trang, vuốt/kéo mép lật trang; phím ← → / Space và không cướp phím trong input; deep link hash ở cả hai chế độ; lật qua biên Phẩm đổi URL + back/forward; đổi cỡ chữ/kiểu chữ/xoay giữ Đoạn đầu tiên; Đoạn dài hơn trang được cắt đúng dòng và Highlight trọn Đoạn; kiểm tra overflow/cắt chữ ở chế độ Sách.

---

## Điểm cần đưa vào /speckit.plan

- **Làm rõ cách hiểu SSR:** SSR render toàn bộ Đoạn của mọi mục con (mặc định Cuộn, không JS vẫn đọc được); chế độ Sách dựng các trang ở client sau hydrate, giữ toàn bộ trang trong DOM và chỉ ẩn bằng CSS (`display:none` + `inert`). Không cố render sẵn ranh giới trang ở server. Xác nhận với người sở hữu nếu cần (hoặc ghi ADR mới nếu muốn cho phép chỉ mount trang gần sau hydrate).
- **Chốt cấu trúc mục con cho chế độ Sách:** Đại thừa/Tiểu Bộ dùng Phẩm; Nam tông — Kinh rời dùng Tụng phẩm hoặc Toàn văn (ẩn nhãn, URL `/kinh/{slug}`); Truyện là một luồng không mục con; khối đầu đề đầy đủ chỉ ở trang đầu mục con, các trang sau có dải chạy mảnh (Tên Kinh/Tụng phẩm/Toàn văn + "Trang x/y"); nhãn nút đọc xong đổi theo mẫu (Phẩm / Tụng phẩm / Kinh).
- **Chốt quy tắc biên:** hết Phẩm → tự nối Phẩm kế (pushState 1 lần, spread mới bắt đầu bằng trang lót trống + trang 1 bên phải); lùi về Phẩm trước; hết Kinh chỉ có Toàn văn / hết Truyện thì dừng (cần quyết định rõ có tự nối Kinh kế không); URL giữ hash thế nào khi rời trang đích; `history.state` lưu gì (mục con + Đoạn neo, không lưu số trang).
- **Thuật toán phân trang:** mirror đo `visibility:hidden` + `inert`; chờ `document.fonts.ready` + `loadingdone`; greedy giữ trọn Đoạn; ngưỡng/dung sai làm tròn; cắt Đoạn dài hơn trang theo dòng bằng `Range.getClientRects()` + offset ký tự/`caretPositionFromPoint` (fallback `caretRangeFromPoint`); fallback dòng cao hơn trang; xử lý `blockquote`; cấu trúc dữ liệu Đoạn/inline runs để tách phần (`partIndex`, `part 0` giữ `id`).
- **Chiến lược phân trang lười & cache:** phân trang mục con hiện tại trước, phải bảo đảm mục kế sẵn sàng trước khi lật qua biên; khóa cache theo `(mucConId, width, height, fontSize, fontFamily, lineHeight)`; không lưu số trang làm nguồn sự thật; deep link/hash phải chờ phân trang mục chứa Đoạn.
- **Neo khi đo lại & chuyển chế độ:** xác định `anchorDoanId` (Đoạn đầu tiên của spread/đỉnh khung Cuộn), tìm trang chứa phần 0; đổi cuộn ↔ sách giữ vị trí; cập nhật Tiến độ đọc theo mục con + Đoạn cuối cùng hiển thị trên spread (hoặc Đoạn trang hiện tại trên mobile); có thể dùng `IntersectionObserver`/so tọa độ ở Cuộn.
- **Tầng CSS/3D:** cấu trúc DOM `stage → spread → page/leaf(face front/back)`; ma trận slot khi lật (mỗi page một phần tử, không trùng `id`); `perspective`, `transform-style`, `transform-origin` theo hướng lật, `backface-visibility` trên từng mặt; cấm `overflow/opacity/filter/contain` trên tổ tiên 3D (clip/bo góc/bóng nằm trên `.leaf-face`); chỉ animate `transform`/`opacity` 350ms; bật/tắt `will-change` bằng JS; timeout an toàn cho `transitionend`; `inert` cho trang không tương tác trong lúc lật.
- **Chế độ thay thế & phát hiện:** CSS + JS `matchMedia('(prefers-reduced-motion: reduce)')`; `CSS.supports` cho 3D; heuristic máy yếu (`deviceMemory` chỉ Chromium, `hardwareConcurrency`, đo frame lần lật đầu) với ngưỡng ghi rõ trong plan; trượt nhẹ/tức thì vẫn đủ bàn phím/nút/`aria-live`; cấm âm thanh.
- **Cử chỉ & bàn phím:** Pointer Events + ngưỡng tap/vuốt/kéo mép; chỉ capture sau khi nhận diện kéo; `touch-action: pan-y`; xử lý `pointercancel`; chống mở bong bóng khi bôi đen/chạm control khác; bàn phím ← → / Space (+ tùy chọn PageUp/PageDown/Home/End), bỏ qua khi modifier/input/control/dialog, Space trên button/control để native; vùng chạm mép có nút thật tương đương; quản lý focus khi trang chứa focus bị ẩn.
- **Trợ năng:** `aria-live="polite"` rỗng cập nhật thông báo trang; không `aria-hidden` trên control focus được; ẩn trang bằng `display:none` + `inert` (không cần `aria-hidden` khi đã `display:none`); bong bóng Highlight/Ghi chú/Sao chép dùng `<dialog>`/popover có Escape/trả focus; đường mở bong bóng bằng bàn phím/trợ năng tương đương tap Đoạn; không dùng CSS Custom Highlight API làm cơ chế Highlight Đoạn.
- **Nhớ chế độ & chống hydration mismatch:** key `localStorage` rõ ràng, bọc `try/catch`; inline script `<head>` đặt `data-reader-mode` trên `<html>` + `suppressHydrationWarning`; script có nonce nếu CSP; state React lazy initializer cùng nguồn; chỉ bật bố cục Sách khi `data-paginated="true"`; không đọc `localStorage`/`window` trong render gây lệch server.
- **Chiến lược hiển thị lần đầu & chống nhảy:** hiển thị luồng Cuộn SSR cho tới khi phân trang xong (không trang trắng), hoặc skeleton ổn định nếu chọn ẩn; đo/phân trang xong trước paint nhờ `useLayoutEffect`; `ResizeObserver` so sánh kích thước + rAF/debounce; dùng `100svh`/chiều cao ổn định cho stage trên mobile; commit một lần khi đổi cỡ chữ/kiểu chữ/kích thước.
- **Deep link & URL:** `id="doan-{doanId}"` ổn định từ server; phần cắt thêm `id="doan-{id}-pN"`, chung `data-doan-id`; định dạng link thống nhất cho tìm kiếm, điều hướng, Hỏi SutraApp (giai đoạn 2); xử lý hash lúc tải, `hashchange`, `popstate`; `scroll-padding-top`/`scroll-margin-top` cho thanh cố định; Cuộn dùng `scrollIntoView` (không smooth khi reduced motion); Sách mở đúng spread không animation; `pushState` chỉ ở biên Phẩm/Tụng phẩm, `replaceState` cho cập nhật trong cùng mục con; prefetch/đồng bộ dữ liệu mục kế khi qua biên; Next.js native history API tích hợp router.
- **Danh sách mục cần test e2e/kiểm thử thủ công:** mobile + desktop; có/không `prefers-reduced-motion`; không JS; tap/vuốt/kéo mép/pointercancel; phím ← → / Space và không cướp phím trong input/dialog/button; deep link hash ở Cuộn + Sách + hash sang mục khác; qua biên Phẩm/URL/back-forward; đổi cỡ chữ/kiểu chữ/xoay giữ Đoạn đầu tiên; Đoạn dài hơn trang cắt đúng dòng, không mất chữ, Highlight/Ghi chú/Sao chép đúng cả Đoạn; `aria-live`, `inert`, focus khi lật; Ctrl+F ở Cuộn; kiểm tra trực quan Safari desktop + iOS thật; đo hiệu năng/FPS trên thiết bị Android tầm trung; không âm thanh; Thần chú và trang Admin không bị ảnh hưởng.
