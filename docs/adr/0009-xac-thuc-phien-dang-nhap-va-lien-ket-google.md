---
Status: accepted
---

# Xác thực, phiên đăng nhập và liên kết tài khoản Google

Chốt chi tiết kỹ thuật cho các quyết định xác thực đã có (Khách đọc tự do; đăng ký email + mật khẩu hoặc Google OAuth; xác minh email; quên/đặt lại mật khẩu; access token 15 phút + refresh token 30 ngày xoay vòng lưu hash, thu hồi khi đăng xuất/đổi mật khẩu; vai trò Admin/Người dùng; hồ sơ có múi giờ mặc định Asia/Ho_Chi_Minh), dựa trên `docs/research/02-xac-thuc-nextjs-go-gin.md` và `docs/research/06-google-oauth-smtp-go.md`:

- **Cookie phiên**: cả access token và refresh token dùng tiền tố `__Host-` (`Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/`, không `Domain`); không lưu token trong localStorage. Đăng xuất xoá cả hai cookie bằng `Max-Age=0` với đúng thuộc tính. Vì `__Host-` buộc `Path=/`, refresh cookie không giới hạn được theo path — chấp nhận vì `Path` không phải ranh giới bảo mật.
- **Nơi xử lý refresh**: chỉ Go thực hiện refresh trên phản hồi trực tiếp của `/api/v1/auth/refresh` (và các endpoint auth liên quan) để `Set-Cookie` mới tới được trình duyệt. Next.js SSR chỉ đọc access cookie và gọi Go nội bộ; không tự refresh trong Server Components, không đặt logic refresh trong middleware/proxy hay BFF. Client nhiều tab dùng single-flight (Web Locks/BroadcastChannel) và grace window ngắn; phát hiện refresh token bị dùng lại thì thu hồi cả họ token.
- **Access token**: JWT ký bằng `golang-jwt/jwt/v5` (kiểm tra chặt danh sách thuật toán cho phép, bắt buộc `exp`, có `leeway` hợp lý), claims tối thiểu `sub`, `role`, `sid`, `iat`, `exp`. Mỗi request xác thực kiểm thêm phiên `sid` còn hiệu lực và chưa bị thu hồi để đăng xuất/đổi mật khẩu/khoá tài khoản có hiệu lực ngay.
- **Refresh token**: chuỗi ngẫu nhiên 32 byte từ `crypto/rand`, DB chỉ lưu hash SHA-256 (không cần Argon2/bcrypt vì là verifier entropy cao), kèm họ token (family), thời điểm hết hạn, trạng thái thu hồi. Đăng xuất thu hồi phiên hiện tại; đổi mật khẩu thu hồi mọi phiên khác; tài khoản bị Admin khoá bị chặn ở mọi luồng cấp phiên/refresh.
- **CSRF & biên giới**: `SameSite=Lax` chỉ là defense-in-depth; với mọi request thay đổi trạng thái phải kiểm `Origin`/`Referer` (hoặc `Sec-Fetch-Site`), yêu cầu JSON/custom header và có rate-limit theo tài khoản/IP. Không cần CORS vì cùng origin qua Caddy. Gin phải đặt `SetTrustedProxies` đúng dải mạng Caddy để `ClientIP()` không bị giả qua `X-Forwarded-For`.
- **Google OAuth**: Authorization Code + PKCE `S256` + `state` một lần (lưu cookie `HttpOnly` ngắn hạn) + `nonce`; scope tối thiểu `openid email profile`; không lưu token Google. Xác minh ID token đầy đủ: chữ ký JWKS, `iss`, `aud`, `exp`, `iat`, `nonce`, `email_verified` — tự kiểm thêm các trường mà thư viện bỏ qua (`go-oidc` không kiểm `nonce`; `google.golang.org/api/idtoken` không kiểm `iss`, `nonce`, `iat`, `email_verified`). Khóa định danh là `sub` (`googleId` unique), không dùng email làm khóa.
- **Liên kết theo email trùng (bổ sung siết so với quyết định trước)**: khi Google trả `email_verified=true` và email trùng tài khoản hiện có → tự liên kết; nếu tài khoản hiện có chưa xác minh email hoặc có mật khẩu thì **vô hiệu hoá mật khẩu**, **thu hồi mọi phiên cũ** và gửi email thông báo cho chủ email. Tài khoản đã liên kết một `googleId` khác → báo lỗi, không ghi đè. Chưa có tài khoản → tạo Người dùng mới (vai trò user). Không cho đổi email trong MVP. Rủi ro pre-hijack được chấp nhận sau khi giảm thiểu bằng vô hiệu hoá mật khẩu + thu hồi phiên + thông báo email.
- **Xác minh email & đặt lại mật khẩu**: token ngẫu nhiên một lần dùng, DB chỉ lưu hash SHA-256 + hạn dùng + trạng thái đã dùng; link trong email mở trang GET chỉ hiển thị form, POST mới tiêu thụ token. Quên mật khẩu luôn trả thông điệp chung với thời gian tương đương (không lộ email có tồn tại hay không) và có rate-limit theo email/IP. Sau khi đặt lại mật khẩu không tự đăng nhập và thu hồi các phiên cũ.
- **Gửi email**: interface `Mailer` với driver SMTP dùng `github.com/wneessen/go-mail` (`net/smtp` đã đóng băng, `gomail.v2` ngừng cập nhật); cấu hình bằng biến môi trường; dev dùng Mailpit (SMTP 1025, UI 8025); production dùng nhà cung cấp SMTP (Resend/SES/SendGrid tuỳ chọn). Dùng outbox trong MongoDB + worker nền để không làm hỏng đăng ký và không lộ timing; worker sinh token lúc gửi để DB chỉ giữ hash. Email tiếng Việt qua `html/template` (text + HTML), tránh header injection.

