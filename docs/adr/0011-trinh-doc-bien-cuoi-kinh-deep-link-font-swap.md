---
Status: accepted
---

# Trình đọc: biên cuối Kinh, deep link tới Đoạn và font-display swap

Bổ sung cho ADR 0004, 0005, 0006 sau khi nghiên cứu `docs/research/03-trinh-doc-hai-che-do.md` và `docs/research/04-glass-ios-css.md`:

- **Biên cuối Kinh ở chế độ Sách**: với Kinh có nhiều mục con (Phẩm/Tụng phẩm), lật hết trang cuối mục con vẫn tự nối sang mục con kế và lùi về mục con trước như ADR 0006. Với Kinh chỉ có mục Toàn văn (`/kinh/{slug}`), lật hết trang cuối thì **dừng, không tự nối sang Kinh khác**; cuối Kinh hiện liên kết "Kinh kế tiếp" (nếu có Kinh đã Xuất bản kế tiếp trong cùng Nhóm kinh/Bộ) để người đọc bấm tay.
- **Deep link tới Đoạn**: mỗi Đoạn có `id` ổn định và anchor `#doan-<id>`. Mở URL có hash mở đúng Đoạn ở cả chế độ Cuộn và Sách (chế độ Sách mở trang chứa Đoạn đó). Khi đổi Phẩm/Tụng phẩm trong chế độ Sách: nếu URL có hash thì mở trang chứa Đoạn neo, nếu không thì mở trang đầu của mục con. `history.pushState` chỉ gọi khi qua biên mục con; `history.state` chỉ lưu mục con + Đoạn neo, không lưu số trang.
- **SSR & phân trang**: server render toàn bộ Đoạn theo luồng Cuộn; sau hydrate client mới dựng trang Sách và giữ toàn bộ trang trong DOM, ẩn bằng `display:none` + `inert` (các trang ẩn không còn trong accessibility tree/tab order/find-in-page). Chỉ bật bố cục Sách sau khi phân trang xong để luôn có nội dung Cuộn SSR hiển thị; dùng `100svh` (không `100dvh`) cho khung Sách trên mobile; đo trang trong container mirror `visibility:hidden` sau `document.fonts.ready`; Đoạn dài hơn trang cắt theo ranh giới dòng bằng `Range.getClientRects()`/`caretPositionFromPoint`; `preserve-3d` không đặt trên phần tử có `overflow` khác `visible`, `opacity < 1`, `filter`, `contain: paint` — clip/bo góc/bóng đặt trên từng mặt trang, `backface-visibility` đặt trên từng mặt.
- **Font tiếng Việt self-host**: WOFF2 subset đủ dấu + ASCII, khai báo `font-display: swap` cho cả UI lẫn thân bài; chấp nhận chữ có thể đổi font nhẹ ở lần tải đầu (chế độ Cuộn). Chế độ Sách chỉ đo phân trang sau khi font sẵn sàng và đo lại khi font đổi (`document.fonts.onloadingdone`), neo giữ Đoạn đầu tiên đang xem. Không dùng `optional` hay chỉ font hệ thống.

## Considered Options

- **Tự nối sang Kinh kế tiếp ở cuối Kinh Toàn văn** — liền mạch như lật sách nhưng dễ gây bất ngờ khi người đọc tưởng đã hết Kinh, URL đổi sang Kinh khác; bị loại.
- **Dừng ở cuối Kinh, không cần liên kết "Kinh kế tiếp"** — đơn giản nhất nhưng thiếu đường dẫn khám phá tự nhiên; bị loại.
- **`font-display: optional` cho thân bài đọc** — hạn chế nhảy chữ tối đa nhưng lần đầu mạng chậm người dùng đọc cả phiên bằng font hệ thống, mất bản sắc typography; bị loại.
- **Chỉ dùng font hệ thống** — không có CLS/font loading nhưng không đồng nhất giữa các nền tảng và mất định hướng thiết kế; bị loại.

## Consequences

- Test e2e cần phủ: deep link `#doan-<id>` ở cả hai chế độ, đổi mục con giữ/xoá hash, nút "Kinh kế tiếp" ở cuối Kinh Toàn văn, không tự nối sang Kinh khác, đổi cỡ chữ/kiểu chữ/kích thước khi đang ở chế độ Sách vẫn neo đúng Đoạn, font tải xong thì đo lại trang.
- Các ngưỡng cử chỉ, breakpoint, heuristic phát hiện máy yếu và lỗi Safari/iOS cụ thể chưa xác minh trong nghiên cứu sẽ được chốt trong `/speckit.plan` kèm test trên thiết bị thật.
- Liên kết "Kinh kế tiếp" chỉ hiện Kinh đã Xuất bản; thứ tự lấy theo thứ tự trong cùng Nhóm kinh/Bộ (với Bộ Đại thừa/Tiểu Bộ: theo thứ tự Kinh trong Bộ).
