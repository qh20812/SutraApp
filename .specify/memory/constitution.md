<!--
Sync Impact Report
Version change: template chưa đánh số (bản nháp) → 1.0.0
Modified principles:
- [PRINCIPLE_1_NAME] → I. Nội dung Tiếng Việt & Thuật ngữ Chuẩn (NON-NEGOTIABLE)
- [PRINCIPLE_2_NAME] → II. Trình đọc & Định dạng Do Code Kiểm soát (NON-NEGOTIABLE)
- [PRINCIPLE_3_NAME] → III. Kiến trúc Monolith, Dữ liệu & Tìm kiếm
- [PRINCIPLE_4_NAME] → IV. Frontend CSS Thuần & Glass iOS "Kính trong, Ánh trà ấm"
- [PRINCIPLE_5_NAME] → V. Chất lượng, TDD & Kiểm chứng (NON-NEGOTIABLE)
Added sections:
- Additional Constraints (thay placeholder [SECTION_2_NAME])
- Development Workflow & Quality Gates (thay placeholder [SECTION_3_NAME])
Removed sections: Không có (các placeholder của template đã được thay thế hoàn toàn)
Follow-up TODOs: Không có
Cập nhật 2026-12-19 (PATCH 1.0.0 → 1.0.1): cập nhật ví dụ số ADR mới trong Development Workflow
  thành `0013-...` trở đi do đã có ADR 0008–0012; không đổi nguyên tắc.
Ghi chú đối chiếu: Đã đọc AGENTS.md, GLOSSARY.md và toàn bộ docs/adr/0001–0012 trong repo.
  ADR 0008–0012 làm rõ/bổ sung ADR 0002, 0004, 0006 (chuẩn hoá Meilisearch tích hợp, xác thực/phiên,
  MongoDB replica set, biên cuối Kinh/font, glass mặc định gần đục + Giảm trong suốt); không phát hiện
  mâu thuẫn với yêu cầu. Các ADR 0008–0012 đã được đưa vào hiến pháp để không trái quyết định đã chốt.
-->
# SutraApp Constitution

## Core Principles

### I. Nội dung Tiếng Việt & Thuật ngữ Chuẩn (NON-NEGOTIABLE)
Toàn bộ nội dung, giao diện, email, thông báo lỗi và tài liệu dành cho người đọc PHẢI viết bằng
tiếng Việt. Dự án KHÔNG có thực thể Bản dịch, KHÔNG có trường ngôn ngữ hay cơ chế chuyển ngữ, và
KHÔNG thêm tên Pali/Hán vào nội dung hoặc đầu đề (ADR 0001). Mọi thuật ngữ miền PHẢI dùng đúng từ
in đậm trong `GLOSSARY.md` và KHÔNG dùng các từ ở dòng `_Avoid_`; các cặp dễ nhầm phải giữ tách biệt:
Bộ (không phải danh mục), Phẩm/Tụng phẩm (không phải chương), Nhóm kinh (không phải mục lục/chương),
Toàn văn, Nhãn số phẩm ≠ Nhãn số kinh, Hệ phái (không phải tông phái/truyền thống), Đoạn (không phải
câu), Thần chú (không phải Mật chú/mantra), Lời chú (không phải câu chú), Chủ đề chỉ dùng cho Truyện,
Tag chỉ dùng cho Kinh/Thần chú, Ưa thích ≠ Highlight ≠ Tủ kinh ≠ Tiến độ đọc, Số lần gợi ý ≠ Mục tiêu,
Hỏi SutraApp (không phải chatbot/AI Phật giáo).

Dự án có đúng ba loại nội dung: **Kinh** (thuộc đúng một Bộ, thừa hưởng Hệ phái Đại thừa hoặc Nam tông;
ba mẫu trình bày theo ADR 0005–0006), **Truyện** (phân loại bằng Chủ đề; giai đoạn đầu chỉ Admin được
đăng) và **Thần chú** (Loại chú là enum cố định Thần chú/Đà-la-ni/Chân ngôn, mặc định Thần chú; KHÔNG có
Phẩm/Đoạn/Tiến độ đọc/Highlight/Ghi chú; không thuộc Bộ hay Chủ đề). Mỗi nội dung có trạng thái
Nháp/Xuất bản/Lưu trữ; CHỈ nội dung Xuất bản được hiển thị công khai và đưa vào tìm kiếm. Câu kinh mỗi
ngày chỉ lấy từ một Đoạn của Kinh đã Xuất bản, chọn theo ngày giờ `Asia/Ho_Chi_Minh`, giống nhau cho mọi
người đọc và không lấy từ Thần chú (ADR 0003). Các quy tắc nghiệp vụ đã chốt trong ADR và `GLOSSARY.md`
(ví dụ Lịch tụng không đổi Kinh/Thần chú sau khi tạo và sửa Mục tiêu/chu kỳ chỉ áp dụng từ hôm nay;
Tủ kinh tối đa 20 tủ, tên tối đa 50 ký tự; mỗi Đoạn tối đa một Ghi chú/Người dùng; Đoạn có ID ổn định và
xoá mềm bằng tombstone) PHẢI được giữ nguyên trừ khi có ADR mới thay thế.

