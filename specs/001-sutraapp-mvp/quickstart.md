# Quickstart Validation Guide — SutraApp MVP giai đoạn 1

- **Ngày**: 2026-12-18
- **Mục đích**: hướng dẫn dựng, chạy và kiểm chứng end-to-end MVP. Đây là tài liệu validation/run guide, không chứa mã nguồn triển khai chi tiết (mã nguồn và task nằm ở giai đoạn `/speckit.tasks` + `/speckit.implement`).
- **Liên quan**: `spec.md`, `plan.md`, `data-model.md`, `contracts/openapi.yaml`, `contracts/error-catalog.md`, `contracts/import-format.md`, `contracts/interfaces.md`, `docs/design/DESIGN.md`.

## 1. Điều kiện tiên quyết

- Docker Engine/Desktop ≥ 24 và Docker Compose v2.
- (Tuỳ chọn khi phát triển ngoài container): Go ≥ 1.25, Node.js 24 LTS + npm, `make`, Playwright (cài browser bằng `npx playwright install`).
- Cổng local trống: `80`, `443` (hoặc đổi `HTTP_PORT`/`HTTPS_PORT` trong `.env`), `8025` (Mailpit UI) khi bật profile dev.
- Trình duyệt kiểm thử: Chrome/Edge/Firefox/Safari hiện đại (desktop) và Safari iOS/Chrome Android hoặc Playwright mobile emulation.

## 2. Cấu hình môi trường

Sao chép `.env.example` → `.env` và điền tối thiểu:

```dotenv
# Site & Caddy
SITE_ADDRESS=localhost
ALLOWED_ORIGINS=https://localhost
HTTP_PORT=80
HTTPS_PORT=443

# Ứng dụng
APP_BASE_URL=https://localhost
API_INTERNAL_URL=http://server:8080/api/v1
NEXT_PUBLIC_SITE_URL=https://localhost

# MongoDB (single-node replica set rs0)
MONGO_INITDB_ROOT_USERNAME=sutraapp
MONGO_INITDB_ROOT_PASSWORD=doi-mat-khau-manh
MONGO_DATABASE=sutraapp
MONGO_URI=mongodb://sutraapp:doi-mat-khau-manh@mongodb:27017/sutraapp?authSource=admin&replicaSet=rs0

# Meilisearch (pin v1.60.1)
MEILI_URL=http://meilisearch:7700
MEILI_MASTER_KEY=doi-mat-khau-meili-toi-thieu-16-byte
MEILI_INDEX=sutraapp

# Bảo mật & phiên
JWT_SECRET=chuoi-bi-mat-toi-thieu-32-byte-ngau-nhien
ACCESS_TOKEN_TTL=15m
REFRESH_TOKEN_TTL=720h
TRUSTED_PROXIES=172.16.0.0/12
COOKIE_SECURE=true

# SMTP / Mailer (dev dùng Mailpit)
MAILER_DRIVER=smtp
SMTP_HOST=mailpit
SMTP_PORT=1025
SMTP_USERNAME=
SMTP_PASSWORD=
SMTP_FROM=SutraApp <no-reply@sutraapp.local>
SMTP_TLS_MODE=none

# Google OAuth (tuỳ chọn khi test; có thể dùng mock trong e2e)
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
GOOGLE_REDIRECT_URL=https://localhost/api/v1/auth/google/callback

# Storage & upload
STORAGE_DRIVER=local
UPLOAD_DIR=/data/uploads
MAX_COVER_BYTES=5242880

# Seed
SEED_ADMIN_EMAIL=admin@sutraapp.local
SEED_ADMIN_PASSWORD=MatKhauAdmin123
SEED_SAMPLE_CONTENT=true

# Rate limit & AI (AI chỉ chuẩn bị interface, không bật tính năng)
RATE_LIMIT_ENABLED=true
AI_PROVIDER=mock
```

> `__Host-` cookie yêu cầu `Secure` + `Path=/` + không `Domain`; vì vậy dev dùng HTTPS local qua Caddy (`SITE_ADDRESS=localhost` với chứng chỉ nội bộ Caddy — tin chứng chỉ khi test hoặc dùng `NODE_EXTRA_CA_CERTS`/Playwright `ignoreHTTPSErrors: true` trong môi trường test). Không đặt `COOKIE_SECURE=false` ngoài trường hợp đặc biệt đã ghi nhận trong ADR 0009.

## 3. Dựng và chạy toàn bộ stack

```bash
cp .env.example .env
# sửa .env theo mục 2
docker compose up -d --build
docker compose ps                 # mongo healthy (replica set PRIMARY), meilisearch, server, web, caddy, mailpit
docker compose logs -f server     # xem migration/index init + seed + outbox worker
```

