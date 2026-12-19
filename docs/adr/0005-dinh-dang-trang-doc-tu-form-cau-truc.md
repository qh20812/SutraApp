---
Status: accepted
---

# Định dạng trang đọc do code kiểm soát từ form cấu trúc

Trang đọc Kinh được định dạng như một cuốn kinh in: khối đầu đề gồm Tên Kinh → Tên Phẩm → Nhãn số phẩm → nội dung. Thay vì để Admin tự định dạng kiểu Word (WYSIWYG, tự căn giữa/căn đều/in đậm/xuống dòng thủ công hay dán từ Word), dự án chọn form cấu trúc và code tự định dạng: Admin nhập các trường riêng (Kinh: Tên Kinh, Bộ, ảnh bìa, Tag, trạng thái; mỗi Phẩm: Tên Phẩm + ô Nội dung với các Đoạn tách bằng dòng trống + khung xem trước đúng như trang đọc; Truyện: Tên, Nguồn/trích dẫn, Chủ đề, Nội dung; Thần chú: Tên, Loại chú, Lời chú, Ý nghĩa/công dụng, Cách tụng, Số lần gợi ý, Nguồn, liên kết Kinh), còn khối đầu đề, thứ bậc tiêu đề, bố cục và căn lề do code render. Thân bài hỗ trợ Markdown nhẹ (đậm/nghiêng/trích dẫn) với nút chèn nhanh B/I/Trích dẫn trong form, không nhận HTML tự do; tiêu đề tự đậm theo cấp bậc nên không có công tắc in đậm riêng cho từng trường. Lý do: bảo đảm typography đồng nhất khi Người dùng đổi cỡ chữ/kiểu chữ, bật Sáng/Tối, chuyển Cuộn/Sách, xem 2 trang trên desktop hay dùng mobile; giữ Đoạn ổn định cho Highlight, Ghi chú, Tiến độ đọc, danh sách mục con, tìm kiếm, SEO, import; tránh rác style và HTML nguy hiểm từ Word.

Đầu mỗi Phẩm, code render khối đầu đề căn giữa kiểu trang kinh in gồm ba dòng: (1) Tên Kinh — tiêu đề lớn nhất kiểu tên sách; (2) Tên Phẩm — đậm vừa; (3) Nhãn số phẩm — chữ nhỏ in hoa giãn cách, mặc định "Phẩm Thứ Nhất", "Phẩm Thứ Hai"… sinh tự động theo thứ tự Phẩm. Admin chỉ nhập Tên Phẩm (không kèm chữ "Phẩm thứ…") và có thể nhập Nhãn số phẩm để ghi đè khi bản kinh gốc dùng cách gọi khác; kéo đổi thứ tự, chèn hay xoá Phẩm không phải sửa số. Chế độ Cuộn hiện khối đầu đề một lần ở đầu Phẩm và không lặp lại khi cuộn; chế độ Sách hiện khối đầy đủ chỉ ở trang đầu tiên của Phẩm, các trang tiếp theo có dải chạy mảnh trên đầu trang (Tên Kinh / Tên Phẩm + "Trang x/…"), trang đầu Phẩm để trống trang trái như trang lót. Thân bài Kinh và Truyện căn trái, không thụt đầu dòng, các Đoạn cách nhau bằng khoảng dòng, giãn dòng thoáng (~1.7–1.8), không tự gạch nối từ; khối đầu đề Kinh vẫn căn giữa.

Trang Truyện (`/truyen/{slug}`) gồm Tên truyện (tiêu đề lớn, căn trái kiểu bài viết) → hàng Chủ đề + Nguồn/trích dẫn (nếu có) → thân bài các Đoạn; không có Phẩm hay Nhãn số phẩm; ở chế độ Sách dải chạy mảnh là tên truyện + số trang. Trang Thần chú (`/than-chu/{slug}`) là trang giấy tĩnh một trang, không lật: Tên Thần chú → badge Loại chú + Tag → Lời chú (khối chữ lớn, căn giữa, giãn dòng thoáng, giữ nguyên xuống dòng như Admin nhập) → bộ đếm nhanh + các nút Ưa thích/Tủ kinh/Tạo Lịch tụng → Ý nghĩa/công dụng → Cách tụng (kèm "Số lần gợi ý: …") → Nguồn → Kinh liên quan (nếu có).