### II. Trình đọc & Định dạng Do Code Kiểm soát (NON-NEGOTIABLE)
Trang đọc PHẢI được định dạng bằng form cấu trúc và do code render (form có khung xem trước đúng như
trang đọc). Thân bài lưu Markdown nhẹ (đậm/nghiêng/trích dẫn); KHÔNG dùng WYSIWYG, KHÔNG nhận HTML tự
do, KHÔNG dán định dạng từ Word. Tiêu đề tự đậm theo cấp bậc, không có công tắc in đậm riêng cho từng
trường (ADR 0005).

Khối đầu đề PHẢI căn giữa theo đúng ba mẫu trình bày: Đại thừa (Tên Kinh → Tên Phẩm → Nhãn số phẩm),
Nam tông — Kinh rời (`BỘ • NHÓM KINH…` → Tên Kinh → Nhãn số kinh; bên trong Kinh có Tụng phẩm tùy chọn
hoặc mục Toàn văn ẩn nhãn) và Nam tông — Tiểu Bộ (dòng "TIỂU BỘ KINH" → Tên Kinh → Tên Phẩm → Nhãn số
phẩm). Chế độ Sách có dải chạy mảnh trên đầu trang. Thân bài Kinh/Truyện căn trái, không thụt đầu dòng;
Lời chú căn giữa, cỡ lớn và giữ nguyên cách xuống dòng như Admin nhập (ADR 0005–0006). Nhãn số phẩm và
Nhãn số kinh tự sinh theo thứ tự, cho phép Admin ghi đè; ghi đè giữ nguyên khi thay đổi thứ tự.

Trình đọc Kinh/Truyện có hai chế độ: **Cuộn** (mặc định) và **Sách — lật trang**, công tắc trên thanh
công cụ kính và lựa chọn được nhớ theo trình duyệt. Chế độ Sách dùng 1 trang trên mobile, 2 trang trên
desktop, lật 3D CSS khoảng 350ms, không âm thanh; khi `prefers-reduced-motion` bật hoặc máy yếu/không hỗ
trợ 3D thì chuyển trang tức thì hoặc trượt nhẹ. Trang PHẢI chứa trọn từng Đoạn (chỉ cắt Đoạn khi bản
thân Đoạn dài hơn một trang); phân trang được đo phía trình duyệt, đổi cỡ chữ/kiểu chữ/kích thước màn
hình phải đo lại và neo về Đoạn đầu tiên đang xem. MỌI trang PHẢI được render SSR đầy đủ trong HTML; trang
không xem chỉ ẩn bằng CSS (kèm `inert`), không phụ thuộc JavaScript để có nội dung cho SEO và người đọc
(ADR 0004, 0011).

Lật hết trang cuối Phẩm/Tụng phẩm tự nối sang mục con kế; với Kinh chỉ có mục Toàn văn
(`/kinh/{slug}`), lật hết trang cuối thì dừng, không tự nối sang Kinh khác và hiện liên kết "Kinh kế
tiếp" để bấm tay. Deep link `#doan-<id>` PHẢI mở đúng Đoạn ở cả hai chế độ; Tiến độ đọc lưu theo mục con
+ Đoạn cuối đã xem + mốc đọc xong từng mục con, KHÔNG lưu số trang; nút đọc xong ở trang cuối mục con
luôn thủ công và đổi nhãn theo mẫu. Thần chú là trang giấy tĩnh một trang, không áp dụng hiệu ứng sách;
trang admin cũng không áp dụng hiệu ứng sách (ADR 0004, 0006, 0011).