- **Khởi tạo MongoDB replica set**: service `mongodb-init` (hoặc entrypoint) chạy `rs.initiate()` idempotent; chờ `docker compose ps` báo `healthy`.
- **Seed**: container `server` khi khởi động lần đầu chạy seed idempotent: tạo Admin từ `SEED_ADMIN_EMAIL`/`SEED_ADMIN_PASSWORD` (không tạo trùng khi restart), seed nội dung mẫu tự soạn (3 Bộ: Kinh Đại thừa, Trung Bộ Kinh kèm cây Nhóm kinh 2 cấp, Tiểu Bộ Kinh; 3 Kinh mẫu; 2 Truyện mẫu; 3 Thần chú mẫu; Chủ đề/Tag mẫu; tất cả ghi rõ "Nội dung mẫu"). Có thể chạy lại chủ động:
  ```bash
  docker compose exec server /app/server seed
  ```
- **Truy cập**:
  - Web công khai: `https://localhost/`
  - API health: `https://localhost/api/v1/healthz`
  - Meilisearch (chỉ trong mạng Docker): `http://meilisearch:7700/health`
  - Mailpit UI (dev): `http://localhost:8025`
  - Admin: `https://localhost/admin` (đăng nhập bằng tài khoản seed)

### Chạy local không qua container (tuỳ chọn khi phát triển)

Từ thư mục gốc repo, một lệnh chạy cả API (cổng 8080) và web (cổng 3000):

```bash
node dev.mjs                 # server + web
node dev.mjs --with-infra    # bật thêm MongoDB, mongodb-init, Meilisearch, Mailpit bằng Docker Compose
```

- Cần Go 1.26+, Node.js 24+ và chạy `cd web && npm ci` một lần trước. Server chạy bằng `air` v1.67.4 (`server/.air.toml`): cài một lần bằng `go install github.com/air-verse/air@v1.67.4` rồi mở lại terminal.
- Script đợi `GET http://127.0.0.1:8080/api/v1/healthz` trả OK mới bật Next.js; đặt `API_INTERNAL_URL=http://127.0.0.1:8080/api/v1` cho web khi chạy local (không ghi đè biến môi trường bạn đã đặt sẵn) và tắt cả hai khi nhấn Ctrl+C.
- Hot reload: `web/` tự cập nhật qua Next.js; `server/` do `air` tự build lại và khởi động lại khi lưu file `.go` (lỗi build hiện trong log `[server]`, sửa xong tự chạy lại). Sửa `server/.env` hoặc `server/.air.toml` cần chạy lại `node dev.mjs`.
- Truy cập web tại `http://localhost:3000`; API health tại `http://localhost:8080/api/v1/healthz`.
- Chỉ chạy một bên: `node dev.mjs --server-only` hoặc `node dev.mjs --web-only`. Trên môi trường có `make`, lệnh `make dev` tương đương `node dev.mjs`.

## 4. Kiểm thử

| Lệnh (gợi ý Makefile) | Nội dung | Yêu cầu |
|---|---|---|
| `make lint` | `gofmt -l`, `go vet ./...`, ESLint, `tsc --noEmit` | Go 1.25, Node 24 |
| `make test-unit` | Go unit test (logic nhãn số phẩm/kinh, parser import, tính ngày/múi giờ, Bộ đếm, chunk/pagination helpers) | Không cần DB |
| `make test-integration` | Go integration test với MongoDB replica set thật + Meilisearch thật (Docker Compose test profile) | Docker |
| `make test-e2e` | Playwright e2e luồng chính (mobile + desktop, reduced-motion on/off) chạy trên stack `docker compose` đã seed | Docker, Playwright |
| `make test` | `test-unit` + `test-integration` | Docker |
| `make seed` | Chạy seed Admin + nội dung mẫu (idempotent) | Docker |
| `make backup` | Snapshot MongoDB (`mongodump` vào volume/backup dir) | Docker |

### Bộ kiểm thử integration bắt buộc (Go, với MongoDB thật + Meilisearch thật)

