# Error catalog & quy ước API — SutraApp MVP

- **Ngày**: 2026-12-18
- **Phạm vi**: toàn bộ REST API `/api/v1` của Go Gin; Next.js chỉ hiển thị thông điệp tiếng Việt thân thiện từ `error.message` hoặc thông điệp mặc định theo `error.code`.
- **Định dạng lỗi (mọi response lỗi)**:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Dữ liệu không hợp lệ.",
    "details": [
      { "field": "email", "code": "INVALID_EMAIL", "message": "Email không hợp lệ." }
    ],
    "requestId": "req_01J..."
  }
}
```

- `message` luôn bằng tiếng Việt, không lộ stack trace/SQL/chi tiết hạ tầng. `details` chỉ có khi lỗi theo trường/dòng (validation, import). `requestId` lấy từ header `X-Request-ID` (middleware sinh nếu thiếu) để đối chiếu log.
- **Thành công**: `200`/`201` với JSON (hoặc `204` khi không có body); upload ảnh trả `201 { url, width, height }`. Không bọc thêm `data` ngoài schema từng endpoint.

## 1. Bảng mã lỗi HTTP

| HTTP | `error.code` | Khi nào | Ghi chú cho UI |
|---|---|---|---|
| 400 | `VALIDATION_ERROR` | Request sai định dạng/thiếu trường/sai enum/ghi đè giới hạn; ảnh hỏng hoặc nhỏ hơn 64×64; thao tác Bộ đếm sai loại mục (ví dụ `Tang`/`DatLai` trên Kinh, `BoDanhDau` trên Thần chú) | Hiển thị `details` cạnh field; `message` chung nếu không có details |
| 400 | `INVALID_TOKEN` | Token xác minh email/đặt lại mật khẩu sai, hết hạn hoặc đã dùng | Hiện thông báo riêng + nút "Gửi lại email xác minh"/"Yêu cầu liên kết mới" |
| 400 | `INVALID_OAUTH_STATE` | `state`/`nonce`/PKCE cookie Google thiếu, hết hạn hoặc không khớp | Chuyển về `/dang-nhap?error=google_state` kèm thông báo thử lại |
| 401 | `UNAUTHENTICATED` | Thiếu access token hợp lệ, hết hạn, phiên bị thu hồi | Client gọi single-flight `/auth/refresh` rồi thử lại; nếu vẫn lỗi → nhắc đăng nhập |
| 401 | `INVALID_CREDENTIALS` | Sai email hoặc mật khẩu | Thông báo chung "Email hoặc mật khẩu không đúng." |
| 401 | `REFRESH_REUSE_DETECTED` | Refresh token cũ bị dùng lại; hệ thống đã thu hồi cả họ phiên | Xoá trạng thái đăng nhập cục bộ, chuyển tới đăng nhập kèm thông báo phiên hết hạn |
| 403 | `ACCOUNT_LOCKED` | Người dùng bị Admin khoá (khi đăng nhập/làm mới phiên) | "Tài khoản của bạn đã bị tạm khoá. Vui lòng liên hệ quản trị viên." |
| 403 | `FORBIDDEN` | Người dùng/Khách truy cập tài nguyên chỉ Admin hoặc thao tác không được phép | Trang 403 thân thiện hoặc chuyển hướng |
| 404 | `NOT_FOUND` | Không tìm thấy tài nguyên hoặc nội dung không công khai với người đọc | Trang 404 thân thiện; không phân biệt Nháp/Lưu trữ/xoá với người đọc |
| 405 | `METHOD_NOT_ALLOWED` | Sai HTTP method | — |
| 409 | `SLUG_TAKEN` | Slug trùng trong phạm vi cùng loại (hoặc cùng Bộ với Nhóm kinh) | Báo lỗi cạnh field slug |
| 409 | `CONFLICT` | Xung đột phiên bản ghi (`phienBan` optimistic concurrency), trùng dữ liệu duy nhất khác | Tải lại form/tài nguyên trước khi lưu lại |
| 409 | `LAST_ADMIN_PROTECTED` | Thao tác khoá/hạ quyền sẽ khiến không còn Admin hoạt động | Thông báo rõ trong modal/ toast |
| 409 | `IN_USE` | Xoá Chủ đề/Tag/Bộ/Nhóm kinh khi còn nội dung tham chiếu | Nêu số lượng tham chiếu và hướng dẫn xử lý |
| 409 | `GOOGLE_ACCOUNT_CONFLICT` | Tài khoản đã liên kết `googleId` khác | "Email này đã được liên kết với một tài khoản Google khác." |
| 409 | `IMPORT_CONFLICT_UNRESOLVED` | Commit import còn xung đột slug chưa có quyết định | Quay lại bước xem trước, đánh dấu các dòng còn xung đột |
| 409 | `IMPORT_STALE_PREVIEW` | Bản ghi đích đã bị sửa/xoá kể từ lúc xem trước (thiếu hoặc lệch `expectedVersions`/`phienBan`) | Yêu cầu xem trước lại tệp; không có bản ghi nào bị ghi |
| 413 | `PAYLOAD_TOO_LARGE` | Ảnh > 5 MB, tệp import > 5 MB, body vượt giới hạn | Thông báo giới hạn cụ thể |
| 415 | `UNSUPPORTED_MEDIA_TYPE` | Ảnh không phải JPEG/PNG/WebP (hoặc SVG/GIF); tệp import không phải JSON/Markdown | Báo định dạng được nhận |
| 422 | `CONTENT_LIMIT_EXCEEDED` | Vượt giới hạn nội dung: > 500 Phẩm/Tụng phẩm/Kinh, > 5.000 Đoạn/mục con, > 20.000 ký tự/Đoạn hoặc trường Thần chú, Truyện > 500 Đoạn/200.000 ký tự | Báo field/mục vượt giới hạn; không ghi dữ liệu |
| 422 | `LIMIT_EXCEEDED` | > 20 Tủ kinh/Người dùng, tên tủ > 50 ký tự (validate cùng `VALIDATION_ERROR` nếu là input) | Thông báo giới hạn tương ứng |
| 422 | `IMPORT_VALIDATION_FAILED` | Commit/preview phát hiện lỗi dữ liệu chặn (cấu trúc, enum, thiếu trường, slug sai, tham chiếu không hợp lệ) | Hiển thị bảng lỗi theo dòng/field; không ghi bản ghi nào |
| 429 | `RATE_LIMITED` | Vượt giới hạn tần suất (đăng nhập, quên mật khẩu, xác minh/gửi lại email, thao tác nhạy cảm) | Hiển thị thời gian chờ từ header `Retry-After` |
| 503 | `SEARCH_UNAVAILABLE` | Meilisearch lỗi/timeout/không khả dụng | Hiện khung lỗi tìm kiếm thân thiện; phần đọc vẫn hoạt động |
| 503 | `SERVICE_UNAVAILABLE` | Thành phần phụ thuộc tạm thời không khả dụng (ví dụ MongoDB mất kết nối) | Trang lỗi thân thiện + thử lại |
| 500 | `IMPORT_PARTIAL_FAILURE` | Lỗi hệ thống giữa chừng khi commit import (ví dụ DB lỗi sau khi đã ghi một số bản ghi) | Dừng ghi, hiển thị báo cáo `details` gồm bản ghi `daGhi`/`chuaGhi`; giữ nguyên bản ghi đã ghi; yêu cầu xem trước lại phần còn lại hoặc bỏ qua bản ghi đã ghi trước khi chạy tiếp |
| 500 | `INTERNAL_ERROR` | Lỗi không mong đợi | Thông báo chung + `requestId` để hỗ trợ |

## 2. Quy ước xác thực, CSRF & rate-limit

- **Cookie**:
  - `__Host-sutraapp-access`: JWT access token, `Max-Age=900` (15 phút), `Path=/`, `Secure`, `HttpOnly`, `SameSite=Lax`.
  - `__Host-sutraapp-refresh`: refresh token (32 byte base64url), `Max-Age=2592000` (30 ngày), cùng thuộc tính.
  - Cookie tạm OAuth: `__Host-sutraapp-oauth-state` (HTTP-only, `Max-Age=600`), chứa state + nonce + code_verifier đã ký/mã hoá hoặc id phiên ngắn hạn.
  - Xoá cookie: `Set-Cookie` cùng tên/thuộc tính với `Max-Age=0` và giá trị rỗng, trả kèm response `200`.
- **CSRF/Origin**: mọi request `POST/PUT/PATCH/DELETE` (trừ callback Google là điều hướng trình duyệt được kiểm state) phải:
  1. Có `Origin` (hoặc `Referer`) thuộc danh sách `ALLOWED_ORIGINS` (mặc định `https://${SITE_ADDRESS}` + `http://localhost:*` ở dev), hoặc `Sec-Fetch-Site: same-origin`.
  2. Có `Content-Type: application/json` (hoặc multipart cho upload/import) — form cross-site đơn giản bị từ chối; client gửi header `X-Requested-With: sutraapp-web`.
  3. Với request có cookie xác thực, middleware kiểm tra thêm header trên trước khi xử lý; sai → `403 FORBIDDEN`.
