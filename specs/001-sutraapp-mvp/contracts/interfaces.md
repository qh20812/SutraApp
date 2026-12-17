# Contract — Go interfaces & thiết kế pipeline AI (giai đoạn 2)

- **Ngày**: 2026-12-18
- **Căn cứ**: constitution, ADR 0007, ADR 0002/0008, `docs/research/04-glass-ios-css.md`, `docs/research/01-meilisearch-tieng-viet.md`.
- **Phạm vi**: hợp đồng nội bộ giữa các tầng trong `server/` (Go). Không phải API công khai. Các interface được khai báo trong gói `internal/` tương ứng; chỉ `AIProvider` là chuẩn bị sẵn cho giai đoạn 2, **không** gắn route hay UI trong MVP.

## 1. `Storage` — lưu trữ tệp tải lên

Gói gợi ý: `server/internal/storage`.

```go
type StoredFile struct {
    Key         string // khóa nội bộ, ví dụ "anh-bia/01JQ....jpg"
    URL         string // URL công khai, ví dụ "/media/anh-bia/01JQ....jpg"
    ContentType string
    Size        int64
}

type Storage interface {
    // Save lưu luồng dữ liệu tại key (hoặc sinh key nếu rỗng) và trả thông tin tệp.
    Save(ctx context.Context, key string, r io.Reader, contentType string, size int64) (StoredFile, error)
    // Delete xoá tệp theo key; không lỗi nếu tệp không tồn tại.
    Delete(ctx context.Context, key string) error
    // PublicURL trả URL công khai cho key.
    PublicURL(key string) string
}
```

- **MVP**: `LocalStorage` ghi vào thư mục `UPLOAD_DIR` (mặc định `/data/uploads` trong container, mount volume `uploads`); Caddy phục vụ `/media/*` từ cùng volume (read-only) hoặc Go phục vụ qua route nội bộ; URL công khai `/media/<key>`. Kiểm tra tên tệp, chặn path traversal; key do server sinh (ULID + đuôi hợp lệ), không dùng tên gốc từ client làm đường dẫn.
- **Tương lai**: `S3Storage` cùng interface (bucket + CDN/domain); đổi bằng biến môi trường `STORAGE_DRIVER=local|s3`.
- **Upload ảnh bìa** (tầng HTTP): nhận multipart ≤ 5 MB, chỉ JPEG/PNG/WebP (decode thực tế bằng `image/jpeg`, `image/png`, `golang.org/x/image/webp`; không tin header), chuẩn hoá hướng theo EXIF trước khi cắt, từ chối ảnh hỏng hoặc `< 64×64`, cắt giữa 16:9, **không phóng to** ảnh nhỏ hơn 1200×675, resize tối đa 1200×675 (thư viện `github.com/disintegration/imaging`), làm phẳng alpha lên nền trắng `#FFFFFF`, mã hoá lại JPEG chất lượng 85, lưu `Storage` với tên `<ULID>.jpg`, trả `{url, width, height}`.

## 2. `Mailer` — gửi email giao dịch

Gói gợi ý: `server/internal/mailer`.

```go
type Message struct {
    To      []string
    Subject string
    Text    string // nội dung thuần
    HTML    string // nội dung HTML đã render từ html/template
    ReplyTo string
}

type Mailer interface {
    Send(ctx context.Context, msg Message) error
}
```

- **MVP**: `SMTPMailer` dùng `github.com/wneessen/go-mail` với cấu hình từ env (`SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM`, `SMTP_TLS_MODE`, `SMTP_TIMEOUT`); dev trỏ tới Mailpit (`mailpit:1025`, `SMTP_TLS_MODE=none`); production dùng nhà cung cấp SMTP (Resend/SES/SendGrid) qua cùng biến môi trường. `LogMailer`/`NoopMailer` cho unit test.
- **Outbox**: API không gọi `Mailer.Send` trực tiếp trong request nghiệp vụ; API ghi `outbox` (`loai=Email`) trong cùng giao dịch/ghi với thay đổi; worker nền dùng `Mailer.Send`. Worker với email xác minh/đặt lại mật khẩu sinh raw token 32 byte, lưu SHA-256 + hạn dùng vào `token_xac_thuc` rồi mới gửi; không ghi raw token vào DB/log. Retry/backoff tối đa cấu hình; hết lượt → `trangThai=Loi`, giữ `loiCuoi` để vận hành xem.
- **Template**: `html/template` + bản text; tiếng Việt; liên kết dùng `APP_BASE_URL`; không chèn dữ liệu người dùng chưa escape; tiêu đề không chứa ký tự xuống dòng.

