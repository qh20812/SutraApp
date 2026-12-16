---
Status: accepted
---

# Dùng Meilisearch sidecar ngoài MongoDB cho tìm kiếm tiếng Việt

MongoDB là nguồn sự thật của dự án, nhưng text index mặc định không xử lý tốt tiếng Việt (gõ không dấu không khớp có dấu) và không có typo tolerance hay trích đoạn tô đậm. Dự án chọn Meilisearch chạy chung stack Docker Compose, đồng bộ một chiều từ MongoDB, chuẩn hoá bỏ dấu + viết thường trước khi index và trước khi truy vấn; chỉ nội dung đã Xuất bản (Kinh, Phẩm, Đoạn, Truyện) được index. Meilisearch ban đầu được cân nhắc một phần vì tìm chữ Hán/Pali cho kế hoạch đa ngữ; sau khi dự án chỉ còn tiếng Việt vẫn giữ lại vì các lợi ích trên.

## Considered Options

- **Tìm trong MongoDB** — thêm trường `searchText` đã chuẩn hoá bỏ dấu + text index, không cần dịch vụ mới. Bị loại vì relevance, typo tolerance, gợi ý tức thì và trích đoạn tô đậm kém hơn, đồng thời công tự xử lý truy vấn/snippet nhiều hơn.
- **MongoDB Atlas Search** — không thêm dịch vụ tìm kiếm nhưng phụ thuộc nhà cung cấp cloud và chi phí, không hợp với lựa chọn self-host Docker Compose.

## Consequences

- Có thêm một dịch vụ phải vận hành trong Docker Compose; index là dữ liệu phái sinh nên có thể rebuild từ MongoDB, không cần backup riêng.
- Cần đồng bộ index khi Admin xuất bản, lưu trữ hoặc xoá nội dung (Kinh, Phẩm, Đoạn, Truyện) và khi index trống lúc khởi động; integration test phải kiểm tra cả đồng bộ Meilisearch, không chỉ MongoDB.
- Khi Meilisearch không khả dụng, đọc nội dung và các tính năng tài khoản vẫn hoạt động; riêng tìm kiếm báo lỗi thân thiện thay vì trả kết quả sai.
- Kết quả tìm kiếm chỉ phản ánh nội dung đã Xuất bản; nội dung Nháp/Lưu trữ không bao giờ xuất hiện với người đọc.