### III. Kiến trúc Monolith, Dữ liệu & Tìm kiếm
Kiến trúc PHẢI là monolith gồm Go Gin REST API (`/api/v1`) và Next.js App Router SSR đặt sau Caddy cùng
origin (`/api/*` → Go Gin, còn lại → Next.js), đóng gói bằng Docker Compose self-host. Tệp tải lên đi
qua interface `Storage` (local disk trước, S3 sau); gửi email qua interface `Mailer` cấu hình SMTP bằng
biến môi trường (dev dùng Mailpit); Admin khởi tạo bằng seed qua biến môi trường. MongoDB là nguồn sự
thật, chạy dạng single-node replica set (`rs0`) kèm backup/snapshot định kỳ (ADR 0010). Đồng bộ tìm kiếm
là một chiều từ MongoDB sang Meilisearch qua outbox + worker nền; truy vấn đọc dùng partial index với
`daXoa: false`; Đoạn dùng `_id` ULID ổn định + tombstone khi xoá; Bộ đếm Thần chú tăng bằng
`findOneAndUpdate` + `$inc` trên bản ghi `(Lịch tụng, ngày)`.

Meilisearch sidecar CHỈ được index nội dung Xuất bản. Tìm kiếm PHẢI không phân biệt dấu tiếng Việt và
hoa/thường ở cả lúc index lẫn truy vấn nhờ chuẩn hoá tích hợp của Meilisearch (Charabia); index giữ văn
bản gốc có dấu để hiển thị và highlight đúng dấu, Go KHÔNG tự bỏ dấu nội dung trước khi index (ADR 0002,
0008). Khi Meilisearch lỗi hoặc không khả dụng, tìm kiếm báo lỗi thân thiện còn phần đọc vẫn phải chạy;
integration test bắt buộc phải kiểm tra đồng bộ Meilisearch.

Trợ lý **Hỏi SutraApp** (ADR 0007) là tính năng giai đoạn 2: MVP chỉ được chuẩn bị interface `AIProvider`
và thiết kế pipeline embedding, KHÔNG triển khai tính năng AI, KHÔNG dịch Kinh và KHÔNG tạo lời Phật hay
Thần chú mới. Khi triển khai giai đoạn 2, Hỏi SutraApp PHẢI dùng RAG + persona trên API model có sẵn
(không huấn luyện/fine-tune), vector trong MongoDB, dev dùng mock, chỉ dùng nội dung Xuất bản (không lấy
Nháp/Lưu trữ/Ghi chú/Tiến độ đọc/Tủ kinh/dữ liệu cá nhân), câu trả lời bắt buộc trích dẫn tới Đoạn kèm ghi
chú "do AI tạo…", từ chối lịch sự ngoài phạm vi, trung lập Hệ phái (bộ lọc Tất cả/Đại thừa/Nam tông,
trình bày riêng từng Hệ phái), có nút nổi + trang `/hoi-dap` SSR, hạn mức theo Khách/Người dùng và không
lưu lịch sử hội thoại vào cơ sở dữ liệu ở giai đoạn đầu.

### IV. Frontend CSS Thuần & Glass iOS "Kính trong, Ánh trà ấm"
Frontend PHẢI dùng CSS Modules + design tokens bằng CSS custom properties, KHÔNG dùng Tailwind,
KHÔNG dùng CSS-in-JS và KHÔNG dùng UI kit ngoài; icon dùng SVG inline (bộ mã nguồn mở Lucide); font
tiếng Việt self-host (WOFF2) với `font-display: swap` cho cả UI lẫn thân bài, và phân trang chờ
`document.fonts.ready` trước khi đo rồi đo lại khi font thay đổi (ADR 0004, 0011).

Phong cách thiết kế là glass iOS "kính trong, ánh trà ấm": bề mặt kính cho khung (nav, sidebar, card,
modal, bottom sheet, nút nổi, bottom tab), nền giấy dịu tương phản cao cho trang đọc (không đặt blur sau
chữ), chế độ Sáng/Tối theo hệ thống kèm công tắc thủ công và cơ chế chống nháy theme khi SSR. Theo ADR
0012, mặc định bề mặt kính dùng nền gần đục + viền mảnh, blur chỉ là lớp tăng cường bật khi `@supports`
(`backdrop-filter` hoặc `-webkit-backdrop-filter`) và khi người dùng không bật công tắc "Giảm trong
suốt"; công tắc "Giảm trong suốt" thủ công (nhớ theo trình duyệt) tắt blur và dùng nền đục. Ngân sách
kính: tối đa khoảng 3–4 khối kính lớn cùng lúc trên màn hình, không kính trên kính, không kính sau chữ
hoặc trên vùng đang lật 3D, khung kính render ngoài khung lật 3D. Giao diện PHẢI đạt tương phản WCAG 2.2
AA, có focus ring rõ, hỗ trợ bàn phím, mobile-first và tôn trọng `prefers-reduced-motion` ở cả CSS lẫn
JavaScript.