## 3. `AIProvider` — chuẩn bị giai đoạn 2 (KHÔNG dùng trong MVP)

Gói: `server/internal/ai`; chỉ compile interface + `MockProvider` cho test/compile; **không** đăng ký route, không gọi mạng, không thêm UI/nút nổi Hỏi SutraApp trong MVP. Trang `/hoi-dap` là placeholder tĩnh.

```go
type GenerateRequest struct {
    System      string
    Messages    []ChatMessage
    Temperature float64
    MaxTokens   int
    // Metadata phục vụ log/kiểm soát chi phí, không chứa dữ liệu cá nhân người dùng.
}

type GenerateResponse struct {
    Text       string
    Citations  []Citation // Đoạn nguồn mà câu trả lời phải trích dẫn
    Usage      Usage
    Model      string
}

type EmbedRequest struct {
    Inputs []string // các Đoạn đã lược Markdown, chỉ nội dung Xuất bản
    Model  string
}

type EmbedResponse struct {
    Vectors [][]float32
    Model   string
    Usage   Usage
}

type AIProvider interface {
    Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error)
    Embed(ctx context.Context, req EmbedRequest) (EmbedResponse, error)
}
```

- **MVP**: `MockProvider` trả dữ liệu giả lập cố định; không cấu hình API key thật trong CI; không lưu lịch sử hội thoại vào DB.
- **Thiết kế pipeline embedding giai đoạn 2** (chỉ ghi nhận, chưa triển khai):
  1. Collection `doan_embedding` (chưa tạo ở MVP): `_id`, `doanId` (ULID, unique), `model`, `vector` (`float32[]`/BSON binary), `updatedAt`, metadata nguồn (loại nội dung, parentId, slug, mục con).
  2. Nguồn dữ liệu: chỉ Đoạn/Thần chú của nội dung **Xuất bản** (sau khi lược Markdown nhẹ, chunk theo Đoạn; Thần chú một document). Không lấy Nháp/Lưu trữ/Ghi chú/Tiến độ đọc/Tủ kinh/dữ liệu cá nhân.
  3. Đồng bộ: thêm `loaiOutbox = Embedding` (hoặc worker riêng đọc outbox `TimKiem` khi bật cờ giai đoạn 2); Upsert khi Xuất bản/sửa, Delete khi Lưu trữ/xoá; retry/backoff như worker hiện tại; đổi model embedding → job re-embed toàn bộ.
  4. Truy hồi: top-k Đoạn theo cosine similarity (tính trong Go khi corpus nhỏ–vừa; Phase 2 mới cân nhắc vector index) + lọc theo Hệ phái/bộ lọc; chuyển Đoạn + metadata cho `Generate` để trả lời có trích dẫn tới `href` deep link và ghi chú "do AI tạo, có thể sai sót, đối chiếu nguyên văn".
  5. Kiểm soát: hạn mức theo Khách/Người dùng (gợi ý 5–10 câu/ngày/IP cho Khách, 50–100 câu/ngày cho Người dùng), cache câu hỏi phổ biến, log lỗi không chứa dữ liệu cá nhân, từ chối ngoài phạm vi/không có trích dẫn hợp lệ; trung lập Hệ phái; không dịch Kinh/không tạo lời Phật/Thần chú mới.

## 4. Hợp đồng nội bộ khác (tóm tắt)

- **`internal/search`**: `Searcher.Search(ctx, SearchRequest) (SearchResult, error)` (timeout ngắn, `DisableRetries`, ánh xạ lỗi → `ErrSearchUnavailable`); `Syncer.ProcessOutbox(ctx)` (worker lease, batch upsert/delete); `Rebuilder.Rebuild(ctx)` (index tạm + swap).
- **`internal/auth`**: `TokenIssuer`/`SessionStore` cho access JWT + refresh rotation; `OAuthClient` (Google authorize URL + code exchange + xác minh ID token); `OneTimeTokenService` (sinh/tiêu thụ token xác minh/đặt lại).
- **`internal/content`**: service cho Bộ/Nhóm kinh/Kinh/mục con/Đoạn/Truyện/Chủ đề/Thần chú/Tag; mọi thay đổi nội dung/trạng thái ghi outbox trong cùng transaction/ghi; hàm render/nhãn đầu đề (ba mẫu) dùng chung logic với preview admin.
- **`internal/personal`**: Ưa thích, Tủ kinh, Lịch tụng/Hôm nay (Bộ đếm `$inc` atomic), Tiến độ đọc, Highlight, Ghi chú.
- **`internal/importer`**: parser JSON/Markdown, validation, preview report, commit với `resolutions`.
