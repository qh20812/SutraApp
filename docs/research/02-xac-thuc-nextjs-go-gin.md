# Nghiên cứu 02 — Xác thực Next.js App Router (SSR) ↔ Go Gin REST API sau Caddy cùng origin

> Ngày khảo sát: 2026-12-17. Chỉ dùng nguồn sơ cấp: tài liệu chính thức Next.js, Go, Gin, OWASP Cheat Sheet Series, MDN, Google Identity, RFC/IETF, OpenID.
> Ghi chú phiên bản tại thời điểm khảo sát:
> - **Next.js App Router**: tài liệu chính thức cập nhật 2026-11-11 đến 2026-12-15; áp dụng từ **v16.0.0** (thay đổi `middleware` → `proxy`, Proxy mặc định chạy Node.js runtime). Minor version mới nhất của Next.js: **Chưa xác minh** (trang khảo sát không nêu số minor; các API dưới đây theo tài liệu hiện hành).
> - **Go**: bản ổn định mới nhất **go1.27.5** (phát hành 2026-12-08); chính sách hỗ trợ 2 bản major gần nhất (1.27, 1.26) ([go.dev/doc/devel/release](https://go.dev/doc/devel/release)).
> - **Gin**: tài liệu cập nhật 2026-11-28, yêu cầu Go ≥ 1.25 ([gin-gonic.com/docs](https://gin-gonic.com/en/docs/)); số phiên bản Gin mới nhất: **Chưa xác minh** (tài liệu chỉ nêu mốc hỗ trợ `http.Cookie` từ v1.11+).
> - **golang-jwt/jwt/v5**: **v5.4.0** (phát hành 2026-11-30) ([pkg.go.dev](https://pkg.go.dev/github.com/golang-jwt/jwt/v5)).
> - **OWASP Cheat Sheets / MDN**: bản hiện hành tại ngày khảo sát (MDN `Set-Cookie` sửa lần cuối 2026-09-01; OWASP Session Management có dẫn RFC/chuẩn năm 2026).

---

## 1. Bối cảnh và ràng buộc

### 1.1. Ràng buộc từ ADR và GLOSSARY

- **Repo hiện chỉ có tài liệu**, `server/` và `web/` trống; chưa có code/CI/build. Mọi lựa chọn kỹ thuật phải ghi nhận thành quyết định (ADR mới) khi đủ chắc. (`AGENTS.md`)
- **ADR 0001**: chỉ tiếng Việt, không có thực thể Bản dịch/trường ngôn ngữ; không thêm tên Pali/Hán vào nội dung hay đầu đề. → Thông báo lỗi, email xác minh, màn hình đăng nhập/đặt lại mật khẩu đều tiếng Việt; không tách theo ngôn ngữ.
- **ADR 0002**: MongoDB là nguồn sự thật; Meilisearch là index phụ; khi Meilisearch lỗi thì tính năng đọc và tài khoản vẫn chạy. → Phiên đăng nhập, refresh token, tài khoản, token xác minh/đặt lại mật khẩu phải lưu trong **MongoDB**; xác thực **không được phụ thuộc Meilisearch**.
- **ADR 0004**: mọi trang đọc vẫn render **SSR đầy đủ**; trang không xem chỉ ẩn bằng CSS. → Trạng thái đăng nhập (Hiển thị nút Ưa thích/Tủ kinh/Ghi chú, thông tin Người dùng) phải có được trong lần render SSR đầu tiên; không được để SSR "vỡ" hay trả trang lỗi khi token truy cập hết hạn.
- **ADR 0007**: Hỏi SutraApp là giai đoạn 2, hạn mức theo **Khách/Người dùng**; có phân biệt đăng nhập. → Nền tảng xác thực cần ổn định và phân biệt được Khách với Người dùng đã đăng nhập ngay từ MVP.
- **GLOSSARY**: ba vai trò **Khách**, **Người dùng**, **Admin**. Tài liệu, UI và code xưng hô đúng ba thuật ngữ này; không dùng các từ đồng nghĩa bị liệt kê trong dòng `_Avoid_`.
- **Kiến trúc đặt ra cho chủ đề này** (theo yêu cầu điều tra):
  - Caddy phục vụ **một origin**: `/api/*` → Go Gin, phần còn lại → Next.js App Router (SSR).
  - Cookie `HttpOnly` cùng origin; **access token 15 phút** + **refresh token 30 ngày** xoay vòng, lưu hash trong MongoDB, thu hồi khi đăng xuất/đổi mật khẩu.
  - Có đăng nhập Google OAuth, xác minh email, quên/đặt lại mật khẩu.

### 1.2. Hệ quả quan trọng của "một origin + Caddy"

- Nếu Caddy route `/api/*` trực tiếp tới Go Gin thì **trình duyệt gọi API Go trực tiếp**; Go có thể tự đặt/xoá cookie trên phản hồi HTTP gửi về trình duyệt, không cần Next làm trung gian (BFF) cho các API xác thực.
- Next.js chỉ nhận các request trang (HTML/RSC) và tài nguyên tĩnh. Vì cookie cùng origin, trình duyệt gửi cookie cho cả Next lẫn Go (trừ khi cookie bị giới hạn `Path`).
- Ràng buộc lớn nhất của Next.js App Router: **Server Components chỉ đọc được cookie, không ghi được cookie**; do đó không thể vừa refresh token xoay vòng vừa gửi `Set-Cookie` mới về trình duyệt trong lúc render SSR. Đây là điểm quyết định nơi đặt logic refresh (§2.3).

---

## 2. Phát hiện chính (có trích dẫn nguồn)

### 2.1. Giới hạn của Next.js App Router đối với cookie, SSR, proxy và route handler

**Đọc/ghi cookie (`next/headers`)**
- `cookies()` là hàm **async**, đọc cookie trong Server Components; **chỉ ghi/xoá được trong Server Functions (Server Actions) hoặc Route Handlers**. Next.js nêu rõ: *"Setting cookies is not supported during Server Component rendering"*; *"HTTP does not allow setting cookies after streaming starts"* ([Next.js docs — cookies()](https://nextjs.org/docs/app/api-reference/functions/cookies)).
- `cookies()` là Request-time API, không thể biết trước lúc build. Không dùng Cache Components thì gọi `cookies()` trong layout/page sẽ chuyển route sang dynamic rendering; có Cache Components thì gọi trong `<Suspense>` chỉ stream subtree đó, còn gọi ngoài boundary sẽ chặn prerender ([Next.js docs — cookies()](https://nextjs.org/docs/app/api-reference/functions/cookies)).
- Các thuộc tính cookie Next hỗ trợ khi set: `httpOnly`, `secure`, `sameSite` (`lax`/`strict`/`none`), `path` (mặc định `/`), `maxAge`, `expires`, `domain`, `priority`, `partitioned`; khi xoá phải cùng phạm vi domain/path/protocol với lúc set ([Next.js docs — cookies()](https://nextjs.org/docs/app/api-reference/functions/cookies)).

**Server Components gọi backend ngoài**
- Tài liệu chính thức về Data Security khuyến nghị mô hình **Zero Trust** khi gọi HTTP API ngoài từ Server Components: đọc token từ `cookies()`, rồi `fetch('https://api.example.com/...', { headers: { Cookie: ... } })`; xử lý phân quyền trong **Data Access Layer (DAL)** chỉ chạy server (`server-only`), trả DTO tối thiểu ([Next.js docs — Data Security](https://nextjs.org/docs/app/guides/data-security)).
- Không nên cho Server Components gọi ngược vào Route Handler của chính Next.js: vừa chậm thêm một vòng HTTP, vừa lỗi lúc build nếu route prerender ([Next.js docs — Backend for Frontend, mục Caveats](https://nextjs.org/docs/app/guides/backend-for-frontend)).
- Khi proxy bằng Route Handler, Next.js cảnh báo chỉ chuyển tiếp header thật cần, không chép mọi header (tránh lộ `Cookie`/`Authorization`), và không để đường dẫn đích lấy từ URL do client kiểm soát để tránh SSRF/chuyển token ra ngoài ([Next.js docs — Backend for Frontend](https://nextjs.org/docs/app/guides/backend-for-frontend)).

**Middleware → Proxy (Next.js 16)**
- Từ **v16.0.0**, file convention `middleware` bị thay bằng `proxy`; Proxy mặc định chạy **Node.js runtime**, không cấu hình được option `runtime` ([Next.js docs — proxy.js](https://nextjs.org/docs/app/api-reference/file-conventions/proxy); [Edge Runtime](https://nextjs.org/docs/app/api-reference/edge)).
- Proxy chạy trước khi render route, có thể đọc/ghi cookie trên request/response, rewrite/redirect; nhưng không nên là tuyến phòng thủ duy nhất. Next.js khuyến nghị dùng Proxy cho kiểm tra **lạc quan** (chỉ đọc cookie, tránh gọi DB vì Proxy chạy trên mọi route kể cả route prefetch) ([Next.js docs — Authentication](https://nextjs.org/docs/app/guides/authentication); [proxy.js](https://nextjs.org/docs/app/api-reference/file-conventions/proxy)).
- Server Functions được gửi như **POST tới chính route chứa nó**; matcher loại trừ path sẽ bỏ qua luôn Server Function trên path đó; vì vậy mọi Server Action phải tự kiểm tra xác thực/phân quyền ([Next.js docs — proxy.js](https://nextjs.org/docs/app/api-reference/file-conventions/proxy); [Data Security](https://nextjs.org/docs/app/guides/data-security)).
- Next.js đang chuyển hướng *"avoid relying on Middleware unless no other options exist"* và tài liệu Authentication đặt Proxy ngang hàng "optimistic checks, optional". Với hạ tầng đã có Go Gin phía sau Caddy, **không nên đặt logic refresh token vào Proxy của Next**.
- Server Actions có sẵn một lớp chống CSRF: so sánh `Origin` với `Host`/`X-Forwarded-Host`, chỉ nhận POST; có cấu hình `serverActions.allowedOrigins` cho trường hợp reverse proxy ([Next.js docs — Data Security, mục Allowed origins](https://nextjs.org/docs/app/guides/data-security)). Proxy đứng sau Caddy cần cấu hình đúng origin/host nếu dùng Server Actions.

**Kết luận mục 2.1 cho SutraApp**
- Không thể refresh token (xoay vòng) bên trong Server Component vì không thể giao `Set-Cookie` mới về trình duyệt. Nếu cố làm, Go sẽ xoay refresh token nhưng trình duyệt vẫn giữ token cũ → lần refresh sau dính reuse-detection và có thể bị thu hồi cả họ token (mất phiên oan). Vì vậy **SSR chỉ đọc access token, không refresh**.
- Server Component gọi Go qua địa chỉ nội bộ (ví dụ `http://gin:8080`), gửi `Authorization: Bearer <access token>` (hoặc tối thiểu một cookie truy cập cần thiết) — không gửi kèm refresh cookie. Go vẫn là nơi xác minh token thật sự.

### 2.2. Vị trí đặt logic refresh token: so sánh phương án

Bối cảnh: trình duyệt gọi `/api/*` trực tiếp tới Go qua Caddy; Next SSR chỉ nhận request trang.

| Phương án | Cách làm | Ưu điểm | Nhược điểm |
|---|---|---|---|
| **A. Go refresh lười (lazy) khi access hết hạn** | Client-side fetch gọi API Go; gặp `401` → gọi `POST /api/v1/auth/refresh` (đi thẳng Go qua Caddy); Go xoay refresh, trả `Set-Cookie` mới trực tiếp cho trình duyệt; retry request. SSR nếu access hết hạn thì render trạng thái Khách/khung chờ, client refresh rồi `router.refresh()`. | Một nguồn sự thật (Go); cookie do Go set trực tiếp; không phụ thuộc Proxy/Route Handler Next; đúng với việc Caddy đã route `/api/*` → Go. | Khi access hết hạn đúng lúc SSR, lần render đầu là trạng thái Khách/khung chờ (nháy trạng thái); tốn thêm 1 round-trip 401→refresh→retry. |
| **B. Refresh chủ động trước khi hết hạn** | Client theo dõi thời điểm hết hạn (hoặc khi tab quay lại foreground) và gọi refresh trước khi access hết hạn vài chục giây. | Giảm khả năng SSR gặp access hết hạn; có thể cuộn mới access mà không cần chờ 401. | Cần timer/lịch; nhiều tab có thể refresh đồng thời (race); đồng hồ máy khách lệch; vẫn phải có fallback 401. |
| **C. BFF Route Handler trong Next** | Trình duyệt gọi Next (`/bff/...`), Next gọi Go rồi chuyển `Set-Cookie` từ Go về trình duyệt. | Có thể refresh trong Route Handler (được phép set cookie); gom logic auth vào Next. | Trùng lặp với Caddy đã route `/api/*` → Go; hai nơi cùng quản cookie/CSRF; Next server thành điểm phụ thuộc cho mọi request auth; tài liệu Next cảnh báo Route Handler công cộng, không dùng cho Server Components fetch dữ liệu; tăng độ trễ. |
| **D. Refresh trong Proxy (middleware) Next** | Proxy đọc refresh cookie, gọi Go, set cookie mới rồi `NextResponse.next()`. | Một chỗ chặn mọi request trang. | Proxy chạy mọi route kể cả prefetch; tài liệu Next khuyên chỉ kiểm tra lạc quan, tránh DB, dùng như biện pháp cuối; xử lý đồng thời nhiều tab/prefetch sinh refresh trùng; cookie refresh phải gửi tới cả Next; khó bảo đảm nguyên tử với rotation ở Go. |

**Khuyến nghị**: **A + B (lai)**, refresh luôn do **Go** thực hiện tại `POST /api/v1/auth/refresh`:
- Client fetch dùng cookie access; gặp 401 thì gọi refresh (single-flight ở trình duyệt + cơ chế grace phía Go cho nhiều tab), rồi retry.
- Tùy chọn chủ động refresh khi tab quay lại foreground/nếu access sắp hết hạn, nhưng không thay thế fallback 401.
- SSR chỉ đọc access token; khi gặp 401 thì render khung trạng thái Khách/placeholder nhỏ có client component gọi refresh rồi `router.refresh()` (hoặc coi là Khách nếu refresh thất bại). Không đặt refresh trong Server Component, Route Handler BFF, hay Proxy.
- Lưu ý: khi dùng Client Component gọi refresh xong cần `router.refresh()` để Server Component đọc lại cookie mới; tài liệu Next xác nhận Server Actions/refresh cookie cho client không tự rerender RSC nếu không revalidate/refresh ([Next.js docs — cookies()](https://nextjs.org/docs/app/api-reference/functions/cookies)). Việc `router.refresh()` hoạt động với RSC là hành vi chuẩn của App Router (tham khảo tài liệu `useRouter`); chi tiết kiểm chứng trong e2e khi triển khai.

### 2.3. Thiết kế cookie an toàn

**Thuộc tính bắt buộc (OWASP Session Management Cheat Sheet)**
- `Secure`: bắt buộc, chỉ gửi qua HTTPS; tránh lộ session qua MITM ([OWASP Session Management — Secure Attribute](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#secure-attribute)).
- `HttpOnly`: bắt buộc, JS không đọc được `document.cookie`; giảm đánh cắp qua XSS ([OWASP Session Management — HttpOnly](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#httponly-attribute)).
- `SameSite`: phải đặt tường minh `Strict` (ưu tiên) hoặc `Lax`; không dựa vào mặc định trình duyệt; coi SameSite là **defense in depth** chống CSRF, không thay thế CSRF token ([OWASP Session Management — SameSite](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#samesite-attribute); [CSRF Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#samesite-cookie-attribute)).
- `Domain` và `Path`: nên thu hẹp; không set `Domain` (host-only cookie) để tránh chia sẻ chéo subdomain; `Path` càng hẹp càng tốt ([OWASP Session Management — Domain and Path](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#domain-and-path-attributes)).
- `Expires`/`Max-Age`: dùng cho cookie phiên dài hạn; cookie access 15 phút nên có `Max-Age=900`, cookie refresh 30 ngày `Max-Age=2592000`; `Max-Age` ưu tiên hơn `Expires` ([OWASP Session Management — Expire/Max-Age](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#expire-and-max-age-attributes); [MDN Set-Cookie](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie)).

**Tiền tố cookie (`__Host-`, `__Secure-`, mới hơn)**
- OWASP khuyến nghị dùng `__Host-` cho **session ID**: bắt buộc `Secure`, **không có `Domain`**, **`Path=/`**; ngăn giả mạo cookie từ subdomain và hạ cấp HTTPS; `__Secure-` chỉ bắt buộc `Secure`, dùng khi cần chia sẻ subdomain ([OWASP Session Management — Cookie Name Prefixes](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#cookie-name-prefixes)).
- MDN nêu rõ: `__Host-` yêu cầu `Secure`, HTTPS, **không `Domain`**, **`Path=/`**; còn `__Http-` và `__Host-Http-` (yêu cầu thêm `HttpOnly`) là các prefix mới được mô tả, nhưng **mức hỗ trợ trình duyệt rộng rãi của `__Host-Http-`: Chưa xác minh** → không nên phụ thuộc; dùng `__Host-` + `Secure` + `HttpOnly` ([MDN Set-Cookie — Cookie prefixes](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie#cookie_prefixes)).
- **Mâu thuẫn cần chọn có ý thức**: `__Host-` buộc `Path=/`, nên **không thể** đồng thời đặt refresh cookie `__Host-...` với `Path=/api/v1/auth`. Ngoài ra MDN nhắc `Path` **không phải biện pháp bảo mật** (không chặn đọc cookie từ path khác cùng host); OWASP cũng nêu mọi ứng dụng trên cùng host đều set được cookie cho mọi path ([MDN Set-Cookie — Path](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie#pathpath-value); [OWASP Session Management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#domain-and-path-attributes)).
  - **Chọn 1 — ưu tiên `__Host-` (khuyến nghị)**: `__Host-sutra_at` và `__Host-sutra_rt`, `Path=/`, không `Domain`, `Secure`, `HttpOnly`, `SameSite=Lax`. Cookie refresh sẽ được gửi kèm cả request trang tới Next, nhưng Next không đọc/không log/không dùng cookie refresh; Go chỉ chấp nhận nó ở endpoint auth. Đánh đổi: mất tách path nhưng được bảo vệ chống cookie injection subdomain.
  - **Chọn 2 — ưu tiên thu hẹp `Path=/api/v1/auth`**: buộc dùng `__Secure-sutra_rt` (hoặc `__Host-` không áp dụng được); cookie refresh không đi tới Next khi render trang. Đánh đổi: mất đảm bảo `__Host-` (chống subdomain/Domain override) và `__Http-` chưa chắc phổ biến.
  - Không nên trộn nửa vời: nếu chọn `__Host-` thì cả hai cookie đều `Path=/`.

**SameSite Lax vs Strict trong bối cảnh SutraApp**
- `SameSite=Lax`: cookie chỉ gửi cho same-site request; với cross-site chỉ gửi ở top-level navigation dùng phương thức an toàn (GET/HEAD). `Strict`: không gửi cho cross-site request nào ([MDN Set-Cookie — SameSite](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie#samesitesamesite-value)).
- Google OAuth redirect về callback là **top-level GET cross-site**: nếu cookie `state` (hoặc cookie access dùng ngay sau callback) đặt `SameSite=Strict`, trình duyệt sẽ không gửi kèm ở lần redirect từ Google → mất `state`/trạng thái đăng nhập tạm thời. Vì vậy cookie `state` OAuth nên `SameSite=Lax`, và cookie access dùng `Lax` để Người dùng mở link từ ngoài vào trang SSR vẫn thấy ngay trạng thái đã đăng nhập (UX). Cookie refresh chỉ dùng cho `POST` same-origin nên `Strict` hoặc `Lax` đều chạy; thống nhất `Lax` cho cả bộ để đơn giản, bù bằng CSRF defense ở §2.6.

**Xoá cookie khi đăng xuất**
- Go dùng `http.Cookie{MaxAge: -1}` (hoặc giá trị âm) với đúng `Name`, `Path`, `Domain`, `Secure`, `HttpOnly`, `SameSite` như lúc đặt; Gin hỗ trợ `c.SetCookieData(&http.Cookie{...})` từ v1.11+, có `SameSite`/`Expires`/`MaxAge` ([Gin docs — Cookie](https://gin-gonic.com/en/docs/server-config/cookie/); [net/http Cookie](https://pkg.go.dev/net/http#Cookie)).
- OWASP nhấn mạnh: **xoá cookie thôi không vô hiệu hoá phiên ở server**; phải thu hồi session trong DB vì bản sao cookie bị đánh cắp vẫn dùng được ([OWASP Session Management — Expire and Max-Age](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#expire-and-max-age-attributes)).

**Không lưu token trong `localStorage`/`sessionStorage`**
- OWASP nêu cảnh báo trực tiếp: *"Do not store authentication tokens, session IDs, JWTs, refresh tokens, or any credential in localStorage or sessionStorage"*; lý do là mọi JavaScript cùng origin đọc được, một lỗ hổng XSS lộ toàn bộ token; khuyến nghị cookie `HttpOnly; Secure; SameSite=Strict` hoặc mô hình BFF ([OWASP Session Management — localStorage API](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#the-localstorage-api)).

### 2.4. Access token (JWT) vs session opaque; thư viện Go; refresh token, hash, họ token, race

**JWT hay session opaque?**
- OWASP JWT Cheat Sheet cảnh báo: JWT thường được gợi ý cho session "stateless", nhưng khi dùng cho phiên người dùng vẫn phải có cơ chế vô hiệu hoá (denylist/trạng thái), làm mất lợi ích stateless; cân nhắc hệ thống session đơn giản theo Session Management Cheat Sheet ([OWASP JWT](https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_Cheat_Sheet.html#not-using-jwts)).
- Với SutraApp, mô hình **access JWT ngắn hạn (15 phút) + refresh opaque trong MongoDB** là hợp lý nếu:
  - Access JWT có `sid` (định danh phiên/họ refresh). Vì đã có collection session trong MongoDB để quản lý refresh, Go có thể kiểm tra `sid` còn hoạt động hay không (index theo `sessionId`), giúp đăng xuất/đổi mật khẩu **thu hồi ngay** thay vì chờ tối đa 15 phút. Nếu chấp nhận trễ tối đa 15 phút thì middleware chỉ cần verify chữ ký (stateless); nhưng yêu cầu "thu hồi khi đăng xuất/đổi mật khẩu" nên **kiểm tra session active theo `sid`** (hoặc cache ngắn ≤ vài giây) là an toàn hơn.
  - Access JWT không chứa PII (không email, không họ tên); chỉ `sub`, `role`, `sid`, `jti`, `iat`, `exp`, `iss`, `aud`. OWASP JWT nhắc JWS chỉ ký, **không mã hoá**, payload chỉ base64url ai có token cũng đọc được; tối giản claims ([OWASP JWT — Signed JWTs are not confidential](https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_Cheat_Sheet.html#signed-jwts-are-not-confidential)); Next.js cũng khuyến nghị payload phiên chỉ chứa dữ liệu tối thiểu, không PII ([Next.js docs — Authentication](https://nextjs.org/docs/app/guides/authentication)).
  - Vai trò `role` trong JWT có thể cũ trong tối đa 15 phút; nếu Admin bị hạ quyền, hoặc kiểm tra DB theo `sid` đã lấy user/role hiện tại, hoặc chấp nhận cửa sổ 15 phút. Khuyến nghị: middleware Go đọc `sub`/`sid`, xác nhận session active; với hành vi Admin nhạy cảm có thể đọc role từ DB.

**Thư viện Go: `golang-jwt/jwt/v5`**
- Bản v5.4.0 hỗ trợ ký/verify HMAC-SHA (HS256/384/512), RSA/PSS, ECDSA, Ed25519; có `WithValidMethods`, `WithExpirationRequired`, `WithIssuer`, `WithAudience`, `WithIssuedAt`, `WithLeeway`, `WithSubject`, `WithTimeFunc`; mặc định từ chối `alg=none` trừ khi dùng hằng đặc biệt `UnsafeAllowNoneSignatureType`; README nhấn mạnh phải xác minh đúng `alg` mong đợi ([pkg.go.dev — golang-jwt/jwt/v5](https://pkg.go.dev/github.com/golang-jwt/jwt/v5)).
- OWASP JWT khuyến nghị:
  - **Thuật toán**: bảng hiện hành ghi **HMAC SHA-2 (HS256/HS384/HS512): Recommended**; ghi **EdDSA (Ed25519) và ECDSA ES256: "Not recommended / deprecated"** trong bối cảnh chuyển sang hậu lượng tử (PQC) — ES384/ES512/PS256/RSASSA-PSS là lựa chọn cổ điển khi cần chữ ký công khai ([OWASP JWT — Public-key Signatures & MAC](https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_Cheat_Sheet.html#public-key-signatures)).
  - **Khi nào dùng MAC (HMAC)**: hợp lý khi issuer là audience duy nhất (Go vừa phát hành vừa xác minh access token của chính nó). Secret phải sinh bằng CSPRNG, dài ít nhất bằng output (HS256 ≥ 32 byte/256 bit), ≥ 160 bit entropy, không dùng mật khẩu, không tái sử dụng secret cho mục đích khác, không tái sử dụng cho issuer/audience khác ([OWASP JWT — MAC](https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_Cheat_Sheet.html#mac)).
  - Nếu sau này có service khác cùng verify token (multi-audience) thì mới cần chuyển sang chữ ký bất đối xứng + JWKS + `kid`, xoay khoá; khi đó ES384/PS256 là lựa chọn theo bảng OWASP.
  - **Chống nhầm loại token**: đặt header `typ: at+jwt` (theo RFC 9068) và kiểm tra `typ` khi verify; tránh dùng chung khoá cho token có mục đích khác (ID token, reset token) ([OWASP JWT — Cross-JWT and token type confusion](https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_Cheat_Sheet.html#cross-jwt-and-token-type-confusion)).
  - **Claims**: `exp`, `iat`, `sub`, `iss`, `aud`, `jti`, `nbf` (tùy chọn); role/nhóm quyền, `sid` (định danh phiên). Kiểm tra bắt buộc `alg` allowlist, `exp`, `iss`, `aud`; dùng `leeway` nhỏ (ví dụ 30 giây) cho lệch đồng hồ. OWASP nhấn mạnh issuer/audience confusion: chỉ verify bằng key gắn với issuer đã validate, không lấy key từ header token (`jku`/`jwk`/`x5u`) ([OWASP JWT — Issuer and audience confusion & Trusting key material in header](https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_Cheat_Sheet.html#issuer-and-audience-confusion)).
  - OWASP cũng cảnh báo denylist kiểu `SHA-256(raw JWT)` có thể bị bypass do JWT malleability; dùng `jti`/`sid` + `iss` hoặc trạng thái session (`sid`) thay vì hash cả chuỗi token ([OWASP JWT — JWT denylist](https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_Cheat_Sheet.html#jwt-denylist)).

**Sinh refresh token**
- Dùng `crypto/rand` (CSPRNG của Go): `rand.Read(b)` luôn điền đầy `b`, không trả lỗi (panic bất khả phục hồi nếu nguồn lỗi); `rand.Text()` (thêm từ Go 1.24) trả chuỗi base32 ngẫu nhiên ≥ 128 bit ([pkg.go.dev — crypto/rand go1.27.5](https://pkg.go.dev/crypto/rand)).
- OWASP Session Management: session ID/token ≥ 64 bit entropy tối thiểu, khuyến nghị **≥ 128 bit, ưu tiên ≥ 160 bit**, sinh bằng CSPRNG; token client-side phải vô nghĩa (opaque), không chứa PII ([OWASP Session Management — Session ID Properties](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#session-id-properties)).
- Đề xuất cho SutraApp: sinh **32 byte (256 bit)** từ `crypto/rand`, encode base64url không padding (hoặc 43 ký tự) cho refresh token; không dùng `math/rand`. OWASP cũng mô tả mẫu **tách identifier + secret verifier**: cookie chứa `<sessionId>.<verifier>`, server lưu `sessionId` (công khai để tra cứu) + hash SHA-256 của verifier; verify bằng so sánh constant-time; không bao giờ chấp nhận chỉ `sessionId` ([OWASP Session Management — Server-Side Session Token Storage](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#server-side-session-token-storage)). Mẫu này phù hợp với MongoDB (index unique theo `sessionId`, tìm nhanh 1 document, không cần collscan).

**Lưu hash refresh token: SHA-256 hay Argon2/bcrypt?**
- OWASP Session Management nêu rõ với **verifier ngẫu nhiên entropy cao** thì **"a fast hash is sufficient ... password hashing algorithms are unnecessary"** (SHA-256 là đủ); password hashing chỉ cần cho mật khẩu con người ([OWASP Session Management — Server-Side Session Token Storage](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#server-side-session-token-storage)).
- OWASP Password Storage khuyến nghị Argon2id (tối thiểu 19 MiB, t=2, p=1; hoặc các cấu hình tương đương), bcrypt chỉ cho hệ cũ (cost ≥ 10, giới hạn 72 byte), vì mật khẩu có entropy thấp nên cần hàm chậm, tốn bộ nhớ ([OWASP Password Storage](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)).
- **Phân tích cho SutraApp**:
  - Refresh token 256 bit ngẫu nhiên: brute-force offline bất khả thi kể cả khi biết hash SHA-256; SHA-256 nhanh, cho phép tra cứu/verify vài lần/giây/phút với chi phí thấp, tránh tự tạo DoS (Argon2id mỗi request refresh sẽ tốn 19 MiB + CPU, nhiều tab/người dùng dễ nghẽn).
  - Nếu lo lộ DB + muốn thêm lớp, có thể dùng HMAC-SHA-256 với pepper lưu ngoài DB (không cần Argon2), nhưng không bắt buộc với verifier 256 bit.
  - **Mật khẩu Người dùng/Admin**: bắt buộc **Argon2id** (hoặc bcrypt thấp nhất nếu chưa có Argon2, nhưng khuyến nghị Argon2id dùng `golang.org/x/crypto/argon2`); salt riêng từng mật khẩu; so sánh constant-time; khi đăng nhập với email không tồn tại vẫn chạy dummy Argon2id để cân bằng thời gian.
- Các token xác minh email/đặt lại mật khẩu cũng là chuỗi ngẫu nhiên ≥ 128–256 bit, lưu hash SHA-256 (tương tự lý do trên), không dùng JWT cho mục đích này (OWASP Forgot Password lưu ý JWT có thể mang thêm rủi ro) ([OWASP Forgot Password](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html#general-security-practices)).

**Họ token (family), rotation, phát hiện reuse**
- RFC 9700 (OAuth 2.0 Security BCP, BCP 240, 01/2025) §2.2.2: refresh token cho public client **MUST** được sender-constrained hoặc dùng **refresh token rotation** ([RFC 9700 §2.2.2](https://www.rfc-editor.org/rfc/rfc9700.html#section-2.2.2)).
- RFC 9700 §4.14: rotation = mỗi lần refresh phát refresh token mới và vô hiệu hoá token cũ, nhưng **giữ quan hệ** giữa chúng ở server; nếu token bị lộ và cả kẻ tấn công lẫn client hợp lệ cùng dùng, một bên sẽ trình token đã bị vô hiệu hoá → server **thu hồi toàn bộ token trong chuỗi/grant** (họ token) ([RFC 9700 §4.14](https://www.rfc-editor.org/rfc/rfc9700.html#section-4.14)).
- Thiết kế đề xuất (dữ liệu MongoDB):
  - Collection `auth_sessions` (họ/phiên thiết bị): `_id`/`sessionId`, `userId`, `createdAt`, `lastUsedAt`, `expiresAt` (mốc tuyệt đối 30 ngày), `revokedAt`, `revokeReason`, `ipHash`, `userAgent`, `authMethod` (`password`/`google`), `generation` hiện tại.
  - Mỗi lần refresh: xoay `verifier` mới, tăng `generation`, lưu `{sessionId, generation, verifierHash, createdAt, expiresAt, status: active|rotated|revoked}`; hoặc nhúng `sessionId.generation.secret` và lưu hash của successor.
  - Nếu nhận token có `generation` cũ hơn hiện tại (ngoài cửa sổ grace) → **revoke cả `sessionId`** (revokedAt, reason `refresh_reuse`), ghi audit log, xoá cookie, trả 401.
  - Thu hồi theo phiên/thiết bị: liệt kê phiên active của Người dùng (từ `auth_sessions`), cho phép đăng xuất từng phiên hoặc tất cả; đăng xuất hiện tại thu hồi đúng `sessionId` và xoá cookie.
  - Đổi mật khẩu: yêu cầu mật khẩu hiện tại + phiên hợp lệ; cập nhật hash Argon2id; **thu hồi mọi phiên khác** (`revokedAt` cho các `sessionId` khác của `userId`), vô hiệu hoá token đặt lại mật khẩu còn hiệu lực, gửi email thông báo; (tùy chọn: xoay luôn phiên hiện tại để lấy cookie mới). Đặt lại mật khẩu qua email: thu hồi **tất cả** phiên, không tự đăng nhập lại ([OWASP Forgot Password — User Resets Password](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html#user-resets-password)).
  - Thời hạn: refresh token 30 ngày tính từ lúc tạo phiên (mốc tuyệt đối, không trượt vô hạn) để giới hạn thời gian sống tối đa; có thể thêm idle timeout (ví dụ thu hồi nếu không dùng quá N ngày) — OWASP Session Management mô tả idle/absolute/renewal timeout ([OWASP Session Management — Session Expiration](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#session-expiration)).

**Race khi 2 tab refresh đồng thời**
- Với rotation + reuse detection nghiêm ngặt, hai tab cùng gửi token generation N: tab thắng nhận cặp mới; tab thua trình token đã bị đánh dấu rotated → nếu server coi là reuse sẽ thu hồi cả họ → Người dùng bị đăng xuất oan. Đây là hệ quả logic của mô hình rotation (RFC 9700 §4.14 không quy định cửa sổ grace; **cơ chế grace cụ thể là lựa chọn thiết kế, chưa có chuẩn hoá được xác minh**).
- Cách xử lý khuyến nghị (kết hợp cả hai):
  1. **Grace window ở Go** (ví dụ 10–30 giây): lưu token vừa rotated kèm `rotatedAt` và **successor đã phát** (hoặc cho phép tái sử dụng trong grace để trả lại cùng successor/verifier). Nếu token generation N được trình lại trong grace window → **không thu hồi**, trả 200 với cùng cặp access/refresh successor (idempotent), không tạo thêm generation mới. Nếu trình lại sau grace → coi là reuse → thu hồi cả họ. Lưu ý bảo mật: trong grace, kẻ tấn công đã lấy cặp mới vẫn dùng được cặp cũ 1 lần; cửa sổ nên ngắn và chỉ áp dụng cho token ngay trước (generation = current-1).
  2. **Single-flight phía trình duyệt**: trong một tab dùng promise dùng chung; giữa các tab dùng Web Locks API (`navigator.locks`) hoặc BroadcastChannel để chỉ một tab gọi refresh, các tab khác chờ rồi đọc lại kết quả. (Hỗ trợ Web Locks/BroadcastChannel cần kiểm chứng theo trình duyệt mục tiêu tại thời điểm triển khai — **Chưa xác minh** trong phạm vi nguồn đã khảo sát.)
  3. Vì cookie access token nằm chung một cookie name, cả hai tab tự động nhận access mới sau khi tab thắng nhận `Set-Cookie`; không cần đồng bộ token qua JS (và không được để JS đọc token).
- Hệ quả cho SSR: không refresh trong Server Component (§2.1) để tránh tuyệt đối tình huống rotation "mồ côi" (đã xoay nhưng không gửi được cookie mới tới trình duyệt).

### 2.5. CSRF với cookie auth cùng origin, CORS, security headers, rate-limit

**SameSite có đủ không?**
- Không. OWASP nói rõ: coi `SameSite` là **defense in depth** chống CSRF, **không thay thế CSRF token**; cookie phiên phải set tường minh `Strict` (ưu tiên) hoặc `Lax` ([OWASP Session Management — SameSite](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html#samesite-attribute)).
- CSRF Cheat Sheet: XSS có thể phá mọi biện pháp CSRF; với ứng dụng dùng cookie xác thực, CSRF token vẫn cần thiết; ưu tiên kiểm tra dựng sẵn của framework, nếu không thì Fetch Metadata + fallback, synchronizer token (stateful) hoặc double-submit cookie (stateless), custom header cho API, và tối thiểu một lớp defense-in-depth ([OWASP CSRF](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#introduction)).
- OWASP nêu Go **từ 1.25** có sẵn `net/http.CrossOriginProtection` triển khai phòng thủ CSRF dựa trên Fetch Metadata (kiểm `Sec-Fetch-Site` và header liên quan) trong standard library ([OWASP CSRF — Built-In Or Existing CSRF Implementations](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#built-in-or-existing-csrf-implementations); [pkg.go.dev — net/http CrossOriginProtection](https://pkg.go.dev/net/http@go1.27.5#CrossOriginProtection)). Go 1.27.5 hiện có `NewCrossOriginProtection()`, `Check(req)`, `Handler(h)`, `AddTrustedOrigin(origin)`, `SetDenyHandler(h)` ([pkg.go.dev — net/http@go1.27.5](https://pkg.go.dev/net/http@go1.27.5#CrossOriginProtection)).
- Với API JSON cùng origin của SutraApp, khuyến nghị nhiều lớp cho **mọi request thay đổi trạng thái** (`POST`/`PUT`/`PATCH`/`DELETE`):
  1. **Chỉ nhận JSON** (`Content-Type: application/json`), từ chối `application/x-www-form-urlencoded`, `multipart/form-data`, `text/plain` cho endpoint JSON thuần (OWASP: disallow simple content types) ([OWASP CSRF — Disallowing simple content types](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#disallowing-simple-content-types)).
  2. **Kiểm tra Fetch Metadata**: `Sec-Fetch-Site: cross-site` + phương thức không an toàn → từ chối; `same-origin` cho phép; `same-site` chỉ cho phép nếu thật sự tin sibling subdomain (SutraApp một origin, nên **không tin** `same-site`); nếu vắng `Sec-Fetch-*` thì fallback kiểm `Origin`/`Referer` (OWASP nói fallback là bắt buộc) ([OWASP CSRF — Fetch Metadata headers](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#fetch-metadata-headers)).
  3. **Kiểm tra `Origin` (và `Referer` nếu thiếu `Origin`)** đối chiếu **allowlist origin cấu hình sẵn** (ví dụ `https://sutraapp.vn`), không đối chiếu `Host` do client gửi; request không có `Origin` lẫn `Referer` với phương thức không an toàn → từ chối (hoặc cho qua nếu là internal server-to-server có xác thực riêng, tách endpoint nội bộ) ([OWASP CSRF — Using Standard Headers to Verify Origin](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#using-standard-headers-to-verify-origin)).
  4. **Custom header hoặc CSRF token**: client gửi `X-CSRF-Token` (signed double-submit cookie HMAC gắn `sessionId` — OWASP khuyến nghị signed double-submit thay vì naive; naive double-submit bị cảnh báo có thể bypass qua cookie injection) hoặc tối thiểu custom header như `X-Requested-With` buộc preflight với cross-origin; lưu ý custom header chỉ an toàn nếu API không mở CORS rộng ([OWASP CSRF — Signed Double-Submit Cookie & Custom Request Headers](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#signed-double-submit-cookie-recommended)).
  5. **Không dùng GET cho thao tác thay đổi trạng thái**; logout/refresh/đặt lại mật khẩu đều POST ([OWASP CSRF](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#introduction)).
  6. **Re-authentication** (nhập lại mật khẩu hiện tại) cho đổi mật khẩu/đổi email/xoá tài khoản ([OWASP Authentication — Require Re-authentication for Sensitive Features](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html#require-re-authentication-for-sensitive-features)).
- Riêng endpoint `POST /api/v1/auth/refresh` không cần body nhưng vẫn phải được bảo vệ CSRF (Origin/Fetch Metadata + chỉ nhận same-origin); nếu bị CSRF refresh thì chỉ gây khó chịu/đổi cookie vô hại, nhưng vẫn chặn để nhất quán.
- Lưu ý **Client-side CSRF**: không dùng URL/hash do người dùng kiểm soát làm endpoint fetch kèm header/CSRF token ([OWASP CSRF — Dealing with Client-Side CSRF Attacks](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#dealing-with-client-side-csrf-attacks-important)).
- Lưu ý Proxy Next/Caddy: `Origin`/`Sec-*` có thể bị intermediary xoá/sửa; phải test thật qua Caddy và cấu hình Caddy forward đầy đủ `Host`, `X-Forwarded-*`, giữ `Origin`, `Sec-Fetch-*` ([OWASP CSRF — Concerns](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#concerns)). Chi tiết cấu hình Caddy: **Chưa xác minh** trong phạm vi nguồn đã khảo sát.

**CORS**
- Vì cùng một origin (Caddy), trình duyệt coi `/api/*` và trang Next là same-origin → **không cần CORS**. Không gửi `Access-Control-Allow-Origin`/`Access-Control-Allow-Credentials` cho API nội bộ; không mở wildcard.
- Nếu sau này có origin khác: OWASP HTTP Headers khuyến nghị `Access-Control-Allow-Credentials: true` chỉ đi cùng `Access-Control-Allow-Origin` khớp chính xác allowlist, không bao giờ `*` hay `null`, và gửi `Vary: Origin` ([OWASP HTTP Headers — Access-Control-Allow-Credentials](https://cheatsheetseries.owasp.org/cheatsheets/HTTP_Headers_Cheat_Sheet.html#access-control-allow-credentials)); OWASP CSRF cũng cảnh báo regex subdomain dễ bị bypass nếu subdomain bị chiếm ([OWASP CSRF — Custom Headers and CORS](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#custom-headers-and-cors)).

**Security headers**
- OWASP HTTP Headers khuyến nghị: `X-Content-Type-Options: nosniff`; `Referrer-Policy: strict-origin-when-cross-origin` (đặt tường minh); `Strict-Transport-Security: max-age=63072000; includeSubDomains; preload` (cân nhắc kỹ trước khi preload); `X-Frame-Options: DENY` hoặc CSP `frame-ancestors`; **không đặt `X-XSS-Protection` hoặc đặt `0`** (đã lỗi thời, có thể gây hại); CSP cho trang web (không có ý nghĩa với JSON API); `Permissions-Policy` tắt tính năng không dùng; `Cross-Origin-Opener-Policy: same-origin`; ẩn/loại `Server`, `X-Powered-By`; `Cache-Control: no-store` cho phản hồi nhạy cảm ([OWASP HTTP Headers](https://cheatsheetseries.owasp.org/cheatsheets/HTTP_Headers_Cheat_Sheet.html); [Cache-Control](https://cheatsheetseries.owasp.org/cheatsheets/HTTP_Headers_Cheat_Sheet.html#cache-control)).
- Gin có trang Security Headers minh hoạ middleware tự set header và kiểm tra `Host` ([Gin docs — Security Headers](https://gin-gonic.com/en/docs/middleware/security-headers/)); **lưu ý ví dụ của Gin còn set `X-XSS-Protection: 1; mode=block` và CSP nới lỏng `*`/`unsafe-inline` — không nên sao chép nguyên mà theo OWASP hiện hành**. Với SutraApp: đặt headers trang web ở Next (hoặc Caddy), headers API ở Go; tránh gửi trùng giá trị xung đột giữa các tầng.
- Trang nhận token đặt lại mật khẩu trong URL: OWASP khuyến nghị `Referrer-Policy: no-referrer` để tránh lộ token qua Referer ([OWASP Forgot Password — URL Tokens](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html#url-tokens)); phản hồi auth nên `Cache-Control: no-store`.

**Rate-limit đăng nhập/quên mật khẩu**
- OWASP Authentication — Login Throttling: đếm số lần thất bại gắn với **tài khoản** (không chỉ theo IP, vì kẻ tấn công đổi IP); có ngưỡng, cửa sổ quan sát, thời gian khoá; cân nhắc exponential lockout; cẩn thận DoS bằng cách khoá tài khoản người khác; cho phép dùng quên mật khẩu để đăng nhập kể cả khi tài khoản tạm khoá; CAPTCHA sau vài lần thất bại ([OWASP Authentication — Login Throttling / Account Lockout / CAPTCHA](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html#login-throttling)).
- Quên mật khẩu: rate-limit theo từng tài khoản và có thể thêm CAPTCHA để tránh dội email; **không khoá tài khoản chỉ vì kẻ tấn công gửi yêu cầu quên mật khẩu** (DoS) ([OWASP Forgot Password — Forgot Password Request & Account Lockout](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html#forgot-password-request)).
- Thông báo lỗi đăng nhập/đăng ký phải generic, không lộ tài khoản tồn tại hay chưa; xử lý thời gian phản hồi tương đương (không quick-exit) ([OWASP Authentication — Authentication and Error Messages](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html#authentication-and-error-messages)).
- **Gin đứng sau Caddy**: Gin theo mặc định **tin tưởng mọi proxy**; nếu rate-limit theo `ClientIP()` mà không cấu hình, client có thể giả `X-Forwarded-For` để vượt rate-limit/poison log. Phải gọi `SetTrustedProxies([]string{...})` với địa chỉ/CIDR của Caddy (hoặc `SetTrustedProxies(nil)` nếu không dùng proxy) ([Gin docs — Trusted proxies](https://gin-gonic.com/en/docs/server-config/trusted-proxies/)). Rate-limit nhiều instance cần kho dùng chung (Redis/MongoDB); bộ đếm in-memory chỉ theo từng instance ([Next.js docs — Backend for Frontend rate limiting](https://nextjs.org/docs/app/guides/backend-for-frontend#rate-limiting)).

### 2.6. Google OAuth/OIDC và tự liên kết tài khoản

**Chuẩn luồng (server flow)**
- Google khuyến nghị dùng Authorization Code flow phía server; các bước: tạo `state` chống CSRF, gửi authorization request (`response_type=code`, `scope=openid email`, `redirect_uri` khớp chính xác, `state`, `nonce`), xác nhận `state` trả về khớp session, đổi `code` tại token endpoint (HTTPS POST kèm `client_id`, `client_secret`, `redirect_uri`, `grant_type=authorization_code`), nhận `id_token` (JWT) và `access_token`, validate ID token, rồi tra DB của ứng dụng ([Google Identity — OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect)).
- Không dùng implicit flow (`response_type=token`/`id_token token`): OWASP OAuth2 gọi là **DEPRECATED — DO NOT USE**; RFC 9700 §2.1.2 khuyến nghị dùng `code` ([OWASP OAuth2](https://cheatsheetseries.owasp.org/cheatsheets/OAuth2_Cheat_Sheet.html#implicit-grant-deprecated--do-not-use); [RFC 9700 §2.1.2](https://www.rfc-editor.org/rfc/rfc9700.html#section-2.1.2)).
- Dù là confidential client, RFC 9700 khuyến nghị dùng **PKCE** (§2.1.1) và OWASP OAuth2 nêu PKCE S256 là code challenge method nên dùng; `state`/`nonce` phải gắn với transaction và user agent, một lần dùng; Google Discovery quảng bá `S256` ([RFC 9700 §2.1.1](https://www.rfc-editor.org/rfc/rfc9700.html#section-2.1.1); [OWASP OAuth2 — PKCE](https://cheatsheetseries.owasp.org/cheatsheets/OAuth2_Cheat_Sheet.html#pkce---proof-key-for-code-exchange-mechanism); [Google OIDC Discovery](https://developers.google.com/identity/openid-connect/openid-connect#discovery)).
- Không có open redirector: `redirect_uri` và tham số `returnTo`/`next` phải khớp allowlist đường dẫn nội bộ; RFC 9700 §2.1 cấm URL chuyển hướng tuỳ ý từ query param ([RFC 9700 §2.1](https://www.rfc-editor.org/rfc/rfc9700.html#section-2.1); [OWASP OAuth2 — Essential Basics](https://cheatsheetseries.owasp.org/cheatsheets/OAuth2_Cheat_Sheet.html#oauth-20-essential-basics)).
- Sau callback, nên xử lý phía server rồi redirect ngay sang URL không chứa `code`/`state` để tránh lộ qua `Referer`/tài nguyên trang ([Google OAuth Web Server — Step 4](https://developers.google.com/identity/protocols/oauth2/web-server#handle-response)).

**Validate ID token**
- Google yêu cầu: xác minh chữ ký bằng khoá công khai tại `jwks_uri` (cache theo HTTP caching, không gọi `tokeninfo` trong production), `iss` là `https://accounts.google.com` hoặc `accounts.google.com`, `aud` bằng client ID của ứng dụng, `exp` chưa quá hạn; nếu gửi `hd` thì kiểm tra claim `hd` ([Google Identity — Validating an ID token](https://developers.google.com/identity/openid-connect/openid-connect#validatinganidtoken)). Ngoài ra kiểm tra `nonce` khớp giá trị đã tạo (chống replay) ([Google Identity — Authentication URI parameters](https://developers.google.com/identity/openid-connect/openid-connect#authenticationuriparameters)).
- **Không dùng `email` làm định danh duy nhất**: Google cảnh báo rõ *"Always use the sub field as it is unique to a Google Account even if the user changes their email address"*; email có thể không duy nhất và thay đổi theo thời gian ([Google Identity — An ID token's payload](https://developers.google.com/identity/openid-connect/openid-connect#an-id-tokens-payload)). OWASP Authentication cũng nêu định danh federated phải là tổ hợp `iss` + `sub`, không chỉ `sub` ([OWASP Authentication — Secure Federated Account Linking](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html#secure-federated-account-linking)).

**Mâu thuẫn quan trọng: "tự liên kết theo email đã xác minh" vs OWASP**
- Yêu cầu đặt ra: nếu email Google đã xác minh trùng email tài khoản hiện có → liên kết; nếu chưa có → tạo Người dùng mới.
- OWASP Authentication Cheat Sheet khuyến nghị ngược lại: **không tự liên kết tài khoản chỉ vì `email`/`preferred_username`/thuộc tính profile trùng**, vì các claim này không được đảm bảo duy nhất/ổn định; khi liên kết định danh federated vào tài khoản hiện có phải **yêu cầu phiên đã xác thực với tài khoản ứng dụng trước**, rồi mới thêm liên kết, và áp dụng tái xác thực cho thao tác nhạy cảm; validate ID token trước khi lưu liên kết; thông báo cho Người dùng khi thêm/gỡ liên kết ([OWASP Authentication — Secure Federated Account Linking](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html#secure-federated-account-linking)). OIDC Core §5.7 cũng nêu email không đảm bảo duy nhất/ổn định giữa các issuer (OWASP dẫn [OIDC Core §5.7](https://openid.net/specs/openid-connect-core-1_0.html#ClaimStability)).
- Rủi ro của tự liên kết im lặng: nếu tài khoản SutraApp có email A đăng ký bằng mật khẩu nhưng chưa xác minh, hoặc email bị tái sử dụng/đổi chủ (đặc biệt với email không phải Gmail hoặc Workspace), kẻ kiểm soát tài khoản Google trùng chuỗi email có thể chiếm tài khoản SutraApp; ngược lại, nếu email Google xác minh trùng tài khoản Người dùng đã có (đã xác minh) thì việc liên kết tiện lợi nhưng cần chủ tài khoản xác nhận.
- **Khuyến nghị cho SutraApp**:
  - Luồng an toàn (khuyến nghị): khi đăng nhập Google lần đầu, chưa tìm thấy `(iss, sub)`:
    - Nếu không có tài khoản SutraApp nào dùng email (đã chuẩn hoá) → tạo Người dùng mới (email đánh dấu đã xác minh vì Google `email_verified=true`), liên kết `(Google, sub)`.
    - Nếu đã có tài khoản SutraApp dùng email đó → **không tự liên kết**; chuyển sang bước "Xác nhận liên kết": yêu cầu Người dùng đăng nhập tài khoản SutraApp hiện có (mật khẩu hoặc phương thức hiện có), sau khi xác thực thành công thì tự động liên kết `(Google, sub)` vào tài khoản (một lần, có thông báo email) rồi đăng nhập. Trải nghiệm vẫn gần như "tự liên kết" sau khi chứng minh quyền sở hữu tài khoản, nhưng đúng OWASP/OIDC.
  - Nếu người sở hữu dự án vẫn muốn **tự liên kết ngay khi email Google `email_verified=true` trùng tài khoản**: phải ghi rõ thành **ADR quyết định chấp nhận rủi ro** (vì lệch hướng dẫn OWASP), kèm điều kiện siết: chỉ chấp nhận `email_verified` đúng kiểu boolean true (Google trả chuỗi `"true"` trong ví dụ ID token — phải parse cẩn thận); email đã chuẩn hoá (trim, lowercase; không tự xoá dấu chấm Gmail); `sub` chưa liên kết tài khoản khác; tài khoản đích đang hoạt động/không bị khoá; tài khoản đích chưa liên kết Google khác; ghi audit + gửi email thông báo "tài khoản vừa được liên kết với Google"; đăng nhập Google lần sau chỉ khớp `sub` đã lưu. Cảnh báo: ngay cả khi siết, đây vẫn là điểm yếu chuỗi liên kết email nếu hệ thống email không kiểm soát hoàn toàn.
  - Không gộp/tự chuyển liên kết khi `sub` đã thuộc tài khoản khác; không tự đổi email SutraApp khi email Google thay đổi.

**Xử lý trường hợp biên**
| Trường hợp | Hướng xử lý |
|---|---|
| ID token thiếu/`email_verified=false` | Từ chối tạo mới hay liên kết theo email; hiển thị lỗi thân thiện, hướng dẫn xác minh email (hoặc không cấp quyền dùng email đó). Không tin `email` để liên kết. |
| Tài khoản SutraApp bị khoá/vô hiệu hoá | Từ chối đăng nhập (kể cả qua Google); không tạo tài khoản trùng; thông báo chung "không thể đăng nhập" theo OWASP Authentication. |
| `(iss, sub)` đã liên kết với tài khoản khác | Không tự chuyển/gộp; đăng nhập đúng tài khoản sở hữu liên kết đó; ghi log. |
| Tài khoản đích đã liên kết một Google `sub` khác | Không ghi đè liên kết; yêu cầu gỡ liên kết cũ trước (có xác thực lại). |
| Email Google trùng email tài khoản nhưng tài khoản đó đã bị xoá mềm/khoá | Không liên kết; xử lý theo chính sách khoá. |
| Người dùng đổi email trên Google | Vì khóa theo `sub`, vẫn vào đúng tài khoản; **không** tự cập nhật email SutraApp; nếu muốn đổi email SutraApp phải qua luồng đổi email có xác minh (`email_verified` mới + thông báo). |
| Tài khoản chỉ có Google (không mật khẩu) muốn đặt mật khẩu | Cho đặt mật khẩu sau khi đăng nhập (hoặc qua reset tới email đã xác minh), yêu cầu re-auth; không lưu mật khẩu rỗng. |
| Gỡ liên kết Google | Yêu cầu phiên + re-auth; phải còn phương thức đăng nhập khác (mật khẩu) nếu không sẽ khoá tài khoản; thông báo; sau khi gỡ, không được dùng định danh cũ truy cập tài khoản ([OWASP Authentication — Secure Federated Account Linking](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html#secure-federated-account-linking)). |
| Tài khoản đích chưa xác minh email (đăng ký mật khẩu) | Không tự liên kết; nếu theo hướng an toàn: đăng nhập mật khẩu để liên kết, khi đó có thể đánh dấu email đã xác minh nhờ Google. |
| Google không trả `email` (thiếu scope) | Yêu cầu `scope=openid email`; nếu vẫn thiếu → không tạo tài khoản qua luồng này. |
| Code/state/nonce hết hạn, lặp lại, hoặc callback không có cookie `state` | Từ chối, xoá cookie tạm, bắt đầu lại luồng; `state`/`nonce` một lần dùng, TTL ngắn. |
| `access_type=offline` / refresh token của Google | Chỉ xin `access_type=offline` nếu thật sự cần gọi Google API thay mặt Người dùng; hiện tại để đăng nhập chỉ cần `openid email` nên **không** xin refresh token Google và không lưu token Google dài hạn ([Google OAuth Web Server — Refresh tokens](https://developers.google.com/identity/protocols/oauth2/web-server#offline)). |

### 2.7. Xác minh email và quên/đặt lại mật khẩu

**Token một lần dùng, lưu hash + hạn dùng**
- OWASP Forgot Password: token/code phải sinh bằng CSPRNG, đủ dài chống brute-force, liên kết với một Người dùng, **chỉ dùng một lần**, lưu trữ an toàn, hết hạn hợp lý; ưu tiên URL token random thay vì JWT ([OWASP Forgot Password — General Security Practices & Methods](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html#general-security-practices)).
- Thiết kế đề xuất: token 32 byte ngẫu nhiên (`crypto/rand`), base64url; DB lưu SHA-256 hash + `userId` + `purpose` (`verify_email`/`reset_password`) + `expiresAt` + `usedAt`; **chỉ dùng một lần** (atomic update `usedAt` khi đang null và chưa hết hạn); đặt lại mật khẩu thành công thì vô hiệu hoá mọi token reset khác của Người dùng; xác minh email thành công cũng vô hiệu hoá token cũ. Hạn dùng gợi ý: reset 1 giờ, xác minh 24 giờ (giá trị cụ thể là quyết định thiết kế, chưa có chuẩn bắt buộc).
- URL đặt lại phải dùng **HTTPS** và base URL **hard-code/validate theo allowlist**, không dựng từ header `Host` để tránh Host Header Injection ([OWASP Forgot Password — URL Tokens](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html#url-tokens)).
- Trang `GET` chứa token trong query cần `Referrer-Policy: no-referrer`; giới hạn brute-force token (rate-limit) ([OWASP Forgot Password — URL Tokens](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html#url-tokens)).
- Đặt lại mật khẩu: Người dùng nhập mật khẩu mới hai lần, áp dụng cùng chính sách mật khẩu với đăng ký; lưu Argon2id; gửi email thông báo đã đổi mật khẩu (không gửi mật khẩu trong email); **không tự đăng nhập lại** sau khi đặt lại (giảm phức tạp session/auth); hỏi hoặc tự động vô hiệu hoá mọi phiên hiện có ([OWASP Forgot Password — User Resets Password](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html#user-resets-password)). SutraApp chọn **tự động thu hồi tất cả phiên** sau đặt lại mật khẩu, người dùng đăng nhập lại.
- Chính sách mật khẩu theo OWASP Authentication/NIST: tối thiểu 15 ký tự nếu không MFA (hoặc tối thiểu 8 nếu có MFA — SutraApp MVP không MFA nên dùng ≥ 15 ký tự hoặc tối thiểu 12 kèm blocklist; OWASP nêu rõ < 15 ký tự yếu khi không MFA), tối đa ≥ 64 ký tự để hỗ trợ passphrase, cho phép mọi ký tự Unicode/khoảng trắng, không bắt buộc luật ký tự phức tạp, kiểm tra blocklist mật khẩu phổ biến/bị lộ ([OWASP Authentication — Implement Proper Password Strength Controls](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html#implement-proper-password-strength-controls)).
- Đổi mật khẩu khi đang đăng nhập: yêu cầu phiên active + **xác minh mật khẩu hiện tại**; sau đổi thu hồi mọi phiên khác + token reset còn hạn + gửi email thông báo ([OWASP Authentication — Change Password Feature](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html#change-password-feature)).

**Không lộ email có tồn tại hay không khi quên mật khẩu**
- Trả **cùng một thông điệp** cho email tồn tại và không tồn tại (ví dụ: "Nếu địa chỉ email này có trong hệ thống, chúng tôi sẽ gửi email hướng dẫn đặt lại mật khẩu."), và **thời gian phản hồi tương đương** (xử lý bất đồng bộ hoặc cùng luồng, không quick-exit) ([OWASP Forgot Password — Forgot Password Request](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html#forgot-password-request); [OWASP Authentication — Password recovery](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html#password-recovery)).
- Tương tự với đăng ký/xác minh email: thông báo trung tính, không tiết lộ email đã có tài khoản hay chưa qua HTTP status khác nhau ([OWASP Authentication — Error Codes and URLs](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html#error-codes-and-urls)).
- Giới hạn tần suất gửi email theo tài khoản (ví dụ tối đa 1 email/phút, 5 email/giờ/tài khoản — giá trị gợi ý) và theo IP, thêm CAPTCHA khi vượt ngưỡng; không khoá tài khoản vì yêu cầu quên mật khẩu ([OWASP Forgot Password](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html#forgot-password-request)).
- Không tiết lộ token trong log/URL referer; URL token chỉ dùng một lần; sau khi dùng redirect sang trang không còn token trên URL.

### 2.8. Tổng hợp phiên bản/API đã kiểm chứng

| Thành phần | Thông tin kiểm chứng | Nguồn |
|---|---|---|
| Next.js App Router | `cookies()` async; Server Components chỉ đọc, set/delete chỉ ở Server Function/Route Handler; không set cookie sau khi streaming | [nextjs.org/docs/app/api-reference/functions/cookies](https://nextjs.org/docs/app/api-reference/functions/cookies) |
| Next.js Proxy | `middleware` → `proxy` từ v16.0.0; mặc định Node.js runtime; khuyên chỉ kiểm tra lạc quan | [nextjs.org/docs/app/api-reference/file-conventions/proxy](https://nextjs.org/docs/app/api-reference/file-conventions/proxy) |
| Next.js BFF/Route Handler | Route Handler là endpoint công cộng; không nên để Server Component fetch qua Route Handler; cẩn thận header khi proxy | [nextjs.org/docs/app/guides/backend-for-frontend](https://nextjs.org/docs/app/guides/backend-for-frontend) |
| Go | go1.27.5 (2026-12-08); hỗ trợ 2 bản major gần nhất; `crypto/rand` CSPRNG; `net/http.CrossOriginProtection` từ 1.25 | [go.dev/doc/devel/release](https://go.dev/doc/devel/release); [pkg.go.dev/crypto/rand](https://pkg.go.dev/crypto/rand); [pkg.go.dev/net/http](https://pkg.go.dev/net/http@go1.27.5) |
| Gin | yêu cầu Go ≥ 1.25; `SetTrustedProxies` (mặc định tin mọi proxy — nguy hiểm); `SetCookieData(&http.Cookie{...})` từ v1.11+; phiên bản mới nhất: Chưa xác minh | [gin-gonic.com/en/docs](https://gin-gonic.com/en/docs/); [Trusted proxies](https://gin-gonic.com/en/docs/server-config/trusted-proxies/); [Cookie](https://gin-gonic.com/en/docs/server-config/cookie/) |
| golang-jwt/jwt/v5 | v5.4.0 (2026-11-30); `WithValidMethods`, `WithExpirationRequired`, `WithIssuer`, `WithAudience`, `WithLeeway`; từ chối `alg=none` mặc định | [pkg.go.dev/github.com/golang-jwt/jwt/v5](https://pkg.go.dev/github.com/golang-jwt/jwt/v5) |
| Google OIDC | Authorization Code flow; validate ID token: chữ ký JWKS + `iss` + `aud` + `exp` (+ `hd`); dùng `sub`, không dùng `email` làm định danh | [developers.google.com/identity/openid-connect/openid-connect](https://developers.google.com/identity/openid-connect/openid-connect); [OAuth web server](https://developers.google.com/identity/protocols/oauth2/web-server) |
| OWASP Cheat Sheets | Session Management; Authentication; Forgot Password; Password Storage; CSRF Prevention; JWT; OAuth2; HTTP Headers; (bản hiện hành 2026) | [cheatsheetseries.owasp.org](https://cheatsheetseries.owasp.org/) |
| RFC 9700 | OAuth 2.0 Security BCP (01/2025): PKCE, code flow, refresh token rotation + thu hồi khi reuse | [rfc-editor.org/rfc/rfc9700.html](https://www.rfc-editor.org/rfc/rfc9700.html) |
| MDN | Set-Cookie: `Secure`, `HttpOnly`, `SameSite`, `Path` không phải biện pháp bảo mật, `__Host-` yêu cầu `Path=/` không `Domain`; `__Host-Http-` mới, độ phủ trình duyệt: Chưa xác minh | [developer.mozilla.org/.../Set-Cookie](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Set-Cookie) |

---

## 3. Sơ đồ luồng đề xuất (text)

### 3.1. Đăng nhập bằng mật khẩu
```
Trình duyệt
  │ POST /api/v1/auth/login  {email, password}  (Caddy → Go Gin)
  ▼
Go Gin
  ├─ rate-limit theo tài khoản + IP; kiểm tra khoá tạm
  ├─ tìm Người dùng theo email chuẩn hoá; nếu không có vẫn chạy dummy Argon2id
  ├─ verify Argon2id (constant-time); thất bại → 401 thông điệp chung
  ├─ tạo auth_sessions mới (sessionId, family, expiresAt = now + 30d, ipHash, UA, authMethod=password)
  ├─ sinh refresh token 32 byte: cookie chứa sessionId.verifier; DB lưu SHA-256(verifier), generation=0
  ├─ ký access JWT HS256 (15m): sub, role, sid, jti, iat, exp, iss, aud; typ=at+jwt
  └─ Set-Cookie:
       __Host-sutra_at=<jwt>; Path=/; Secure; HttpOnly; SameSite=Lax; Max-Age=900
       __Host-sutra_rt=<sessionId>.<verifier>; Path=/; Secure; HttpOnly; SameSite=Lax; Max-Age=2592000
Trình duyệt lưu cookie (HttpOnly; JS không đọc được)
```

### 3.2. Render SSR trang cần trạng thái đăng nhập (Next Server Component gọi Go nội bộ)
```
Trình duyệt ──GET /tai-khoan (Cookie: __Host-sutra_at, __Host-sutra_rt)──▶ Caddy ──▶ Next.js
Next Server Component:
  cookieStore = await cookies()                     // chỉ đọc
  at = cookieStore.get('__Host-sutra_at')?.value
  ├─ không có at → render trạng thái Khách (hoặc client RefreshGate rồi router.refresh())
  └─ có at:
       fetch("http://gin:8080/api/v1/me", {
          headers: { Authorization: "Bearer " + at },   // KHÔNG gửi cookie refresh
          cache: "no-store"
       })
       ├─ 200 → Go verify chữ ký/claims + session sid active → trả DTO → render HTML đầy đủ (SSR)
       └─ 401 → KHÔNG refresh ở đây (không set được cookie); render khung Khách/RefreshGate
                 RefreshGate (client) → POST /api/v1/auth/refresh (Go) → router.refresh()
```
**Quy tắc**: Server Component/DAL (`server-only`) chỉ đọc access token, gọi Go nội bộ; không set/xoá cookie, không refresh, không đọc/trả refresh token cho client.

### 3.3. Gọi API từ client và refresh khi access hết hạn (lazy + single-flight + grace)
```
Tab A (Client Component):
  fetch('/api/v1/...', { method:'POST', credentials:'same-origin',
                        headers:{'Content-Type':'application/json','X-CSRF-Token':...} })
  ▶ Caddy → Go: verify Origin/Sec-Fetch-Site + CSRF + access JWT + session sid
  ◀ 200 → xong
  ◀ 401 (access hết hạn)
       → single-flight (Web Locks/BroadcastChannel) POST /api/v1/auth/refresh
            (cùng origin; qua Caddy → Go; Go KHÔNG cần access JWT nhưng cần refresh cookie + CSRF check)
Tab A, B cùng gửi refresh token generation N:
  Go: tra auth_sessions theo sessionId
      - session revoked/hết hạn → 401 + xoá cookie
      - khớp generation hiện tại (N) → xoay: generation=N+1, lưu hash verifier mới,
        giữ rotatedAt + successor trong grace window (10–30s); Set-Cookie cặp mới; 200
      - generation cũ (N-1) trình lại TRONG grace → trả idempotent cùng cặp successor (200), không thu hồi
      - generation cũ trình lại NGOÀI grace → REUSE: revoke cả sessionId, audit, xoá cookie, 401
  ◀ Set-Cookie access mới (15m) + refresh mới (30d) → browser tự cập nhật cookie
  → retry request 401 ban đầu; nếu vẫn 401/refresh 401 → chuyển trạng thái Khách/đăng xuất
```
- Tùy chọn: chủ động gọi refresh khi tab quay lại foreground hoặc access còn < 60 giây; không thay thế nhánh 401.
- Client không bao giờ nhận access/refresh token trong body JSON; chỉ nhận dữ liệu người dùng/trạng thái.

### 3.4. Đăng xuất / đổi mật khẩu
```
POST /api/v1/auth/logout (CSRF check)
  → Go: revoke sessionId hiện tại (revokedAt, reason=logout)
  → Set-Cookie __Host-sutra_at=; Max-Age=0 (đúng Path/Secure/HttpOnly/SameSite)
    Set-Cookie __Host-sutra_rt=; Max-Age=0

POST /api/v1/auth/password/change {currentPassword, newPassword} (phiên active + CSRF + re-auth)
  → verify currentPassword Argon2id
  → hash newPassword Argon2id (mật khẩu mới)
  → revoke mọi auth_sessions khác của userId; vô hiệu hoá reset/verify token còn hạn
  → (tùy chọn) xoay phiên hiện tại / cấp cookie mới
  → gửi email thông báo đổi mật khẩu

POST /api/v1/auth/password/reset {token, newPassword} (CSRF check, rate-limit)
  → tìm token hash chưa dùng, chưa hết hạn → atomic mark used
  → hash Argon2id; revoke TẤT CẢ auth_sessions của userId; vô hiệu hoá token reset khác
  → gửi email thông báo; KHÔNG tự đăng nhập; client chuyển về trang đăng nhập
```

### 3.5. Đăng nhập/lần đầu Google OAuth + liên kết (luồng an toàn khuyến nghị)
```
GET /api/v1/auth/google/start?returnTo=/...
  → Go tạo state + nonce + PKCE verifier; lưu transaction ngắn hạn (cookie HttpOnly SameSite=Lax/DB TTL)
  → 302 https://accounts.google.com/o/oauth2/v2/auth?
        response_type=code&scope=openid%20email&client_id=...&redirect_uri=https://<origin>/api/v1/auth/google/callback
        &state=...&nonce=...&code_challenge=...&code_challenge_method=S256
Google → người dùng đồng ý → 302 callback?code=...&state=...
GET /api/v1/auth/google/callback
  → kiểm state khớp transaction (một lần); lấy code verifier theo transaction
  → POST https://oauth2.googleapis.com/token (code, client_id, client_secret, redirect_uri, grant_type=authorization_code, code_verifier)
  → nhận id_token; validate: chữ ký JWKS Google (cache), iss ∈ {https://accounts.google.com, accounts.google.com},
     aud == client_id, exp > now, nonce khớp
  → xác định subject = (iss, sub); email = claim email đã chuẩn hoá; emailVerified = claim email_verified === true
  ├─ tìm oauth_identities theo (iss, sub):
  │    ├─ có → lấy userId; nếu tài khoản khoá → từ chối; ngược lại tạo session mới + Set-Cookie + redirect returnTo (allowlist)
  │    └─ chưa có:
  │         ├─ không có tài khoản nào dùng email (emailVerified=true):
  │         │     tạo Người dùng mới (emailVerified=true) + liên kết (iss, sub) + session + Set-Cookie + redirect
  │         ├─ đã có tài khoản dùng email:
  │         │     KHÔNG tự liên kết; chuyển sang màn hình "Đăng nhập tài khoản hiện có để liên kết Google"
  │         │     → Người dùng xác thực tài khoản SutraApp (re-auth) → liên kết (iss, sub) → thông báo email → session + cookie
  │         └─ emailVerified != true → từ chối liên kết/tạo mới theo email, hiển thị hướng dẫn
  └─ các trường hợp biên khác: xem bảng §2.6
```

### 3.6. Quên mật khẩu + xác minh email
```
POST /api/v1/auth/password/forgot {email}  (CSRF + rate-limit theo tài khoản & IP)
  → LUÔN trả 200 cùng thông điệp chung ("Nếu email có trong hệ thống…") và thời gian tương đương
  → nếu tìm thấy tài khoản: sinh token 32 byte CSPRNG; lưu SHA-256(token) + purpose=reset + expiresAt=+1h;
     vô hiệu hoá token reset cũ chưa dùng (tùy chọn); gửi email link https://<base cố định>/dat-lai-mat-khau?token=...
Người dùng mở link (trang có Referrer-Policy: no-referrer) → nhập mật khẩu mới 2 lần → POST reset (§3.4)

Đăng ký → tạo tài khoản emailVerified=false → sinh token verify (32 byte, hash SHA-256, hạn 24h)
  → gửi email link xác minh; POST /api/v1/auth/email/verify {token} → atomic dùng một lần → emailVerified=true
  → gửi lại email xác minh: rate-limit theo tài khoản + IP, thông điệp chung, vô hiệu hoá token cũ
```

---

## 4. Rủi ro và lưu ý

1. **Refresh trong SSR/Server Component/Proxy**: không thể set cookie mới; xoay refresh mà không cập nhật được cookie trình duyệt sẽ kích hoạt reuse detection → thu hồi oan cả họ. Tuyệt đối chỉ refresh qua phản hồi HTTP trực tiếp từ Go về trình duyệt; Next SSR chỉ đọc access token.
2. **`__Host-` vs `Path=/api/v1/auth`**: không thể có cả hai; `Path` không phải ranh giới bảo mật. Nếu chọn `__Host-` (khuyến nghị OWASP), cookie refresh đi kèm request trang tới Next — phải bảo đảm Next không log/không đọc/không trả cookie này ra HTML/client.
3. **Race nhiều tab**: cần grace window ngắn phía Go + single-flight phía client; grace quá dài làm yếu reuse detection, quá ngắn dễ đăng xuất oan khi mạng chậm.
4. **Thu hồi tức thời**: JWT access 15 phút nếu thuần stateless sẽ còn hiệu lực tới 15 phút sau đăng xuất/đổi mật khẩu. Cần kiểm tra `sid` trong session store (MongoDB, có index, cân nhắc cache ngắn) hoặc chấp nhận cửa sổ trễ (không khuyến nghị nếu yêu cầu thu hồi ngay).
5. **Tự liên kết Google theo email lệch OWASP**: OWASP nói không tự liên kết chỉ vì email trùng; nếu vẫn làm theo yêu cầu sản phẩm phải có ADR chấp nhận rủi ro + điều kiện siết; rủi ro chiếm tài khoản khi email có thể tái sử dụng/không ổn định hoặc tài khoản nội bộ chưa xác minh email.
6. **CSRF**: chỉ dựa SameSite là chưa đủ theo OWASP; phải có kiểm Origin/Fetch Metadata + JSON-only/custom header/signed double-submit; XSS vẫn phá được mọi phòng thủ CSRF nên CSP + tránh lưu token trong localStorage là bắt buộc.
7. **Gin sau Caddy**: quên `SetTrustedProxies` → mặc định tin mọi proxy → giả `X-Forwarded-For` vượt rate-limit/poison audit; `ClientIP()` chỉ đáng tin khi cấu hình đúng.
8. **Chuẩn hoá email**: trim/lowercase, thống nhất toàn hệ thống (đăng ký, Google, quên mật khẩu); không tự xoá dấu chấm Gmail; lưu cả email gốc và email chuẩn hoá nếu cần hiển thị.
9. **Rate-limit phân tán**: bộ đếm in-memory mất khi restart/không dùng chung nhiều instance; nếu chạy nhiều bản Go cần kho chung (Redis/MongoDB).
10. **Email giao dịch**: gửi bất đồng bộ để thời gian phản hồi forgot-password không lộ email tồn tại; tránh gửi trùng do retry; link dùng base URL cố định, không dùng header `Host`.
11. **Cookie của Go và Next**: chỉ Go set/xoá cookie xác thực; Next không set cookie trùng tên. Khi xoá phải khớp đủ thuộc tính; nếu Caddy/Go gộp nhiều `Set-Cookie` sai cách sẽ lỗi cookie — cần test tích hợp qua Caddy (hành vi Caddy với nhiều `Set-Cookie`: **Chưa xác minh** bằng tài liệu Caddy tại khảo sát này).
12. **Proxy Next/Server Actions**: nếu dùng Server Actions, cấu hình `allowedOrigins`/host sau Caddy; không dựa vào matcher Proxy để bảo vệ Server Action. Với kiến trúc SutraApp, ưu tiên không dùng Server Actions cho xác thực (để Go xử lý).
13. **Lưu log**: không log `Authorization`, `Cookie`, token reset, mật khẩu; `ipHash`/UA phục vụ quản lý thiết bị là dữ liệu cá nhân nhẹ — ghi rõ trong chính sách riêng tư (lưu ý ADR 0007 về dữ liệu cá nhân khi làm AI sau này).
14. **Thay đổi email**: phải xác minh email mới + thông báo email cũ (OWASP Authentication có mục Changing a User's Registered Email Address) — ngoài phạm vi bắt buộc MVP nhưng nên thiết kế cột `emailVerified` từ đầu.
15. **Phiên bản/API chưa kiểm chứng**: hỗ trợ `__Host-Http-` trên trình duyệt phổ biến; minor version Next.js mới nhất; phiên bản Gin mới nhất; chi tiết cấu hình Caddy forward header/Set-Cookie. Cần kiểm chứng khi triển khai.

---

## 5. Khuyến nghị cho SutraApp

1. **Phân tuyến request**: Trình duyệt gọi thẳng `/api/*` → Caddy → Go Gin cho toàn bộ API (kể cả auth). Next.js chỉ render trang; Server Components/DAL (`server-only`) đọc `cookies()` lấy access token, gọi Go nội bộ (`http://gin:8080`) bằng `Authorization: Bearer`, `cache: 'no-store'`; **không refresh, không set cookie, không gửi refresh token** trong SSR. Không dựng BFF Route Handler cho auth; không đặt logic refresh trong Proxy Next (chỉ có thể dùng Proxy cho redirect lạc quan nếu cần).
2. **Refresh**: duy nhất tại `POST /api/v1/auth/refresh` ở Go. Client refresh lười khi gặp 401 + tùy chọn chủ động khi tab foreground/sắp hết hạn; single-flight giữa các tab (Web Locks/BroadcastChannel nếu trình duyệt mục tiêu hỗ trợ, kèm fallback). Khi SSR gặp access hết hạn: render trạng thái Khách/RefreshGate → client refresh → `router.refresh()`.
3. **Cookie**: `__Host-sutra_at` (JWT, `Max-Age=900`) và `__Host-sutra_rt` (opaque, `Max-Age=2592000`); cả hai `Path=/`, không `Domain`, `Secure`, `HttpOnly`, `SameSite=Lax`; Go là nơi duy nhất set/xoá (`http.Cookie{MaxAge:-1}` khi logout). Không lưu token trong `localStorage`/`sessionStorage`. Nếu bắt buộc thu hẹp refresh còn `/api/v1/auth` thì phải chấp nhận `__Secure-sutra_rt` thay vì `__Host-` (ghi rõ đánh đổi trong ADR).
4. **Access JWT**: thư viện `golang-jwt/jwt/v5` (v5.4.0); thuật toán **HS256** với secret 32 byte CSPRNG từ biến môi trường/secret manager (OWASP JWT 2026: HMAC SHA-2 Recommended cho issuer=audience duy nhất; EdDSA/ES256 bị đánh dấu không khuyến nghị trong bối cảnh PQC — nếu sau này có service khác verify thì chuyển sang chữ ký bất đối xứng + JWKS + `kid`). Header `typ: at+jwt`; claims `sub`, `role` (`Admin`/`user`), `sid`, `jti`, `iat`, `exp` (15m), `iss`, `aud`; không PII. Parser bật `WithValidMethods([]string{"HS256"})`, `WithExpirationRequired()`, `WithIssuer`, `WithAudience`, `WithIssuedAt()`, `WithLeeway(30s)`. Middleware xác thực JWT rồi kiểm tra `auth_sessions` theo `sid` còn active (index unique) để thu hồi tức thì khi logout/đổi mật khẩu/khoá tài khoản.
5. **Refresh token & họ token**: opaque 32 byte `crypto/rand` base64url; cookie dạng `<sessionId>.<verifier>`; DB lưu `sessionId` + SHA-256(verifier) (so sánh constant-time), không lưu plaintext. Collection `auth_sessions` (userId, createdAt, lastUsedAt, expiresAt tuyệt đối +30 ngày, revokedAt, revokeReason, ipHash, userAgent, authMethod, generation) và collection token xoay vòng/hoặc document nhúng generation. Xoay mỗi refresh; grace window 10–30s trả idempotent successor cho token generation ngay trước; ngoài grace → thu hồi cả `sessionId` + audit. Đăng xuất thu hồi phiên hiện tại; đổi mật khẩu (yêu cầu mật khẩu hiện tại + re-auth) thu hồi mọi phiên khác; đặt lại mật khẩu thu hồi tất cả phiên và không tự đăng nhập.
6. **Mật khẩu & Argon2id**: hash mật khẩu Người dùng/Admin bằng Argon2id tối thiểu m=19 MiB, t=2, p=1 (tune theo phần cứng, mục tiêu < 1s); blocklist mật khẩu phổ biến; độ dài tối thiểu ≥ 15 ký tự (không MFA), tối đa ≥ 64, không luật ký tự phức tạp; so sánh constant-time; dummy hash khi email không tồn tại; thông báo lỗi đăng nhập/đăng ký generic, thời gian tương đương.
7. **CSRF & headers**: middleware Go cho mọi request thay đổi trạng thái: chỉ JSON; chặn `Sec-Fetch-Site: cross-site` + `same-site` (hoặc dùng `net/http.CrossOriginProtection` của Go 1.25+ nếu chạy được trong Gin, kiểm chứng tích hợp); kiểm `Origin`/`Referer` theo origin allowlist cấu hình; thêm signed double-submit `X-CSRF-Token` (HMAC gắn `sessionId`) hoặc tối thiểu custom header; không dùng GET cho thao tác thay đổi trạng thái. Không bật CORS. Security headers: HSTS, `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin` (trang reset: `no-referrer`), CSP cho trang Next (frame-ancestors), `Permissions-Policy`, bỏ `X-XSS-Protection` (không sao chép ví dụ cũ của Gin), `Cache-Control: no-store` cho phản hồi auth, ẩn `Server`/`X-Powered-By`. Cấu hình `SetTrustedProxies` của Gin đúng dải mạng Caddy và bật rate-limit đăng nhập (theo tài khoản + IP, exponential backoff, CAPTCHA sau ngưỡng), quên mật khẩu (theo tài khoản + IP, không khoá tài khoản).
8. **Google OAuth**: Authorization Code + PKCE S256 + `state` + `nonce` (cookie giao dịch HttpOnly `SameSite=Lax`, một lần dùng, TTL ngắn); redirect URI khớp chính xác; `scope=openid email` (không xin offline/refresh token Google); validate ID token: chữ ký JWKS cache, `iss`, `aud`, `exp`, `nonce`; định danh khóa `(iss, sub)`. `email_verified` phải đúng true mới dùng email. **Luồng liên kết khuyến nghị**: chưa có `(iss, sub)` và email chưa thuộc tài khoản nào → tạo Người dùng mới + liên kết; email đã thuộc tài khoản hiện có → không tự liên kết, yêu cầu đăng nhập tài khoản hiện có rồi tự động liên kết + gửi email thông báo. Nếu người sở hữu dự án vẫn yêu cầu tự liên kết ngay theo email Google đã xác minh → tạo ADR quyết định chấp nhận rủi ro, kèm điều kiện siết ở §2.6 và thông báo email. Xử lý đủ các ca biên ở bảng §2.6 (khoá tài khoản, `sub` thuộc tài khoản khác, đã liên kết Google khác, đổi email, gỡ liên kết).
9. **Xác minh email & quên mật khẩu**: token 32 byte CSPRNG, lưu SHA-256 + `userId` + purpose + `expiresAt` + `usedAt` (dùng một lần, atomic); reset hạn 1 giờ, verify hạn 24 giờ (giá trị cấu hình được); forgot-password luôn trả 200 cùng thông điệp chung + thời gian tương đương; link HTTPS từ base URL hard-code; trang reset `Referrer-Policy: no-referrer`; sau reset không tự đăng nhập, thu hồi mọi phiên, gửi email thông báo; đặt lại token cũ khi phát token mới (hoặc vô hiệu hoá khi dùng thành công).
10. **Kiểm thử tích hợp/e2e bắt buộc**: cookie flags và prefix qua Caddy; SSR với access hết hạn không làm treo/vòng lặp refresh; 2 tab refresh đồng thời (grace) và reuse ngoài grace thu hồi cả họ; logout/đổi mật khẩu thu hồi phiên ngay (access token cũ bị từ chối ở request kế tiếp); CSRF âm tính (cross-site form/fetch bị chặn) và dương tính; OAuth Google mock các ca biên; rate-limit forgot-password không lộ email tồn tại; test Meilisearch lỗi vẫn đăng nhập/đọc được (ADR 0002).

---

## 6. Điểm cần đưa vào `/speckit.plan`

- **Quyết định kiến trúc refresh**: Go là nơi duy nhất cấp/xoay/thu hồi token và set/xoá cookie; trình duyệt gọi `/api/*` trực tiếp qua Caddy; Next SSR chỉ đọc access token và gọi Go nội bộ; không refresh trong Server Component/Proxy/BFF. Ghi ADR cho lựa chọn này (có thể gộp chung ADR xác thực mới, ví dụ `0008-...`).
- **Đặc tả cookie**: `__Host-sutra_at` (15m, `Path=/`, `Secure`, `HttpOnly`, `SameSite=Lax`) + `__Host-sutra_rt` (30d, cùng thuộc tính), hoặc phương án `__Secure-` + `Path=/api/v1/auth` nếu người sở hữu dự án chọn tách path (cần ADR nêu đánh đổi); quy trình xoá cookie khi logout.
- **Đặc tả JWT**: HS256 + secret 32 byte, `typ=at+jwt`, claims `sub`, `role`, `sid`, `jti`, `iat`, `exp`, `iss`, `aud`; parser options golang-jwt v5; middleware kiểm session `sid` active; chính sách xoay secret/khoá khi cần.
- **Mô hình dữ liệu MongoDB**: `users` (email chuẩn hoá, emailVerified, passwordHash Argon2id nullable cho tài khoản Google-only, role `Admin`/Người dùng, status/locked, timestamps); `oauth_identities` (issuer, sub, userId, emailAtLink, unique `(issuer, sub)`); `auth_sessions` (sessionId, userId, generation, verifierHash SHA-256, createdAt, lastUsedAt, expiresAt, revokedAt, revokeReason, ipHash, userAgent, authMethod); `verification_tokens` (tokenHash, userId, purpose `verify_email`/`reset_password`, expiresAt, usedAt, createdAt) + index TTL; `audit_logs` (đăng nhập, refresh reuse, đổi mật khẩu, liên kết/gỡ Google); chính sách dọn dữ liệu hết hạn.
- **Danh sách endpoint Go** (đề xuất, có thể đổi khi thiết kế chi tiết): `POST /api/v1/auth/register`, `POST /api/v1/auth/email/verify`, `POST /api/v1/auth/email/resend`, `POST /api/v1/auth/login`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/logout`, `POST /api/v1/auth/logout-all`, `POST /api/v1/auth/password/forgot`, `POST /api/v1/auth/password/reset`, `POST /api/v1/auth/password/change`, `GET /api/v1/auth/google/start`, `GET /api/v1/auth/google/callback`, `POST /api/v1/auth/google/link` (hoặc luồng xác nhận liên kết), `DELETE /api/v1/auth/google/link`, `GET /api/v1/me`, quản lý phiên/thiết bị `GET /api/v1/auth/sessions`, `DELETE /api/v1/auth/sessions/{id}`; nội bộ cho Next: `GET /api/v1/me` chấp nhận `Authorization: Bearer` từ mạng nội bộ.
- **Middleware Gin**: xác thực access (JWT + session active), CSRF (Origin/Referer allowlist + Fetch Metadata + JSON-only/custom header hoặc signed double-submit), rate-limit (đăng nhập/forgot/register/verify/resend), `SetTrustedProxies` khớp Caddy, request ID + audit log không chứa bí mật, security headers API, `Cache-Control: no-store`.
- **Chính sách mật khẩu & token**: Argon2id tham số cụ thể; độ dài/blocklist; TTL token reset/verify; grace window refresh (giá trị cụ thể, ví dụ 15s) và quy tắc thu hồi họ; độ dài secret/JWT; chính sách xoay mặc định cho token cũ (chỉ generation-1 trong grace).
- **Chính sách liên kết Google**: quyết định giữa (a) khuyến nghị an toàn "xác nhận bằng đăng nhập tài khoản hiện có rồi liên kết" và (b) tự liên kết theo email đã xác minh (cần ADR chấp nhận rủi ro + điều kiện siết + thông báo email); bảng xử lý ca biên; xử lý tài khoản Google-only (đặt mật khẩu, gỡ liên kết).
- **Quy tắc SSR/Next**: DAL `server-only` đọc access token, gọi Go nội bộ bằng URL cố định từ biến môi trường, timeout, không log token, không chuyển tiếp cookie refresh; chiến lược UI khi access hết hạn (RefreshGate + `router.refresh()`), không dùng Server Actions cho auth (nếu dùng phải cấu hình `allowedOrigins`); nếu dùng Proxy Next thì chỉ redirect lạc quan.
- **Rate-limit & chống enumeration**: ngưỡng cụ thể theo tài khoản/IP, exponential backoff, CAPTCHA (nếu có), thông điệp lỗi chung, yêu cầu thời gian phản hồi tương đương, không khoá tài khoản vì quên mật khẩu.
- **Bảo mật vận hành**: biến môi trường/secret cho JWT, Google client secret, cấu hình Caddy forward header đúng (`Origin`, `Sec-Fetch-*`, `X-Forwarded-*`, nhiều `Set-Cookie`), headers tại Next/Caddy/Go tránh trùng lặp; chính sách log và che dữ liệu nhạy cảm.
- **Kế hoạch kiểm thử**: unit (sinh/verify JWT, Argon2id, hash refresh, grace/reuse, state/nonce/PKCE, chuẩn hoá email, rate-limit), integration với MongoDB + Caddy (cookie flags/prefix, Set-Cookie nhiều cookie, SSR hết hạn access, 2 tab refresh, logout/đổi mật khẩu thu hồi ngay, CSRF, forgot-password không lộ tồn tại, Meilisearch lỗi), e2e mobile + desktop cho đăng nhập/Google mock/đặt lại mật khẩu/SSR trạng thái Khách ↔ Người dùng (theo tinh thần ADR 0004 nếu chạm trang đọc), test bảo mật âm tính (cross-site, token reuse, cookie bị sửa).
- **Câu hỏi mở cần người sở hữu dự án chốt trước `/speckit.plan`**: (1) chọn `__Host-` `Path=/` hay `__Secure-` `Path=/api/v1/auth` cho refresh cookie; (2) tự liên kết Google theo email đã xác minh hay theo luồng xác nhận đăng nhập tài khoản hiện có (hoặc cả hai: mặc định an toàn, có tùy chọn cho người dùng); (3) thời hạn cụ thể token reset/verify và grace window; (4) có cần MFA/đăng nhập từ nhiều thiết bị + quản lý phiên trong MVP hay không; (5) gửi email giao dịch bằng nhà cung cấp nào (ảnh hưởng hàng đợi/retry, ngoài phạm vi nghiên cứu này).
- **Các điểm "Chưa xác minh" cần kiểm chứng khi triển khai**: minor version Next.js mới nhất; phiên bản Gin mới nhất; hành vi Caddy với nhiều `Set-Cookie`/forward `Sec-Fetch-*`/`Origin`; hỗ trợ `__Host-Http-` và Web Locks/BroadcastChannel trên trình duyệt mục tiêu; mức hỗ trợ của `net/http.CrossOriginProtection` khi bọc trong Gin (Go 1.25+).