### V. Chất lượng, TDD & Kiểm chứng (NON-NEGOTIABLE)
Mọi code mới PHẢI phát triển theo TDD: viết test đỏ trước → triển khai tối thiểu cho test xanh → refactor;
mọi sửa lỗi PHẢI kèm test hồi quy. Backend Go PHẢI có unit test cho logic nghiệp vụ, integration test với
MongoDB thật (replica set) và kiểm tra đồng bộ Meilisearch; frontend PHẢI có Playwright e2e cho các luồng
chính trên cả mobile lẫn desktop, có và không có `prefers-reduced-motion`. Các hành vi trọng yếu bắt buộc
có test gồm: tìm kiếm không dấu khớp có dấu và highlight giữ dấu, chỉ nội dung Xuất bản vào tìm kiếm, SSR
đầy đủ nội dung ở cả hai chế độ đọc, ba mẫu trình bày Kinh (Đại thừa/Nam tông — Kinh rời/Tiểu Bộ), nhãn
số phẩm/nhãn số kinh tự sinh và ghi đè, Bộ đếm/Mục tiêu/Hoàn thành của Lịch tụng Thần chú, xác thực và
CSRF/Origin, neo mồ côi khi Đoạn bị xoá.

CI GitHub Actions PHẢI chạy lint, test và build cho mọi thay đổi; không được merge khi test thất bại. Bàn
giao PHẢI gồm `docker compose up`, README, Makefile và seed Admin qua biến môi trường. Mọi thay đổi phải
qua code review theo hai trục: Standards (AGENTS.md, hiến pháp này, ADR, `GLOSSARY.md`) và Spec
(spec/plan/tasks của tính năng hiện hành).

## Additional Constraints

### Xác thực, Phiên & An toàn
- Access token 15 phút + refresh token 30 ngày xoay vòng; cả hai dùng cookie tiền tố `__Host-` (`Secure`,
  `HttpOnly`, `SameSite=Lax`, `Path=/`, không `Domain`), không lưu token trong localStorage. Refresh chỉ do
  Go xử lý trên phản hồi trực tiếp từ `/api/v1/auth/refresh`; Next.js SSR chỉ đọc cookie và gọi Go nội bộ,
  không tự refresh trong Server Components hay middleware/proxy. DB chỉ lưu hash SHA-256 của refresh
  token, kèm family, reuse detection, grace window ngắn và single-flight phía client (ADR 0009).
- Kiểm tra `Origin`/`Referer` (hoặc `Sec-Fetch-Site`) cho mọi request thay đổi trạng thái, yêu cầu JSON/custom
  header, rate-limit theo tài khoản/IP; Gin đặt `SetTrustedProxies` đúng dải mạng Caddy. Tài khoản bị khoá,
  đổi mật khẩu hoặc đăng xuất phải có hiệu lực ngay ở request kế tiếp nhờ kiểm tra `sid` của phiên.
- Google OAuth dùng Authorization Code + PKCE `S256` + `state` một lần + `nonce`, scope tối thiểu
  `openid email profile`, không lưu token Google; xác minh ID token đầy đủ (chữ ký JWKS, `iss`, `aud`,
  `exp`, `iat`, `nonce`, `email_verified`), khóa định danh là `sub` (`googleId`). Khi email Google đã xác
  minh trùng tài khoản hiện có thì tự liên kết; nếu tài khoản hiện có chưa xác minh email hoặc có mật khẩu
  thì vô hiệu hoá mật khẩu, thu hồi mọi phiên cũ và gửi email thông báo; tài khoản đã liên kết `googleId`
  khác thì báo lỗi, không ghi đè; không cho đổi email trong MVP (ADR 0009).
- Token xác minh email/đặt lại mật khẩu là chuỗi ngẫu nhiên một lần dùng, DB chỉ lưu hash SHA-256 + hạn
  dùng; link GET chỉ hiện form, POST mới tiêu thụ token; quên mật khẩu trả thông điệp chung, thời gian
  tương đương và có rate-limit; không tự đăng nhập sau khi đặt lại mật khẩu và thu hồi phiên cũ (ADR 0009).
- Email gửi qua interface `Mailer` (`github.com/wneessen/go-mail`), dev dùng Mailpit; outbox trong MongoDB
  + worker nền sinh token lúc gửi để DB chỉ giữ hash; lỗi gửi mail không được làm hỏng luồng đăng ký.

