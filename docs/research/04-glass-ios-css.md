# Nghiên cứu 04 — Glass iOS bằng CSS thuần cho SutraApp

> Phạm vi: nền kính kiểu iOS cho khung giao diện (thanh điều hướng, sidebar, thẻ, modal, nút nổi, bottom tab), nền giấy dịu cho Trang đọc, chế độ Sáng/Tối, chuyển động, font tiếng Việt tự lưu trữ — dùng CSS Modules + CSS custom properties, **không** Tailwind/CSS-in-JS/UI kit.
> Ngày tổng hợp: 17/12/2026. Nguồn: tài liệu sơ cấp (MDN, W3C/WAI, web.dev, Chrome for Developers, WebKit Blog/Bugzilla, CSS Working Group, tài liệu Next.js, Google Fonts). Chỗ chưa đủ bằng chứng sơ cấp được ghi rõ **"Chưa xác minh"**.
> Ghi chú thuật ngữ: tài liệu dùng đúng thuật ngữ trong `GLOSSARY.md` (Kinh, Truyện, Thần chú, Đoạn, Phẩm, Tụng phẩm, Toàn văn, Hệ phái, Bộ, Nhóm kinh, Tiến độ đọc, Highlight, Ghi chú, Tủ kinh, Ưa thích, Lịch tụng, Hôm nay, Người dùng, Khách, Admin, Hỏi SutraApp). "Chế độ Sách" là tên chế độ đọc theo ADR 0004.

---

## 1. Ràng buộc từ ADR và GLOSSARY

### 1.1. ADR 0004 — Trình đọc hai chế độ Cuộn / Sách

- Trang đọc Kinh có hai chế độ: **Cuộn** (mặc định) và **Sách — lật trang**; công tắc nằm trên **thanh công cụ kính**; lựa chọn được nhớ theo trình duyệt (ADR 0004). Truyện cũng có công tắc Cuộn / Lật trang; Thần chú là trang giấy tĩnh một trang, không lật; trang admin không áp dụng hiệu ứng sách.
- Chế độ Sách: mobile một trang, desktop hai trang mở như sách (gáy giữa; trang đầu Phẩm để trống trang trái kiểu trang lót, trang lẻ nằm bên phải). **Lật 3D CSS ~350ms, không âm thanh**; cử chỉ vuốt ngang, kéo mép trang, nhấn nút/chạm vùng mép, phím ← → / Space.
- **`prefers-reduced-motion` hoặc máy yếu/không hỗ trợ 3D thì chuyển trang tức thì hoặc trượt nhẹ.** Animation không bao giờ chặn thao tác.
- **Mọi trang vẫn render SSR đầy đủ trong HTML; trang không xem chỉ ẩn bằng CSS** (SEO, deep link không phụ thuộc chế độ đọc).
- Phân trang thực hiện phía trình duyệt **sau khi tải font/đo DOM**; đổi cỡ chữ, kiểu chữ hoặc kích thước màn hình phải đo lại và neo về Đoạn đầu tiên đang xem. Số trang hiển thị tương đối ("Trang 3/…").
- Trang luôn chứa trọn từng Đoạn (chấp nhận khoảng trắng cuối trang), chỉ cắt Đoạn khi bản thân Đoạn dài hơn một trang.
- Test e2e phủ tối thiểu một cỡ mobile và một cỡ desktop, **có/không `prefers-reduced-motion`**.
- Tiến độ đọc vẫn lưu theo Phẩm (hoặc Tụng phẩm/Toàn văn với Kinh Nam tông) + Đoạn; nút "Đã đọc xong Phẩm" vẫn thủ công ở trang cuối Phẩm.

### 1.2. ADR 0005 (và phần kế thừa ở ADR 0006) — Định dạng Trang đọc

- Định dạng do code kiểm soát từ form cấu trúc; thân bài Markdown nhẹ (đậm/nghiêng/trích dẫn), không HTML tự do.
- Khối đầu đề **căn giữa** (Tên Kinh → Tên Phẩm → Nhãn số phẩm; biến thể Nam tông theo ADR 0006: thêm dòng `BỘ • TÊN CÁC NHÓM KINH TỔ TIÊN`, Nhãn số kinh, hoặc dòng "TIỂU BỘ KINH"); thân bài **căn trái, không thụt đầu dòng**, giãn dòng thoáng (~1.7–1.8), không tự gạch nối từ.
- Chế độ Sách hiện khối đầu đề đầy đủ chỉ ở trang đầu tiên của Phẩm; các trang tiếp theo có **dải chạy mảnh** trên đầu trang (Tên Kinh / Tên Phẩm + "Trang x/…"; Kinh Nam tông thêm Tụng phẩm nếu có; Truyện là tên truyện + số trang).
- Lời chú của Thần chú: căn giữa, cỡ lớn, giữ nguyên xuống dòng như Admin nhập; các quy tắc thân bài chung vẫn là căn trái, không thụt đầu dòng.
- Khối đầu đề, Nhãn số phẩm, dải chạy và căn lề dùng chung **design tokens**; đổi theme, cỡ chữ, kiểu chữ hay chế độ Cuộn/Sách **không làm thay đổi cấu trúc định dạng**.

### 1.3. ADR 0003, 0002, 0007 — Phạm vi liên quan

- ADR 0003: mobile có **5 tab dưới đáy** (bottom tab); Thần chú không có Tiến độ đọc/Highlight/Ghi chú; "Câu kinh mỗi ngày" chỉ lấy từ Kinh, theo ngày giờ `Asia/Ho_Chi_Minh`.
- ADR 0002: tìm kiếm chỉ index nội dung Xuất bản; khi Meilisearch lỗi, tìm kiếm báo lỗi thân thiện còn phần đọc vẫn chạy → trạng thái lỗi/ tải của giao diện kính phải rõ ràng, không phụ thuộc blur để đọc được thông báo.
- ADR 0007: **Hỏi SutraApp thuộc giai đoạn 2**; MVP chỉ chuẩn bị interface `AIProvider` + thiết kế pipeline, **không triển khai AI**. Hình dung UI giai đoạn 2 có nút kính nổi "Hỏi SutraApp" ở góc màn hình (khung chat kính trên desktop, bottom sheet trên mobile) và trang `/hoi-dap` SSR — vì vậy token/khuôn kính nên sẵn sàng cho nút nổi + bottom sheet nhưng **không** đưa tính năng này vào MVP.
- ADR 0001: chỉ tiếng Việt, không có thực thể Bản dịch/trường ngôn ngữ, không thêm tên Pali/Hán vào nội dung hay đầu đề → font và copy UI tiếng Việt là mặc định duy nhất.

### 1.4. Yêu cầu thiết kế của chủ đề (đầu vào)

- Kính cho **khung** (nav, sidebar, thẻ, modal, nút nổi, bottom tab); **nền giấy dịu tương phản cao cho cột đọc, không blur sau chữ**.
- Sáng/Tối theo hệ thống + công tắc thủ công; phong cách "kính trong, ánh trà ấm".
- Tôn trọng `prefers-reduced-motion`; mobile-first; lật trang 3D ở chế độ Sách.
- Ràng buộc kỹ thuật: CSS Modules + CSS custom properties, **không** Tailwind/CSS-in-JS/UI kit.

---

## 2. Phát hiện chính

### 2.1. `backdrop-filter`: cú pháp, tiền tố, hỗ trợ, `@supports`, fallback

