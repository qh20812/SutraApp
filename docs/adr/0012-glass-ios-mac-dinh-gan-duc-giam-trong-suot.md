---
Status: accepted
---

# Glass iOS mặc định gần đục, blur là lớp tăng cường, có công tắc Giảm trong suốt

Theo `docs/research/04-glass-ios-css.md`, `backdrop-filter` chỉ không cần tiền tố từ Chrome 76/Edge 79/Firefox 103/Safari 18 (Safari/iOS cũ cần `-webkit-backdrop-filter`), mỗi lớp kính là thêm một render pass càng nặng khi nền động (lật trang 3D), và `prefers-reduced-transparency` mới có trên Chrome/Edge 118+ — Safari/iOS chưa hỗ trợ. Vì vậy thay vì mặc định "kính mờ dày", dự án chốt chính sách:

- **Mặc định**: bề mặt kính dùng nền gần đục + viền sáng mảnh + bóng mềm; blur chỉ là lớp tăng cường được bật khi `@supports ((backdrop-filter: blur(…)) or (-webkit-backdrop-filter: blur(…)))` và không bị người dùng tắt. Không polyfill bằng ảnh; fallback là nền gần đục.
- **Công tắc "Giảm trong suốt"**: thêm công tắc thủ công trong cài đặt giao diện (nhớ theo trình duyệt) bên cạnh Sáng/Tối → tắt toàn bộ blur, dùng nền đục; đồng thời vẫn tôn trọng `prefers-reduced-transparency` khi trình duyệt hỗ trợ. Không đặt giao diện kính chỉ trong nhánh `prefers-reduced-transparency: no-preference` để Safari/iOS không bị mất glass mặc định.
- **Ngân sách kính**: chỉ dùng kính cho nav, sidebar, card, modal, bottom sheet, nút nổi, bottom tab; tối đa khoảng 3–4 khối kính lớn cùng lúc trên màn hình; không kính trên kính; không kính sau chữ (trang đọc dùng nền giấy dịu) và không kính trên vùng đang lật trang 3D.
- **Render khung kính ngoài khung lật 3D**: `backdrop-filter` tạo stacking context và containing block cho hậu duệ `absolute`/`fixed`, và tổ tiên có `opacity < 1`/`filter`/`mask`/`clip-path`/`will-change` tương ứng có thể tạo backdrop root làm mất blur → nav, bottom tab, modal, bottom sheet, nút nổi, bong bóng thao tác Đoạn phải render ngoài khung lật 3D (portal hoặc cùng cấp); `border-radius` đặt ngay trên phần tử kính.
- **Theme & khả dụng**: tokens Sáng/Tối bằng CSS custom properties, `color-scheme` + script inline trong `<head>` đọc lựa chọn đã lưu trước khi paint (kèm `suppressHydrationWarning`, `:root:not([data-theme])` để mặc định theo hệ thống); tương phản WCAG 2.2 AA cho cả trường hợp xấu nhất trên nền bán trong suốt; focus ring rõ và không bị thanh kính sticky che; `prefers-reduced-motion` xử lý cả CSS lẫn `matchMedia` (lật trang 3D → tức thì/trượt nhẹ, có fallback máy yếu/không hỗ trợ 3D); `will-change` chỉ gắn tạm trên lớp lật, không animate `backdrop-filter`.

## Considered Options

- **Glass mặc định mạnh hơn (blur rõ, trong hơn)** — đẹp trên máy mạnh nhưng dễ giật trên điện thoại tầm trung, giảm tương phản chữ và phải test từng bề mặt; bị loại làm mặc định.
- **Chỉ dựa vào `prefers-reduced-transparency`, không có công tắc thủ công** — gọn UI hơn nhưng Safari/iOS không có cách giảm blur; bị loại.
- **Bỏ hẳn glass, dùng bề mặt đục hoàn toàn** — bền và dễ tiếp cận nhất nhưng mất phong cách "kính trong, ánh trà ấm" đã chốt; bị loại.

## Consequences

- Design tokens cần nhóm riêng cho bề mặt kính (nền, viền, bóng, blur) và biến thể "giảm trong suốt"; component dùng CSS Modules, không hard-code blur/màu.
- Test e2e bắt buộc: Sáng/Tối theo hệ thống và thủ công, không nhấp nháy theme (FOUC), bật/tắt "Giảm trong suốt", `prefers-reduced-motion` có/không, kiểm tương phản token ở trường hợp xấu nhất, lật trang khi có/không có kính, kiểm tra Safari/iOS thật.
- Cần bước benchmark hiệu năng lật trang có kính trên thiết bị tầm trung trước khi chốt ngân sách kính cuối cùng (các số đo FPS/ms được đánh dấu "Chưa xác minh" trong nghiên cứu).
- Nút nổi và bottom sheet của Hỏi SutraApp (giai đoạn 2, ADR 0007) sẽ tái sử dụng đúng bề mặt kính theo chính sách này.