- **Rate limit** (mặc định cấu hình qua env, trả `429` + `Retry-After`):
  - `POST /auth/login`: 10 lần/15 phút/IP + 5 lần/15 phút/email (đếm cả thất bại).
  - `POST /auth/register`: 5 lần/giờ/IP.
  - `POST /auth/forgot-password`: 3 lần/giờ/email + 10 lần/giờ/IP.
  - `POST /auth/verify-email`, `POST /auth/verify-email/resend`: 10 lần/giờ/IP + 5 lần/giờ/tài khoản.
  - `POST /auth/refresh`: 60 lần/giờ/IP (bảo vệ brute force; lỗi reuse xử lý riêng).
  - `PATCH /me/profile`, `POST /me/change-password`: 20 lần/giờ/tài khoản.
  - Các API đọc công khai: 300 request/phút/IP (nới lỏng cho SSR/Next gọi nội bộ — request nội bộ từ mạng Docker được miễn hoặc hạn mức riêng theo `X-Internal-Token` không bắt buộc; đơn giản: rate-limit theo IP thực sau khi tin proxy).
- **Phân quyền**:

| Nhóm endpoint | Khách | Người dùng | Admin |
|---|---|---|---|
| `GET /home`, `/bo*`, `/kinh*`, `/truyen*`, `/than-chu*`, `/tim-kiem` | Có | Có | Có |
| `POST /auth/*`, `GET /auth/google*` | Có | Có (trừ khi đã đăng nhập) | Có |
| `/me/*` | Không (401) | Có (chỉ dữ liệu của mình) | Có (dữ liệu của mình) |
| `/admin/*` | Không (401/403) | Không (403) | Có |