## Considered Options

- **Admin tự định dạng kiểu Word (WYSIWYG)** — linh hoạt nhưng vỡ khi đổi cỡ chữ/kiểu chữ, Sáng/Tối, chuyển Cuộn/Sách, xem 2 trang desktop hay dùng mobile; khó tách Đoạn ổn định; rủi ro XSS; mâu thuẫn quyết định Markdown nhẹ; bị loại.
- **Dán trực tiếp từ Word** — mang style rác, vỡ layout, không đồng nhất giữa các bản kinh; bị loại.
- **Form cấu trúc + công tắc In đậm riêng từng trường** — dễ hiểu với người quen Word nhưng cùng một loại tiêu đề chỗ đậm chỗ không, lệch design tokens, phải lưu thêm cờ style; bị loại, thay bằng thứ bậc tiêu đề do code quy định.
- **Form cấu trúc, thân bài văn bản thuần (bỏ Markdown nhẹ)** — đơn giản nhất nhưng mất khả năng làm nổi câu kệ/trích dẫn mà quyết định trước đã có; bị loại.
- **Căn đều hai bên (justify) kiểu sách in, thụt đầu dòng mỗi Đoạn** — giống trang kinh in hơn nhưng trên màn hẹp/cỡ chữ lớn dễ tạo khe hở bất thường giữa từ tiếng Việt, Highlight theo Đoạn trông lệch nếu thụt đầu dòng; bị loại.
- **Khối đầu đề căn trái / gộp "Phẩm Thứ Nhất: Tên Phẩm" một dòng / lặp khối đầu đề đầy đủ ở mọi trang / không có dải chạy** — bị loại vì ít chất trang kinh in, chiếm chỗ trên mobile hoặc không đồng nhất với ví dụ đã chốt.
- **Admin tự nhập cả nhãn số phẩm / không cho ghi đè nhãn** — bị loại vì dễ trùng sai khi sắp xếp lại hoặc không khớp bản kinh đánh số kiểu khác.

## Consequences

- Form admin phải có khung xem trước đúng như trang đọc; thân bài lưu dạng Markdown nhẹ (đậm/nghiêng/trích dẫn) trên nền văn bản thuần, Đoạn tách theo dòng trống, không nhận HTML tự do từ Admin; import JSON/Markdown cũng phải theo định dạng trường này.
- Khối đầu đề, Nhãn số phẩm, dải chạy và căn lề là thành phần code render dùng chung design tokens; đổi theme, cỡ chữ, kiểu chữ hay chế độ Cuộn/Sách đều không làm thay đổi cấu trúc định dạng.
- Nhãn số phẩm sinh tự động theo thứ tự Phẩm nhưng có thể ghi đè; khi thêm, xoá hoặc kéo đổi thứ tự Phẩm, nhãn mặc định tự cập nhật còn nhãn ghi đè giữ nguyên như Admin đã nhập.
- Trang Truyện và Thần chú dùng chung quy tắc thân bài căn trái, không thụt đầu dòng; riêng Lời chú của Thần chú căn giữa, cỡ lớn và giữ nguyên xuống dòng.
- Test cần kiểm tra khối đầu đề trang Kinh, nhãn số phẩm tự sinh/ghi đè, dải chạy trong chế độ Sách, hiển thị Markdown nhẹ và việc giữ nguyên xuống dòng của Lời chú.
- "Nhãn số phẩm" và "Lời chú" là thuật ngữ chính thức trong `GLOSSARY.md`; code, UI và tài liệu dùng đúng các thuật ngữ này.