- **MongoDB**: replica set `rs0`; unique/partial index; ULID Đoạn ổn định khi sửa form (Đoạn cũ không còn → tombstone); Bộ đếm `$inc` đồng thời 200 request +1 không mất lượt; giới hạn 20 Tủ kinh khi tạo đồng thời; `phienBan` optimistic concurrency; TTL/herHan của token; neo mồ côi vẫn giữ.
- **Meilisearch v1.60.1**: `kinh phap hoa` (không dấu) khớp "Kinh Pháp Hoa"; highlight `_formatted` giữ dấu; chỉ nội dung `XuatBan` vào index; Xuất bản/Lưu trữ/Xuất bản lại/xoá phản ánh sau outbox worker; outbox retry khi Meili tạm tắt; rebuild + swap index; Meili tắt → API tìm kiếm trả `503 SEARCH_UNAVAILABLE` thông điệp tiếng Việt, API đọc vẫn 200.
- **Auth**: cookie `__Host-`; refresh rotation + reuse detection thu hồi family; grace window 2 tab; logout/đổi mật khẩu/khoá tài khoản có hiệu lực ở request kế tiếp; CSRF/Origin âm/dương; rate-limit; Google OAuth mock (state/nonce/aud/iss/email_verified; auto-link unverified → vô hiệu hoá mật khẩu + thu hồi phiên); verify/reset token một lần dùng; Mailpit/outbox gửi email.
- **Import**: preview JSON/Markdown (Kinh 3 mẫu, Truyện, Thần chú) + lỗi theo dòng; xung đột slug chọn cập nhật/bỏ qua/tạo mới; còn lỗi chặn → 0 bản ghi ghi; preview trả `phienBan`, commit lệch `expectedVersions` → `409 IMPORT_STALE_PREVIEW` không ghi gì; lỗi DB giữa chừng → `500 IMPORT_PARTIAL_FAILURE` kèm `daGhi`/`chuaGhi`, giữ bản ghi đã ghi; giới hạn 5 MB/1.000 bản ghi/FR-080.
- **Upload ảnh bìa**: ảnh < 64×64 hoặc hỏng → `400 VALIDATION_ERROR`; xoay theo EXIF; ảnh nhỏ hơn 1200×675 không bị phóng to; PNG/WebP trong suốt được làm phẳng nền trắng khi lưu JPEG; `413`/`415` cho quá dung lượng/định dạng.

### Playwright e2e tối thiểu (mobile 390×844 + desktop 1440×900; reduced-motion bật và tắt)

1. Trang chủ hiển thị Câu kinh mỗi ngày (cùng ngày `Asia/Ho_Chi_Minh` giống nhau cho hai phiên Khách) + các khối; CTA tạo tài khoản ẩn khi đăng nhập.
2. Thư viện Kinh: lọc Hệ phái/Tag; Bộ Đại thừa/Tiểu Bộ danh sách; Trung Bộ Kinh hiển thị cây Nhóm kinh 2 cấp → Kinh có Nhãn số kinh + Tên.
3. Trang đọc Kinh: 3 mẫu đầu đề (Đại thừa, Nam tông — Kinh rời có Tụng phẩm, Tiểu Bộ, và Kinh Toàn văn); Cuộn mặc định; bật Sách → nhớ khi tải lại; mobile 1 trang, desktop 2 trang; lật bằng phím/vuốt/nút; giữ Đoạn đầu tiên đang xem khi đổi cỡ chữ; hết mục con tự nối + URL đổi; cuối Kinh Toàn văn dừng + "Kinh kế tiếp"; deep link `#doan-<id>` đúng trang; trang chứa trọn Đoạn; chế độ Sách khi tắt JavaScript vẫn có toàn bộ nội dung trong HTML; `prefers-reduced-motion` không 3D.
4. Trang Truyện & Thần chú: bố cục đúng; Thần chú không có công tắc Sách; bộ đếm nhanh tăng và reset khi tải lại; liên kết Kinh liên quan ẩn khi Kinh Nháp/Lưu trữ.
5. Tìm kiếm: "kinh phap hoa" ra kết quả có dấu, 3 nhóm, bộ lọc; khi tắt Meilisearch → thông báo lỗi thân thiện, trang đọc vẫn mở.
6. Auth: đăng ký → nhận email trong Mailpit → xác minh (GET form, POST tiêu thụ) → đăng nhập; quên/đặt lại mật khẩu; Google mock; đổi mật khẩu thu hồi phiên khác; Admin khoá → phiên bị đẩy ra.
7. Cá nhân: Ưa thích; Tủ kinh tạo tối đa 20, thêm trùng không nhân đôi, xoá tủ giữ dữ liệu khác; Lịch tụng + Hôm nay + Bộ đếm Thần chú (+1 vượt Mục tiêu 120/108, tự Hoàn thành, Đánh dấu đã tụng xong, Đặt lại chỉ có trên Thần chú); mục Kinh đánh dấu/bỏ đánh dấu Hoàn thành thủ công, không có Đặt lại; Tiến độ đọc — xoá mục con/Đoạn đã lưu → `/kinh/{slug}` mở mục con đầu tiên còn hiệu lực; Highlight toggle; Ghi chú 1/Đoạn; xoá Đoạn → nhãn "đoạn không còn trong nội dung".
8. Admin: tạo Bộ/Nhóm kinh/Kinh 3 mẫu với preview; xuất bản → tìm kiếm + công khai + sitemap trong ≤10 giây; Lưu trữ → gỡ khỏi tìm kiếm/công khai/sitemap, mục trong Ưa thích/Tủ kinh có nhãn "không còn công khai", Lịch tụng không sinh mục Hôm nay; import preview/commit xung đột, stale preview → 409, lỗi giữa chừng → báo cáo đã ghi/chưa ghi; upload ảnh EXIF/alpha/ảnh nhỏ; Người dùng khoá/mở/đổi vai trò + chặn hạ Admin cuối; Tổng quan số liệu khớp.
9. Giao diện & khả dụng: Sáng/Tối/Hệ thống không nháy theme; công tắc "Giảm trong suốt" tắt blur còn nền đục; focus ring; bàn phím; tương phản token; ảnh bìa mặc định theo Bộ/Chủ đề/Loại chú; ảnh OG 1200×630/metadata/JSON-LD (`Book`/`CreativeWork` đủ trường bắt buộc)/sitemap ≤10 giây/robots.