- **ID nội dung công khai**: API công khai trả `id` (ObjectId hex) cho Kinh/Truyện/Thần chú, `mucCon.id`, `doan.id` (ULID) để client gọi các API `/me/*` và dựng anchor `#doan-<id>`.

## 3. Quy ước validation & giới hạn đầu vào

- Email: trim + lowercase, định dạng hợp lệ, ≤ 254 ký tự. Mật khẩu: 8–128 ký tự, có ít nhất 1 chữ cái và 1 chữ số, không nằm trong danh sách mật khẩu phổ biến (danh sách nhúng trong server, ví dụ top 10k mật khẩu phổ biến/tiếng Việt + phổ thông).
- Slug: `^[a-z0-9]+(?:-[a-z0-9]+)*$`, ≤ 100 ký tự; tự sinh từ tên (bỏ dấu tiếng Việt, `đ`→`d`, chữ thường, thay ký tự không hợp lệ bằng `-`, gộp `-`, cắt còn ≤ 100) nếu Admin không nhập; nếu trùng tự thêm hậu tố `-2`, `-3`... hoặc báo `SLUG_TAKEN` khi Admin chủ động nhập slug.
- `ten` tủ: trim, 1–50 ký tự sau khi trim; cho phép chữ, số, khoảng trắng và dấu câu thông dụng tiếng Việt; từ chối ký tự điều khiển; không cần duy nhất.
- Đoạn: `noiDung` ≤ 20.000 ký tự, tách Đoạn theo dòng trống (`\n\s*\n`); loại bỏ HTML tự do (chỉ chấp nhận Markdown nhẹ: `**đậm**`, `*nghiêng*`, `> trích dẫn`; escape mọi thẻ HTML khi render).
- Ngày: `ngayBatDau`/`ngay` dạng `YYYY-MM-DD`; `cacThu` là mảng số nguyên không trùng trong `1..7` (1 = Thứ Hai … 7 = Chủ Nhật theo ISO-8601); `chuKy.loai = CacThu` bắt buộc `cacThu.length >= 1`.
- `mucTieu`, `soLanGoiY`: số nguyên ≥ 1, ≤ 100.000.
- Ảnh bìa: multipart field `file`; nhận JPEG/PNG/WebP, ≤ 5 MB; server decode kiểm tra thực sự là ảnh (không tin Content-Type), chuẩn hoá hướng theo EXIF trước khi cắt, từ chối ảnh hỏng hoặc nhỏ hơn 64×64, cắt giữa 16:9, **không phóng to** ảnh nhỏ hơn 1200×675 (resize tối đa 1200×675), làm phẳng kênh trong suốt lên nền trắng `#FFFFFF`, mã hoá lại JPEG chất lượng 85, lưu qua `Storage`, trả URL `/media/anh-bia/<ULID>.jpg` kèm `width`, `height`. Ảnh OG 1200×630 sinh động phía Next.js bằng `next/og` (hoặc lưu khi upload nếu tiện); ảnh mặc định theo Bộ/Chủ đề/Loại chú là tệp tĩnh trong `web/public/images/defaults/`.
- Import: xem `contracts/import-format.md` (≤ 5 MB, ≤ 1.000 bản ghi/tệp).
- Tủ kinh: tối đa 20 tủ/Người dùng (áp dụng cả khi tạo đồng thời bằng unique slot `viTri` 1..20 + kiểm tra transaction/unique; khi xoá mềm giải phóng slot hoặc giữ slot? Chọn: giải phóng `viTri = null`/bỏ trường khi xoá mềm để tạo tủ mới dùng lại slot; lịch sử không cần giữ slot).
