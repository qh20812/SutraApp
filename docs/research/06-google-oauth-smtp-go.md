# Nghiên cứu 06 — Google OAuth và gửi email SMTP (Mailpit cho dev) trong Go Gin cho SutraApp

> Khảo sát ngày 17/12/2026. Chủ đề: đăng nhập/đăng ký bằng Google OAuth (OpenID Connect) và email xác minh / đặt lại mật khẩu qua SMTP cho SutraApp.
> Nguồn ưu tiên: tài liệu Google Identity/OAuth, RFC 6749/7636/7519/9700 và OAuth 2.1 draft, OpenID Connect Core, OWASP Cheat Sheets, tài liệu Go (`x/oauth2`, `idtoken`, `go-oidc`, `net/smtp`, `go-mail`), Mailpit, MongoDB, tài liệu nhà cung cấp email.
> Quy ước: khẳng định quan trọng có URL nguồn; điểm chưa kiểm chứng ghi rõ **Chưa xác minh**.

---

## 1. Ràng buộc từ ADR và GLOSSARY

### 1.1. Từ `docs/adr/0001`–`0007`

- **ADR 0001 — chỉ tiếng Việt**: mọi email, tiêu đề, trang lỗi/trạng thái đăng nhập, trang đặt lại mật khẩu đều bằng tiếng Việt; không thêm trường ngôn ngữ hay tên Pali/Hán vào nội dung/đầu đề. Điều này không cản trở email tiếng Việt dùng UTF-8, nhưng cần kiểm tra hiển thị tiêu đề tiếng Việt qua Mailpit và hộp thư thật.
- **ADR 0002 — MongoDB là nguồn sự thật, Docker Compose**: tài khoản, `googleId`, token xác minh/đặt lại mật khẩu, trạng thái OAuth và hàng đợi email đều nên lưu trong MongoDB (nguồn sự thật của dự án). Mailpit là service thêm vào Docker Compose cho dev, không phải thành phần bắt buộc của production. Nguyên tắc "dịch vụ phụ lỗi thì phần đọc và tính năng tài khoản vẫn chạy" được vận dụng: Google OAuth hoặc SMTP lỗi không được làm sập ứng dụng hay mất tài khoản đã tạo.
- **ADR 0003, 0004, 0005, 0006**: không có ràng buộc trực tiếp lên xác thực/SMTP; không được sửa mô hình nội dung, trình đọc, URL `/kinh/...`, `/truyen/...`, `/than-chu/...` khi thêm luồng đăng nhập. Các thuật ngữ Kinh, Truyện, Thần chú, Đoạn, Hệ phái… giữ nguyên.
- **ADR 0007 — Hỏi SutraApp**: là tính năng giai đoạn 2, không thuộc phạm vi chủ đề này. Không đưa token xác thực, mã OAuth, email người dùng hay dữ liệu phiên vào kho tri thức/bất kỳ luồng AI nào (giai đoạn này chưa triển khai AI).

### 1.2. Từ `GLOSSARY.md`

- **Người dùng**: tài khoản cá nhân dùng để lưu và theo dõi việc tu học. Tài khoản tạo mới qua email + mật khẩu hoặc qua Google OAuth có vai trò **Người dùng** (không phải **Admin**).
- **Khách**: người chưa có tài khoản. Dùng "Khách" cho người chưa đăng ký/đăng nhập; không gọi tài khoản đã tạo là "Khách".
- **Admin**: người dùng có vai trò quản trị; chỉ Admin được khoá/mở khoá tài khoản Người dùng trong phạm vi chủ đề này.
- Không dùng các từ ở dòng `_Avoid_` trong `GLOSSARY.md` (kể cả các cách gọi sai cho tài khoản hoặc vai trò).
- Ràng buộc nghiệp vụ của chủ đề (tóm tắt để làm căn cứ thiết kế):
  - Khách đăng ký/đăng nhập bằng email + mật khẩu **hoặc** Google OAuth; Người dùng mới qua Google nhận vai trò Người dùng.
  - Nếu email Google **đã xác minh** (`email_verified == true`) trùng email tài khoản hiện có → tự liên kết với tài khoản đó.
  - Email xác minh + quên/đặt lại mật khẩu gửi qua interface `Mailer`, cấu hình SMTP bằng biến môi trường; dev dùng Mailpit/log, production dùng Resend/SES/SendGrid tuỳ chọn; nội dung tiếng Việt.
  - Tài khoản bị Admin khoá thì không đăng nhập (mọi phương thức) và không refresh được.

---

## 2. Phát hiện chính

### 2.1. Google OAuth 2.0 / OpenID Connect cho web server (Go Gin)

#### Luồng và endpoint

