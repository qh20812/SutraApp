---
Status: accepted
---

# MongoDB chạy single-node replica set trong Docker Compose

Theo `docs/research/05-mongodb-schema-index.md`, MongoDB standalone không hỗ trợ transaction, retryable writes hay change streams. SutraApp cần nhất quán cho các thao tác nhiều document ngắn (tạo Người dùng + phiên, giới hạn 20 Tủ kinh, lưu Lịch tụng + thay đổi thứ tự/kéo thả Phẩm, import có kiểm soát) và có thể cần change streams về sau. Dự án quyết định chạy MongoDB trong Docker Compose dưới dạng **single-node replica set** (`--replSet rs0` + lệnh `rs.initiate()` idempotent khi khởi động) và **backup/snapshot định kỳ** vì replica set một node không có failover.

Kèm theo các nguyên tắc dữ liệu đã được nghiên cứu để `/speckit.plan` áp dụng:

- Tách collection cho Đoạn và mục con (Phẩm/Tụng phẩm/Toàn văn), không nhúng mảng lớn vào Kinh/Truyện/người dùng; không nhúng danh sách Ưa thích, Highlight, Ghi chú, phiên, token vào document người dùng.
- Xoá mềm dùng cờ boolean `daXoa: false` luôn hiện diện để partial unique index hoạt động (`partialFilterExpression` không hỗ trợ `$exists: false`); trường tùy chọn như `googleId` dùng partial index `{ googleId: { $type: "string" } }`.
- Đoạn dùng `_id` là chuỗi ULID ổn định; xoá Đoạn dùng tombstone (`daXoa: true`, `deletedAt`) để Highlight/Ghi chú/Tiến độ đọc nhận biết đoạn mồ côi; import/export mang `id` tường minh, fallback khớp theo nội dung thay vì vị trí thuần.
- Bộ đếm Thần chú tăng bằng `findOneAndUpdate` upsert + `$inc` trên document `(lichTungId, ngay)` có unique index (retry khi đụng unique), không cần transaction. Transaction chỉ dùng cho thao tác nhiều document ngắn (mặc định dưới 60 giây), không gói import hàng loạt vào một transaction lớn.
- TTL index chỉ dọn rác nền (khoảng 60 giây/lần) nên code vẫn phải kiểm tra hạn dùng của token/phiên.
- Luôn kèm `daXoa: false` trong truy vấn đọc để dùng partial index; Admin sửa/kéo thả dùng optimistic concurrency (trường phiên bản).
- Đồng bộ Meilisearch dùng outbox trong MongoDB + worker retry/backoff; id document Meilisearch chỉ gồm chữ/số/`-`/`_`, trùng id thì ghi đè, một id sai làm lỗi cả batch nên phải kiểm soát trước khi gửi.

## Considered Options

- **Giữ standalone, tránh transaction (cập nhật nguyên tử từng document + bù trừ)** — đơn giản hơn khi dev nhưng các thao tác nhiều document dễ sinh dữ liệu lệch khi lỗi giữa chừng; bị loại.
- **Dùng MongoDB Atlas (replica set sẵn)** — không hợp hướng self-host Docker Compose đã chốt, phụ thuộc cloud/chi phí; bị loại.

## Consequences

- Dev/prod cần bước khởi tạo replica set idempotent (healthcheck chờ PRIMARY), volume bền cho dữ liệu, lịch backup/snapshot định kỳ và tài liệu khôi phục; single-node replica set không chịu được lỗi ổ đĩa/node.
- Transaction làm tăng yêu cầu tài nguyên nhẹ và cần xử lý `TransientTransactionError`/`UnknownTransactionCommitResult` khi retry; các thao tác đọc/ghi đơn document vẫn ưu tiên nguyên tử một lệnh.
- Integration test phải chạy trên MongoDB replica set thật (không phải mock/standalone) để kiểm cả transaction, unique/partial index, TTL và đồng bộ Meilisearch.
- Một số chi tiết còn lại sẽ chốt trong `/speckit.plan`: chính sách slug xoá mềm có được tái sử dụng không, có lưu mirror `trangThai` trên Đoạn không, quy ước `cacThu` 1..7, kiểm tra kích thước corpus thực tế khi import.