### Phạm vi ngoài MVP (Giai đoạn 2)
Các tính năng sau KHÔNG được đưa vào MVP: Hỏi SutraApp/AI, tìm kiếm ngữ nghĩa, audio tụng, thống kê tu
học, xuất PDF/EPUB, bình luận, đa ngôn ngữ giao diện/đối chiếu bản dịch, cộng tác viên gửi Truyện, nhắc
nhở email/push, streak, tự xoá tài khoản, xuất dữ liệu cá nhân. MVP chỉ chuẩn bị interface `AIProvider`
và thiết kế pipeline embedding cho giai đoạn 2 (ADR 0007).

## Development Workflow & Quality Gates

- Quy trình phát triển theo Spec Kit: `/speckit.constitution` → `/speckit.specify` → `/speckit.clarify`
  → `/speckit.plan` → `/speckit.checklist` → `/speckit.tasks` → `/speckit.analyze` → `/speckit.implement`.
  Không trộn tuyến Spec Kit với `to-spec`/`to-tickets`; kỷ luật kỹ thuật (`tdd`, `code-review`,
  `diagnosing-bugs`, `improve-codebase-architecture`, `retro`) vẫn áp dụng song song.
- Nguồn sự thật: `GLOSSARY.md` là ngôn ngữ miền nghiệp vụ (không chứa quyết định kỹ thuật);
  `docs/adr/*.md` là các quyết định kỹ thuật đã chốt (`Status: accepted`), thắng trí nhớ hay suy đoán.
  Quyết định mới hoặc thay đổi quyết định cũ PHẢI thêm ADR mới đánh số tiếp (`0013-...` trở đi; hiện đã có 0001–0012),
  giữ frontmatter `Status:` và viết bằng tiếng Việt; KHÔNG sửa âm thầm nội dung ADR cũ. Thuật ngữ mới
  PHẢI được thêm vào `GLOSSARY.md`. `AGENTS.md` tổng hợp ràng buộc đang hiệu lực; `SKILL-AND-PROMPT.md`
  chỉ là sổ tay thực thi cục bộ, không commit và không phải nguồn quyết định.
- Khi tài liệu mâu thuẫn nhau, PHẢI dừng lại báo người sở hữu dự án để giải quyết bằng ADR mới (hoặc sửa
  hiến pháp nếu là ràng buộc cấp nguyên tắc), không tự chọn một bên.
- Cổng chất lượng: unit test + integration test (MongoDB replica set thật + đồng bộ Meilisearch) +
  Playwright e2e (mobile/desktop, có/không `prefers-reduced-motion`) + lint/build trong CI; code review
  hai trục Standards và Spec trước khi commit/merge; mọi ngoại lệ phức tạp phải được biện minh bằng ADR.

## Governance

Hiến pháp này chi phối cách SutraApp được đặc tả, lập kế hoạch, xây dựng và kiểm chứng. Các quyết định
kỹ thuật đã chấp nhận trong `docs/adr/*.md` và thuật ngữ trong `GLOSSARY.md` là nguồn sự thật miền; nếu
một thực hành hoặc yêu cầu mâu thuẫn với hiến pháp, hiến pháp được ưu tiên cho đến khi được sửa đổi hợp
lệ. Mọi spec, plan, task, pull request và code review PHẢI kiểm tra tuân thủ hiến pháp; vi phạm là điều
kiện chặn merge. Độ phức tạp hoặc ngoại lệ chỉ được chấp nhận khi có ADR giải thích rõ lý do và đánh đổi.

**Quy trình sửa đổi**: đề xuất sửa đổi phải nêu rõ lý do, nguyên tắc/phần bị tác động, phương án di trú và
tác động tới spec/plan/task hiện hành; người sở hữu dự án phê duyệt; cập nhật phiên bản, ngày sửa đổi và
đồng bộ các tài liệu phụ thuộc. Thay đổi quyết định kỹ thuật cụ thể vẫn phải tạo ADR mới đánh số tiếp theo
thay vì sửa ADR cũ. **Chính sách phiên bản**: dùng SemVer — MAJOR khi bỏ/định nghĩa lại nguyên tắc theo
cách không tương thích ngược; MINOR khi thêm nguyên tắc/phần mới hoặc mở rộng hướng dẫn có ý nghĩa; PATCH
khi làm rõ câu chữ/sửa lỗi không đổi ngữ nghĩa. **Rà soát tuân thủ**: người sở hữu dự án hoặc người được
uỷ quyền rà soát định kỳ và trước mỗi mốc bàn giao; mọi trường hợp không tuân thủ phải được ghi nhận, xử lý
hoặc hợp thức hoá bằng ADR/sửa đổi hiến pháp.

**Version**: 1.0.1 | **Ratified**: 2026-12-17 | **Last Amended**: 2026-12-19