- Google hỗ trợ luồng **Authorization Code** cho web server: trình duyệt được chuyển tới authorization endpoint, Google trả `code` về `redirect_uri`, server đổi `code` tại token endpoint (có `client_secret`) để nhận `id_token` (và `access_token`). Google khuyến nghị dùng thư viện OAuth đã được kiểm chứng thay vì tự cài đặt giao thức ([Google OAuth 2.0 for Web Server Applications](https://developers.google.com/identity/protocols/oauth2/web-server)).
- Discovery document thực tế tại `https://accounts.google.com/.well-known/openid-configuration` công bố:
  - `issuer`: `https://accounts.google.com`
  - `authorization_endpoint`: `https://accounts.google.com/o/oauth2/v2/auth`
  - `token_endpoint`: `https://oauth2.googleapis.com/token`
  - `userinfo_endpoint`: `https://openidconnect.googleapis.com/v1/userinfo`
  - `jwks_uri`: `https://www.googleapis.com/oauth2/v3/certs`
  - `revocation_endpoint`: `https://oauth2.googleapis.com/revoke`
  - `id_token_signing_alg_values_supported`: `["RS256"]`
  - `scopes_supported`: `["openid","email","profile"]`
  - `code_challenge_methods_supported`: `["plain","S256"]`
  - `authorization_response_iss_parameter_supported`: `true`
  ([Google discovery document](https://accounts.google.com/.well-known/openid-configuration); Google cũng khuyên hard-code URL discovery rồi lấy endpoint từ đó và tôn trọng cache ([Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect))).
- Google yêu cầu `redirect_uri` trùng **chính xác** với URI đã đăng ký trong Google Cloud Console (kể cả scheme, chữ hoa/thường, dấu `/` cuối); cấu hình sai trả `redirect_uri_mismatch`. Google chỉ cho phép `http` với `localhost`/IP loopback; trên production bắt buộc HTTPS; không wildcard, không fragment, không userinfo, không path traversal ([Redirect URI validation rules](https://developers.google.com/identity/protocols/oauth2/web-server#uri-validation)).
- **Scopes tối thiểu**: `openid email profile`. `openid` là bắt buộc cho OpenID Connect; `email` cấp `email` và `email_verified`; `profile` có thể cấp `name`, `picture` (không được đảm bảo luôn có). Không cần scope Google API nào khác ([Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect); [OpenID Connect Core §5.4](https://openid.net/specs/openid-connect-core-1_0.html#ScopeClaims)).
- Không cần `access_type=offline` hay refresh token của Google vì SutraApp chỉ dùng Google để xác thực danh tính, không gọi Google API thay Người dùng. `access_token`/`refresh_token` của Google (nếu token endpoint vẫn trả `access_token`) không nên lưu; chỉ lấy `id_token` từ response để xác minh ([Google OAuth Web Server](https://developers.google.com/identity/protocols/oauth2/web-server)).

#### State, PKCE, nonce và CSRF

- **State chống CSRF**: RFC 6749 §10.12 yêu cầu client phải có biện pháp chống CSRF cho redirect URI, điển hình là `state` không đoán được, gắn với trạng thái của user-agent ([RFC 6749 §10.12](https://www.rfc-editor.org/rfc/rfc6749#section-10.12)). Google khuyên `state` là chuỗi ngẫu nhiên chất lượng cao (ví dụ ~30 ký tự) hoặc hash có chữ ký của trạng thái phiên, và **bắt buộc kiểm tra `state` nhận về trước khi xử lý code/error** ([Google OpenID Connect — Create/Confirm state](https://developers.google.com/identity/openid-connect/openid-connect); [Google OAuth Web Server — Step 4](https://developers.google.com/identity/protocols/oauth2/web-server)).
- **PKCE cho confidential web client**: có cần không? Câu trả lời theo chuẩn hiện hành là **nên bật**:
  - RFC 9700 (BCP 240, tháng 1/2025) nói client công khai **MUST** dùng PKCE; với client bí mật (confidential), dùng PKCE là **RECOMMENDED** vì bảo vệ mạnh trước đánh cắp/chèn authorization code, đồng thời giảm rủi ro CSRF; nếu dùng `nonce` của OpenID Connect thay thế thì cần các biện pháp phòng ngừa bổ sung ([RFC 9700 §2.1.1](https://www.rfc-editor.org/rfc/rfc9700#section-2.1.1)). RFC 9700 §2.1 cũng cho phép client đã chắc chắn authorization server hỗ trợ PKCE được dựa vào PKCE để chống CSRF ([RFC 9700 §2.1](https://www.rfc-editor.org/rfc/rfc9700#section-2.1)).
  - OWASP OAuth2 Cheat Sheet khuyên dùng Authorization Code + PKCE cho **mọi loại client**, kể cả SPA/native/web, và coi implicit grant là deprecated ([OWASP OAuth2 Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/OAuth2_Cheat_Sheet.html)).
  - Bản nháp **OAuth 2.1** (`draft-ietf-oauth-v2-1-18`, cập nhật 11/12/2026, **chưa phải RFC**) yêu cầu client dùng `code_challenge`/`code_verifier`, loại bỏ `plain` và yêu cầu authorization server hỗ trợ PKCE ([OAuth 2.1 draft](https://datatracker.ietf.org/doc/draft-ietf-oauth-v2-1/)).
  - Google: discovery công bố hỗ trợ `S256` ([discovery](https://accounts.google.com/.well-known/openid-configuration)); tài liệu Google dùng PKCE S256 cho OAuth client và có ví dụ Web Server confidential client gửi `code_challenge`/`code_challenge_method=S256` cùng `nonce`, rồi gửi `code_verifier` khi đổi code ([Google DPoP Adoption Guide](https://developers.google.com/identity/protocols/oauth2/resources/dpop-adoption); [Google OAuth for Native Apps](https://developers.google.com/identity/protocols/oauth2/native-app)).
  - **Kết luận**: dùng **Authorization Code + PKCE `S256`** cho cả web client bí mật; không dùng `plain`.
- Chi tiết PKCE (RFC 7636): `code_verifier` là chuỗi ngẫu nhiên mật mã 43–128 ký tự thuộc tập unreserved; khuyến nghị 32 octet ngẫu nhiên mã base64url không padding → 43 ký tự; `code_challenge = BASE64URL(SHA256(ASCII(code_verifier)))`; `plain` **SHOULD NOT** dùng trong triển khai mới ([RFC 7636 §4.1–4.2, §7.2](https://www.rfc-editor.org/rfc/rfc7636)).
- **Nonce chống replay ID token**: gửi `nonce` ngẫu nhiên trong request; Google trả lại nguyên vẹn trong claim `nonce` của ID token. Nếu đã gửi `nonce` trong request, client **MUST** kiểm tra ID token có `nonce` và bằng đúng giá trị đã gửi ([OpenID Connect Core §2, §3.1.3.7 bước 11](https://openid.net/specs/openid-connect-core-1_0.html#IDTokenValidation); [Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect)). OIDC Core cũng lưu ý `nonce` nên đủ entropy để tránh bị đoán ([OIDC Core §3.1.2.1](https://openid.net/specs/openid-connect-core-1_0.html#AuthRequest)).
- **Cookie giữ state**: nếu dùng cookie, cần `HttpOnly`, `Secure` (production), `SameSite=Lax` (callback của Google là điều hướng GET top-level từ site khác; `SameSite=Lax` gửi cookie cho top-level navigation an toàn, còn `Strict` có thể chặn và làm hỏng luồng đăng nhập; `SameSite` chỉ là lớp phòng thủ bổ sung, không thay thế state/PKCE) ([OWASP CSRF Prevention — SameSite](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#samesite-cookie-attribute)). `SameSite=Lax` không chặn được state-changing qua GET, nên endpoint callback phải kiểm state/PKCE và chỉ dùng một lần; các thao tác đổi mật khẩu/xác minh phải là POST ([OWASP CSRF Prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)).

#### Xác minh ID token và thông tin hồ sơ đáng tin cậy

- ID token là JWT ([RFC 7519](https://www.rfc-editor.org/rfc/rfc7519)) do Google ký; các claim cần dùng: `iss`, `aud`, `sub`, `exp`, `iat`, `nonce`, `email`, `email_verified`, `name`, `picture` (tùy chọn), `azp` (nếu có) ([Google OpenID Connect — ID token payload](https://developers.google.com/identity/openid-connect/openid-connect); [OpenID Connect Core §2](https://openid.net/specs/openid-connect-core-1_0.html#IDToken)).
- Google khuyên phải validate ID token trên server (chữ ký từ JWKS, `iss` là `https://accounts.google.com` hoặc `accounts.google.com`, `aud` bằng client ID của mình, `exp` chưa qua, và `hd` nếu có ràng buộc domain). Không dùng endpoint debug `tokeninfo` cho production; lấy khóa công khai từ `jwks_uri` và cache theo HTTP cache ([Google OpenID Connect — Validating an ID token](https://developers.google.com/identity/openid-connect/openid-connect)).
- OpenID Connect Core §3.1.3.7 yêu cầu kiểm: `iss` khớp issuer; `aud` chứa `client_id`; `exp` chưa qua; nếu có `azp` thì `azp` phải khớp `client_id`; chữ ký hợp lệ theo khóa của issuer; nếu đã gửi `nonce` thì claim `nonce` phải tồn tại và khớp; `iat` **có thể** dùng để từ chối token phát hành quá xa hiện tại (khoảng chấp nhận do client quy định). Với luồng code trực tiếp qua TLS tới token endpoint, spec cho phép dùng TLS server validation thay cho kiểm chữ ký, nhưng kiểm chữ ký bằng thư viện vẫn nên làm để phòng thủ nhiều lớp ([OpenID Connect Core §3.1.3.7](https://openid.net/specs/openid-connect-core-1_0.html#IDTokenValidation)).
- **`sub` là định danh bền vững, không dùng `email` làm khóa định danh**: Google nói rõ `sub` duy nhất trên toàn bộ tài khoản Google, không bao giờ tái sử dụng; một tài khoản Google có thể có nhiều email tại các thời điểm khác nhau, còn `email` có thể thay đổi và không đảm bảo duy nhất. Google khuyên dùng `sub` làm khóa định danh người dùng ([Google OpenID Connect — ID token claims](https://developers.google.com/identity/openid-connect/openid-connect)). OIDC Core §5.7 khẳng định chỉ tổ hợp `iss` + `sub` là định danh ổn định; `email` **MUST NOT** được dùng làm định danh duy nhất ([OIDC Core §5.7](https://openid.net/specs/openid-connect-core-1_0.html#ClaimStability)). Vì vậy lưu `googleId = sub` (unique) và chỉ dùng `email` để tìm/liên kết tài khoản khi `email_verified == true`.
- `email_verified` là boolean: `true` nghĩa là OP đã thực hiện bước xác minh để đảm bảo End-User kiểm soát email đó tại thời điểm xác minh ([OIDC Core §5.1](https://openid.net/specs/openid-connect-core-1_0.html#StandardClaims)). Chỉ tự động liên kết khi `email_verified == true`; nếu thiếu/false → từ chối liên kết/tạo tài khoản qua Google và thông báo tiếng Việt.
- **ID token thay vì gọi userinfo**: với scope `openid email profile`, ID token đã chứa đủ `sub`, `email`, `email_verified`, `name`, `picture`. Gói `go-oidc` khuyến nghị validate ID token thay vì gọi UserInfo vì ít round-trip hơn và được hỗ trợ tốt hơn ([go-oidc docs — Provider.UserInfo](https://pkg.go.dev/github.com/coreos/go-oidc/v3/oidc#Provider.UserInfo)). Chỉ gọi `userinfo_endpoint` nếu cần claim không có trong ID token; khi đó phải xác minh `sub` của UserInfo khớp `sub` của ID token ([OIDC Core §5.3.4](https://openid.net/specs/openid-connect-core-1_0.html#UserInfoResponseValidation)). MVP không cần gọi UserInfo.
- Không tin dữ liệu hồ sơ từ query string, form, hay JWT chưa xác minh chữ ký; không log `id_token`, `code`, `state`, `nonce` hay token đặt lại mật khẩu.

#### Thư viện Go cho OAuth/OIDC: so sánh và phát hiện quan trọng

| Lựa chọn | Ưu | Nhược / lưu ý |
|---|---|---|
| `golang.org/x/oauth2` (v0.38.0, 06/11/2026) + `golang.org/x/oauth2/google` | Thư viện chuẩn của Go cho OAuth2; có sẵn PKCE: `GenerateVerifier()` (32 octet ngẫu nhiên → 43 ký tự), `S256ChallengeOption`, `VerifierOption`; `Config.AuthCodeURL` khuyên dùng kèm PKCE S256; `Exchange` trả `*oauth2.Token`, `Token.Extra("id_token")`; lỗi token endpoint là `*oauth2.RetrieveError` có `ErrorCode`; `google.Endpoint` có sẵn AuthURL/TokenURL ([pkg.go.dev/x/oauth2](https://pkg.go.dev/golang.org/x/oauth2); [pkg.go.dev/x/oauth2/google](https://pkg.go.dev/golang.org/x/oauth2/google)) | Không tự xác minh ID token; cần thư viện xác minh JWT/OIDC đi kèm; `google.Endpoint` dùng AuthURL `https://accounts.google.com/o/oauth2/auth` (khác path `v2/auth` trong discovery nhưng cùng endpoint Google) |
| `github.com/coreos/go-oidc/v3/oidc` (v3.22.0, 03/12/2026) | OIDC đầy đủ: `NewProvider` đọc discovery và kiểm issuer khớp; `Provider.Endpoint()` lấy endpoint từ discovery; `Provider.Verifier(&oidc.Config{ClientID})`; `Verify` kiểm chữ ký (thuật toán theo discovery, mặc định RS256), `iss` (có ngoại lệ chấp nhận `accounts.google.com` cho Google), `aud`, `exp`, `nbf`; cache JWKS và tự fetch lại khi gặp `kid` mới; `Claims(&struct)` giải mã `email`, `email_verified`, `name`, `picture`; `IDToken` có `Subject`, `Issuer`, `Audience`, `Expiry`, `IssuedAt`, `Nonce` ([pkg.go.dev/go-oidc](https://pkg.go.dev/github.com/coreos/go-oidc/v3/oidc); [source verify.go](https://github.com/coreos/go-oidc/blob/v3.22.0/oidc/verify.go)) | **`Verify` KHÔNG kiểm tra `nonce`** — doc ghi rõ caller phải tự kiểm; `IDToken.Nonce` chỉ là dữ liệu đọc ra; cần tự so khớp `nonce`, `email_verified`, `iat`, `azp` (nếu cần); phụ thuộc thêm `go-jose` và phải gọi discovery lúc khởi tạo (cần timeout/retry) |
| `google.golang.org/api/idtoken` (v0.319.0, 14/12/2026) | Gói chính thức của Google; `idtoken.Validate(ctx, idToken, audience)` kiểm chữ ký bằng cert Google, kiểm `aud` (nếu truyền audience) và `exp`; trả `Payload{Issuer, Audience, Expires, IssuedAt, Subject, Claims map}`; cache cert nội bộ ([pkg.go.dev/idtoken](https://pkg.go.dev/google.golang.org/api/idtoken)) | Đọc source v0.319.0: `validate` **không kiểm `iss`**, **không kiểm `iat`**, **không kiểm `nonce`**, **không kiểm `email_verified`** — caller phải tự kiểm tất cả; gói nằm trong module `google.golang.org/api` lớn hơn và chỉ dành cho token Google; `ParsePayload` **không** validate ([source validate.go](https://github.com/googleapis/google-api-go-client/blob/v0.319.0/idtoken/validate.go)) |

- **Đề xuất**: dùng `golang.org/x/oauth2` cho luồng OAuth2/PKCE + `github.com/coreos/go-oidc/v3/oidc` cho discovery và xác minh ID token, rồi tự kiểm `nonce`, `email_verified` và `iat`. Nếu chỉ muốn phụ thuộc gói Google, `google.golang.org/api/idtoken` dùng được nhưng **bắt buộc** tự thêm các kiểm tra còn thiếu (`iss`, `nonce`, `email_verified`, `iat`), nếu không sẽ bỏ sót kiểm tra issuer/nonce. Tránh tự viết xác minh JWT bằng tay.
- **Danh sách kiểm tra ID token đề xuất (sau khi `Verify` thành công)**:

  | Kiểm tra | Giá trị/kết luận |
  |---|---|
  | Chữ ký | Hợp lệ với khóa Google (`RS256` theo discovery) |
  | `iss` | `https://accounts.google.com` hoặc `accounts.google.com` (go-oidc đã kiểm) |
  | `aud` | Chứa đúng `GOOGLE_CLIENT_ID` (go-oidc đã kiểm) |
  | `azp` | Nếu có, phải bằng `GOOGLE_CLIENT_ID` |
  | `exp` | Chưa quá hạn (go-oidc đã kiểm) |
  | `iat` | Không ở tương lai xa; ví dụ chấp nhận lệch tối đa vài phút (đề xuất 5 phút) |
  | `nonce` | Tồn tại và bằng `nonce` đã lưu cho state này (so sánh hằng thời gian) |
  | `sub` | Không rỗng; dùng làm `googleId` |
  | `email`, `email_verified` | Yêu cầu `email_verified == true` trước khi liên kết/tạo tài khoản với email đó |
  | `hd` | Không áp dụng (SutraApp mở cho mọi tài khoản Google, không giới hạn domain) |

- **Xử lý khi thư viện/Google lỗi**: nếu Google discovery/JWKS không tải được lúc khởi động, không nên làm sập toàn bộ ứng dụng; nên log lỗi, vô hiệu hoá nút Google (hoặc trả thông báo "Đăng nhập bằng Google tạm thời không khả dụng, vui lòng thử lại sau") trong khi đăng nhập email + mật khẩu và phần đọc vẫn chạy.

#### Xử lý các tình huống lỗi OAuth

| Tình huống | Hành vi đề xuất |
|---|---|
| Người dùng bấm huỷ / từ chối consent | Google redirect về callback với `error=access_denied` (và `state` nếu đã gửi) ([RFC 6749 §4.1.2.1](https://www.rfc-editor.org/rfc/rfc6749#section-4.1.2.1); [Google OAuth Web Server — Errors](https://developers.google.com/identity/protocols/oauth2/web-server)); kiểm tra `state` trước, xoá state dùng một lần, quay lại trang đăng nhập với thông báo tiếng Việt "Bạn đã huỷ đăng nhập bằng Google." Không tạo phiên, không log lỗi ở mức error. |
| `state` thiếu/sai/hết hạn/đã dùng | Từ chối, xoá cookie state, không đổi code; thông báo "Phiên đăng nhập đã hết hạn, vui lòng thử lại." Quay lại `/dang-nhap` (không tự chuyển tiếp tới URL lấy từ query — tránh open redirect). |
| Người dùng bấm Back/gửi lại callback (code đã dùng) | Token endpoint trả `invalid_grant` (qua `*oauth2.RetrieveError`); thông báo phiên đăng nhập hết hạn, yêu cầu thử lại; không log code. ([Google OAuth Web Server — Step 5 Errors](https://developers.google.com/identity/protocols/oauth2/web-server)) |
| Thiếu `id_token` trong token response | Từ chối đăng nhập, log lỗi cấu hình/Google, thông báo thân thiện. |
| ID token sai chữ ký / hết hạn / `nonce` sai / `aud` sai | Từ chối, log cảnh báo không chứa token; không tạo phiên. |
| `email_verified` thiếu hoặc `false` | Không tự liên kết, không tạo tài khoản bằng email Google; thông báo "Email Google của bạn chưa được xác minh. Vui lòng xác minh email hoặc đăng ký bằng email và mật khẩu." |
| Tài khoản bị Admin khoá | Từ chối đăng nhập (cả Google lẫn mật khẩu) và từ chối refresh; thông báo "Tài khoản của bạn đã bị khoá. Vui lòng liên hệ Admin." |
| Tài khoản Google (`sub`) đã liên kết với Người dùng khác | Ở luồng đăng nhập: `sub` đó chính là Người dùng sở hữu tài khoản Google — đăng nhập vào tài khoản đó (nếu không bị khoá). Nếu đang ở luồng "liên kết khi đã đăng nhập" và `sub` thuộc Người dùng khác: từ chối, không ghi đè `googleId`. Nếu email Google khớp tài khoản A nhưng `sub` đã gắn tài khoản B: từ chối (xung đột dữ liệu), log để Admin xử lý; không tự động gộp tài khoản. |
| Tài khoản hiện có đã có mật khẩu và đăng nhập Google cùng email | Nếu `email_verified == true` và tài khoản chưa có `googleId` (hoặc đã đúng `sub`): liên kết `googleId = sub`, đánh dấu email đã xác minh; giữ mật khẩu để Người dùng tiếp tục đăng nhập bằng cả hai cách (trừ trường hợp tài khoản chưa xác minh email — xem rủi ro §5.1). |
| Google trả `error=admin_policy_enforced`, `org_internal`, `invalid_client`, `redirect_uri_mismatch`… | Không hiển thị chi tiết kỹ thuật cho người dùng; log chi tiết (không chứa secret) cho vận hành; thông báo "Không thể đăng nhập bằng Google lúc này, vui lòng thử lại hoặc dùng email và mật khẩu." ([Google OAuth Web Server — Errors](https://developers.google.com/identity/protocols/oauth2/web-server)) |

- **Kiểm tra `iss` trong authorization response** (tùy chọn phòng thủ): discovery công bố `authorization_response_iss_parameter_supported: true`; có thể kiểm `iss` query param ở callback khớp `https://accounts.google.com`. RFC 9700 chỉ bắt buộc phòng chống mix-up khi client dùng nhiều authorization server; SutraApp chỉ dùng Google nên đây là lớp bảo vệ bổ sung ([discovery](https://accounts.google.com/.well-known/openid-configuration); [RFC 9700 §2.1](https://www.rfc-editor.org/rfc/rfc9700#section-2.1)).
- **Không làm lộ code/id_token qua trang callback**: callback nên xử lý xong rồi redirect ngay tới URL sạch không chứa tham số; không nhúng script bên thứ ba/analytics trên trang callback (code có thể lộ qua `Referer` hoặc script) ([Google OAuth Web Server — Step 4](https://developers.google.com/identity/protocols/oauth2/web-server); [RFC 9700 §4.2](https://www.rfc-editor.org/rfc/rfc9700#section-4.2); [RFC 6749 §3.1.2.5](https://www.rfc-editor.org/rfc/rfc6749#section-3.1.2.5)).

---

### 2.2. Tài khoản, liên kết Google và trạng thái khoá

- **Khóa định danh**: `googleId` lưu `sub` (tối đa 255 ký tự ASCII theo Google) và có unique index; không dùng email làm khóa chính ([Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect); [OIDC Core §5.7](https://openid.net/specs/openid-connect-core-1_0.html#ClaimStability)).
- **Unique index cho tài khoản Google**: nên tạo partial unique index trên `users.googleId` với `partialFilterExpression: { googleId: { $type: "string" } }` để bảo đảm duy nhất khi có giá trị mà không đụng các tài khoản chỉ đăng nhập mật khẩu không có trường này (MongoDB partial unique index chỉ áp dụng cho document khớp filter) ([MongoDB Partial Indexes](https://www.mongodb.com/docs/manual/core/index-partial/)). Email cũng nên có unique index sau khi chuẩn hoá `strings.ToLower(strings.TrimSpace(email))`; giữ cả email gốc/chuẩn hoá nếu cần hiển thị.
- **Quy trình phân giải tài khoản sau khi xác minh ID token** (đề xuất):
  1. `sub` đã tồn tại trong `users.googleId` → là tài khoản của chính Người dùng đó; kiểm tra `status != locked`; tạo phiên đăng nhập. Không tự đổi email tài khoản nếu `email` Google hiện tại khác email đã lưu (tránh chiếm quyền/trùng email); chỉ có thể cập nhật `name`/`picture` nếu muốn.
  2. `sub` chưa có:
     - Nếu `email_verified != true` → từ chối, không tạo/liên kết.
     - Tìm Người dùng theo email chuẩn hoá:
       - **Không có** → tạo Người dùng mới: `email`, `emailVerified: true`, `googleId: sub`, `role: Người dùng`, `status: active`, `name`, `picture` (nếu có); xử lý race bằng unique index + bắt lỗi duplicate key (`E11000`) rồi đọc lại bản ghi.
       - **Có tài khoản A**:
         - `A.googleId` đã có và khác `sub` → **xung đột**, từ chối, không ghi đè.
         - `A.googleId` rỗng → tự động liên kết theo yêu cầu: gán `googleId = sub`, `emailVerified = true`; nếu `A.status == locked` → từ chối đăng nhập (không tạo phiên). Nếu A trước đó **chưa xác minh email** và có mật khẩu → xem cảnh báo chiếm tài khoản trước ở §5.1.
- **Không cho đổi email trong MVP (khuyến nghị)**: `sub` ổn định còn email có thể đổi/không duy nhất ([OIDC Core §5.7](https://openid.net/specs/openid-connect-core-1_0.html#ClaimStability); [Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect)). Đổi email làm phức tạp việc liên kết theo email, gửi lại xác minh, token đang hiệu lực, phiên đăng nhập và hỗ trợ đăng nhập Google khi email Google thay đổi. Nếu sau này cần đổi email: tách luồng riêng, yêu cầu đăng nhập lại, xác minh email mới, kiểm tra trùng unique, vô hiệu token/phiên cũ và thông báo cho email cũ. Khi Người dùng đã có `googleId`, luôn đăng nhập bằng `sub`; không tự liên kết lại theo email mới.
- **Tài khoản bị Admin khoá**: đặt trường `status` (ví dụ `active`/`locked`) hoặc `lockedAt`; kiểm tra ở mọi điểm cấp phiên: đăng nhập mật khẩu, callback Google, refresh token/phiên, và không cấp phiên mới từ link đặt lại mật khẩu. Khi Admin khoá, nên thu hồi phiên/refresh token hiện có (ví dụ tăng `authVersion` hoặc xoá session/refresh tokens) để "không refresh được" có hiệu lực ngay. Mở khoá do Admin thực hiện; không tự mở khoá khi đặt lại mật khẩu.
- **Đăng ký bằng email + mật khẩu và xác minh email**: tài khoản tạo mới có `emailVerified: false` cho tới khi bấm link xác minh; không cho liên kết Google tự động vào tài khoản chưa xác minh mà không xử lý rủi ro ở §5.1. Có thể cho phép đăng nhập sau khi xác minh email (theo thiết kế xác thực chung của dự án) hoặc giới hạn tính năng; chủ đề này chỉ quy định việc gửi/xác minh token.

---

### 2.3. Gửi email trong Go: thư viện, SMTP, Mailpit và kiến trúc `Mailer`

#### So sánh thư viện

| Lựa chọn | Bảo trì / trạng thái | TLS, auth, context | Nhận xét cho SutraApp |
|---|---|---|---|
| `net/smtp` (stdlib Go 1.27.5) | Chuẩn thư viện; **đóng băng, không nhận tính năng mới**; là cơ chế mức thấp, không hỗ trợ DKIM, MIME attachment… ([pkg.go.dev/net/smtp](https://pkg.go.dev/net/smtp)) | Có `STARTTLS`, `AUTH` (PLAIN, CRAM-MD5); `SendMail` tự STARTTLS nếu server hỗ trợ; `PlainAuth` chỉ gửi mật khẩu qua TLS hoặc localhost; **không có tham số `context`/timeout** trong API; muốn implicit TLS (465) phải tự `tls.Dial` + `smtp.NewClient`; `SendMail` kiểm CR/LF cho địa chỉ envelope `from`/`to` bằng `validateLine` nhưng không kiểm header trong `msg` ([pkg.go.dev/net/smtp](https://pkg.go.dev/net/smtp); [source smtp.go](https://github.com/golang/go/blob/go1.27.5/src/net/smtp/smtp.go)) | Dùng được cho bản tối giản, nhưng phải tự dựng MIME, encode tiếng Việt, timeout, implicit TLS, xử lý lỗi tạm/thời. Không phải lựa chọn chính. |
| `github.com/wneessen/go-mail` (v0.8.2, 08/11/2026, MIT) | Đang bảo trì tích cực, phát hành thường xuyên; gói SMTP ban đầu fork từ `net/smtp` rồi mở rộng ([pkg.go.dev/go-mail](https://pkg.go.dev/github.com/wneessen/go-mail)) | Implicit SSL/TLS (`WithSSL()`, mặc định cổng 465), STARTTLS với policy `TLSMandatory`/`TLSOpportunistic`/`NoTLS` (mặc định `TLSMandatory`, TLS tối thiểu 1.2, timeout mặc định 15s), context (`DialAndSendWithContext`), timeout, nhiều cơ chế auth (PLAIN, LOGIN, CRAM-MD5, SCRAM, XOAUTH2…), template `html/template`/`text/template`, kiểm tra địa chỉ RFC 5322, tái dùng kết nối an toàn đồng thời, `SendError` có `IsTemp()` để phân loại lỗi tạm/thời, hỗ trợ DKIM ([pkg.go.dev/go-mail](https://pkg.go.dev/github.com/wneessen/go-mail)) | **Đề xuất**: đủ nhu cầu, context/timeout chuẩn, TLS rõ ràng, template tiếng Việt, xử lý lỗi tốt; không cần tự viết MIME. |
| `gopkg.in/gomail.v2` | Bản phát hành mới nhất là pseudo-version từ **11/04/2016**, không có `go.mod` hợp lệ, không còn được bảo trì ([pkg.go.dev/gomail.v2](https://pkg.go.dev/gopkg.in/gomail.v2)) | Có SSL/TLS, auth cơ bản nhưng API cũ, thiếu context/timeout hiện đại | Không dùng cho dự án mới. |
| `github.com/resend/resend-go/v4` (v4.17.0, 14/12/2026) | SDK chính thức của Resend, bảo trì tốt; v2 cũ hơn (v2.28.0, 10/2025) ([pkg.go.dev/resend-go/v4](https://pkg.go.dev/github.com/resend/resend-go/v4)) | Gọi HTTP API của Resend (không phải SMTP client); có webhook event `email.bounced`, `email.complained`… | Không cần cho MVP nếu dùng SMTP; có thể thêm driver `ResendMailer` sau nếu cần webhook bounce/complaint hoặc idempotency API. |

#### Mailpit cho dev

- Mailpit là SMTP server + web UI + REST API để xem email bị chặn trong môi trường dev; ảnh Docker chính thức `axllent/mailpit`; web UI mặc định cổng **8025**, SMTP mặc định cổng **1025** ([Mailpit features](https://mailpit.axllent.org/docs/); [Mailpit Docker images](https://mailpit.axllent.org/docs/install/docker/)).
- Mặc định SMTP của Mailpit **không mã hoá, không xác thực**; có thể bật STARTTLS/SSL-TLS và auth qua biến môi trường, cũng có chế độ `MP_SMTP_AUTH_ACCEPT_ANY=1` + `MP_SMTP_AUTH_ALLOW_INSECURE=1` cho test ([Mailpit SMTP server](https://mailpit.axllent.org/docs/configuration/smtp/); [Docker compose example](https://mailpit.axllent.org/docs/install/docker/)). Vì vậy app dev dùng `SMTP_HOST=mailpit` (nếu cùng Compose) hoặc `localhost`, `SMTP_PORT=1025`, `SMTP_TLS_MODE=none`, không user/pass.
- Mailpit có API v1 để phục vụ integration test (đọc message, link xác minh thay vì gửi thật) ([Mailpit API v1](https://mailpit.axllent.org/docs/api-v1/)).

#### Kiến trúc `Mailer` và xử lý lỗi gửi mail

- Interface đề xuất:

```go
type Message struct {
    To      string
    Subject string
    Text    string
    HTML    string
    ReplyTo string
}

type Mailer interface {
    Send(ctx context.Context, msg Message) error
}
```

- Driver:
  - `SMTPMailer`: dùng `go-mail`; cấu hình hoàn toàn từ biến môi trường; `From` lấy từ `SMTP_FROM_EMAIL`/`SMTP_FROM_NAME` cố định (không lấy từ input người dùng).
  - `LogMailer` (dev/test): ghi nội dung text + link ra logger có che token một phần hoặc dùng khi không có SMTP; hữu ích khi chạy test không cần Mailpit. Không dùng `LogMailer` ở production.
  - `RecordingMailer` trong unit test để kiểm tra nội dung/link/nỗ lỗi.
- **Gửi đồng bộ hay hàng đợi nền**:
  - Gửi đồng bộ trong HTTP request có ưu điểm đơn giản, dễ test, nhưng nhược điểm: SMTP chậm/lỗi làm tăng thời gian phản hồi; nếu chỉ gửi mail khi tài khoản tồn tại thì thời gian phản hồi khác nhau giữa email tồn tại/không tồn tại → **lộ thông tin qua timing**, trái khuyến nghị OWASP "thời gian phản hồi đồng nhất" ([OWASP Forgot Password Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)); gửi `go func()` không giới hạn sẽ mất mail khi restart và khó kiểm soát.
  - **Đề xuất MVP: outbox nhẹ trong MongoDB + worker nền trong cùng tiến trình**. Request chỉ ghi job (không chứa raw token), trả phản hồi đồng nhất ngay; worker nhặt job, sinh token (lưu hash), render email tiếng Việt, gửi qua `Mailer` với context timeout, retry lỗi tạm với backoff, đánh dấu lỗi vĩnh viễn. Cách này vừa tránh lộ timing, vừa không làm hỏng đăng ký/khiếu nại khi SMTP lỗi, vừa không lưu raw token trong DB. Nếu chấp nhận đơn giản hơn trong MVP, có thể gửi đồng bộ với timeout ngắn và cố định thời gian phản hồi cho quên mật khẩu, nhưng outbox vẫn an toàn hơn.
- **Quan trọng**: nếu outbox chứa sẵn link có raw token thì DB bị đọc sẽ lộ token đang hiệu lực, làm mất ý nghĩa "chỉ lưu hash". Vì vậy thiết kế đề xuất: job chỉ chứa `userId` + `kind` (`verify_email`, `reset_password`, `password_changed`); **worker sinh token ngay lúc gửi**, lưu hash + hạn dùng, gửi email chứa raw token rồi bỏ raw token khỏi bộ nhớ. Nếu gửi lại (retry), worker sinh token mới và vô hiệu token cũ cùng mục đích.
- **Gửi lỗi không làm hỏng đăng ký**: dù gửi mail thất bại, tài khoản/email đã đăng ký vẫn được giữ; phản hồi cho Khách vẫn là thông báo chung (ví dụ "Nếu email hợp lệ, chúng tôi đã gửi hướng dẫn…"), có nút "Gửi lại email xác minh" chịu rate-limit. Lỗi gửi được log (không log token/link đầy đủ) và retry nếu là lỗi tạm (`go-mail` `SendError.IsTemp()`; lỗi mạng/timeout cũng coi là tạm; lỗi 5xx vĩnh viễn như địa chỉ không hợp lệ thì không retry vô hạn).
- Với `Resend` qua SMTP: có thể thêm header `Resend-Idempotency-Key` để tránh gửi trùng khi retry ([Resend SMTP](https://resend.com/docs/send-with-smtp)); không phải nhà cung cấp SMTP nào cũng hỗ trợ header này.
- **Nội dung email tiếng Việt**:
  - Dùng template nhúng (`embed.FS`) hoặc file template cố định; HTML render bằng `html/template` (tự động escape theo ngữ cảnh HTML/CSS/JS/URL, chống XSS) ([pkg.go.dev/html/template](https://pkg.go.dev/html/template)); bản text thuần dùng `text/template` (không dùng `html/template` cho text vì sẽ escape `&`, `<`…). Không dùng `template.HTML` cho dữ liệu người dùng.
  - Email gồm 2 phần text + HTML (multipart/alternative); `go-mail` hỗ trợ template và alternative part ([pkg.go.dev/go-mail](https://pkg.go.dev/github.com/wneessen/go-mail)).
  - Tiêu đề tiếng Việt: kiểm tra encode header UTF-8/RFC 2047 hiển thị đúng trên Mailpit và Gmail thật bằng integration test; **Chưa xác minh** hành vi encode tiêu đề cụ thể của `go-mail v0.8.2` khi chưa chạy thử thực tế (cần test).
  - Nội dung gợi ý: lời chào, mục đích, nút/link dạng `APP_BASE_URL/...`, thời hạn token, ghi chú "Nếu bạn không thực hiện yêu cầu này, hãy bỏ qua email", không gửi mật khẩu trong email, không đưa token vào tiêu đề hay tên người gửi.
- **Chống header injection**:
  - Không ghép chuỗi tùy ý của người dùng vào header (`Subject`, `From`, `Reply-To`, custom headers); tiêu đề và template do code kiểm soát. `name` lấy từ Google là dữ liệu không tin cậy → chỉ dùng trong thân email (template escape) hoặc từ chối/ký tự CR/LF trước khi đưa vào header.
  - RFC 5322 không cho phép CR/LF thô trong nội dung header (ngoài folding) ([RFC 5322 §2.2](https://www.rfc-editor.org/rfc/rfc5322#section-2.2)). `net/smtp` chặn CR/LF ở địa chỉ envelope (`Mail`, `Rcpt`, `SendMail`) bằng `validateLine` nhưng không kiểm nội dung `msg` ([source smtp.go](https://github.com/golang/go/blob/go1.27.5/src/net/smtp/smtp.go)); `go-mail` có kiểm tra địa chỉ RFC 5322 ([pkg.go.dev/go-mail](https://pkg.go.dev/go-mail)). Dù vậy, chúng ta vẫn validate/sanitize mọi giá trị header ở lớp ứng dụng: địa chỉ người nhận lấy từ DB đã validate khi đăng ký (`net/mail.ParseAddress`), từ chối `\r`/`\n` trong mọi trường header tự tạo.
  - Địa chỉ `From` cố định thuộc domain đã xác thực của SutraApp, không lấy email Người dùng làm `From` (tránh giả mạo/SPF fail); nếu cần nhận phản hồi thì dùng `Reply-To` cố định.

---

### 2.4. Token xác minh email và đặt lại mật khẩu

- **Sinh token**: dùng `crypto/rand` (CSPRNG của hệ điều hành; `crypto/rand.Text()` từ Go 1.24 trả chuỗi base32 ngẫu nhiên ≥128 bit, nhưng để có 256 bit ta dùng `io.ReadFull(rand.Reader, b[:32])` rồi `base64.RawURLEncoding.EncodeToString` → 43 ký tự an toàn URL) ([pkg.go.dev/crypto/rand](https://pkg.go.dev/crypto/rand)). OWASP yêu cầu token được sinh bằng thuật toán ngẫu nhiên mật mã, đủ dài để chống brute-force, lưu an toàn, dùng một lần và hết hạn sau khoảng thời gian phù hợp ([OWASP Forgot Password Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)).
- **Chỉ lưu hash SHA-256**: token 256 bit ngẫu nhiên có entropy đủ lớn nên lưu `hex(SHA256(token))` (64 ký tự) là đủ; không cần salt (lập luận tương tự RFC 7636 §7.3 với `code_verifier` 256 bit: salt không tăng độ khó brute-force với chuỗi entropy cao) ([RFC 7636 §7.3](https://www.rfc-editor.org/rfc/rfc7636#section-7.3)). Không dùng SHA-256 trần cho mật khẩu người dùng (phần mật khẩu do thiết kế xác thực chung quyết định; dùng thuật toán băm mật khẩu chậm như Argon2id/bcrypt theo OWASP Password Storage — không lặp lại ở đây).
- **Bản ghi token** (collection `authTokens`):
  - `_id` hoặc `tokenHash`: `hex(SHA256(token))` (unique).
  - `userId`, `purpose` (`verify_email` | `reset_password`), `expiresAt`, `createdAt`.
  - Hạn dùng đề xuất: xác minh email **24 giờ**, đặt lại mật khẩu **30–60 phút** (cấu hình được; OWASP chỉ nói "thời gian phù hợp", không chốt số).
- **Dùng một lần + vô hiệu token cũ**:
  - Khi cấp token mới cho cùng `userId` + `purpose`: xoá/vô hiệu tất cả token cũ trước khi ghi token mới (ví dụ `deleteMany({userId, purpose})` rồi `insertOne` token hash mới; hoặc dùng transaction nếu MongoDB chạy replica set). Nếu worker retry sinh token mới, token cũ bị vô hiệu đúng như vậy.
  - Khi dùng: `FindOneAndDelete({_id: hash, purpose, expiresAt: {$gt: now}})` (hoặc `FindOneAndUpdate` đánh dấu `usedAt` với điều kiện tương tự) để bảo đảm hai request đồng thời chỉ một request thành công. Nếu không tìm thấy → token sai/hết hạn/đã dùng; luôn hiển thị thông báo chung "Liên kết không hợp lệ hoặc đã hết hạn."
- **TTL index MongoDB**: tạo TTL index trên `expiresAt` với `expireAfterSeconds: 0` để dọn token hết hạn. Lưu ý TTL index là single-field; background task của MongoDB chạy khoảng **60 giây/lần** và có thể xoá trễ hơn, nên **không được dựa vào TTL để kiểm tra hạn dùng** — mọi truy vấn dùng token vẫn phải kiểm `expiresAt > now` ([MongoDB TTL Indexes](https://www.mongodb.com/docs/manual/core/index-ttl/)).
- **Link và trang xử lý**:
  - Dạng `APP_BASE_URL/reset-password?token=<token>` và `APP_BASE_URL/verify-email?token=<token>`; `APP_BASE_URL` lấy từ biến môi trường đã validate (production bắt buộc `https://`), **không** dựng URL từ header `Host` để tránh Host Header Injection; OWASP nhấn mạnh không dựa vào Host header, URL phải hard-code hoặc validate theo danh sách tin cậy, dùng HTTPS ([OWASP Forgot Password — URL Tokens](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)).
  - Trang đặt lại/xác minh đặt header `Referrer-Policy: no-referrer` để tránh rò token qua `Referer` ([OWASP Forgot Password](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)).
  - **GET chỉ hiển thị form** (kiểm tra token còn hiệu lực để báo lỗi sớm nếu muốn, nhưng **không tiêu thụ token**); **POST mới tiêu thụ token và đổi mật khẩu/xác minh email**. Lý do: trình quét mail/email client có thể tự mở link GET trước khi Người dùng bấm; nếu GET tiêu thụ token, link sẽ chết. Đây là khuyến nghị thiết kế (không phải trích dẫn chuẩn).
  - Không ghi token đầy đủ vào access log/structured log; nếu reverse proxy ghi query string, cấu hình lọc hoặc tránh log query của các đường dẫn này (lưu ý vận hành).
  - Sau khi đặt lại mật khẩu: cập nhật mật khẩu theo chính sách chung, **không tự động đăng nhập**, gửi email thông báo "mật khẩu của bạn đã được thay đổi" (không gửi mật khẩu), vô hiệu các token đặt lại khác và **thu hồi phiên/refresh token hiện có** (tăng `authVersion` hoặc xoá phiên) ([OWASP Forgot Password — User Resets Password](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)). Đặt lại mật khẩu không mở khoá tài khoản đang bị Admin khoá.
  - Với tài khoản đăng nhập Google (không có mật khẩu): vẫn trả thông báo chung khi yêu cầu đặt lại; có thể không gửi link đặt lại mật khẩu (hoặc gửi hướng dẫn dùng Google) để tránh tạo mật khẩu ngoài ý muốn; nếu Người dùng vốn có cả mật khẩu thì xử lý bình thường.
- **Không lộ email có tồn tại hay không**:
  - Quên mật khẩu, gửi lại email xác minh: **luôn trả cùng một thông báo** cho dù email tồn tại hay không; **thời gian phản hồi đồng nhất** (outbox/asynchronous hoặc xử lý giống nhau), và rate-limit theo email + IP; OWASP nêu rõ các yêu cầu này ([OWASP Forgot Password — Forgot Password Request](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)).
  - Không khoá tài khoản khi có yêu cầu quên mật khẩu (tránh bị lợi dụng để DoS tài khoản người khác) ([OWASP Forgot Password — Account Lockout](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)).
  - Đăng ký bằng email đã tồn tại: cân nhắc thông báo chung "Nếu email hợp lệ, hãy kiểm tra hộp thư" và gửi email phù hợp (xác minh nếu tài khoản chưa xác minh, nhắc đăng nhập/đặt lại nếu đã có tài khoản) để hạn chế enumeration; nếu sản phẩm muốn báo "email đã được sử dụng" thì chấp nhận rủi ro enumeration — cần chốt trong plan.
  - Rate-limit: theo email (ví dụ tối đa 1 email/60 giây, 5 email/giờ cho cùng email) và theo IP (ví dụ 10 yêu cầu/giờ/IP cho các endpoint quên mật khẩu/gửi lại); đặt rate-limit **trước khi** tra cứu email để không tạo khác biệt trạng thái; chống brute-force token trên URL bằng rate-limit IP và hạn dùng ngắn ([OWASP Forgot Password](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)).

---

### 2.5. Vận hành email production: SPF/DKIM/DMARC, tốc độ gửi, bounce

- **Xác thực domain gửi**:
  - **SPF** (RFC 7208): bản ghi TXT `v=spf1 ... -all` cho domain gửi, chỉ định các máy chủ/nhà cung cấp được phép dùng domain trong `MAIL FROM`/HELO ([RFC 7208](https://www.rfc-editor.org/rfc/rfc7208)).
  - **DKIM** (RFC 6376): nhà cung cấp ký email bằng khóa riêng, công bố khóa công khai qua DNS theo selector (`<selector>._domainkey.<domain>`); chữ ký giúp người nhận kiểm tra email không bị sửa và đúng domain ([RFC 6376](https://www.rfc-editor.org/rfc/rfc6376)).
  - **DMARC** (RFC 7489): bản ghi TXT tại `_dmarc.<domain>` với `v=DMARC1; p=none; rua=mailto:...`; DMARC yêu cầu domain trong `From` (RFC 5322.From) phải **align** với domain đã pass SPF hoặc DKIM; `p=none` chỉ báo cáo, `p=quarantine`/`p=reject` mới chặn ([RFC 7489 §3.1, §4, §6.3](https://www.rfc-editor.org/rfc/rfc7489)). Thực hành: bắt đầu `p=none` có `rua`, kiểm tra tất cả nguồn gửi đều pass, rồi nâng dần `quarantine` → `reject` ([Resend — Implementing DMARC](https://resend.com/docs/dashboard/domains/dmarc)).
  - Gửi email xác thực từ **subdomain riêng** (ví dụ `auth.` hoặc `no-reply.` trên subdomain đã xác thực) để tách uy tín khỏi email marketing, và tắt open/click tracking cho email giao dịch ([Resend — Verified Domains](https://resend.com/docs/dashboard/domains/introduction)).
- **Lựa chọn nhà cung cấp**: cùng một driver SMTP (`go-mail`) dùng được với Mailpit (dev) và nhà cung cấp SMTP relay ở production.
  - Resend SMTP: host `smtp.resend.com`; cổng `465`/`2465` là implicit SSL/TLS, cổng `25`/`587`/`2587` là STARTTLS; username `resend`, password là API key; rate limit khi gửi SMTP giống API; hỗ trợ header `Resend-Idempotency-Key` ([Resend SMTP](https://resend.com/docs/send-with-smtp)). Lưu ý Resend không cung cấp log SMTP server để debug; email gửi qua SMTP vẫn hiện trong bảng emails của dashboard ([Resend SMTP FAQ](https://resend.com/docs/send-with-smtp)).
  - SES/SendGrid: dùng SMTP relay tương ứng; cấu hình `SMTP_HOST/PORT/USER/PASS/TLS_MODE` là đủ để đổi nhà cung cấp. **Chưa xác minh** chi tiết host/cổng/chính sách xác thực cụ thể của SES và SendGrid trong khảo sát này (chưa tải tài liệu chính thức của họ).
- **Giới hạn tốc độ gửi**: ngoài rate-limit ứng dụng theo email/IP, tôn trọng rate-limit của nhà cung cấp; với worker outbox nên giới hạn số job xử lý đồng thời (ví dụ 1–2 worker tuần tự) và backoff khi gặp lỗi 4xx/5xx tạm thời.
- **Xử lý bounce cơ bản**:
  - Phân biệt **hard bounce** (địa chỉ không tồn tại, hộp thư đầy vĩnh viễn → không gửi lại, đánh dấu email không hợp lệ/cần xác minh lại) và **soft bounce** (lỗi tạm thời → retry có giới hạn).
  - Qua SMTP, lỗi có thể chỉ trả về ngay ở phiên SMTP (đồng bộ); bounce bất đồng bộ sau đó cần đọc từ dashboard/webhook của nhà cung cấp. Với Resend, SDK `resend-go` có các event `email.bounced`, `email.complained`… để làm webhook; nếu chỉ dùng SMTP thì nên theo dõi dashboard hoặc thêm webhook API ([pkg.go.dev/resend-go/v4](https://pkg.go.dev/resend-go/v4); [Resend SMTP FAQ](https://resend.com/docs/send-with-smtp)). **Chưa xác minh** webhook có sẵn khi chỉ gửi qua SMTP hay phải tạo webhook/API key riêng trong dashboard Resend.
  - Không đưa địa chỉ người dùng vào `From`; `From` cố định trên domain đã xác thực; dùng `Reply-To` nếu cần.

---

## 3. Sơ đồ luồng (text)

### 3.1. Luồng đăng nhập Google (Authorization Code + PKCE + state + nonce)

```text
Trình duyệt                    Gin server                         MongoDB                 Google
    |                              |                                |                        |
    |-- GET /auth/google/start --->|                                |                        |
    |                              | sinh state, nonce, verifier    |                        |
    |                              | lưu {hash(state), nonce,       |                        |
    |                              |  verifier, expiresAt} (TTL 10m)-->|                        |
    |                              | Set-Cookie state (HttpOnly,    |                        |
    |                              | Secure, SameSite=Lax, Path=...) |                        |
    |<-- 302 accounts.google.com/o/oauth2/v2/auth?response_type=code&client_id=...&
    |    redirect_uri=...&scope=openid email profile&state=...&nonce=...&
    |    code_challenge=...&code_challenge_method=S256 --------------|----------------------->|
    |                                                                                         |
    |<-- 302 /auth/google/callback?code=...&state=... (hoặc ?error=access_denied&state=...) --|
    |                              |                                |                        |
    |-- GET /auth/google/callback ->| kiểm cookie state == query state,|                       |
    |                              | FindOneAndDelete(hash(state),   |                        |
    |                              |   expiresAt > now) -> {nonce, verifier}                   |
    |                              | xoá cookie state               |                        |
    |                              | nếu error -> huỷ, về trang đăng nhập thông báo            |
    |                              | Exchange(code, VerifierOption)  |----------------------->|
    |                              |<-- {id_token, access_token} (không lưu access_token) -----|
    |                              | Verify(id_token): chữ ký, iss, aud, exp, nbf (go-oidc)    |
    |                              | tự kiểm: nonce == nonce đã lưu, iat gần now, azp nếu có,  |
    |                              | email_verified == true, sub không rỗng                    |
    |                              | phân giải tài khoản theo sub/email (xem 3.2)              |
    |                              | nếu locked -> từ chối, không tạo phiên                     |
    |                              | tạo phiên/refresh token của SutraApp                       |
    |<-- 302 / (URL sạch, không chứa code) ----------------------------------------------------|
```

### 3.2. Phân giải tài khoản sau khi ID token hợp lệ

```text
sub = payload.sub; verified = payload.email_verified
email = normalize(payload.email)
|
|-- Tìm user theo googleId = sub
|     |-- CÓ (user B) --------------------------> nếu B.status == locked: từ chối
|     |                                             nếu không: đăng nhập B (không tự đổi email B)
|     |-- KHÔNG
|           |-- verified != true ----------------> từ chối (không tạo/không liên kết)
|           |-- Tìm user theo email = normalize(email)
|                 |-- KHÔNG ---------------------> tạo user mới:
|                 |                                 {email, emailVerified:true, googleId:sub,
|                 |                                  role: Người dùng, status: active}
|                 |                                 (unique email/googleId; bắt E11000 -> đọc lại)
|                 |-- CÓ (user A)
|                       |-- A.googleId != "" và != sub --> XUNG ĐỘT: từ chối, không ghi đè
|                       |-- A.status == locked ----------> từ chối
|                       |-- A.googleId == "" ------------> tự liên kết:
|                                                         A.googleId = sub; emailVerified = true
|                                                         nếu trước đó emailVerified == false:
|                                                           vô hiệu mật khẩu + thu hồi phiên + thông báo
|                                                         đăng nhập A (giữ mật khẩu nếu đã xác minh)
```

### 3.3. Gửi email xác minh / đặt lại mật khẩu qua outbox

```text
Request (đăng ký / quên mật khẩu / gửi lại xác minh)
  |
  |-- rate-limit theo email + IP (trước khi tra cứu) -- nếu vượt: trả 429/thông báo chung
  |-- tra cứu Người dùng (không tiết lộ kết quả ra response)
  |-- nếu cần gửi: insert emailOutbox {kind, userId, status: pending, nextAttemptAt: now}
  |-- luôn trả về CÙNG thông báo tiếng Việt ("Nếu email hợp lệ, hãy kiểm tra hộp thư...")
  |
Worker nền (poll MongoDB / claim job nguyên tử)
  |
  |-- claim job pending -> processing (FindOneAndUpdate)
  |-- nếu kind verify/reset:
  |     - sinh token 32 byte ngẫu nhiên (base64url)
  |     - xoá token cũ cùng userId+purpose; lưu sha256(token) + expiresAt (TTL index)
  |     - dựng link APP_BASE_URL/reset-password?token=... (hoặc /verify-email?token=...)
  |     - render HTML (html/template) + text (text/template) tiếng Việt
  |-- gọi Mailer.Send(ctx timeout 10s, msg)
  |     - thành công -> job sent
  |     - lỗi tạm & attempts < max -> job pending, nextAttemptAt = now + backoff
  |     - lỗi vĩnh viễn/hết attempts -> job failed + log (không log token/link)
  |
Người dùng bấm link trong email
  |
  |-- GET  /reset-password?token=...  -> kiểm tra (không tiêu thụ token), render form; Referrer-Policy: no-referrer
  |-- POST /reset-password            -> FindOneAndDelete(hash(token), purpose, expiresAt > now)
  |                                       - không thấy: lỗi chung "Liên kết không hợp lệ hoặc đã hết hạn"
  |                                       - hợp lệ: cập nhật mật khẩu (băm chậm), authVersion++ (thu hồi phiên),
  |                                                 xoá các token reset khác, gửi email "đã đổi mật khẩu",
  |                                                 KHÔNG tự đăng nhập; yêu cầu đăng nhập lại
  |-- GET/POST /verify-email?token=... -> tương tự: POST tiêu thụ token, set emailVerified = true
```

### 3.4. Sơ đồ trạng thái khoá tài khoản

```text
Admin khoá tài khoản
  -> users.status = locked (và authVersion++ / xoá phiên, refresh token)
Mọi luồng cấp phiên (mật khẩu, Google callback, refresh, đặt lại mật khẩu xong)
  -> đọc lại user; status == locked => 403/thông báo "Tài khoản đã bị khoá", không cấp phiên/không refresh
Admin mở khoá
  -> status = active; Người dùng đăng nhập lại bình thường (phiên cũ đã thu hồi vẫn không hồi sinh)
```

---

## 4. Lựa chọn thư viện và cấu hình đề xuất

### 4.1. Thư viện Go đề xuất

| Mục đích | Thư viện | Ghi chú |
|---|---|---|
| OAuth2 + PKCE | `golang.org/x/oauth2` (v0.38.0) + `golang.org/x/oauth2/google` (hoặc endpoint từ discovery) | `GenerateVerifier()`, `S256ChallengeOption`, `VerifierOption`; không tự viết PKCE |
| OIDC discovery + xác minh ID token | `github.com/coreos/go-oidc/v3/oidc` (v3.22.0) | Tự kiểm `nonce`, `email_verified`, `iat`, `azp`; dùng `VerifierContext` với timeout JWKS |
| Gửi SMTP | `github.com/wneessen/go-mail` (v0.8.2) | Driver SMTP duy nhất cho dev (Mailpit) và production (SMTP relay); context/timeout/TLS |
| Template | `html/template` + `text/template` (stdlib) | HTML tự escape; text thuần không escape |
| Token ngẫu nhiên | `crypto/rand` + `crypto/sha256` + `encoding/base64` (stdlib) | 32 byte → base64url; lưu hash SHA-256 |
| HTTP framework | Gin (theo stack dự án) | Cookie `http.SetCookie`/`c.SetCookie`; dùng `SameSiteLaxMode`, `Secure` theo môi trường |
| MongoDB | driver hiện có của dự án | Collections: `users`, `oauthStates`, `authTokens`, `emailOutbox`, `rateLimits` |
| Không cần trong MVP | `resend-go` SDK | Chỉ thêm nếu chuyển sang Resend HTTP API/webhook hoặc cần idempotency API |

- **Cấu hình `go-oidc`**: khởi tạo `oidc.NewProvider(ctx timeout, "https://accounts.google.com")` lúc startup (hoặc lazy có đồng bộ an toàn); `verifier := provider.Verifier(&oidc.Config{ClientID: cfg.GoogleClientID})`; lưu verifier dùng suốt vòng đời tiến trình (remote key set đã cache, không tạo mới mỗi request) ([pkg.go.dev/go-oidc](https://pkg.go.dev/github.com/coreos/go-oidc/v3/oidc)).
- **Cấu hình `x/oauth2`**: `oauth2.Config{ClientID, ClientSecret, RedirectURL, Scopes: []string{"openid","email","profile"}, Endpoint: provider.Endpoint()}`; `AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("nonce", nonce))`; `Exchange(reqCtx, code, oauth2.VerifierOption(verifier))`.
- **Cấu hình `go-mail`**:
  - STARTTLS (587): `mail.NewClient(host, mail.WithPort(587), mail.WithTimeout(10*time.Second), mail.WithTLSPolicy(mail.TLSMandatory), mail.WithUsername(user), mail.WithPassword(pass), mail.WithSMTPAuth(mail.SMTPAuthPlain))` (hoặc `SMTPAuthAutoDiscover` nếu nhà cung cấp yêu cầu; với Resend dùng PLAIN/LOGIN tùy server).
  - Implicit TLS (465): `mail.NewClient(host, mail.WithPort(465), mail.WithSSL(), mail.WithTimeout(...), ...)`.
  - Mailpit dev (1025, không TLS/auth): `mail.NewClient(host, mail.WithPort(1025), mail.WithTLSPolicy(mail.NoTLS), mail.WithTimeout(...))`; bỏ qua username/password/auth khi rỗng.
  - Không dùng `TLSOpportunistic` ở production (có thể fallback port 25 không mã hoá) ([pkg.go.dev/go-mail](https://pkg.go.dev/github.com/wneessen/go-mail)).
  - Gửi: `client.DialAndSendWithContext(ctx, msg)`; tạo `msg := mail.NewMsg()`, `FromFormat(cfg.FromName, cfg.FromEmail)`, `AddTo(to)`, `Subject(subject)`, `SetBodyString(mail.TypeTextPlain, text)`, `AddAlternativeString(mail.TypeTextHTML, html)`; hoặc dùng template methods của `go-mail` với `html/template`/`text/template`.

### 4.2. Biến môi trường đề xuất

| Biến | Ví dụ dev | Ví dụ production | Ghi chú |
|---|---|---|---|
| `APP_ENV` | `development` | `production` | Bắt buộc rõ ràng để chặn cấu hình không an toàn |
| `APP_BASE_URL` | `http://localhost:8080` | `https://sutraapp.example` | Không có `/` cuối; production phải `https://`; dùng dựng link trong email |
| `GOOGLE_CLIENT_ID` | `...apps.googleusercontent.com` | như dev/prod riêng | Không commit; bắt buộc nếu bật Google login |
| `GOOGLE_CLIENT_SECRET` | secret dev | secret prod | Không gửi ra client; không log |
| `GOOGLE_REDIRECT_URL` | `http://localhost:8080/auth/google/callback` | `https://sutraapp.example/auth/google/callback` | Trùng chính xác URI đăng ký trong Google Cloud Console |
| `GOOGLE_ISSUER` | `https://accounts.google.com` | như dev | Cố định; discovery lấy từ issuer |
| `MAIL_DRIVER` | `smtp` (Mailpit) hoặc `log` | `smtp` | `log` chỉ dev/test |
| `SMTP_HOST` | `mailpit` (trong Compose) / `localhost` | `smtp.resend.com` (hoặc SES/SendGrid) | |
| `SMTP_PORT` | `1025` | `587` (STARTTLS) hoặc `465` (implicit) | |
| `SMTP_USERNAME` | rỗng | `resend`/user của nhà cung cấp | Rỗng thì không gửi auth |
| `SMTP_PASSWORD` | rỗng | API key/secret | Không log, không commit |
| `SMTP_FROM_EMAIL` | `no-reply@sutraapp.local` | `no-reply@auth.sutraapp.example` | Thuộc domain đã xác thực SPF/DKIM/DMARC |
| `SMTP_FROM_NAME` | `SutraApp` | `SutraApp` | |
| `SMTP_TLS_MODE` | `none` | `starttls` hoặc `implicit` | Production phải khác `none`; khởi động fail nếu sai |
| `SMTP_TIMEOUT` | `5s` | `10s` | Timeout gửi mỗi email |
| `OAUTH_STATE_TTL` | `10m` | `10m` | Giới hạn ngắn; khớp hạn code OAuth (RFC 6749 khuyến nghị tối đa 10 phút) |
| `AUTH_VERIFY_TTL` | `24h` | `24h` | Hạn token xác minh email |
| `AUTH_RESET_TTL` | `30m` | `30m` | Hạn token đặt lại mật khẩu |
| `RATE_LIMIT_*` | giá trị test thấp | theo chính sách | Ví dụ email 5/giờ, IP 10/giờ cho quên mật khẩu |

- Khởi động production phải kiểm tra: `APP_BASE_URL` https; `SMTP_TLS_MODE` không phải `none`; `SMTP_FROM_EMAIL` thuộc domain hợp lệ; nếu thiếu `GOOGLE_*` thì tắt nút Google kèm log cảnh báo thay vì panic toàn app (hoặc panic nếu chính sách vận hành yêu cầu).
- `.env`/secret không commit; dùng `.env.example` chỉ chứa tên biến, không giá trị thật.

### 4.3. Mongo collections và index đề xuất

| Collection | Trường chính | Index / TTL |
|---|---|---|
| `users` | `email` (chuẩn hoá lowercase), `emailVerified`, `passwordHash` (nếu có), `googleId` (`sub`, nếu có), `name`, `picture`, `role`, `status`, `authVersion`, `createdAt`, `updatedAt` | unique `{email:1}` (trên email đã chuẩn hoá); partial unique `{googleId:1}` với `partialFilterExpression: {googleId: {$type: "string"}}` |
| `oauthStates` | `_id` = `sha256hex(state)`, `nonce`, `codeVerifier`, `redirectTo?` (chỉ path nội bộ đã allowlist), `createdAt`, `expiresAt` | TTL `{expiresAt:1}` `expireAfterSeconds: 0`; luôn kiểm `expiresAt > now` khi dùng |
| `authTokens` | `_id` = `sha256hex(token)`, `userId`, `purpose`, `createdAt`, `expiresAt` | TTL `{expiresAt:1}` `expireAfterSeconds: 0`; có thể index `{userId:1, purpose:1}` để xoá token cũ |
| `emailOutbox` | `kind`, `userId`, `status`, `attempts`, `nextAttemptAt`, `createdAt`, `updatedAt`, `lastError` (không chứa token) | index `{status:1, nextAttemptAt:1}`; TTL tuỳ chọn cho job đã gửi (ví dụ xoá sau 7 ngày) |
| `rateLimits` | `_id` = `<scope>:<hash(key)>:<window>`, `count`, `expiresAt` | TTL `{expiresAt:1}` `expireAfterSeconds: 0`; cập nhật nguyên tử `$inc`/upsert |

- Lưu ý TTL index của MongoDB chạy nền khoảng 60 giây/lần và có thể trễ ([MongoDB TTL Indexes](https://www.mongodb.com/docs/manual/core/index-ttl/)); vì vậy các điều kiện `expiresAt > now` trong truy vấn là bắt buộc, TTL chỉ dọn rác.
- Partial unique index cho `googleId` theo đúng ngữ nghĩa unique chỉ áp dụng cho document khớp filter ([MongoDB Partial Indexes](https://www.mongodb.com/docs/manual/core/index-partial/)).

### 4.4. Docker Compose Mailpit (dev)

```yaml
services:
  mailpit:
    image: axllent/mailpit
    restart: unless-stopped
    ports:
      - "1025:1025"   # SMTP
      - "8025:8025"   # Web UI — chỉ mở ở máy dev, không public ra Internet
    environment:
      MP_MAX_MESSAGES: 5000
      # Chỉ bật khi muốn app test đăng nhập SMTP trên Mailpit (không TLS):
      # MP_SMTP_AUTH_ACCEPT_ANY: 1
      # MP_SMTP_AUTH_ALLOW_INSECURE: 1
```

- Tham khảo cấu hình gốc từ tài liệu Mailpit ([Docker compose example](https://mailpit.axllent.org/docs/install/docker/); [SMTP server](https://mailpit.axllent.org/docs/configuration/smtp/)). Dev có thể bỏ map cổng 1025 ra host nếu app chạy trong cùng mạng Docker Compose; khi đó app dùng `SMTP_HOST=mailpit`.
- Kiểm tra email trong UI `http://localhost:8025`; integration test có thể gọi API v1 của Mailpit ([Mailpit API v1](https://mailpit.axllent.org/docs/api-v1/)) hoặc dùng `RecordingMailer` cho unit test.

### 4.5. Endpoint Gin đề xuất (tên minh hoạ)

- `GET /auth/google/start` (hoặc `/auth/google`): sinh state/nonce/verifier, lưu `oauthStates`, set cookie state, redirect Google.
- `GET /auth/google/callback`: kiểm state cookie/query, xoá state record + cookie, xử lý error, exchange code + PKCE, xác minh ID token, phân giải tài khoản, tạo phiên SutraApp, redirect URL sạch.
- `POST /auth/register`: tạo tài khoản email + mật khẩu (chưa xác minh), rate-limit, ghi outbox `verify_email`, trả thông báo chung.
- `POST /auth/verify-email/resend`: rate-limit, nếu tài khoản tồn tại và chưa xác minh thì ghi outbox; luôn thông báo chung.
- `GET /verify-email?token=...`: kiểm tra và hiển thị kết quả/form (không tiêu thụ token); `POST /verify-email` tiêu thụ token và đặt `emailVerified = true`.
- `POST /auth/forgot-password`: rate-limit theo email + IP, luôn thông báo chung; nếu tài khoản có mật khẩu thì ghi outbox `reset_password`.
- `GET /reset-password?token=...`: hiển thị form đặt mật khẩu mới (Referrer-Policy no-referrer); `POST /reset-password`: tiêu thụ token, cập nhật mật khẩu, thu hồi phiên, gửi thông báo đổi mật khẩu, yêu cầu đăng nhập lại.
- Kiểm tra `status == locked` trong middleware xác thực/refresh dùng chung (phần thiết kế phiên/refresh token của chủ đề xác thực chung).

---

## 5. Rủi ro và lưu ý

### 5.1. Chiếm tài khoản trước qua tài khoản email chưa xác minh (pre-hijack)

- Kịch bản: kẻ tấn công đăng ký email của nạn nhân bằng email + mật khẩu nhưng chưa xác minh email; sau đó nạn nhân đăng nhập Google bằng email đã xác minh đó → hệ thống tự liên kết theo yêu cầu, nhưng mật khẩu của kẻ tấn công **vẫn còn hiệu lực** → kẻ tấn công vẫn đăng nhập được.
- Giảm thiểu đề xuất: khi tự liên kết với tài khoản có `emailVerified == false` (cục bộ) và có `passwordHash`: (a) đánh dấu `emailVerified = true`, gán `googleId`; (b) **xoá/vô hiệu hoá mật khẩu hiện tại** (buộc Người dùng đặt lại mật khẩu qua luồng forgot-password nếu muốn dùng mật khẩu), (c) thu hồi toàn bộ phiên/refresh token hiện có, (d) gửi email thông báo liên kết. Với tài khoản đã xác minh email thì giữ mật khẩu để đăng nhập cả hai cách. Cần chốt đây là quyết định sản phẩm trong plan (không mâu thuẫn yêu cầu "tự liên kết": vẫn tự liên kết, chỉ vô hiệu mật khẩu chưa được chứng minh sở hữu).

### 5.2. Thư viện xác minh ID token bỏ sót claim

- `go-oidc` **không kiểm `nonce`**; `google.golang.org/api/idtoken` **không kiểm `iss`, `nonce`, `iat`, `email_verified`** ([source go-oidc verify.go](https://github.com/coreos/go-oidc/blob/v3.22.0/oidc/verify.go); [source idtoken validate.go](https://github.com/googleapis/google-api-go-client/blob/v0.319.0/idtoken/validate.go)). Nếu chỉ gọi `Verify`/`Validate` rồi tin ngay sẽ có lỗ hổng replay/nonce hoặc chấp nhận token sai issuer (với `idtoken`). Phải bọc trong một hàm `validateGoogleIDToken` duy nhất, có test cho từng trường hợp sai: `iss`, `aud`, `exp`, `iat` tương lai, `nonce`, `email_verified=false`, `sub` rỗng, chữ ký sai.

### 5.3. State/nonce/cookie

- `state` phải dùng một lần, lưu server-side (hoặc cookie có chữ ký nếu đơn giản), hết hạn ngắn; nếu chỉ so sánh cookie với query mà không xoá sau dùng → replay. Nếu dùng `SameSite=Lax` với callback top-level, vẫn cần kiểm `state` + PKCE (SameSite không thay thế CSRF token, và GET top-level vẫn gửi cookie) ([OWASP CSRF](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#samesite-cookie-attribute)).
- Không lưu `code`, `id_token`, `state` trong log/audit; không để URL callback/mật khẩu/token bị cache hoặc lộ qua Referer.
- `redirectTo` sau đăng nhập (nếu có) chỉ nhận path nội bộ bắt đầu bằng `/` và không phải `//`; không redirect tới URL tuyệt đối từ query để tránh open redirect ([RFC 9700 §2.1, §4.11](https://www.rfc-editor.org/rfc/rfc9700#section-2.1)).

### 5.4. Token đặt lại mật khẩu/xác minh email

- Không lưu raw token ở DB/outbox/log; chỉ lưu hash. Trong outbox, worker sinh token để không phải cất raw token chờ gửi.
- GET link không tiêu thụ token (tránh email scanner/link preview làm chết link); POST mới tiêu thụ. Token hết hạn/sai/đã dùng đều trả cùng thông báo.
- Đặt lại mật khẩu phải thu hồi phiên cũ và token cũ; không tự đăng nhập lại; không mở khoá tài khoản bị Admin khoá ([OWASP Forgot Password](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)).
- Rate-limit cả endpoint gửi mail (theo email/IP) và endpoint POST dùng token (theo IP); tránh brute-force token dù token 256 bit ([OWASP Forgot Password](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)).
- Không lộ email tồn tại: thông báo giống nhau, thời gian phản hồi đồng nhất (outbox giúp việc này), không khoá tài khoản khi có yêu cầu quên mật khẩu ([OWASP Forgot Password](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)).

### 5.5. Vận hành email

- Gửi email xác thực từ domain chưa cấu hình SPF/DKIM/DMARC dễ vào spam/bị chặn; bắt đầu DMARC `p=none` có báo cáo rồi mới siết ([Resend DMARC guide](https://resend.com/docs/dashboard/domains/dmarc); [RFC 7489](https://www.rfc-editor.org/rfc/rfc7489)).
- Không gửi đồng bộ không giới hạn trong request; không dùng goroutine fire-and-forget không theo dõi. Worker cần recover job kẹt `processing` sau crash/restart (ví dụ quá 5 phút thì trả về `pending`), backoff có giới hạn, tránh retry vô hạn với hard bounce.
- Retry có thể gửi trùng email; chấp nhận đánh đổi (link cũ bị vô hiệu khi token mới được sinh; email trùng gây khó chịu nhẹ nhưng an toàn hơn mất mail). Với Resend, có thể dùng `Resend-Idempotency-Key` ([Resend SMTP](https://resend.com/docs/send-with-smtp)).
- Bounce/complaint bất đồng bộ qua SMTP cần theo dõi dashboard/webhook; không có webhook thì không thể tự động hoá hoàn toàn việc đánh dấu email hỏng. **Chưa xác minh** chi tiết webhook Resend có khả dụng khi chỉ dùng SMTP (chưa tìm tài liệu xác nhận).
- **Chưa xác minh**: encode tiêu đề tiếng Việt của `go-mail v0.8.2` chưa được kiểm chứng thực tế trong khảo sát này; cần integration test với Mailpit + kiểm tra raw header (MIME encoded-word) trước khi chốt.
- **Chưa xác minh**: cấu hình SMTP chi tiết của Amazon SES và SendGrid (host, cổng, xác thực) chưa được đối chiếu tài liệu chính thức trong khảo sát này; khi chọn nhà cung cấp cần bổ sung nguồn.
- **Chưa xác minh**: Google có luôn trả `email_verified=true` cho mọi loại tài khoản Google/Workspace hay không; không được giả định — luôn kiểm claim.

### 5.6. Tài khoản và phiên

- Race condition khi hai callback Google đồng thời tạo/liên kết cùng email: dựa vào unique index `email` và `googleId`, bắt lỗi duplicate key rồi đọc lại; không dùng `upsert` mù quáng ghi đè `googleId` của tài khoản khác.
- Không tự đổi email tài khoản theo email Google (xem §2.2); không gộp hai tài khoản tự động khi xung đột `sub`/email.
- Khoá tài khoản phải chặn cả Google callback, đăng nhập mật khẩu, refresh token và phiên đang hoạt động (thu hồi khi khoá). Kiểm tra `locked` sau khi xác thực và trước khi cấp phiên; không tiết lộ trạng thái khoá cho người không nắm đúng thông tin đăng nhập.
- Không dùng `email` làm khóa ngoài cho phiên/liên kết; dùng `_id` nội bộ của Người dùng; `googleId` là `sub`.

---

## Khuyến nghị cho SutraApp

- **Google OAuth**: Authorization Code + **PKCE S256** + `state` một lần lưu server-side (Mongo `oauthStates` TTL 10 phút + cookie `HttpOnly; Secure; SameSite=Lax`) + `nonce`; scope tối thiểu `openid email profile`; không xin/không lưu refresh token hay access token Google; `redirect_uri` cố định từ biến môi trường, trùng khớp Google Cloud Console.
- **Thư viện OAuth/OIDC**: `golang.org/x/oauth2` (v0.38.0) + `github.com/coreos/go-oidc/v3/oidc` (v3.22.0); tự kiểm thêm `nonce`, `email_verified == true`, `iat` gần hiện tại, `azp` nếu có; chỉ dùng `sub` làm `googleId` unique.
- **Liên kết tài khoản**: tự liên kết khi email Google đã xác minh trùng tài khoản hiện có; nếu tài khoản cục bộ chưa xác minh email thì vô hiệu mật khẩu + thu hồi phiên cũ khi liên kết (chống pre-hijack); chưa cho đổi email trong MVP; mọi luồng cấp phiên/refresh đều chặn tài khoản bị Admin khoá.
- **Email**: interface `Mailer` + driver `go-mail` (v0.8.2) cấu hình qua biến môi trường + `LogMailer` cho dev/test + Mailpit (`axllent/mailpit`, SMTP 1025, UI 8025) trong Docker Compose; production yêu cầu TLS, dùng Resend/SES/SendGrid SMTP relay.
- **Outbox**: dùng outbox MongoDB + worker nền để gửi mail không chặn/không làm hỏng đăng ký, đồng nhất thời gian phản hồi, retry lỗi tạm; **worker sinh token lúc gửi** để DB chỉ giữ hash, không giữ raw token.
- **Token**: 32 byte `crypto/rand` → base64url 43 ký tự; chỉ lưu SHA-256 hash; dùng một lần bằng `FindOneAndDelete` nguyên tử; vô hiệu token cũ khi cấp mới; TTL index trên `expiresAt` nhưng luôn kiểm hạn trong query; link `APP_BASE_URL/...` dựng từ env, `Referrer-Policy: no-referrer`; GET chỉ hiển thị form, POST mới tiêu thụ token.
- **Bảo mật & chống enumeration**: quên mật khẩu/gửi lại xác minh luôn trả thông báo chung + thời gian đồng nhất + rate-limit theo email/IP; không khoá tài khoản khi có yêu cầu quên mật khẩu; đặt lại mật khẩu không tự đăng nhập, thu hồi phiên cũ, gửi email xác nhận.
- **Nội dung & header**: template HTML bằng `html/template`, text bằng `text/template`, nội dung tiếng Việt; `From` cố định trên domain đã xác thực; chặn CR/LF ở mọi giá trị header; không log token/code/id_token; không lưu mật khẩu trong email.
- **Production email**: cấu hình SPF, DKIM, DMARC (`p=none` có `rua` trước, sau đó `quarantine`/`reject`), gửi từ subdomain giao dịch, theo dõi bounce/complaint, rate-limit theo nhà cung cấp.

---

## Điểm cần đưa vào `/speckit.plan`

- **Quyết định & phụ thuộc**: chốt dùng `golang.org/x/oauth2` + `github.com/coreos/go-oidc/v3/oidc` cho OAuth/OIDC và `github.com/wneessen/go-mail` cho SMTP; ghi rõ phiên bản tối thiểu và lý do không dùng `net/smtp`/`gomail.v2`/`resend-go` trong MVP.
- **Biến môi trường & kiểm tra cấu hình**: liệt kê đầy đủ `APP_BASE_URL`, `GOOGLE_CLIENT_ID/SECRET/REDIRECT_URL`, `MAIL_DRIVER`, `SMTP_HOST/PORT/USERNAME/PASSWORD/FROM_EMAIL/FROM_NAME/TLS_MODE/TIMEOUT`, các TTL token/state, rate-limit; validate production (HTTPS, TLS không `none`, redirect URI tuyệt đối); `.env.example` không chứa secret.
- **Mongo schema & index**: `users` (unique email chuẩn hoá, partial unique `googleId`), `oauthStates` (TTL), `authTokens` (TTL + index userId/purpose), `emailOutbox` (index status/nextAttemptAt), `rateLimits` (TTL); nêu rõ TTL chỉ dọn rác, truy vấn luôn kiểm `expiresAt > now`.
- **Route & handler Gin**: `/auth/google/start`, `/auth/google/callback`, đăng ký/đăng nhập mật khẩu (tích hợp với chủ đề xác thực chung), `/verify-email` (GET form + POST tiêu thụ), `/auth/verify-email/resend`, `/auth/forgot-password`, `/reset-password` (GET form + POST tiêu thụ); tên route tiếng Việt/thân thiện nhất quán với web.
- **State/PKCE/nonce**: lưu `{hash(state), nonce, verifier, expiresAt}`; cookie `HttpOnly`, `Secure` theo môi trường, `SameSite=Lax`, `Path=/auth/google`, `Max-Age=600`; tiêu thụ state một lần bằng `FindOneAndDelete`; xử lý đủ nhánh `error=access_denied`, thiếu/sai/hết hạn state, callback lặp.
- **Xác minh ID token**: một hàm duy nhất kiểm chữ ký, `iss`, `aud`, `azp` (nếu có), `exp`, `nbf`, `iat`, `nonce`, `sub`, `email_verified`; unit test từng trường hợp token sai/hết hạn/sai nonce/sai audience; không gọi userinfo nếu không cần.
- **Phân giải tài khoản**: viết rõ decision tree `sub` → email → tạo mới/liên kết/xung đột; quyết định xử lý tài khoản cục bộ chưa xác minh khi liên kết (xoá mật khẩu + thu hồi phiên hay yêu cầu xác nhận); thống nhất không cho đổi email trong MVP; xử lý race bằng unique index + `E11000`.
- **Trạng thái khoá**: trường `status`/`lockedAt`, kiểm tra ở đăng nhập mật khẩu, Google callback, refresh token/phiên; Admin khoá thì thu hồi phiên/refresh token; test Người dùng bị khoá không đăng nhập được bằng cả hai cách và không refresh được.
- **Mailer & template**: định nghĩa interface `Message`/`Mailer`, driver SMTP (`go-mail`), LogMailer; template HTML + text tiếng Việt cho 4 email (xác minh, đặt lại mật khẩu, thông báo đổi mật khẩu, thông báo liên kết Google nếu có); `From` cố định; hàm chặn CR/LF header; test bằng Mailpit/RecordingMailer.
- **Outbox & worker**: lược đồ job `{kind, userId, status, attempts, nextAttemptAt}` không chứa raw token; worker claim nguyên tử, sinh token lúc gửi, backoff lỗi tạm, giới hạn attempts, recover job kẹt sau crash; dừng sạch theo context khi shutdown.
- **Token & link**: sinh 32 byte `crypto/rand` → base64url; lưu SHA-256 hash; vô hiệu token cũ trước khi cấp mới; tiêu thụ một lần nguyên tử; GET không tiêu thụ, POST tiêu thụ; `Referrer-Policy: no-referrer`; không log token; test hết hạn/đã dùng/token cũ bị vô hiệu.
- **Không lộ email tồn tại**: quên mật khẩu/gửi lại xác minh trả cùng thông báo, thời gian đồng nhất (outbox), rate-limit theo email + IP trước khi tra cứu; không khoá tài khoản khi có yêu cầu quên mật khẩu; test so sánh response cho email tồn tại/không tồn tại.
- **Đặt lại mật khẩu**: áp dụng chính sách mật khẩu chung, không tự đăng nhập, thu hồi phiên/refresh token cũ, gửi email thông báo, vô hiệu token reset khác; tài khoản bị khoá vẫn bị chặn đăng nhập sau khi đổi mật khẩu.
- **Docker Compose & test**: thêm service `mailpit` (`axllent/mailpit`, cổng 1025/8025) cho dev; integration test với mock OIDC server (`oidctest`/`httptest` ký JWT) + Mailpit API/RecordingMailer; e2e phủ: đăng ký mới qua Google, liên kết tài khoản mật khẩu đã xác minh, liên kết tài khoản chưa xác minh, email chưa xác minh, người dùng huỷ, state hết hạn, `sub` thuộc tài khoản khác, tài khoản bị khoá, gửi lại mail sau lỗi SMTP.
- **Production checklist**: cấu hình SPF/DKIM/DMARC (`p=none` có `rua` → `quarantine`/`reject`), domain/subdomain gửi, nhà cung cấp SMTP (Resend/SES/SendGrid), theo dõi bounce/complaint, tắt tracking trên email xác thực, ghi log vận hành không chứa PII/token.
- **Tài liệu/ADR**: nếu các quyết định trên (PKCE web, outbox, chính sách pre-hijack, không đổi email trong MVP, cấu hình Mailpit) được chốt, cân nhắc ghi ADR mới đánh số tiếp theo và cập nhật thuật ngữ vào `GLOSSARY.md` nếu xuất hiện khái niệm miền mới.