## Considered Options

- **Tự liên kết Google theo email trùng mà không vô hiệu hoá mật khẩu/thu hồi phiên** — dễ bị pre-hijack; bị loại.
- **Chỉ tự liên kết khi tài khoản hiện có đã xác minh email, còn lại bắt đăng nhập rồi liên kết trong hồ sơ** — an toàn hơn nhưng thêm luồng liên kết trong hồ sơ; người sở hữu dự án chọn tự liên kết kèm vô hiệu hoá mật khẩu + thu hồi phiên + thông báo email.
- **Luôn yêu cầu đăng nhập tài khoản hiện có mới liên kết Google (không tự liên kết)** — an toàn nhất theo OWASP nhưng nhiều ma sát, khác trải nghiệm mong muốn; bị loại.
- **Access dùng `__Host-`, refresh dùng `__Secure-` với `Path=/api/v1/auth`** — refresh ít được gửi hơn nhưng ràng buộc kém hơn `__Host-` và vẫn cần kiểm Origin/CSRF như nhau; bị loại.
- **Một cookie session opaque thay cặp JWT + refresh token** — khác quyết định trước và mỗi request SSR tốn truy vấn DB; bị loại.
- **Refresh trong Next.js middleware/proxy hoặc Server Components** — Next.js 16 `proxy` mặc định Node runtime nhưng chỉ nên kiểm tra lạc quan; Server Components không set được cookie nên dễ gây reuse detection thu hồi oan; bị loại.
- **Dùng `net/smtp` hoặc `gomail.v2`** — bảo trì kém/thiếu tính năng TLS hiện đại; bị loại.

## Consequences

- Cần collection/index cho người dùng, định danh OAuth (hoặc trường `googleId` partial unique), phiên/refresh token, token xác minh email/đặt lại mật khẩu, outbox email; TTL index chỉ dọn rác nên code vẫn phải kiểm tra hạn dùng.
- Mọi luồng cấp phiên (đăng nhập mật khẩu, Google, refresh) đều phải kiểm tra tài khoản không bị khoá; đổi mật khẩu/đăng xuất/khoá tài khoản có hiệu lực ngay ở request kế tiếp nhờ kiểm `sid`.
- Test tích hợp bắt buộc: qua Caddy (nhiều `Set-Cookie`), refresh xoay vòng + reuse detection, hai tab refresh đồng thời, đăng xuất/đổi mật khẩu thu hồi ngay, tài khoản bị khoá, CSRF/Origin âm và dương, rate-limit, luồng Google OAuth với mock OIDC kiểm đủ `iss`/`aud`/`nonce`/`email_verified`, xác minh email/đặt lại mật khẩu với Mailpit.
- Các điểm "Chưa xác minh" cần kiểm khi triển khai: minor Next.js/Gin mới nhất, hành vi Caddy với nhiều `Set-Cookie`/forward header, hỗ trợ `__Host-Http-`, encode tiêu đề tiếng Việt của `go-mail`, cấu hình SMTP chi tiết của nhà cung cấp production.