## 5. Kịch bản kiểm chứng end-to-end thủ công

1. **Chuẩn bị**: `docker compose up -d --build`, chờ healthy, mở `https://localhost`.
2. **Khách đọc & tìm**: mở Trang chủ → thấy Câu kinh mỗi ngày; vào Thư viện Kinh → Trung Bộ Kinh → cây Nhóm kinh → mở một Kinh; kiểm tra đầu đề, chuyển Sách/Cuộn, lật trang, đổi cỡ chữ; tìm "kinh phap hoa" ra kết quả có dấu; bấm kết quả mở đúng Đoạn.
3. **Admin xuất bản**: đăng nhập `admin@sutraapp.local` → `/admin` → sửa một Kinh (thêm 1 Phẩm, nội dung) → xem trước → Xuất bản → chờ ≤10 giây → tìm kiếm công khai thấy nội dung mới.
4. **Tài khoản**: đăng ký email mới → thấy banner nhắc xác minh (vẫn đăng nhập được) → mở Mailpit lấy link xác minh → xác minh thành công → đăng xuất/đăng nhập lại.
5. **Tu học cá nhân**: tạo Tủ kinh, thêm Kinh/Truyện/Thần chú; tạo Lịch tụng cho một Thần chú (Mục tiêu 108) → Hôm nay → bấm +1 tới 120/108 → Hoàn thành tự động → Đặt lại → về 0 chưa Hoàn thành → Đánh dấu đã tụng xong → 108/108 Hoàn thành; kiểm tra mục Kinh chỉ đánh dấu/bỏ đánh dấu thủ công, không có nút Đặt lại.
6. **Neo & Lưu trữ**: tạo Highlight/Ghi chú trên một Đoạn → Admin xoá Đoạn đó → mục Highlight/Ghi chú vẫn còn kèm "đoạn không còn trong nội dung"; Admin chuyển Kinh đang có trong Tủ kinh sang Lưu trữ → mục trong Tủ kinh có nhãn "không còn công khai" và không mở đọc được; Lịch tụng của Kinh đó không sinh mục trong Hôm nay.
7. **Import**: tải tệp JSON mẫu (Kinh có `mucCons` + Đoạn ID) → xem trước lỗi/xung đột slug → chọn cập nhật/bỏ qua/tạo mới → ghi → nội dung ở Nháp; sửa tệp có lỗi → preview liệt kê lỗi, không cho ghi.
8. **Giao diện**: bật Sáng/Tối/Hệ thống (không nhấp nháy), bật "Giảm trong suốt" (blur tắt, nền đục), bật `prefers-reduced-motion` (lật trang tức thì/trượt nhẹ), zoom 200%/cỡ chữ đọc 30px không cuộn ngang.

## 6. Kiểm tra vận hành & khắc phục nhanh

- `docker compose ps` mọi service healthy; `docker compose logs server` không có lỗi kết nối Mongo/Meili.
- Nếu MongoDB báo `not primary`: chạy `docker compose exec mongodb mongosh --eval "rs.status()"`; kiểm tra `mongodb-init` đã chạy `rs.initiate()`.
- Nếu tìm kiếm trống: kiểm tra `MEILI_MASTER_KEY` khớp giữa server/meilisearch, outbox còn `ChoXuLy` không (`docker compose exec mongodb mongosh ...`); operator chạy `docker compose exec server /app/server reindex` (index tạm + swap, file lock; lỗi giữa chừng giữ index cũ, xoá index tạm).
- Nếu cookie không được đặt: kiểm tra đang truy cập qua HTTPS (`SITE_ADDRESS=localhost`), không có `Domain`, `Path=/`, tiền tố `__Host-`.
- Nếu email không tới: mở Mailpit `http://localhost:8025`; kiểm tra outbox trạng thái `Loi` + `loiCuoi`.
- Nếu trang đọc hiển thị lỗi hydration trên Safari: kiểm tra `suppressHydrationWarning` trên `<html>`, script theme chạy trong `<head>`, các trạng thái `localStorage` chỉ đọc sau mount (hoặc đặt thuộc tính trên `<html>` bằng script inline).
