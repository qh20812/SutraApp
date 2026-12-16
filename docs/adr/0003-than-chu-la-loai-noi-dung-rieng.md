---
Status: accepted
---

# Thần chú là loại nội dung riêng, có Loại chú và bộ đếm trong Lịch tụng

Dự án có ba loại nội dung: Kinh (Bộ → Kinh → Phẩm → Đoạn), Truyện (các Đoạn, Chủ đề) và Thần chú. Thần chú được bổ sung sau và được chọn là thực thể riêng thay vì xếp vào một Bộ của Kinh, vì cấu trúc khác hẳn: câu chú hoặc bài trì tụng ngắn không chia Phẩm/Đoạn, có trường riêng (Loại chú, Lời chú, Ý nghĩa/công dụng, Cách tụng kèm Số lần gợi ý, Nguồn, liên kết tùy chọn 0..1 tới một Kinh liên quan), và gắn với hành vi trì tụng theo số lần. Thần chú dùng chung kho Tag với Kinh, không thuộc Bộ hay Chủ đề, không có Tiến độ đọc, Highlight, Ghi chú, nhưng là đối tượng của Ưa thích, Tủ kinh, tìm kiếm và Lịch tụng. Lịch tụng mở rộng để gắn một Kinh hoặc một Thần chú; với Thần chú, lịch có Mục tiêu số lần mỗi ngày và "Hôm nay" có Bộ đếm (+1 không giới hạn, tự Hoàn thành khi đạt hoặc vượt Mục tiêu, có "Đánh dấu đã tụng xong" và "Đặt lại"), lưu theo (Lịch tụng, ngày).

## Considered Options

- **Chỉ là Kinh ngắn trong một Bộ (ví dụ Bộ Mật)** — không thêm thực thể, dùng chung Phẩm/Đoạn; bị loại vì không có chỗ tự nhiên cho phiên âm, ý nghĩa, cách tụng, số lần gợi ý và bộ đếm theo lần.
- **Thực thể riêng nhưng độc lập, không liên kết Kinh** — ít dữ liệu hơn; bị loại để giữ đường dẫn khám phá từ Thần chú sang Kinh liên quan (liên kết tùy chọn 0..1).
- **Phân loại Thần chú bằng Chủ đề riêng hoặc Chủ đề dùng chung với Truyện** — bị loại; chọn chỉ dùng Tag tự do, chung kho tag với Kinh.
- **Đặt tên chung là "Mật chú"** — bị loại; giữ tên "Thần chú" cho thực thể, còn Loại chú là enum cố định ba giá trị (Thần chú, Đà-la-ni, Chân ngôn; mặc định Thần chú), không cho Admin tự thêm và không để trống.
- **Lịch tụng Thần chú chỉ đánh dấu Hoàn thành theo ngày, hoặc chỉ có bộ đếm nhanh không lưu** — bị loại vì mất đặc trưng trì tụng theo số lần và không theo dõi được trong "Hôm nay".

## Consequences

- Các tính năng dùng chung phải nhận thêm Thần chú: tìm kiếm (Meilisearch, chỉ nội dung Xuất bản) với kết quả gom 3 nhóm Kinh / Truyện / Thần chú; Ưa thích; Tủ kinh (chứa cả ba loại); admin CRUD + import JSON/Markdown; seed nội dung mẫu; sitemap/OG/JSON-LD.
- URL và điều hướng mới: `/than-chu`, `/than-chu/{slug}`; trang chủ thêm khối "Thần chú"; nav trên thêm "Thần chú"; trên mobile đổi tab "Kinh" thành "Thư viện" với 3 tab con Kinh / Truyện / Thần chú (vẫn 5 tab dưới đáy).
- Lịch tụng trở thành "gắn một Kinh hoặc một Thần chú"; dữ liệu bổ sung Mục tiêu (chỉ với Thần chú) và bản ghi đếm theo (Lịch tụng, ngày). Sửa Mục tiêu/chu kỳ chỉ áp dụng từ hôm nay, không tính lại lịch sử; không đổi Kinh/Thần chú của Lịch tụng đã tạo (tạo lịch mới, xoá mềm lịch cũ); Admin sửa Số lần gợi ý của Thần chú không tự đổi Mục tiêu các Lịch tụng đã tạo.
- Chỉ nội dung đã Xuất bản mới hiển thị công khai và vào tìm kiếm; liên kết tới Kinh chưa Xuất bản bị ẩn với người đọc.
- "Câu kinh mỗi ngày" vẫn chỉ lấy từ Kinh, không lấy từ Thần chú. Audio tụng Thần chú nằm ngoài MVP (giai đoạn 2). Toàn bộ phần Thần chú còn lại nằm trong MVP lần này.