- **Cú pháp**: `backdrop-filter: none | <filter-value-list>`; nhiều hàm cách nhau bằng khoảng trắng, ví dụ `backdrop-filter: blur(14px) saturate(140%)`. Ứng dụng thứ tự hàm như khai báo. Phần tử phủ phải **trong suốt hoặc bán trong suốt** thì hiệu ứng mới nhìn thấy; phần tử nhận `backdrop-filter` khác `none` tạo **stacking context** và **containing block cho hậu duệ `absolute`/`fixed`** (trừ khi là root của browsing context). [MDN `backdrop-filter`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/backdrop-filter), [Filter Effects Level 2 §2](https://drafts.csswg.org/filter-effects-2/#BackdropFilterProperty).
- **Lưu ý ngữ nghĩa**: filter tác động lên các pixel **phía sau** phần tử, tới ancestor gần nhất là *backdrop root*; nó **không** làm mờ nội dung bên trong phần tử. Vì vậy "không blur sau chữ" đạt được tự nhiên khi cột đọc/chữ nằm trên nền giấy **đục 100%** và không đặt `backdrop-filter` lên tổ tiên của chữ. [MDN `backdrop-filter` — Description / Backdrop root](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/backdrop-filter).
- **Tiền tố `-webkit-backdrop-filter`**: WebKit đề xuất và phát hành có tiền tố từ 2015 vì lúc đó đặc tả chưa hoàn tất. [WebKit Blog — Introducing Backdrop Filters (2015)](https://webkit.org/blog/3632/introducing-backdrop-filters/).
- **Hỗ trợ hiện tại** (theo bảng tương thích MDN/BCD, truy cập 17/12/2026):
  - Chrome 76+, Edge 79+, Chrome Android 76+, WebView Android 76+ (không tiền tố); Edge 17–78 từng dùng `-webkit-`.
  - Firefox 103+; **trước Firefox 123 không hỗ trợ trên hệ thống có GPU vendor không xác định** (theo ghi chú BCD).
  - Safari 18+ mới hỗ trợ **không tiền tố**; Safari 9+ hỗ trợ `-webkit-backdrop-filter`; Safari iOS phản chiếu Safari (iOS 18+ không tiền tố, iOS 9+ có tiền tố).
  - Nguồn: [MDN `backdrop-filter` — Browser compatibility](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/backdrop-filter), dữ liệu gốc [MDN Browser Compat Data `backdrop-filter.json`](https://raw.githubusercontent.com/mdn/browser-compat-data/main/css/properties/backdrop-filter.json). MDN gắn nhãn **Baseline 2024 — Newly available** (do Safari 18 là trình duyệt cuối cùng hỗ trợ không tiền tố).
- **Hệ quả thực dụng**: phải khai báo **cả hai** dòng theo thứ tự
  `-webkit-backdrop-filter: blur(...) saturate(...);` rồi `backdrop-filter: blur(...) saturate(...);` để Safari < 18 dùng bản có tiền tố, trình duyệt mới dùng bản chuẩn. Không dựa vào `@supports (backdrop-filter: blur(1px))` để bật kính cho Safari cũ, vì điều kiện đó có thể không khớp dù bản `-webkit-` chạy được; nếu cần kiểm tra, dùng dạng `@supports ((backdrop-filter: blur(1px)) or (-webkit-backdrop-filter: blur(1px)))` (cú pháp `or` theo [MDN `@supports`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@supports)).
- **Fallback không phụ thuộc blur**: web.dev khuyến nghị **không polyfill** `backdrop-filter`; dùng ảnh/nền thay thế hoặc thiết kế nền gần đục. Trong khối `@supports not (...)` web.dev minh hoạ nền thay thế. [web.dev — Create OS-style backgrounds with backdrop-filter](https://web.dev/articles/backdrop-filter). Với SutraApp, cách bền nhất là **nền gần đục + viền mảnh là mặc định**, chỉ nâng lên bán trong suốt + blur khi trình duyệt hỗ trợ (progressive enhancement). Nền gần đục còn là fallback tự động khi blur bị tắt vì lý do hiệu năng hoặc reduced transparency.
- **Màu nền tách khỏi blur**: dùng `background-color: rgb(var(--glass-tint) / var(--glass-alpha))` thay vì nhúng alpha vào filter; để lộ ánh trà ấm có thể thêm lớp highlight gradient rất nhạt/border sáng mảnh ở trên cùng. Lưu ý cảnh báo từ web.dev: `backdrop-filter` **có thể gây hại hiệu năng, phải test trước khi triển khai**.

### 2.2. Tương thích Safari/WebKit: backdrop root, clipping, stacking context, `position: fixed`, `transform`

- **Backdrop root — nguyên nhân phổ biến làm blur "mất tác dụng"**: theo MDN và đặc tả, các phần tử sau tạo *backdrop root*: root `<html>`, phần tử có `filter` khác `none`, `opacity < 1`, `mask`/`mask-image`/`mask-border`/`clip-path` khác `none`, `backdrop-filter` khác `none`, `mix-blend-mode` khác `normal`, hoặc `will-change` khai báo một trong các thuộc tính trên. Khi tổ tiên của phần tử kính là backdrop root (ví dụ bọc thẻ kính trong `<div style="opacity:.9">` hoặc animation làm mờ bằng `will-change: opacity`), blur **chỉ thấy nội dung bên trong tổ tiên đó**, không thấy nền trang phía sau; kết quả là kính "không ăn". [MDN `backdrop-filter` — Backdrop root](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/backdrop-filter), [Filter Effects 2 §3.2](https://drafts.csswg.org/filter-effects-2/#BackdropRootTriggers).
  - Lưu ý tinh tế từ đặc tả: `transform`, `z-index`, `position: fixed/sticky` **không** tạo backdrop root (nên có thể đặt kính bên trong khung có transform mà vẫn blur nền phía sau khung), nhưng `will-change: opacity`, `filter`, `opacity < 1` **thì có**. Tránh đặt các thuộc tính đó lên tổ tiên của khối kính. [Filter Effects 2 §3](https://drafts.csswg.org/filter-effects-2/#BackdropRoot).
  - `backdrop-filter` lồng nhau: chính phần tử kính là backdrop root, và đặc tả nêu rõ lồng nhiều lớp kính có thể gây **bùng nổ chi phí vẽ lại theo cấp số nhân**. Vì vậy không đặt kính lên trên kính (glass trong glass), không đặt kính cho từng ô nhỏ trong một danh sách dài. [Filter Effects 2 §3.2 — Backdrop-filter and mix-blend-mode](https://drafts.csswg.org/filter-effects-2/#BackdropRootTriggers).
- **Clipping & `border-radius`**: đặc tả quy định bước 4 là cắt vùng blur theo **border box của chính phần tử B, bao gồm `border-radius` của B**; con của B không ảnh hưởng vùng cắt. [Filter Effects 2 §2.1 — Filtering and Clipping](https://drafts.csswg.org/filter-effects-2/#backdrop-filter-operation).
  - Lịch sử WebKit: bug [168418](https://bugs.webkit.org/show_bug.cgi?id=168418) "backdrop-filter ignores parent border-radius, even with overflow: hidden" được báo 2017, vẫn tái hiện trên Safari 15.6 (2022), đến bình luận 2023 ghi nhận **chạy đúng trên Safari 17 beta**. Bug WebKit [98538](https://bugs.webkit.org/show_bug.cgi?id=98538) ghi nhận `overflow: hidden` + `border-radius` không cắt con có `transform` (đã đóng ở trạng thái duplicate). Bài học thực dụng: **đặt `border-radius` trực tiếp lên chính phần tử kính**, không trông chờ cha `overflow: hidden` cắt hộ; hạn chế `overflow: hidden` + phần tử con biến đổi bên trong khối kính; nếu bắt buộc cần cắt (ví dụ ảnh bìa), kiểm thử trên Safari iOS thật. Hành vi chính xác của mọi tổ hợp `overflow`/`transform`/`border-radius` trên Safari iOS hiện tại **Chưa xác minh** đầy đủ — cần test thiết bị.
- **Stacking context & `position: fixed`**:
  - Phần tử có `backdrop-filter` khác `none` tạo **stacking context** mới, nên `z-index` của nó chỉ có ý nghĩa trong ngữ cảnh chồng lớp của cha; các khối kính (nav, bottom tab, modal) phải được thiết kế z-index token rõ ràng để không đè lên nội dung tương tác/focus (liên quan WCAG 2.4.11 bên dưới). [web.dev — Basics](https://web.dev/articles/backdrop-filter), [Filter Effects 2 §2](https://drafts.csswg.org/filter-effects-2/#BackdropFilterProperty).
  - Phần tử có `backdrop-filter` khác `none` tạo **containing block cho hậu duệ `absolute` và `fixed`** (trừ khi chính nó là root). Nghĩa là nếu một thanh kính `position: fixed` chứa phần tử `position: fixed` bên trong, phần tử con sẽ cố định theo thanh kính chứ không theo viewport. Tương tự, khối cha có `transform` (như khung lật trang 3D hoặc animation `transform`) cũng trở thành containing block của `position: fixed` — nếu nav/bottom tab/modal/bottom sheet được render bên trong khung lật, chúng sẽ định vị sai và có thể bị cắt khi lật. **Khuyến nghị: render nav, bottom tab, modal, bottom sheet, nút nổi ở cấp layout gốc (hoặc portal) nằm ngoài khung 3D.** [Filter Effects 2 §2](https://drafts.csswg.org/filter-effects-2/#BackdropFilterProperty), [MDN — Containing block](https://developer.mozilla.org/en-US/docs/Web/CSS/Containing_block).
- **Hiệu ứng lên con bên trong**: nội dung (chữ, icon) nằm bên trong phần tử kính không bị blur — blur chỉ áp lên nền phía sau; muốn chữ nét thì đặt chữ trên nền kính có tint đủ đậm, không dùng opacity cho cả khối chứa chữ. Nếu đặt `opacity < 1` cho phần tử kính thì chính nó thành backdrop root và toàn bộ nền bị mờ nhạt theo, đồng thời opacity áp lên cả ảnh nền đã lọc; vì vậy hãy giữ `opacity: 1` và điều chỉnh độ trong bằng alpha của `background-color`. [Filter Effects 2 §2.1 Note](https://drafts.csswg.org/filter-effects-2/#backdrop-filter-operation).

### 2.3. Hiệu năng: compositing/paint, nơi nên và không nên dùng kính

- **Chi phí bản chất**: WebKit cho biết backdrop effect buộc engine thực hiện **nhiều rendering pass hơn**, ảnh hưởng hiệu năng, và khuyên "chỉ dùng ở nơi thật cần thiết". [WebKit Blog — Introducing Backdrop Filters](https://webkit.org/blog/3632/introducing-backdrop-filters/). Đặc tả Filter Effects 2 giải thích mỗi lần áp `backdrop-filter` cần một render pass riêng (đọc lại nền đã vẽ, lọc, rồi vẽ lại), có thể làm tăng thời gian render và bộ nhớ/băng thông GPU; lồng nhiều lớp kính làm chi phí tăng theo cấp số nhân. [Filter Effects 2 §3.1 Motivation](https://drafts.csswg.org/filter-effects-2/#BackdropRootMotivation). web.dev cũng cảnh báo `backdrop-filter` có thể gây hại hiệu năng và cần test trước khi triển khai. [web.dev — Create OS-style backgrounds with backdrop-filter](https://web.dev/articles/backdrop-filter).
- **Nguyên tắc compositor**: chỉ `transform` và `opacity` được compositor xử lý mà không cần layout/paint lại; phần tử được animate nên được promote lên layer riêng (ví dụ `will-change: transform`) nhưng **không promote tràn lan** vì mỗi layer tốn bộ nhớ, texture GPU và băng thông CPU–GPU; trên thiết bị ít bộ nhớ, lạm dụng layer có thể phản tác dụng. [web.dev — Stick to compositor-only properties and manage layer count](https://web.dev/articles/stick-to-compositor-only-properties-and-manage-layer-count).
- **Suy luận cho SutraApp (từ cơ chế trên, không phải số đo cụ thể)**:
  - Khi nội dung phía sau một lớp kính thay đổi (cuộn, carousel, **lật trang 3D**, animation nền), vùng kính phải lấy lại nền và lọc lại ở mỗi frame. Vì vậy không đặt kính cho toàn bộ trang, không dùng kính phủ lên vùng đang lật, không animate chính thuộc tính `backdrop-filter`.
  - Không dùng kính trên: cột đọc và trang giấy chế độ Sách (chữ phải nằm trên nền đục), danh sách dài nhiều thẻ kính lặp lại, toàn bộ hero/diện tích lớn, trang admin, bất kỳ khối nào chứa chữ dài cần đọc.
  - Nên dùng kính có chọn lọc: **thanh điều hướng trên, bottom tab (5 tab), sidebar desktop, modal/bottom sheet, nút nổi, thanh công tắc Cuộn/Sách, một vài thẻ nổi bật**. Giới hạn **số phần tử kính cùng lúc** trên một màn hình (ví dụ ≤ 3–4 khối kính tĩnh, không lồng nhau), ưu tiên blur nhỏ (10–16px), tránh blur bán kính lớn; chỉ 1 lớp kính cho mỗi vùng (không kính trên kính).
  - **Khi lật trang**: giữ khung kính đứng yên (không animate), chỉ animate `transform` của các trang giấy; nếu đo thấy giật trên máy tầm trung, có thể tạm tắt `backdrop-filter` của khung kính trong lúc lật (chuyển sang nền fallback gần đục) rồi bật lại khi xong. Đây là khuyến nghị cần đo thực nghiệm; **con số FPS/ms cụ thể trên điện thoại tầm trung Chưa xác minh** bằng nguồn sơ cấp trong nghiên cứu này.
  - `will-change` chỉ dùng tạm thời cho lớp đang lật (thêm khi bắt đầu, gỡ sau khi `transitionend`), không gắn vĩnh viễn cho mọi khối kính; đặc biệt tránh `will-change: opacity` trên tổ tiên khối kính vì tạo backdrop root. [web.dev — Manage layers](https://web.dev/articles/stick-to-compositor-only-properties-and-manage-layer-count), [Filter Effects 2 §3.2](https://drafts.csswg.org/filter-effects-2/#BackdropRootTriggers).

### 2.4. Tương phản & khả dụng (WCAG 2.2 mức AA)

- **Ngưỡng văn bản (SC 1.4.3, AA)**: tỷ lệ tương phản tối thiểu **4.5:1** cho văn bản thường; **3:1** cho văn bản lớn (≥ 18pt không đậm hoặc ≥ 14pt đậm; tương đương ~24px và ~18.5px). Giá trị tính ra **không được làm tròn** (4.499:1 không đạt 4.5:1). [W3C Understanding SC 1.4.3 Contrast (Minimum)](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html), [WCAG 2.2 SC 1.4.3](https://www.w3.org/TR/WCAG22/#contrast-minimum).
- **Ngưỡng đồ họa/điều khiển (SC 1.4.11, AA)**: thông tin thị giác để nhận biết thành phần giao diện và **trạng thái** (ví dụ biểu tượng tab đang chọn, viền ô nhập, chỉ báo focus do tác giả tạo) phải đạt **3:1** với màu kề bên; viền mảnh trang trí quanh thẻ không bắt buộc 3:1 nếu đã có nội dung/nhãn khác nhận diện điều khiển — nhưng **chỉ báo focus thì luôn cần đủ tương phản**. [W3C Understanding SC 1.4.11 Non-text Contrast](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html), [WCAG 2.2 SC 1.4.11](https://www.w3.org/TR/WCAG22/#non-text-contrast).
- **Không dùng màu làm tín hiệu duy nhất (SC 1.4.1, A)**: màu không được là phương tiện thị giác duy nhất để truyền tải thông tin, chỉ báo hành động, phản hồi hoặc phân biệt thành phần. Tab đang chọn, trạng thái Sáng/Tối, nút Ưa thích/Highlight, Phẩm đang đọc cần thêm hình dạng/icon/nhãn/gạch chân/đậm chứ không chỉ đổi màu ánh trà. [WCAG 2.2 SC 1.4.1](https://www.w3.org/TR/WCAG22/#use-of-color).
- **Focus visible & không bị che (SC 2.4.7 AA, 2.4.11 AA mới trong WCAG 2.2; 2.4.13 AAA tham khảo)**:
  - 2.4.7: mọi thành phần thao tác bằng bàn phím phải có chế độ hiển thị focus rõ ràng. 2.4.11: khi thành phần nhận focus bàn phím, nó **không được bị che hoàn toàn bởi nội dung do tác giả tạo** (ví dụ thanh kính sticky/bottom tab/modal che mất phần tử đang focus — cần `scroll-padding`, quản lý z-index và vùng che). [WCAG 2.2 SC 2.4.7](https://www.w3.org/TR/WCAG22/#focus-visible), [SC 2.4.11](https://www.w3.org/TR/WCAG22/#focus-not-obscured-minimum).
  - 2.4.13 (AAA, không bắt buộc cho AA nhưng là hướng tốt): vùng chỉ báo focus tối thiểu bằng chu vi dày 2 CSS px của thành phần và tương phản ≥ 3:1 giữa trạng thái focus/unfocused. [WCAG 2.2 SC 2.4.13](https://www.w3.org/TR/WCAG22/#focus-appearance).
  - Thực hành: không `outline: none` nếu không thay bằng chỉ báo tương đương; dùng `:focus-visible` với `outline` dày 2px, `outline-offset` 2px, màu ánh trà đậm (Sáng) / sáng (Tối) đạt ≥ 3:1 trên cả nền giấy và nền kính fallback. Lưu ý WCAG 1.4.11 cũng phạt việc style outline làm chỉ báo focus không còn thấy được.
- **Chữ trên nền bán trong suốt/động**: WCAG đánh giá tương phản dựa trên màu foreground/background lấy từ trình duyệt/stylesheet, không dựa vào ảnh chụp bị khử răng cưa; với nền ảnh/gradient phải kiểm vùng tương phản yếu nhất; lỗi F83 là dùng nền ảnh không đủ tương phản cho chữ. [W3C Understanding SC 1.4.3](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html), [Understanding SC 1.4.11 — Gradients](https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html). Vì nền sau kính bán trong suốt thay đổi theo nội dung và blur, không thể cam kết 4.5:1 nếu chữ nằm trực tiếp trên kính mỏng; **cách an toàn là đặt chữ trên nền tint đủ đậm/gần đục, giới hạn scrim tối đa, và đảm bảo ngay cả khi blur tắt (fallback) hoặc khi nền sau sáng/tối cực đoan thì chữ vẫn đạt ngưỡng**. web.dev cũng minh hoạ modal dùng nền bán trong suốt + blur để chữ đọc được trên nền động. [web.dev — Overlays / Text contrast on dynamic backgrounds](https://web.dev/articles/backdrop-filter).
- **`prefers-reduced-transparency` và vì sao vẫn cần fallback**:
  - Media feature `prefers-reduced-transparency` phát hiện thiết lập giảm trong suốt/ lớp mờ của hệ điều hành (Windows Transparency effects, macOS Reduce transparency, iOS Reduce Transparency); giá trị `reduce` / `no-preference`. MDN xếp mức **"Limited availability"/Experimental, không Baseline**. [MDN `prefers-reduced-transparency`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@media/prefers-reduced-transparency).
  - Chrome for Developers: có từ **Chrome 118** (và Edge 118); khi `reduce`, tăng alpha lên gần đục (ví dụ 85–95%) hoặc bỏ lớp phủ; giao diện không đục có thể gây nhức đầu/khó nhìn với một số dạng suy giảm thị lực. Trang này cũng ghi Safari **chưa hỗ trợ**; Firefox chỉ ở sau cờ thử nghiệm. [Chrome for Developers — CSS prefers-reduced-transparency](https://developer.chrome.com/blog/css-prefers-reduced-transparency), [MDN](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@media/prefers-reduced-transparency).
  - **Hệ quả quan trọng cho iOS**: tính đến thời điểm tổng hợp, Safari (kể cả Safari iOS) chưa hỗ trợ media feature này, nên người dùng iPhone bật "Reduce Transparency" trong cài đặt hệ thống **sẽ không tự động nhận fallback opaque qua CSS media query**. Do đó SutraApp cần: (a) thiết kế nền gần đục đủ tốt làm mặc định/fallback kể cả không có blur; (b) thêm lựa chọn thủ công trong giao diện (ví dụ công tắc "Giảm trong suốt" trong cài đặt giao diện, lưu localStorage) cho người dùng Safari/iOS; (c) dùng media query `@media (prefers-reduced-transparency: reduce)` như lớp tăng cường cho Chrome/Edge; (d) **không** đặt glass trong nhánh `@media (prefers-reduced-transparency: no-preference)` làm điều kiện duy nhất, vì trình duyệt không hỗ trợ media feature sẽ không khớp và mất luôn kính trên Safari/Firefox. Chrome blog lưu ý chiến lược "additive" chỉ nên dùng khi độ phủ trình duyệt tốt.
- **Scrim tối đa & nền kính**: với modal/bottom sheet, dùng scrim tối đa vừa đủ để tách nội dung nền (ví dụ 0.45–0.60 alpha tuỳ Sáng/Tối), nhưng vẫn giữ bề mặt chứa chữ đủ đậm (alpha ≥ 0.70–0.85 hoặc nền gần đục); không để chữ trôi trực tiếp trên ảnh/nội dung đang cuộn. Con số alpha cụ thể là **đề xuất thiết kế cần kiểm bằng công cụ tương phản**, không phải ngưỡng chuẩn.
- **Kiểm thử tương phản token Sáng/Tối**:
  - Kiểm theo cặp token thực tế (ink/paper, ink-muted/paper, accent/paper, ink/glass-fallback, focus/paper, focus/glass-fallback, icon active/inactive trên nền tương ứng).
  - Với bề mặt kính bán trong suốt, kiểm thêm **trường hợp xấu nhất** (nội dung sáng nhất/tối nhất có thể xuất hiện phía sau, hoặc tính màu composite alpha lên nền cực đoan) và **trường hợp fallback/giảm trong suốt**.
  - Tự động hoá: viết test tính tỷ lệ tương phản từ token (công thức độ chói tương đối WCAG) để chặn regression khi đổi bảng màu Sáng/Tối; kết hợp kiểm thủ công trên trình duyệt. Ngưỡng không làm tròn.

Bảng token tham chiếu trong §3 được tính bằng công thức WCAG 2.2 (độ chói tương đối) cho các cặp màu đặc; đây là số tham chiếu của nghiên cứu, **không phải** cam kết thay thế việc kiểm trên bề mặt kính bán trong suốt.

### 2.5. Theming bằng CSS custom properties, Sáng/Tối, chống nhấp nháy (FOUC) khi SSR Next.js

- **`color-scheme`**: `:root { color-scheme: light dark; }` báo trình duyệt trang hỗ trợ cả hai sơ đồ màu để UA chỉnh nền canvas, scrollbar, form control, system colors…; component author vẫn phải dùng `prefers-color-scheme` (hoặc token) để đổi màu phần còn lại. Khi ép theme thủ công, đặt `color-scheme: light` hoặc `dark` tương ứng trên `[data-theme]` để scrollbar/form control khớp. MDN khuyến nghị thêm `<meta name="color-scheme" content="light dark">` trong `<head>` **trước mọi CSS** để tránh nháy màu không mong muốn khi tải trang. [MDN `color-scheme`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/color-scheme).
- **`prefers-color-scheme`**: phát hiện nhu cầu Sáng/Tối của hệ điều hành/trình duyệt; mặc định nên theo hệ thống, có nút cho người dùng ghi đè vì với nhiều người đây là lựa chọn thẩm mỹ. [MDN `prefers-color-scheme`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@media/prefers-color-scheme), [web.dev — Hello darkness, my old friend](https://web.dev/articles/prefers-color-scheme).
- **Mô hình token + ghi đè thủ công**:
  - Token gồm: màu (nền giấy, mực, mực dịu, ánh trà, đường kẻ, tint/alpha kính, nền kính fallback, viền kính, highlight kính, scrim, màu focus), blur/saturate, radius, spacing, typography (font đọc, font UI, cỡ chữ đọc, giãn dòng), bóng, viền, thời lượng/easing chuyển động.
  - Quy ước Sáng/Tối: `:root` giữ token Sáng; `@media (prefers-color-scheme: dark) { :root:not([data-theme]) { …token Tối } }` để **chỉ theo hệ thống khi chưa có lựa chọn thủ công**; `[data-theme="light"] { … token Sáng; color-scheme: light }` và `[data-theme="dark"] { … token Tối; color-scheme: dark }` để ép thủ công. Không đặt sẵn `data-theme="light"` trên `<html>` trong HTML SSR nếu muốn người dùng hệ thống Tối chưa chọn gì vẫn thấy Tối ngay từ khung đầu; nếu đặt sẵn thì script inline phải đọc cả `prefers-color-scheme` để sửa trước paint.
  - Tên token nên mang ngữ nghĩa ("paper", "ink", "accent-tea", "glass-tint") thay vì tên màu cứng để Sáng/Tối đổi giá trị mà component không đổi. [web.dev — Stylesheet architecture](https://web.dev/articles/prefers-color-scheme).
- **Chống nhấp nháy (FOUC) khi SSR Next.js**: Next.js có hướng dẫn chính thức "How to prevent flash before hydration": dùng **script inline chạy đồng bộ trong `<head>`** đọc `localStorage` và đặt `data-theme` trên `<html>` **trước lần paint đầu**, thêm `suppressHydrationWarning` trên thẻ `<html>`, bọc `try/catch` vì `localStorage` có thể không khả dụng; không dùng `useEffect` (chạy sau khi paint, gây nháy) và lưu ý script inline bị chặn bởi CSP nghiêm ngặt nếu không có nonce. [Next.js Docs — How to prevent flash before hydration (Themes)](https://nextjs.org/docs/app/guides/preventing-flash-before-hydration). MDN cũng nhấn mạnh meta `color-scheme` trước CSS để giảm nháy. [MDN `color-scheme`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/color-scheme).
  - Script nhỏ nên: đọc key (ví dụ `sutraapp-theme`), chỉ chấp nhận `"light"` hoặc `"dark"`, nếu có thì `document.documentElement.setAttribute("data-theme", t)`; nếu không có thì để nguyên (theo hệ thống). Khi người dùng chọn "Theo hệ thống", xoá `localStorage` và `removeAttribute("data-theme")`. Nút chuyển theme cập nhật attribute + `localStorage` ngay, không cần reload. Có thể đồng bộ `meta[name="theme-color"]` theo theme nếu muốn.
- **Tổ chức file CSS Modules toàn cục**:
  - Next.js: CSS toàn cục (`app/globals.css` hoặc các file `tokens.css`, `theme.css`, `base.css` được import một lần ở root layout) dành cho token/reset/primitive thực sự toàn cục; **CSS Modules** (`*.module.css`) cho component, tự scope class name; thứ tự CSS phụ thuộc thứ tự import nên cần quy ước import ổn định; CSS import được gắn `<link>` trong `<head>` của HTML SSR nên trình duyệt áp trước paint đầu. [Next.js Docs — CSS (CSS Modules, Global CSS, Ordering)](https://nextjs.org/docs/app/getting-started/css), [Preventing flash before hydration — Stylesheets](https://nextjs.org/docs/app/guides/preventing-flash-before-hydration).
  - Gợi ý cấu trúc: `app/styles/tokens.css` (primitive + semantic + theme Sáng/Tối + media queries accessibility), `app/styles/base.css` (reset nhẹ, `color-scheme`, `:focus-visible`, `prefers-reduced-motion` toàn cục), `app/styles/surfaces.css` (lớp kính dùng chung `.glass-surface` + fallback + reduced transparency) — các component như `Reader.module.css`, `FlipBook.module.css`, `BottomTab.module.css`, `ThemeToggle.module.css` chỉ tiêu thụ `var(--…)`. Lưu ý CSS Modules không cho selector toàn cục nếu không dùng `:global`; vì vậy token/theme nên ở file global riêng thay vì nhét vào module.
- **Cỡ chữ đọc động**: đặt `--reader-font-size` trên phần tử gốc của Trang đọc (inline style hoặc `data-font-size="sm|md|lg|xl"`), các kích thước khác của khối đọc (khoảng cách Đoạn, lề, chiều rộng cột) dùng `em`/`ch`/tỉ lệ theo biến này; công cụ tăng/giảm cỡ chữ cập nhật biến và kích hoạt **đo lại phân trang, neo Đoạn đầu tiên đang xem** theo ADR 0004. Phải đảm bảo chữ phóng to không mất nội dung/chức năng (SC 1.4.4 Resize Text, AA — tới 200%) và nội dung không cần cuộn hai chiều ở chiều rộng tương đương 320 CSS px (SC 1.4.10 Reflow, AA). [WCAG 2.2 SC 1.4.4](https://www.w3.org/TR/WCAG22/#resize-text), [SC 1.4.10](https://www.w3.org/TR/WCAG22/#reflow).
  - Ghi chú: quy định 1.4.4 nói về phóng to văn bản của trình duyệt/trợ năng; công cụ cỡ chữ trong ứng dụng là bổ sung, không thay thế việc trang vẫn dùng được khi zoom/cỡ chữ hệ thống tăng. Không khoá `user-scalable=no` hay `maximum-scale=1` trong viewport.

### 2.6. Motion: `prefers-reduced-motion`, giảm lật 3D, thời lượng/easing

- **`prefers-reduced-motion`**: media feature phát hiện thiết lập giảm chuyển động của hệ điều hành (iOS: Settings → Accessibility → Motion; Android 9+: Remove animations; Windows: Animation effects; macOS: Reduce motion). Giá trị `reduce` / `no-preference`; `@media (prefers-reduced-motion)` tương đương `reduce`. Animation quy mô lớn/zoom/pan có thể gây khó chịu cho người rối loạn tiền đình. [MDN `prefers-reduced-motion`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@media/prefers-reduced-motion), [web.dev — prefers-reduced-motion](https://web.dev/articles/prefers-reduced-motion).
- **CSS + JS**:
  - CSS: viết mặc định an toàn (không animation), chỉ thêm chuyển động trong `@media (prefers-reduced-motion: no-preference)` hoặc override trong `@media (prefers-reduced-motion: reduce)`. web.dev minh hoạ cả hai hướng; với hiệu ứng lật 3D, cách chắc chắn là đặt chuyển động 3D trong `no-preference` và trong `reduce` đặt `transition: none`/chuyển trang tức thì hoặc trượt nhẹ không 3D.
  - JS: dùng `window.matchMedia('(prefers-reduced-motion: reduce)')` và lắng nghe `change` để dừng/khởi động lại animation do JS điều khiển (ví dụ bộ điều khiển lật trang, kéo mép trang). web.dev lưu ý animation JS phải tự lắng nghe thay đổi vì CSS không tự dừng chúng. [web.dev — Working with the media query from CSS and JavaScript contexts](https://web.dev/articles/prefers-reduced-motion).
  - WCAG 2.3.3 Animation from Interactions (AAA): chuyển động do tương tác có thể tắt trừ khi thiết yếu với chức năng/thông tin. ADR 0004 đã biến tinh thần này thành yêu cầu bắt buộc cho SutraApp (`prefers-reduced-motion` → tức thì/trượt nhẹ, animation không bao giờ chặn thao tác). [WCAG 2.2 SC 2.3.3](https://www.w3.org/TR/WCAG22/#animation-from-interactions), [ADR 0004](../adr/0004-trinh-doc-hai-che-do-cuon-va-sach-lat-trang.md).
- **Giảm hiệu ứng lật 3D**: khi `reduce` (hoặc người dùng chọn giảm chuyển động trong ứng dụng, hoặc máy yếu/không hỗ trợ 3D theo ADR 0004): bỏ phép quay `rotateY`/`perspective`/`preserve-3d`, chuyển trang **tức thì** hoặc trượt ngang rất ngắn (~120–160ms, không phóng to, không xoay). Vẫn đảm bảo mọi thao tác (vuốt, kéo mép, nút, phím ← → / Space) hoạt động và cập nhật URL Phẩm + Tiến độ đọc như bình thường.
- **Cách phát hiện "máy yếu/không hỗ trợ 3D"**: ADR 0004 yêu cầu fallback này nhưng không chốt cơ chế. Nguồn sơ cấp cho thấy `CSS.supports('transform-style', 'preserve-3d')` có thể dùng để kiểm hỗ trợ tính năng (tương tự cách `@supports`/`CSS.supports` kiểm tra CSS — [MDN `@supports`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@supports)); còn tiêu chí "máy yếu" không có chuẩn web phổ quát (**Chưa xác minh** ngưỡng `deviceMemory`/`hardwareConcurrency` đáng tin cậy trên Safari iOS). Khuyến nghị: mặc định dùng heuristic đơn giản + luôn có công tắc/nút chọn "giảm chuyển động" trong ứng dụng và đo thời gian frame thực tế; quyết định cụ thể nên đưa vào `/speckit.plan`.
- **Thời lượng & easing hợp lý cho UI kính iOS**:
  - Ràng buộc đã chốt: lật trang 3D CSS **~350ms**, không âm thanh [ADR 0004](../adr/0004-trinh-doc-hai-che-do-cuon-va-sach-lat-trang.md). Nếu người dùng đã giảm chuyển động: 0ms (tức thì) hoặc trượt nhẹ ngắn.
  - Các chuyển cảnh khung kính (mở modal/bottom sheet, đổi trạng thái nút, chuyển theme): **đề xuất thiết kế của nghiên cứu, không phải chuẩn W3C** — micro-interaction 120–220ms; modal/sheet vào 220–300ms, ra nhanh hơn ~150–200ms; tránh hiệu ứng dài > 400ms cho thao tác lặp lại; dùng easing giảm tốc kiểu `ease-out` (`cubic-bezier(0, 0, 0.58, 1)` theo MDN) hoặc đường cong tuỳ chỉnh nhẹ, không dùng `linear` cho chuyển động khối lớn. [MDN `easing-function`](https://developer.mozilla.org/en-US/docs/Web/CSS/easing-function). Khi đổi Sáng/Tối, tránh hiệu ứng chuyển màu toàn trang kéo dài trên các lớp kính đang blur (web.dev có minh hoạ transition `color`/`background-color` cho dark mode trong [web.dev — Hello darkness, my old friend](https://web.dev/articles/prefers-color-scheme) — nhưng với SutraApp nên đổi tức thì hoặc rất ngắn để không tốn paint và tránh nháy; **chi phí cụ thể chưa đo**).
  - Chuyển cảnh phải **không chặn thao tác**: người dùng có thể bấm lật tiếp, đổi Phẩm, mở nội dung khác ngay; nếu animation đang chạy thì huỷ/hoàn tất nhanh thay vì khoá input (theo ADR 0004).

### 2.7. Font tiếng Việt tự lưu trữ (tóm tắt)

- **`font-display`**: quyết định hành vi khi font chưa tải xong — `block` (block period + swap vô hạn), `swap` (block rất ngắn + swap vô hạn), `fallback` (block rất ngắn + swap ngắn), `optional` (block rất ngắn + không swap). Không khai báo thì trình duyệt mặc định `auto`/`block`, và web.dev ghi nhận Chromium/Firefox chặn render chữ tới ~3 giây, Safari chặn vô hạn → **nên khai báo `font-display` rõ ràng**. web.dev khuyến nghị `optional` cho hiệu năng/CLS (không có layout shift do swap, nhưng font có thể không được dùng nếu đến muộn) hoặc `swap` nếu cần hiển thị chữ ngay và chấp nhận shift khi font đến muộn; có thể kết hợp `swap` cho tiêu đề thương hiệu và `optional` cho chữ thân bài. [MDN `font-display`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@font-face/font-display), [web.dev — Best practices for fonts](https://web.dev/articles/font-best-practices).
- **Self-host + WOFF2 + subset tiếng Việt**:
  - Tự lưu trữ nên kèm WOFF2 (nén tốt hơn WOFF ~30% nhờ Brotli) và subset hóa; web.dev lưu ý khi tự host phải tự làm các tối ưu mà nhà cung cấp font thường làm sẵn (subset, WOFF2) và kiểm giấy phép trước khi subset/self-host. [web.dev — Font delivery](https://web.dev/articles/font-best-practices).
  - `unicode-range` cho trình duyệt biết file font chứa dãy ký tự nào; font chỉ được tải nếu trang dùng ít nhất một ký tự trong dải. [MDN `unicode-range`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@font-face/unicode-range).
  - Ví dụ dải `vietnamese` do Google Fonts phát cho Be Vietnam Pro (truy cập 17/12/2026): `U+0102-0103, U+0110-0111, U+0128-0129, U+0168-0169, U+01A0-01A1, U+01AF-01B0, U+0300-0301, U+0303-0304, U+0308-0309, U+0323, U+0329, U+1EA0-1EF9, U+20AB` — cho thấy tiếng Việt dùng các khối dấu tổ hợp (U+0300–0329) và chữ có dấu dựng sẵn (U+1EA0–1EF9), tách khỏi subset `latin` cơ bản. [Google Fonts CSS — Be Vietnam Pro](https://fonts.googleapis.com/css2?family=Be+Vietnam+Pro:wght@400;600&display=swap). Khi tự subset, cần phủ đủ ASCII + dấu tiếng Việt + dấu câu tiếng Việt; nếu chọn font có sẵn subset `vietnamese`/`latin-ext`/`latin` thì dùng đúng các dải đó, **không chỉ tải `latin`** vì sẽ thiếu chữ có dấu.
- **`preload` thận trọng**: `preload` giúp font được khám phá sớm nhưng chiếm tài nguyên cạnh tranh với tài nguyên khác; web.dev nhấn mạnh **`preload` bỏ qua `unicode-range`** nên nếu preload nhiều file subset, trình duyệt tải tất cả dù trang chỉ cần một phần. Cách tốt: inline khai báo `@font-face` quan trọng trong `<head>` hoặc tự host file đã gộp subset tiếng Việt và chỉ preload 1 file thực sự dùng cho chữ thân bài. [web.dev — Preload fonts / Inline font declarations](https://web.dev/articles/font-best-practices).
- **CLS & liên hệ phân trang**: font swap có thể gây layout shift khi font web và font fallback chiếm độ rộng khác nhau; CLS tốt nên ≤ 0.1 ở bách phân vị 75. Giảm shift bằng font fallback có metric điều chỉnh (`size-adjust`, `ascent-override`, `descent-override`, `line-gap-override`), hoặc dùng `next/font` (tự host, preload, sinh fallback chỉnh metric, mặc định `display: swap`). [web.dev — Optimize web fonts / Reduce the shift](https://web.dev/articles/font-best-practices), [web.dev — Cumulative Layout Shift](https://web.dev/articles/cls), [Next.js — Preventing flash before hydration (Fonts)](https://nextjs.org/docs/app/guides/preventing-flash-before-hydration).
  - Với chế độ Sách (ADR 0004): phân trang chỉ chạy **sau khi font tải xong/đo DOM**; nếu dùng `swap` và font đến muộn sau khi đã phân trang, phải đo lại khi `document.fonts.ready`/sự kiện font load và neo về Đoạn đầu tiên đang xem; nếu dùng `optional` thì trang ổn định hơn nhưng có thể hiển thị bằng font fallback ở lần tải đầu. Chọn chiến lược `swap` hay `optional` cần cân nhắc trong plan.

---

## 3. CSS / token mẫu (tham chiếu, chưa phải code sản phẩm)

> Các file dưới đây chỉ minh hoạ cách tổ chức CSS Modules + custom properties. Tên file/đường dẫn là gợi ý. Không dùng Tailwind/CSS-in-JS.

### 3.1. `app/styles/tokens.css` — token và theme Sáng/Tối

```css
/* ---------- Primitive + semantic tokens ---------- */
:root {
  color-scheme: light dark;

  /* Typography */
  --font-ui: system-ui, -apple-system, "Segoe UI", Roboto, "Noto Sans", sans-serif;
  --font-reading: "Sutra Serif", "Noto Serif", Georgia, "Times New Roman", serif;
  --reader-font-size: 1.125rem;      /* 18px; người dùng chỉnh qua UI đọc */
  --leading-reading: 1.75;
  --measure-reading: 34rem;

  /* Spacing / radius / hairline */
  --space-1: 0.25rem;
  --space-2: 0.5rem;
  --space-3: 0.75rem;
  --space-4: 1rem;
  --space-6: 1.5rem;
  --space-8: 2rem;
  --radius-xs: 8px;
  --radius-sm: 12px;
  --radius-md: 16px;
  --radius-lg: 24px;
  --radius-pill: 999px;
  --hairline: 1px;

  /* Glass primitives */
  --blur-glass: 14px;
  --saturate-glass: 130%;
  --glass-alpha: 0.72;
  --shadow-glass: 0 10px 28px rgb(33 22 12 / 0.14);
  --scrim: rgb(24 16 8 / 0.45);

  /* Motion */
  --duration-fast: 140ms;
  --duration-base: 220ms;
  --duration-flip: 350ms;            /* ADR 0004: ~350ms */
  --ease-out: cubic-bezier(0.2, 0, 0, 1);
  --ease-flip: cubic-bezier(0.3, 0, 0.2, 1);
}

/* ---------- Sáng (mặc định) ---------- */
:root,
[data-theme="light"] {
  color-scheme: light;
  --paper: #F7F1E3;                  /* nền giấy ấm, đục 100% cho cột đọc */
  --ink: #231A12;
  --ink-muted: #5A4A3A;
  --accent-tea: #7A4A16;             /* ánh trà */
  --line: #D8C8AE;

  --glass-tint: 255 248 236;         /* RGB channels */
  --glass-alpha: 0.72;
  --glass-fallback: #EFE4D0;         /* nền gần đục khi không blur / giảm trong suốt */
  --glass-border: rgb(255 255 255 / 0.55);
  --glass-highlight: rgb(255 255 255 / 0.35);
  --glass-shadow: 0 10px 28px rgb(33 22 12 / 0.14);

  --focus-color: var(--accent-tea);
  --focus-width: 2px;
  --focus-offset: 2px;
}

/* ---------- Tối khi chưa có lựa chọn thủ công ---------- */
@media (prefers-color-scheme: dark) {
  :root:not([data-theme]) {
    color-scheme: dark;
    --paper: #1B1712;
    --ink: #EDE4D3;
    --ink-muted: #B9AB97;
    --accent-tea: #E0B374;
    --line: #3A3228;

    --glass-tint: 28 24 19;
    --glass-alpha: 0.68;
    --glass-fallback: #241F19;
    --glass-border: rgb(255 240 220 / 0.16);
    --glass-highlight: rgb(255 244 225 / 0.08);
    --glass-shadow: 0 10px 28px rgb(0 0 0 / 0.36);
    --scrim: rgb(8 6 4 / 0.60);
  }
}

/* ---------- Ép thủ công ---------- */
[data-theme="dark"] {
  color-scheme: dark;
  --paper: #1B1712;
  --ink: #EDE4D3;
  --ink-muted: #B9AB97;
  --accent-tea: #E0B374;
  --line: #3A3228;

  --glass-tint: 28 24 19;
  --glass-alpha: 0.68;
  --glass-fallback: #241F19;
  --glass-border: rgb(255 240 220 / 0.16);
  --glass-highlight: rgb(255 244 225 / 0.08);
  --glass-shadow: 0 10px 28px rgb(0 0 0 / 0.36);
  --scrim: rgb(8 6 4 / 0.60);
}
[data-theme="light"] { color-scheme: light; }
```

> Lưu ý: khối token Tối lặp giữa media query và `[data-theme="dark"]`; có thể sinh tự động hoặc dùng `light-dark()` khi trình duyệt đích hỗ trợ đầy đủ (tính năng `light-dark()` được MDN nhắc trong trang `color-scheme`; mức hỗ trợ tối thiểu **chưa xác minh** trong nghiên cứu này).

### 3.2. `app/styles/surfaces.css` — lớp kính có fallback, có tiền tố, tôn trọng reduced transparency

```css
/* Mặc định: nền gần đục + viền mảnh, KHÔNG phụ thuộc blur */
.glass-surface {
  position: relative;
  background-color: var(--glass-fallback);
  border: var(--hairline) solid var(--glass-border);
  border-radius: var(--glass-radius, var(--radius-md)); /* bo góc NGAY trên phần tử kính */
  box-shadow: var(--glass-shadow);
  color: var(--ink);
  /* Không bọc khối kính trong overflow:hidden + border-radius của cha để cắt blur.
     Không đặt opacity < 1 / filter / mask lên tổ tiên khối kính (tránh backdrop root). */
}

/* Nâng lên bán trong suốt + blur khi trình duyệt hỗ trợ (chuẩn hoặc tiền tố Safari < 18) */
@supports ((backdrop-filter: blur(1px)) or (-webkit-backdrop-filter: blur(1px))) {
  .glass-surface {
    background-color: rgb(var(--glass-tint) / var(--glass-alpha));
    -webkit-backdrop-filter: blur(var(--blur-glass)) saturate(var(--saturate-glass));
    backdrop-filter: blur(var(--blur-glass)) saturate(var(--saturate-glass));
  }
}

/* Ánh trà ấm: highlight mảnh phía trên, không animate thuộc tính filter */
.glass-surface::before {
  content: "";
  position: absolute;
  inset: 0;
  border-radius: inherit;
  pointer-events: none;
  background: linear-gradient(
    to bottom,
    var(--glass-highlight),
    transparent 42%
  );
}

/* Chrome/Edge 118+: người dùng bật giảm trong suốt -> về nền gần đục, bỏ blur.
   Không đặt glass chỉ trong nhánh no-preference vì Safari/Firefox không khớp. */
@media (prefers-reduced-transparency: reduce) {
  .glass-surface {
    background-color: var(--glass-fallback);
    -webkit-backdrop-filter: none;
    backdrop-filter: none;
  }
}

/* Người dùng chọn thủ công "Giảm trong suốt" (data-reduced-transparency="true" trên <html>) */
:root[data-reduced-transparency="true"] .glass-surface {
  background-color: var(--glass-fallback);
  -webkit-backdrop-filter: none;
  backdrop-filter: none;
}
```

### 3.3. `Reader.module.css` — cột đọc nền giấy đục, cỡ chữ động

```css
.reader {
  font-family: var(--font-reading);
  font-size: var(--reader-font-size);
  line-height: var(--leading-reading);
  color: var(--ink);
  background-color: var(--paper);     /* đục 100%: không blur sau chữ */
  text-align: left;
  hyphens: none;
  overflow-wrap: break-word;
  max-inline-size: var(--measure-reading);
}

.paragraph + .paragraph {
  margin-block-start: 1em;            /* co giãn theo cỡ chữ đọc */
}

/* Chế độ Sách: trang giấy là lá đục, phép biến đổi 3D nằm trên lớp lật */
.page {
  background-color: var(--paper);
  color: var(--ink);
  border-radius: var(--radius-xs);
  backface-visibility: hidden;
}

.flipLayer {
  transform-style: preserve-3d;
  will-change: auto;                  /* chỉ bật transform khi đang lật, gỡ sau transitionend */
}
```

### 3.4. Motion: lật 3D ~350ms và fallback reduced-motion

```css
@media (prefers-reduced-motion: no-preference) {
  .flipLayer {
    transition: transform var(--duration-flip) var(--ease-flip);
  }
  .glassSurfaceEnter {
    transition:
      opacity var(--duration-base) var(--ease-out),
      transform var(--duration-base) var(--ease-out);
  }
}

@media (prefers-reduced-motion: reduce) {
  .flipLayer {
    transition: none;
    transform: none !important;       /* JS: chuyển trang tức thì */
  }
  .glassSurfaceEnter {
    transition-duration: 0.01ms;      /* hoặc bỏ hẳn hiệu ứng vào */
  }
}
```

> Không animate `backdrop-filter`. Khi đang lật, `will-change: transform` chỉ nên gắn trên chính lớp lật (nếu cần) rồi gỡ ra. Nếu đo thấy giật trên thiết bị tầm trung, cân nhắc tạm chuyển `.glass-surface` về nền fallback trong lúc lật (cần benchmark trước khi chốt).

### 3.5. Script theme chống nhấp nháy (Next.js App Router, root layout)

```tsx
// app/layout.tsx (rút gọn phần theme)
export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="vi" suppressHydrationWarning>
      <head>
        <meta name="color-scheme" content="light dark" />
        <script
          dangerouslySetInnerHTML={{
            __html: `(function(){try{var t=localStorage.getItem("sutraapp-theme");if(t==="light"||t==="dark"){document.documentElement.setAttribute("data-theme",t)}}catch(e){}})()`,
          }}
        />
      </head>
      <body>{children}</body>
    </html>
  );
}
```

- Script chạy đồng bộ khi parse HTML, trước paint đầu; mẫu này dựa trên hướng dẫn chính thức [Next.js — Preventing flash before hydration (Themes)](https://nextjs.org/docs/app/guides/preventing-flash-before-hydration). Nếu dùng CSP nghiêm ngặt cần thêm nonce cho inline script theo tài liệu Next.js.
- Toggle JS (gợi ý): khi bấm chọn `light`/`dark`, set `data-theme` + `localStorage.setItem('sutraapp-theme', value)`; khi chọn "Theo hệ thống", `removeAttribute('data-theme')` + `localStorage.removeItem('sutraapp-theme')`.

### 3.6. Font tiếng Việt tự lưu trữ (ví dụ cấu trúc, tên font chỉ là minh hoạ)

```css
/* File font đã self-host, đã subset tiếng Việt; dải unicode-range lấy theo ví dụ Google Fonts cho subset vietnamese */
@font-face {
  font-family: "Sutra Serif";
  src: url("/fonts/sutra-serif-vietnamese.woff2") format("woff2");
  font-style: normal;
  font-weight: 400 700;              /* nếu là variable font; nếu không, tách file theo weight */
  font-display: swap;                /* hoặc optional nếu ưu tiên CLS; xem §2.7 */
  unicode-range:
    U+0102-0103, U+0110-0111, U+0128-0129, U+0168-0169, U+01A0-01A1,
    U+01AF-01B0, U+0300-0301, U+0303-0304, U+0308-0309, U+0323, U+0329,
    U+1EA0-1EF9, U+20AB;
}
```

- Nếu tách nhiều subset (`latin`, `latin-ext`, `vietnamese`), phải tải đủ các subset chứa ký tự tiếng Việt thực dùng; cân nhắc gộp thành **một file subset tiếng Việt** (ASCII + dấu + dấu câu) để preload đơn giản và tránh lãng phí vì `preload` bỏ qua `unicode-range`. [web.dev — Best practices for fonts](https://web.dev/articles/font-best-practices), [MDN `unicode-range`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@font-face/unicode-range).
- Khai báo font fallback có metric điều chỉnh hoặc dùng `next/font` để giảm CLS; chờ font sẵn sàng trước khi phân trang và đo lại khi font thay đổi. [web.dev — Reduce the shift between your fallback font and your webfont](https://web.dev/articles/font-best-practices), [ADR 0004](../adr/0004-trinh-doc-hai-che-do-cuon-va-sach-lat-trang.md).

### 3.7. Bảng kiểm tương phản token tham chiếu (tính theo công thức WCAG 2.2)

| Theme | Cặp màu | Mã hex | Tỷ lệ | Ngưỡng |
| --- | --- | --- | --- | --- |
| Sáng | ink / paper | `#231A12` trên `#F7F1E3` | 15.18:1 | ≥ 4.5:1 (AA) |
| Sáng | ink-muted / paper | `#5A4A3A` trên `#F7F1E3` | 7.53:1 | ≥ 4.5:1 |
| Sáng | accent-tea / paper | `#7A4A16` trên `#F7F1E3` | 6.62:1 | ≥ 4.5:1 |
| Sáng | ink / glass-fallback | `#231A12` trên `#EFE4D0` | 13.58:1 | ≥ 4.5:1 |
| Sáng | ink-muted / glass-fallback | `#5A4A3A` trên `#EFE4D0` | 6.74:1 | ≥ 4.5:1 |
| Sáng | accent-tea / glass-fallback (focus/icon) | `#7A4A16` trên `#EFE4D0` | 5.92:1 | ≥ 4.5:1 chữ; ≥ 3:1 UI/focus |
| Tối | ink / paper | `#EDE4D3` trên `#1B1712` | 14.13:1 | ≥ 4.5:1 (AA) |
| Tối | ink-muted / paper | `#B9AB97` trên `#1B1712` | 7.93:1 | ≥ 4.5:1 |
| Tối | accent-tea / paper | `#E0B374` trên `#1B1712` | 9.23:1 | ≥ 4.5:1 |
| Tối | ink / glass-fallback | `#EDE4D3` trên `#241F19` | 12.95:1 | ≥ 4.5:1 |
| Tối | ink-muted / glass-fallback | `#B9AB97` trên `#241F19` | 7.26:1 | ≥ 4.5:1 |
| Tối | accent-tea / glass-fallback (focus/icon) | `#E0B374` trên `#241F19` | 8.46:1 | ≥ 4.5:1 chữ; ≥ 3:1 UI/focus |

Ghi chú: các số trên tính cho **màu đặc** (nền giấy, nền fallback). Khi bề mặt kính bán trong suốt nằm trên nội dung động, tỷ lệ thực tế phụ thuộc pixel phía sau; phải kiểm thêm trường hợp xấu nhất hoặc không đặt chữ quan trọng trực tiếp trên kính mỏng. Công thức và cách đánh giá: [W3C Understanding SC 1.4.3](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html).

---

## 4. Rủi ro và lưu ý

1. **Kính "mất blur" vì backdrop root**: chỉ cần một tổ tiên có `opacity < 1`, `filter`, `mask`, `clip-path`, `mix-blend-mode` hoặc `will-change` tương ứng là blur chỉ thấy trong phạm vi tổ tiên đó. Đây là cạm bẫy dễ gặp khi bọc layout trong animation opacity/transform hoặc khi dùng `opacity` để làm "mờ kính". [MDN `backdrop-filter`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/backdrop-filter).
2. **Safari < 18 cần tiền tố**; quên `-webkit-backdrop-filter` sẽ mất blur trên iPhone cũ; Safari 18+ mới hỗ trợ bản không tiền tố. [MDN/BCD](https://raw.githubusercontent.com/mdn/browser-compat-data/main/css/properties/backdrop-filter.json).
3. **Clipping & bo góc Safari**: các bug lịch sử với `border-radius` + `overflow: hidden` + `backdrop-filter`/`transform` cho thấy không nên phụ thuộc cha cắt blur; đặt `border-radius` trên chính phần tử kính và test trên Safari iOS thật. Tình trạng mọi tổ hợp trên Safari iOS hiện tại **Chưa xác minh**. [WebKit bug 168418](https://bugs.webkit.org/show_bug.cgi?id=168418), [WebKit bug 98538](https://bugs.webkit.org/show_bug.cgi?id=98538).
4. **`position: fixed` + `transform`/`backdrop-filter`**: cả hai tạo containing block cho hậu duệ fixed; nav, bottom tab, modal, bottom sheet, nút nổi phải nằm ngoài khung lật 3D/khối có transform. [Filter Effects 2 §2](https://drafts.csswg.org/filter-effects-2/#BackdropFilterProperty).
5. **Chi phí hiệu năng**: lật trang 3D trên nền có kính là tổ hợp nặng nhất (nhiều render pass, blur lại theo frame, layer bộ nhớ lớn). Không kính trên diện tích lớn, không kính lồng nhau, không animate `backdrop-filter`; giới hạn số khối kính cùng lúc; đo trên thiết bị tầm trung. **Số đo FPS/ms cụ thể trên điện thoại tầm trung Chưa xác minh** trong nghiên cứu này. [WebKit Blog](https://webkit.org/blog/3632/introducing-backdrop-filters/), [Filter Effects 2 §3.1](https://drafts.csswg.org/filter-effects-2/#BackdropRootMotivation), [web.dev](https://web.dev/articles/stick-to-compositor-only-properties-and-manage-layer-count).
6. **`prefers-reduced-transparency` không có trên Safari/iOS** (tính đến thời điểm tổng hợp): người dùng bật Reduce Transparency trên iPhone sẽ không tự nhận fallback; cần nền gần đục mặc định + công tắc thủ công. [MDN](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@media/prefers-reduced-transparency), [Chrome for Developers](https://developer.chrome.com/blog/css-prefers-reduced-transparency).
7. **Tương phản trên nền bán trong suốt/động**: không thể chỉ kiểm cặp màu token trên giấy; phải kiểm biến thể kính worst-case và fallback; chữ trên kính mỏng/ảnh nền dễ vi phạm 1.4.3/1.4.11. [W3C Understanding SC 1.4.3](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html).
8. **FOUC theme SSR**: dùng `useEffect` sẽ nháy; script inline trong `<head>` cần `suppressHydrationWarning` và lưu ý CSP nonce; không đặt sẵn `data-theme="light"` làm mất chế độ theo hệ thống Tối. [Next.js — Preventing flash before hydration](https://nextjs.org/docs/app/guides/preventing-flash-before-hydration).
9. **Motion & tiền đình**: quên lắng nghe `matchMedia` thay đổi khi đang chạy animation JS, hoặc quên chuyển fallback cho máy yếu/không hỗ trợ 3D, sẽ vi phạm ADR 0004. [web.dev — prefers-reduced-motion](https://web.dev/articles/prefers-reduced-motion), [ADR 0004](../adr/0004-trinh-doc-hai-che-do-cuon-va-sach-lat-trang.md).
10. **Font & phân trang**: thiếu subset tiếng Việt → chữ có dấu rơi về font hệ thống hoặc sai glyph; `preload` bỏ qua `unicode-range`; font swap sau khi phân trang có thể làm lệch trang nếu không đo lại. [web.dev — Best practices for fonts](https://web.dev/articles/font-best-practices), [ADR 0004](../adr/0004-trinh-doc-hai-che-do-cuon-va-sach-lat-trang.md).
11. **Phạm vi**: không đưa Hỏi SutraApp (giai đoạn 2) vào code MVP; chỉ chuẩn bị token/khuôn kính cho nút nổi + bottom sheet. Không áp dụng kính/3D cho trang admin và không lật cho Thần chú. [ADR 0007](../adr/0007-tro-ly-ai-hoi-sutraapp-rag.md), [ADR 0004](../adr/0004-trinh-doc-hai-che-do-cuon-va-sach-lat-trang.md), [ADR 0003](../adr/0003-than-chu-la-loai-noi-dung-rieng.md).

### 4.1. Điểm "Chưa xác minh" cần đo/kiểm khi làm

- Thời gian frame/CPU/GPU thực tế của kính + lật 3D trên điện thoại tầm trung (không có benchmark sơ cấp định lượng trong phạm vi nghiên cứu).
- Hành vi clipping/`border-radius`/`overflow`/`transform` của Safari iOS phiên bản hiện tại trên từng màn hình (thanh điều hướng cuộn, bottom tab an toàn, modal bo góc, ảnh bìa trong thẻ kính).
- Hỗ trợ `light-dark()` và mức độ ổn định của `@media (prefers-reduced-transparency)` trên các bản Safari/Firefox tương lai (cần kiểm lại trước khi dùng).
- Heuristic "máy yếu" cho fallback lật trang: chưa có chuẩn web phổ quát; cần chốt cách phát hiện + công tắc thủ công trong plan.
- Chi phí/độ nháy khi chuyển theme có transition trên các lớp kính (chưa đo).

---

## Khuyến nghị cho SutraApp

- **Tách rõ hai bề mặt**: khung giao diện dùng kính có chọn lọc (thanh điều hướng, bottom tab 5 tab, sidebar desktop, modal/bottom sheet, nút nổi, thanh công tắc Cuộn/Sách); **Trang đọc và trang giấy chế độ Sách dùng nền giấy đục 100%**, không `backdrop-filter` sau chữ, chữ màu mực tương phản cao.
- **Kính "trong, ánh trà ấm" theo hướng progressive enhancement**: mặc định nền gần đục + viền mảnh + highlight gradient nhạt; chỉ bật tint bán trong suốt + `-webkit-backdrop-filter`/`backdrop-filter` (`blur` nhỏ 10–16px, `saturate` vừa phải) khi `@supports` khớp. Không lồng kính, không kính trên diện tích lớn, giới hạn số khối kính cùng lúc; `border-radius` đặt ngay trên phần tử kính.
- **Tách khung kính khỏi khung lật 3D**: nav, bottom tab, modal, bottom sheet, nút nổi render ngoài khung `transform`/3D để không bị sai containing block; không animate `backdrop-filter`; chỉ animate `transform`/`opacity` của lớp lật (~350ms), gỡ `will-change` sau khi xong.
- **Sáng/Tối**: token ngữ nghĩa ở `app/styles/tokens.css`; mặc định theo `prefers-color-scheme` + `color-scheme: light dark` + `<meta name="color-scheme">`; ghi đè thủ công bằng `data-theme` + script inline `<head>` (Next.js pattern) đọc localStorage, `suppressHydrationWarning`; "Theo hệ thống" xoá attribute. Không đặt sẵn `data-theme="light"`.
- **Khả dụng**: đảm bảo mọi cặp token đặc ≥ 4.5:1 (chữ thường) / 3:1 (chữ lớn, icon, focus, viền điều khiển) ở cả Sáng và Tối; không dùng màu làm tín hiệu duy nhất; focus ring 2px rõ ràng, không bị thanh kính sticky che; `@media (prefers-reduced-transparency: reduce)` + công tắc thủ công "Giảm trong suốt" (vì Safari/iOS chưa hỗ trợ media query này).
- **Motion**: lật 3D ~350ms; `prefers-reduced-motion: reduce` (CSS + `matchMedia` change listener) → chuyển trang tức thì/trượt nhẹ; thêm fallback máy yếu/không hỗ trợ 3D; animation không chặn thao tác.
- **Font**: self-host WOFF2 subset tiếng Việt (đủ dấu + ASCII), khai báo `font-display` rõ ràng, fallback chỉnh metric; chỉ preload file thật sự dùng (nhớ `preload` bỏ qua `unicode-range`); chờ font sẵn sàng trước khi phân trang và đo lại khi font thay đổi, neo về Đoạn đầu tiên đang xem.
- **MVP không làm Hỏi SutraApp**: chỉ chuẩn bị token/khuôn cho nút kính nổi + bottom sheet ở giai đoạn 2.

---

## Điểm cần đưa vào /speckit.plan

- **Kiến trúc token & file CSS**: chốt `app/styles/tokens.css` (màu Sáng/Tối, blur, radius, spacing, typography, bóng, viền, scrim, motion), `app/styles/base.css`, `app/styles/surfaces.css`, quy ước `*.module.css`; thứ tự import ổn định trong root layout Next.js; cấm Tailwind/CSS-in-JS.
- **Theme Sáng/Tối + chống FOUC**: mô hình `:root` mặc định + `@media (prefers-color-scheme: dark)` cho `:root:not([data-theme])` + `[data-theme="light|dark"]`; `color-scheme` và `<meta name="color-scheme">`; script inline `<head>` đọc `localStorage` key thống nhất, xử lý lỗi try/catch, `suppressHydrationWarning`; xử lý CSP nonce nếu có; nút chọn Sáng/Tối/Theo hệ thống; test không nháy khi SSR tải chậm và khi đổi theme.
- **Quy định bề mặt kính được phép / cấm**: nav, bottom tab (5 tab theo ADR 0003), sidebar desktop, modal, bottom sheet, nút nổi, thanh công tắc Cuộn/Sách, thẻ nổi bật; **cấm** kính sau cột đọc, trang giấy chế độ Sách, danh sách dài, diện tích lớn, trang admin; giới hạn số khối kính/màn hình; không kính lồng nhau; không đặt khối kính trong tổ tiên có `opacity < 1`/`filter`/`mask`/`clip-path`/`will-change` tạo backdrop root.
- **Cài đặt kính & fallback**: `border-radius` trên chính phần tử kính; `-webkit-backdrop-filter` + `backdrop-filter`; `blur` nhỏ + `saturate` vừa; nền gần đục mặc định + gradient highlight; kiểm `@supports ((backdrop-filter: …) or (-webkit-backdrop-filter: …))`; không polyfill ảnh; `@media (prefers-reduced-transparency: reduce)` + công tắc "Giảm trong suốt" lưu localStorage; test Safari iOS thật cho clipping fixed/overflow.
- **Tách layout khỏi 3D**: quy định nav/bottom tab/modal/bottom sheet/nút nổi render ở cấp root/portal ngoài khung `transform`/lật trang; z-index layer token cho khung kính; kiểm focus không bị thanh kính sticky che (WCAG 2.4.11).
- **Trang đọc & chế độ Sách**: nền giấy đục token `--paper`/`--ink`; `--reader-font-size` điều khiển cỡ chữ đọc, đo lại phân trang và neo Đoạn đầu tiên đang xem; giữ nguyên cấu trúc đầu đề căn giữa, thân bài căn trái, giãn dòng ~1.7–1.8, dải chạy chế độ Sách, Lời chú căn giữa (ADR 0005/0006); không áp dụng cho Thần chú và admin.
- **Motion & fallback**: token `--duration-flip: 350ms` + easing; CSS `prefers-reduced-motion` kết hợp `matchMedia('(prefers-reduced-motion: reduce)')` + listener `change`; chuyển tức thì/trượt nhẹ khi reduce; cơ chế phát hiện máy yếu/không hỗ trợ 3D + công tắc thủ công; animation không chặn thao tác; `will-change` chỉ gắn tạm trên lớp lật; tùy chọn tạm tắt blur khi lật nếu đo thấy giật.
- **Font tiếng Việt self-host**: chọn font, giấy phép, subset WOFF2 tiếng Việt (ASCII + dấu + dấu câu), `font-display` (`swap` hay `optional`) + fallback metric-adjusted (hoặc `next/font`), preload 1 file thực dùng, chờ `document.fonts.ready` trước phân trang + đo lại khi font đổi, theo dõi CLS.
- **Bộ test bắt buộc**: e2e mobile + desktop, có/không `prefers-reduced-motion` (ADR 0004), Sáng/Tối theo hệ thống và thủ công, giả mô phỏng `prefers-reduced-transparency` trên Chrome/Edge + kiểm công tắc thủ công, kiểm tương phản token tự động (4.5:1/3:1, fallback + worst-case kính), kiểm FOUC theme, kiểm phân trang sau font load, kiểm Safari iOS thật cho prefix/clipping/`position: fixed`.
- **Đo hiệu năng & ngân sách kính**: quy trình đo trên thiết bị tầm trung (DevTools Rendering paint flashing/layers, FPS khi lật trang 3D có kính); đặt ngân sách số khối kính đồng thời và blur radius tối đa; ghi kết quả benchmark vào tài liệu plan để chốt có cần tắt blur khi lật hay không.
- **Phạm vi & ranh giới**: chỉ chuẩn bị token/khuôn kính cho nút nổi + bottom sheet của Hỏi SutraApp giai đoạn 2, không triển khai AI trong MVP; giữ nguyên ADR 0001–0007, không sửa ADR cũ; nếu cần quyết định mới về theme/giảm trong suốt/máy yếu thì tạo ADR mới đánh số tiếp theo bằng tiếng Việt.

---

## Nguồn tham khảo (URL)

- MDN — `backdrop-filter`: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/backdrop-filter
- MDN Browser Compat Data — `backdrop-filter`: https://raw.githubusercontent.com/mdn/browser-compat-data/main/css/properties/backdrop-filter.json
- web.dev — Create OS-style backgrounds with backdrop-filter: https://web.dev/articles/backdrop-filter
- WebKit Blog — Introducing Backdrop Filters: https://webkit.org/blog/3632/introducing-backdrop-filters/
- W3C CSS Filter Effects Module Level 2 (Editor's Draft): https://drafts.csswg.org/filter-effects-2/#BackdropFilterProperty
- WebKit Bugzilla 168418 — backdrop-filter ignores parent border-radius: https://bugs.webkit.org/show_bug.cgi?id=168418
- WebKit Bugzilla 98538 — overflow hidden + border radius + transform child: https://bugs.webkit.org/show_bug.cgi?id=98538
- MDN — `@supports`: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@supports
- MDN — Containing block: https://developer.mozilla.org/en-US/docs/Web/CSS/Containing_block
- web.dev — Stick to compositor-only properties and manage layer count: https://web.dev/articles/stick-to-compositor-only-properties-and-manage-layer-count
- W3C WCAG 2.2: https://www.w3.org/TR/WCAG22/ (SC 1.4.1 `#use-of-color`, 1.4.3 `#contrast-minimum`, 1.4.4 `#resize-text`, 1.4.10 `#reflow`, 1.4.11 `#non-text-contrast`, 2.3.3 `#animation-from-interactions`, 2.4.7 `#focus-visible`, 2.4.11 `#focus-not-obscured-minimum`, 2.4.13 `#focus-appearance`)
- W3C Understanding SC 1.4.3 Contrast (Minimum): https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html
- W3C Understanding SC 1.4.11 Non-text Contrast: https://www.w3.org/WAI/WCAG22/Understanding/non-text-contrast.html
- MDN — `prefers-reduced-transparency`: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@media/prefers-reduced-transparency
- Chrome for Developers — CSS prefers-reduced-transparency: https://developer.chrome.com/blog/css-prefers-reduced-transparency
- MDN — `prefers-reduced-motion`: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@media/prefers-reduced-motion
- web.dev — prefers-reduced-motion: https://web.dev/articles/prefers-reduced-motion
- MDN — `prefers-color-scheme`: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@media/prefers-color-scheme
- MDN — `color-scheme`: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/color-scheme
- web.dev — Hello darkness, my old friend (`prefers-color-scheme`): https://web.dev/articles/prefers-color-scheme
- Next.js Docs — How to prevent flash before hydration: https://nextjs.org/docs/app/guides/preventing-flash-before-hydration
- Next.js Docs — CSS (CSS Modules, Global CSS): https://nextjs.org/docs/app/getting-started/css
- MDN — `easing-function`: https://developer.mozilla.org/en-US/docs/Web/CSS/easing-function
- MDN — `font-display`: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@font-face/font-display
- MDN — `unicode-range`: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@font-face/unicode-range
- web.dev — Best practices for fonts: https://web.dev/articles/font-best-practices
- web.dev — Cumulative Layout Shift (CLS): https://web.dev/articles/cls
- Google Fonts CSS — Be Vietnam Pro (ví dụ dải `unicode-range` tiếng Việt): https://fonts.googleapis.com/css2?family=Be+Vietnam+Pro:wght@400;600&display=swap
- ADR nội bộ: `docs/adr/0004-trinh-doc-hai-che-do-cuon-va-sach-lat-trang.md`, `docs/adr/0005-dinh-dang-trang-doc-tu-form-cau-truc.md`, `docs/adr/0006-he-phai-va-bo-cuc-kinh-dien-nam-tong.md`, `docs/adr/0003-than-chu-la-loai-noi-dung-rieng.md`, `docs/adr/0007-tro-ly-ai-hoi-sutraapp-rag.md`.
