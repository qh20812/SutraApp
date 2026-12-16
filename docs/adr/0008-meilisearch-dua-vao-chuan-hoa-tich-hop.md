---
Status: accepted
---

# Meilisearch dựa vào chuẩn hoá tích hợp thay vì tự bỏ dấu trước khi index

ADR 0002 yêu cầu tìm kiếm "chuẩn hoá bỏ dấu + viết thường cả khi index lẫn truy vấn". Nghiên cứu trong `docs/research/01-meilisearch-tieng-viet.md` cho thấy Meilisearch v1.60.1 (bộ tokenizer Charabia) **đã tự chuẩn hoá tiếng Việt ở cả lúc index lẫn truy vấn**: NFKD → chữ thường → xoá dấu kết hợp → `đ/Đ/ð` thành `d`. Nếu Go tự bỏ dấu nội dung trước khi index thì văn bản lưu trong index mất dấu, khiến kết quả và `_formatted` (highlight/trích đoạn) hiển thị sai chính tả; còn nếu vừa tự chuẩn hoá vừa giữ trường gốc thì trùng lặp việc Meilisearch đã làm và phức tạp highlight. Vì vậy ADR này làm rõ ADR 0002 (không đổi ý định "gõ không dấu vẫn khớp, không phân biệt hoa/thường"):

- Index văn bản gốc **có dấu** (đã bỏ cú pháp Markdown nhẹ khi đưa vào index), dựa vào chuẩn hoá tích hợp của Meilisearch ở cả index lẫn truy vấn; Go **không** tự bỏ dấu nội dung trước khi index, chỉ chuẩn hoá truy vấn/tiện ích phụ nếu cần (ví dụ làm sạch khoảng trắng).
- Pin phiên bản Meilisearch (v1.60.1) và SDK `meilisearch-go` (v0.37.0); khi nâng phiên bản phải chạy lại bộ test chuẩn hoá tiếng Việt trước khi nâng.
- Một index `sutraapp`: mỗi Đoạn của Kinh/Truyện là một document, mỗi Thần chú là một document; dùng `parentId` (filterable) + `distinctAttribute` để kết quả phẳng gom theo Kinh/Truyện/Thần chú; slug ASCII cho các trường lọc (`type`, `hePhai`, `loaiChu`, …); giữ `content` gốc có dấu để highlight/trích đoạn và escape HTML khi render.
- Bắt buộc integration test thực tế trên Meilisearch thật: gõ không dấu khớp văn bản có dấu; highlight/trích đoạn giữ nguyên dấu; cảnh báo `content` không chứa ký tự sentinel của Meilisearch hoặc phải escape; chỉ nội dung Xuất bản được index; xuất bản/lưu trữ/xoá/sửa đều phản ánh đúng; rebuild bằng index tạm + `swap-indexes`; khi Meilisearch tắt, phần đọc vẫn chạy và tìm kiếm báo lỗi thân thiện.
- Đồng bộ một chiều bằng outbox trong MongoDB + worker có retry/backoff riêng; tìm kiếm tương tác dùng `DisableRetries()` + timeout ngắn để lỗi trả về nhanh.

## Considered Options

- **Giữ tự chuẩn hoá bỏ dấu trước khi index đúng câu chữ cũ của ADR 0002** — làm mất dấu trong kết quả/highlight, phải tự dựng snippet hoặc lưu thêm trường gốc; bị loại.
- **Tự chuẩn hoá nhưng index cả trường gốc và trường đã bỏ dấu** — trùng lặp việc Charabia đã làm, phức tạp highlight và tăng kích thước index; bị loại.
- **Không dùng Meilisearch, tìm trong MongoDB** — đã bị loại từ ADR 0002.

## Consequences

- Hành vi "gõ không dấu khớp có dấu" phụ thuộc vào Charabia của Meilisearch; integration test là lưới an toàn bắt buộc khi nâng cấp.
- Không có chế độ phân biệt dấu (vd. phân biệt `ma`/`mà`/`má`) — đánh đổi cố hữu đã chấp nhận ở ADR 0002; truy vấn chỉ xét giới hạn từ đầu theo mặc định của Meilisearch.
- Kết quả tìm kiếm cần trả kèm ngữ cảnh (Bộ, Hệ phái, Nhóm kinh, Nhãn số kinh, Phẩm/Tụng phẩm) lấy từ document/metadata, không chỉ dựa vào `_formatted`.
- Các điểm cần kiểm chứng thực tế trước khi chốt UI: `distinct` + `estimatedTotalHits`/payload khi bỏ `content` khỏi `attributesToRetrieve`; highlight/crop với trường vắng mặt ở một số loại tài liệu; `stopWords` để trống (chưa xác minh hành vi với tiếng Việt).
