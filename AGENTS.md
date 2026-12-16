# AGENTS.md — SutraApp

## Trạng thái repo

- Hiện **chỉ có tài liệu**, chưa có code: `server/` và `web/` là thư mục rỗng, chưa có package/build/test/CI. Đừng giả định stack hay lệnh có sẵn; khi dựng code phải theo các quyết định trong ADR.
- `.codegraph/` là index cục bộ của CodeGraph; chỉ commit `.codegraph/.gitignore`, không commit DB.

## Nguồn sự thật

- `GLOSSARY.md`: ngôn ngữ miền nghiệp vụ (không chứa quyết định kỹ thuật).
- `docs/adr/*.md`: quyết định kỹ thuật đã chốt (`Status: accepted`). Đọc các ADR liên quan trước khi thiết kế/sửa tính năng; nếu mâu thuẫn với trí nhớ hay suy đoán, ADR thắng.
- Quyết định mới hoặc thay đổi quyết định cũ → thêm ADR mới đánh số tiếp (`0005-...`), không sửa âm thầm nội dung ADR cũ; giữ frontmatter `Status:` và viết bằng tiếng Việt.

## Thuật ngữ (bắt buộc)

- Dùng đúng thuật ngữ in đậm trong `GLOSSARY.md` cho code, UI, tài liệu; **không** dùng các từ ở dòng `_Avoid_`.
- Các cặp dễ nhầm: Bộ (không phải danh mục) · Phẩm (không phải chương) · Đoạn (không phải câu) · Thần chú (không phải Mật chú/mantra) · Chủ đề chỉ cho Truyện, Tag chỉ cho Kinh/Thần chú · Ưa thích ≠ Highlight ≠ Tủ kinh ≠ Tiến độ đọc · Số lần gợi ý (trên Thần chú) ≠ Mục tiêu (trên Lịch tụng).

## Ràng buộc đã chốt (xem ADR để biết lý do)

- **ADR 0001**: chỉ tiếng Việt, không có thực thể Bản dịch/trường ngôn ngữ; cấu trúc `Bộ → Kinh → Phẩm → Đoạn`.
- **ADR 0002**: MongoDB là nguồn sự thật; tìm kiếm bằng Meilisearch sidecar (Docker Compose), index một chiều, chỉ nội dung **Xuất bản**, chuẩn hoá bỏ dấu + viết thường cả khi index lẫn truy vấn; Meilisearch lỗi thì tìm kiếm báo lỗi thân thiện, phần đọc vẫn chạy. Integration test phải kiểm cả đồng bộ Meilisearch.
- **ADR 0003**: 3 loại nội dung (Kinh, Truyện, Thần chú). Thần chú không chia Phẩm/Đoạn, không có Tiến độ đọc/Highlight/Ghi chú; Loại chú là enum cố định (Thần chú, Đà-la-ni, Chân ngôn). "Câu kinh mỗi ngày" chỉ lấy từ Kinh, theo ngày giờ `Asia/Ho_Chi_Minh`. Sửa Mục tiêu/chu kỳ Lịch tụng chỉ áp dụng từ hôm nay; không đổi Kinh/Thần chú của Lịch tụng đã tạo.
- **ADR 0004**: trình đọc Kinh/Truyện có 2 chế độ — Cuộn (mặc định) và Sách lật trang; phân trang phía trình duyệt, nhưng **mọi trang vẫn render SSR đầy đủ**, trang không xem chỉ ẩn bằng CSS. Tiến độ đọc lưu theo Phẩm + Đoạn, không lưu số trang. Test e2e phủ tối thiểu mobile + desktop, có/không `prefers-reduced-motion`. Thần chú và trang admin không áp dụng hiệu ứng sách.
