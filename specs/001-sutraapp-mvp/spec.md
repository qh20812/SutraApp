# Feature Specification: SutraApp MVP giai đoạn 1 — Nền tảng đọc Kinh điển & tu học cá nhân

**Feature Branch**: `001-sutraapp-mvp`

**Created**: 2026-12-17

**Status**: Draft

**Input**: User description: "Xây dựng SutraApp — MVP giai đoạn 1: nền tảng đọc Kinh điển, Thần chú và Truyện Phật giáo tiếng Việt, có không gian tu học cá nhân; tác nhân Khách (chưa đăng nhập), Người dùng, Admin; nền tảng đơn, Admin quản trị toàn bộ nội dung."

## Clarifications

### Session 2026-12-17

- Q: Chính sách mật khẩu tối thiểu và thời hạn liên kết xác minh email/đặt lại mật khẩu nên được áp dụng thế nào? → A: Tối thiểu 8 ký tự, ít nhất 1 chữ cái và 1 chữ số (tối đa 128 ký tự), chặn mật khẩu phổ biến; liên kết xác minh email hết hạn sau 24 giờ, liên kết đặt lại mật khẩu hết hạn sau 1 giờ, dùng một lần.
- Q: Giới hạn kích thước nội dung cho mỗi Kinh, mục con, Đoạn, Thần chú và Truyện nên là bao nhiêu? → A: Mỗi Kinh tối đa 500 Phẩm/Tụng phẩm; mỗi mục con tối đa 5.000 Đoạn; mỗi Đoạn tối đa 20.000 ký tự; mỗi trường văn bản Thần chú tối đa 20.000 ký tự; mỗi Truyện tối đa 500 Đoạn và tổng 200.000 ký tự.
- Q: Giới hạn định dạng, dung lượng ảnh bìa/upload và quy tắc ảnh mặc định theo Bộ/Chủ đề nên là gì? → A: Nhận JPEG, PNG, WebP tối đa 5 MB mỗi ảnh (không nhận SVG/GIF); chuẩn hoá ảnh bìa về tỉ lệ 16:9 (tự cắt giữa, lưu tối đa 1200×675) và tạo ảnh xem trước chia sẻ 1200×630; ảnh mặc định riêng theo Bộ (Kinh), theo Chủ đề (Truyện), theo Loại chú (Thần chú) và có ảnh dự phòng chung.
- Q: Định dạng tệp import JSON/Markdown và giới hạn/quy tắc xử lý lỗi khi import nên được chốt thế nào? → A: JSON có trường schemaVersion theo từng loại nội dung (Kinh/Truyện/Thần chú), giữ đủ cấu trúc Nhóm kinh/Tụng phẩm; Markdown dùng khối metadata đầu tệp (front matter) cho thông tin cơ bản, tiêu đề cấp 2 cho Phẩm/Tụng phẩm và Đoạn tách bằng dòng trống; mỗi tệp tối đa 5 MB và 1.000 bản ghi; xem trước liệt kê mọi lỗi/xung đột theo dòng; còn lỗi chặn hoặc xung đột slug chưa xử lý thì không ghi.
- Q: Bộ, Chủ đề, Tag mẫu và phạm vi nội dung mẫu nên gồm những gì? → A: Bộ Kinh Đại thừa (Đại thừa), Trung Bộ Kinh (Nam tông — Kinh rời, kèm cây Nhóm kinh mẫu 2 cấp), Tiểu Bộ Kinh (Nam tông — Tiểu Bộ); Chủ đề Nhân quả, Thiền, Đức Phật, Bồ Tát; Tag Bát Nhã, Dược Sư, Tịnh Độ, Trì tụng hằng ngày; 3 Kinh mẫu (1 Đại thừa 2–3 Phẩm, 1 Nam tông — Kinh rời có Tụng phẩm hoặc Toàn văn, 1 Tiểu Bộ 2–3 Phẩm), 2 Truyện mẫu, 3 Thần chú mẫu (mỗi Loại chú một bài, ít nhất 1 bài liên kết Kinh mẫu); tất cả tự soạn ngắn, ghi rõ "Nội dung mẫu".

### Session 2026-12-18

- Q: Nút "Đặt lại" áp dụng cho mục nào? → A: Chỉ Lịch tụng Thần chú; mục Kinh chỉ đánh dấu/bỏ đánh dấu Hoàn thành thủ công, không có nút Đặt lại.
- Q: Khi mục con/Đoạn đang là Tiến độ đọc bị Admin xoá, `/kinh/{slug}` làm gì? → A: Bỏ qua mục con/Đoạn không còn tồn tại, mở mục con đầu tiên còn hiệu lực; giữ các mốc đọc xong hợp lệ, bỏ qua mốc mồ côi khi hiển thị.
- Q: Nhãn "Kinh số N" tự sinh nên đếm những Kinh nào? → A: Toàn bộ Kinh chưa xoá (kể cả Nháp/Lưu trữ) trong cùng phạm vi để số thứ tự ổn định; số công khai có thể nhảy cóc khi Kinh không Xuất bản.
- Q: Admin có được ghi đè nhãn Tụng phẩm không? → A: Có, như nhãn Phẩm; mặc định "TỤNG PHẨM I", "TỤNG PHẨM II"…; ghi đè giữ nguyên khi đổi thứ tự.
- Q: Ai được rebuild index Meilisearch và xử lý khi rebuild lỗi? → A: Chỉ operator chạy CLI `server reindex` trên máy chủ; tạo index tạm, nạp settings + nội dung Xuất bản, swap với index cũ bằng file lock; lỗi giữa chừng giữ index cũ, xoá index tạm và ghi log; không thêm endpoint/UI Admin trong MVP.
- Q: "SSR đầy đủ" ở chế độ Sách được nghiệm thu thế nào? → A: HTML ban đầu chứa toàn bộ Đoạn của mục con hiện tại (không cần JavaScript vẫn đọc được); sau khi client hydrate dựng các trang, mọi trang được giữ trong DOM và trang không xem chỉ bị ẩn bằng CSS/`inert`; không yêu cầu khung trang có sẵn trước hydrate.
- Q: Sitemap cập nhật trong bao lâu sau Xuất bản/Lưu trữ? → A: Trong vòng tối đa 10 giây như tìm kiếm; sitemap lấy danh sách slug Xuất bản từ API nội bộ với cache ngắn/động.
- Q: JSON-LD cần bộ trường bắt buộc nào? → A: Kinh dùng schema.org `Book`; Truyện/Thần chú dùng `CreativeWork`; bắt buộc `name`, `url`, `image`, `description`, `inLanguage: "vi"` (thêm `datePublished`/`dateModified` khi có) và escape an toàn.
- Q: Quy tắc xử lý ảnh upload nhỏ/EXIF/trong suốt? → A: Xoay theo EXIF trước khi cắt giữa 16:9; không phóng to ảnh nhỏ hơn 1200×675; làm phẳng nền trong suốt sang màu trắng khi mã hoá JPEG; từ chối ảnh hỏng hoặc nhỏ hơn 64×64.
- Q: Commit import xử lý dữ liệu bị sửa từ lúc preview và lỗi giữa chừng thế nào? → A: Preview trả phiên bản (`phienBan`) của từng bản ghi hiện có; commit nhận `expectedVersions`, lệch → 409 `IMPORT_STALE_PREVIEW` yêu cầu xem lại (không ghi gì); lỗi DB giữa chừng dừng và trả 500 `IMPORT_PARTIAL_FAILURE` kèm danh sách bản ghi đã ghi/chưa ghi, giữ nguyên bản ghi đã ghi; lần chạy tiếp dùng preview mới hoặc `bo_qua` bản ghi đã ghi, không tạo trùng.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Khách đọc Kinh với hai chế độ Cuộn và Sách (Priority: P1)

Khách chưa cần tài khoản mở trang đọc một Kinh đã Xuất bản, thấy khối đầu đề đúng mẫu trình bày
theo Hệ phái và Bộ, đọc nội dung theo Phẩm/Tụng phẩm/Toàn văn, chuyển giữa chế độ Cuộn và Sách — lật
trang, điều hướng giữa các mục con, mở đúng Đoạn từ liên kết chia sẻ và đánh dấu đã đọc xong khi đăng
nhập.

**Why this priority**: Đây là giá trị cốt lõi của SutraApp — trải nghiệm đọc Kinh công khai, đúng định
dạng trang kinh và quen thuộc với cả Phật tử Đại thừa lẫn Nam tông.

**Independent Test**: Với ba Kinh mẫu đã Xuất bản (một Đại thừa, một Nam tông — Kinh rời có Tụng phẩm,
một Nam tông — Kinh rời chỉ có Toàn văn) và một Kinh mẫu Tiểu Bộ, khách không đăng nhập mở từng URL,
kiểm tra đầu đề, nội dung, công tắc Cuộn/Sách, lật trang, URL theo mục con, nút đọc xong, deep link tới
Đoạn và nguồn trang ban đầu khi tắt JavaScript.

**Acceptance Scenarios**:

1. **Given** một Kinh đã Xuất bản có nhiều mục con và Khách chưa có Tiến độ đọc, **When** Khách mở
   `/kinh/{slug}`, **Then** hệ thống mở mục con đầu tiên; **Given** Người dùng đã đọc Kinh đó trước đó,
   **When** mở `/kinh/{slug}`, **Then** hệ thống mở mục con đã đọc gần nhất.
2. **Given** Kinh thuộc mẫu Đại thừa, **When** mở trang đọc, **Then** khối đầu đề căn giữa hiển thị theo
   thứ tự Tên Kinh → Tên Phẩm → Nhãn số phẩm; **Given** Kinh thuộc mẫu Nam tông — Kinh rời, **Then**
   hiển thị dòng nhỏ `BỘ • các Nhóm kinh tổ tiên` → Tên Kinh → Nhãn số kinh (mỗi Tụng phẩm có tiêu đề
   riêng "TỤNG PHẨM I", không có "Phẩm Thứ Nhất"); **Given** Kinh thuộc mẫu Tiểu Bộ, **Then** hiển thị
   dòng nhỏ "TIỂU BỘ KINH" → Tên Kinh → Tên Phẩm → Nhãn số phẩm.
3. **Given** trang đọc Kinh mở lần đầu, **When** Khách chưa đổi chế độ, **Then** chế độ Cuộn được bật;
   **When** Khách bật công tắc Sách trên thanh công cụ kính rồi tải lại trang, **Then** chế độ Sách được
   giữ; trên màn hình mobile mỗi trang hiển thị 1 trang, trên desktop hiển thị 2 trang mở như sách; hiệu
   ứng lật 3D khoảng 350ms, không âm thanh.
4. **Given** chế độ Sách đang bật và thiết bị bật thiết lập giảm chuyển động (hoặc thiết bị yếu/không hỗ
   trợ hiệu ứng 3D), **When** Khách lật trang bằng vuốt ngang, kéo mép, nhấn nút, chạm vùng mép hoặc phím
   ← → / Space, **Then** trang chuyển tức thì hoặc trượt nhẹ, không có hiệu ứng 3D nặng.
5. **Given** một mục con có các Đoạn ngắn hơn một trang và một Đoạn dài hơn một trang, **When** hệ thống
   phân trang, **Then** mọi Đoạn ngắn nằm trọn trong một trang, chỉ Đoạn dài hơn một trang mới bị cắt sang
   trang sau; **When** Khách đổi cỡ chữ, kiểu chữ hoặc kích thước màn hình khi đang xem Đoạn X, **Then**
   hệ thống đo lại trang và Đoạn X vẫn là Đoạn đầu tiên đang xem; số trang hiển thị tương đối dạng
   "Trang 3/…".
6. **Given** Khách đang ở trang cuối của một Phẩm/Tụng phẩm, **When** lật tiếp, **Then** hệ thống tự nối
   sang trang đầu mục con kế tiếp và URL đổi theo mục con (lùi lại thì về trang cuối mục con trước);
   **Given** Kinh chỉ có mục Toàn văn (`/kinh/{slug}`), **When** lật hết trang cuối, **Then** trang dừng
   lại, không tự nối sang Kinh khác và hiện liên kết "Kinh kế tiếp" (nếu có Kinh Xuất bản kế tiếp trong
   cùng Nhóm kinh/Bộ) để bấm tay.
7. **Given** trang cuối của mục con, **When** hiển thị nút đọc xong, **Then** nút có nhãn "Đã đọc xong
   Phẩm" / "Đã đọc xong Tụng phẩm" / "Đã đọc xong Kinh" tương ứng mẫu và chỉ đánh dấu khi Người dùng bấm;
   lật tới trang cuối không tự động đánh dấu.
8. **Given** một Đoạn X trong mục con, **When** Khách mở URL có `#doan-<id>` hoặc mở từ kết quả tìm kiếm/mục
   lục, **Then** hệ thống mở đúng mục con và đúng trang chứa Đoạn X ở cả chế độ Cuộn lẫn Sách.
9. **Given** một mục con đã Xuất bản, **When** Khách xem nguồn trang ban đầu hoặc tắt JavaScript, **Then**
   toàn bộ Đoạn của mục con hiện tại vẫn có trong nội dung trang (các trang không xem của chế độ Sách chỉ
   bị ẩn, không làm mất nội dung).

---

### User Story 2 - Khách đọc Truyện và Thần chú (Priority: P1)

Khách mở trang Truyện để đọc truyện Phật giáo với bố cục bài viết (có công tắc Cuộn/Lật trang), và mở
trang Thần chú dạng trang giấy tĩnh một trang để xem Lời chú, ý nghĩa, cách tụng, Số lần gợi ý, Nguồn,
Kinh liên quan và dùng bộ đếm nhanh không lưu.

**Why this priority**: Hai loại nội dung này hoàn thiện ba loại nội dung cốt lõi của SutraApp và phục vụ
nhu cầu đọc/tụng hằng ngày của người dùng.

**Independent Test**: Với một Truyện Xuất bản (có Chủ đề, Nguồn/trích dẫn, nhiều Đoạn) và một Thần chú
Xuất bản (có liên kết tới một Kinh Xuất bản), khách không đăng nhập mở `/truyen/{slug}` và
`/than-chu/{slug}`, kiểm tra bố cục, công tắc chế độ đọc, bộ đếm nhanh và trạng thái nhắc đăng nhập.

**Acceptance Scenarios**:

1. **Given** Truyện đã Xuất bản, **When** mở `/truyen/{slug}`, **Then** trang hiển thị Tên truyện (tiêu
   đề lớn, căn trái) → hàng Chủ đề + Nguồn/trích dẫn (nếu có) → thân bài các Đoạn; không có Phẩm hay Nhãn
   số; có công tắc Cuộn / Lật trang; **When** lật/đọc hết trang cuối, **Then** trang dừng lại, không tự
   nối sang Truyện khác.
2. **Given** Thần chú đã Xuất bản, **When** mở `/than-chu/{slug}`, **Then** trang là trang giấy tĩnh một
   trang không có hiệu ứng lật, hiển thị lần lượt: Tên Thần chú → badge Loại chú + Tag → Lời chú (khối
   chữ lớn, căn giữa, giữ nguyên xuống dòng như Admin nhập) → bộ đếm nhanh + các nút Ưa thích/Tủ kinh/Tạo
   Lịch tụng → Ý nghĩa/công dụng → Cách tụng (kèm "Số lần gợi ý: …") → Nguồn → Kinh liên quan (nếu có).
3. **Given** Khách bấm bộ đếm nhanh nhiều lần trên trang Thần chú, **Then** bộ đếm tăng +1 mỗi lần bấm
   nhưng không được lưu; **When** tải lại trang, **Then** bộ đếm trở về 0.
4. **Given** Khách bấm Ưa thích/Tủ kinh/Tạo Lịch tụng trên trang Thần chú/Truyện/Kinh, **Then** hệ thống
   nhắc đăng nhập và không ghi nhận thao tác cá nhân nào.
5. **Given** Thần chú có liên kết tới Kinh đang Nháp hoặc Lưu trữ, **When** khách xem trang Thần chú,
   **Then** liên kết Kinh liên quan bị ẩn; **When** Kinh đó được Xuất bản, **Then** liên kết hiển thị.

---

### User Story 3 - Khách khám phá nội dung, thư viện và tìm kiếm công khai (Priority: P1)

Khách truy cập trang chủ, duyệt thư viện Kinh/Truyện/Thần chú theo Hệ phái, Tag, Chủ đề, Loại chú và
dùng một ô tìm kiếm toàn văn cho cả ba loại nội dung, gõ tiếng Việt không dấu vẫn ra kết quả có dấu.

**Why this priority**: Giúp người đọc tìm thấy nội dung phù hợp mà không cần tài khoản; quyết định khả
năng tiếp cận và SEO của nền tảng.

**Independent Test**: Với bộ nội dung mẫu gồm đủ ba loại và cả trạng thái Nháp/Lưu trữ, khách kiểm tra
từng khối trang chủ, bộ lọc thư viện, cây Nhóm kinh, các truy vấn không dấu/sai chính tả nhẹ và
tình huống tìm kiếm gặp lỗi.

**Acceptance Scenarios**:

1. **Given** đã có nội dung Xuất bản, **When** Khách mở trang chủ, **Then** thấy khối giới thiệu ngắn,
   Câu kinh mỗi ngày, các Bộ, Kinh mới Xuất bản, Truyện mới, Thần chú; **Given** đã đăng nhập, **Then**
   lời mời tạo tài khoản bị ẩn; **Given** chưa có Đoạn nào của Kinh Xuất bản, **Then** khối Câu kinh mỗi
   ngày bị ẩn.
2. **Given** hai Khách khác nhau mở trang chủ trong cùng một ngày theo giờ `Asia/Ho_Chi_Minh`, **When**
   xem khối Câu kinh mỗi ngày, **Then** cả hai thấy cùng một Đoạn của Kinh Xuất bản; **Given** Đoạn đó
   bị Lưu trữ hoặc xoá, **Then** ngày hiện tại chọn lại Đoạn khác còn Xuất bản (hoặc ẩn khối nếu không
   còn Đoạn phù hợp).
3. **Given** Thư viện Kinh, **When** Khách lọc theo Hệ phái hoặc Tag, **Then** chỉ hiện Kinh Xuất bản khớp
   bộ lọc; Bộ Đại thừa và Tiểu Bộ hiển thị danh sách Kinh; Bộ Nam tông — Kinh rời hiển thị cây
   Nhóm kinh thu gọn/mở được dẫn tới danh sách Kinh có Nhãn số kinh + Tên đúng thứ tự.
4. **Given** Thư viện Truyện và danh sách Thần chú, **When** Khách lọc Truyện theo Chủ đề hoặc Thần chú
   theo Tag/Loại chú, **Then** chỉ hiện nội dung Xuất bản khớp bộ lọc.
5. **Given** có Kinh "Kinh Pháp Hoa" đã Xuất bản, **When** Khách gõ "kinh phap hoa" (không dấu) hoặc một
   truy vấn có sai chính tả nhẹ, **Then** kết quả trả về đúng Kinh đó kèm trích đoạn tô đậm; kết quả gom
   thành 3 nhóm Kinh / Truyện / Thần chú; bộ lọc theo Hệ phái, Tag, Chủ đề, Loại chú thu hẹp đúng nhóm
   tương ứng.
6. **Given** có nội dung Nháp hoặc Lưu trữ, **When** Khách tìm kiếm hoặc duyệt thư viện, **Then** nội
   dung đó không bao giờ xuất hiện.
7. **Given** tìm kiếm gặp lỗi (không khả dụng), **When** Khách thực hiện truy vấn, **Then** hệ thống hiển
   thị thông báo lỗi thân thiện bằng tiếng Việt trong vòng 2 giây, và việc mở trang đọc Kinh/Truyện/Thần
   chú vẫn hoạt động bình thường.
8. **Given** kết quả tìm kiếm là một Đoạn thuộc Kinh Nam tông — Kinh rời, **When** Khách bấm kết quả,
   **Then** mở đúng Đoạn đó và kết quả hiển thị ngữ cảnh Bộ, Nhóm kinh, Nhãn số kinh.

---

### User Story 4 - Admin quản trị Bộ, Nhóm kinh, Kinh và ba mẫu trình bày (Priority: P1)

Admin đăng nhập vào `/admin`, tạo/cập nhật Bộ theo Hệ phái, tổ chức cây Nhóm kinh cho Bộ Nam tông —
Kinh rời, soạn Kinh bằng form cấu trúc (có xem trước đúng trang đọc), quản lý Phẩm/Tụng phẩm/Toàn văn,
ảnh bìa, Tag, trạng thái Nháp/Xuất bản/Lưu trữ và thứ tự sắp xếp.

**Why this priority**: Không có công cụ quản trị nội dung đúng mô hình thì không thể tạo và xuất bản nội
dung cho mọi luồng công khai.

**Independent Test**: Với một tài khoản Admin, thực hiện CRUD đủ ba mẫu trình bày, xem trước, xuất bản,
lưu trữ, đổi thứ tự và đổi slug; kiểm tra kết quả ở trang công khai và nội dung Nháp/Lưu trữ không xuất
hiện công khai.

**Acceptance Scenarios**:

1. **Given** Admin tạo Bộ mới, **When** chọn Hệ phái Đại thừa hoặc Nam tông, **Then** mẫu trình bày mặc
   định theo Hệ phái được áp dụng (riêng Bộ Tiểu Bộ Kinh dùng mẫu Tiểu Bộ); **Given** Bộ Nam tông — Kinh
   rời, **When** thêm/sửa/xoá Nhóm kinh, **Then** cây Nhóm kinh (tên, thứ tự, lồng cấp, slug) được cập
   nhật đúng và không cho tạo chu trình.
2. **Given** Admin sửa Kinh Đại thừa/Tiểu Bộ, **When** thêm nhiều Phẩm với Tên Phẩm và Nội dung, **Then**
   Nhãn số phẩm tự sinh theo thứ tự ("Phẩm Thứ Nhất"…), Admin có thể ghi đè nhãn; khi kéo đổi thứ tự hoặc
   chèn/xoá Phẩm, nhãn mặc định tự cập nhật còn nhãn ghi đè giữ nguyên; khung xem trước hiển thị đúng như
   trang đọc.
3. **Given** Admin sửa Kinh Nam tông — Kinh rời, **When** chọn Nhóm kinh, nhập Nhãn số kinh (hoặc để
   trống) và thêm các Tụng phẩm (hoặc không thêm Tụng phẩm nào), **Then** nhãn mặc định "Kinh số N" tự
   sinh theo thứ tự trong Nhóm kinh/Bộ, ghi đè tùy chọn được giữ nguyên; không có Tụng phẩm thì toàn bộ
   nội dung thuộc mục Toàn văn ẩn nhãn.
4. **Given** Kinh/Truyện/Thần chú ở trạng thái Nháp, **When** Admin chuyển sang Xuất bản, **Then** nội
   dung xuất hiện công khai và trong tìm kiếm theo đúng mẫu trình bày; **When** chuyển sang Lưu trữ,
   **Then** nội dung bị gỡ khỏi công khai và tìm kiếm nhưng dữ liệu vẫn giữ để Xuất bản lại.
5. **Given** Admin đổi tiêu đề nội dung đã Xuất bản, **When** lưu, **Then** slug không tự đổi; **Given**
   Admin chủ động đổi slug, **Then** URL cũ chuyển hướng đến URL mới và liên kết công khai dùng slug mới.
6. **Given** Admin sắp xếp lại thứ tự Phẩm/Tụng phẩm/Kinh/Nhóm kinh, **When** lưu, **Then** thứ tự công
   khai và cây Nhóm kinh phản ánh đúng thứ tự mới, không làm thay đổi nhãn ghi đè đã đặt.

---

### User Story 5 - Admin quản trị Truyện, Chủ đề và Thần chú (Priority: P1)

Admin CRUD Truyện (Tên, Nguồn/trích dẫn, Chủ đề, Nội dung, ảnh bìa, slug, trạng thái, thứ tự), quản
lý danh sách Chủ đề, và CRUD Thần chú đầy đủ trường (bao gồm Loại chú, Lời chú, Số lần gợi ý, liên kết
0..1 Kinh, Tag).

**Why this priority**: Hoàn thiện quản trị ba loại nội dung và các quan hệ của chúng theo mô hình miền đã
chốt.

**Independent Test**: Với tài khoản Admin, tạo/sửa/xuất bản/lưu trữ một Truyện và một Thần chú, gắn
Chủ đề/Tag, liên kết Kinh, sau đó kiểm tra trang công khai tương ứng và kết quả tìm kiếm.

**Acceptance Scenarios**:

1. **Given** Admin tạo Truyện với Tên, Nguồn/trích dẫn, Chủ đề, Nội dung gồm nhiều Đoạn, ảnh bìa, slug,
   trạng thái, thứ tự, **When** Xuất bản, **Then** Truyện hiển thị đúng bố cục trang Truyện và lọc được
   theo Chủ đề; **When** xoá một Chủ đề khỏi danh sách, **Then** hệ thống không cho xoá nếu còn Truyện
   tham chiếu hoặc yêu cầu xử lý trước (xem Assumptions).
2. **Given** Admin tạo Thần chú, **When** nhập Tên, Loại chú, Lời chú, Ý nghĩa/công dụng, Cách tụng, Số
   lần gợi ý, Nguồn, liên kết 0..1 Kinh, Tag, ảnh bìa, trạng thái, thứ tự, **Then** Loại chú chỉ nhận một
   trong ba giá trị cố định Thần chú/Đà-la-ni/Chân ngôn (mặc định Thần chú); **When** Xuất bản, **Then**
   trang Thần chú hiển thị đúng bố cục, badge Loại chú, "Số lần gợi ý: …" và liên kết Kinh (nếu Kinh
   Xuất bản).
3. **Given** Admin sửa Số lần gợi ý của một Thần chú đã có Người dùng tạo Lịch tụng, **When** lưu, **Then**
   Mục tiêu của các Lịch tụng đã tạo không tự thay đổi; Lịch tụng mới mặc định lấy Số lần gợi ý mới.
4. **Given** Admin gắn Tag cho Thần chú/Kinh và Chủ đề cho Truyện, **When** lưu, **Then** Tag chỉ dùng
   cho Kinh/Thần chú, Chủ đề chỉ dùng cho Truyện, và bộ lọc công khai phản ánh đúng.
5. **Given** Truyện hoặc Thần chú đang Nháp, **When** Khách truy cập URL hoặc tìm kiếm, **Then** nội
   dung không hiển thị; **When** chuyển sang Xuất bản, **Then** nội dung xuất hiện công khai và trong tìm
   kiếm; **When** chuyển sang Lưu trữ, **Then** bị gỡ khỏi công khai và tìm kiếm.

---

### User Story 6 - Tài khoản, đăng nhập và xác thực (Priority: P2)

Khách tạo tài khoản bằng email + mật khẩu hoặc đăng nhập bằng Google, xác minh email, quên/đặt lại mật
khẩu, đăng xuất; Người dùng duy trì phiên đăng nhập an toàn, cập nhật hồ sơ và đổi mật khẩu. Tài khoản bị
Admin khoá không thể đăng nhập hoặc duy trì phiên.

**Why this priority**: Cần thiết để mở khoá toàn bộ tính năng tu học cá nhân và bảo vệ dữ liệu Người dùng.

**Independent Test**: Thực hiện trọn vòng đời tài khoản trên môi trường kiểm thử: đăng ký → xác minh email
→ đăng nhập → đặt lại mật khẩu → đổi mật khẩu → đăng xuất; đăng nhập Google với các trường hợp email
trùng; khoá tài khoản và kiểm tra hiệu lực tức thì.

**Acceptance Scenarios**:

1. **Given** Khách đăng ký bằng email + mật khẩu hợp lệ, **When** hoàn tất, **Then** hệ thống gửi email
   xác minh chứa liên kết một lần dùng; **When** mở liên kết (GET) chỉ hiện form, **When** gửi form xác
   nhận (POST), **Then** token được tiêu thụ một lần và email được đánh dấu đã xác minh; dùng lại token đã
   tiêu thụ hoặc hết hạn bị từ chối với thông báo phù hợp.
2. **Given** Khách quên mật khẩu, **When** gửi email bất kỳ, **Then** hệ thống luôn trả thông điệp chung,
   thời gian tương đương (không lộ email có tồn tại hay không); liên kết đặt lại mật khẩu một lần dùng;
   sau khi đặt lại mật khẩu, Người dùng không được tự động đăng nhập và các phiên cũ bị thu hồi.
3. **Given** Khách đăng nhập bằng Google với email Google đã xác minh trùng tài khoản hiện có, **When**
   hoàn tất, **Then** tài khoản được tự liên kết; nếu tài khoản hiện có chưa xác minh email hoặc có mật
   khẩu, **Then** mật khẩu cũ bị vô hiệu hoá, mọi phiên cũ bị thu hồi và email thông báo được gửi; nếu
   tài khoản đã liên kết một tài khoản Google khác, **Then** báo lỗi và không ghi đè.
4. **Given** Khách đăng nhập bằng Google lần đầu (email chưa có tài khoản), **When** hoàn tất, **Then**
   hệ thống tạo Người dùng mới với vai trò user. **Given** Google trả email chưa xác minh, **Then** hệ
   thống không dùng email đó để liên kết tự động.
5. **Given** Người dùng đã đăng nhập, **When** truy cập trang trong vòng 30 ngày và không đăng xuất/đổi
   mật khẩu/bị khoá, **Then** phiên được gia hạn tự động (access token 15 phút + refresh token 30 ngày
   xoay vòng, DB chỉ lưu bản băm, phát hiện dùng lại token cũ thì thu hồi cả họ phiên); **When** đăng
   xuất hoặc đổi mật khẩu, **Then** phiên tương ứng/bị thu hồi có hiệu lực ngay ở request kế tiếp.
6. **Given** Admin khoá một Người dùng đang có phiên, **When** Người dùng gửi request kế tiếp hoặc thử
   làm mới phiên/đăng nhập lại, **Then** bị từ chối; dữ liệu cá nhân của Người dùng vẫn giữ nguyên.
7. **Given** Người dùng mở Hồ sơ, **When** cập nhật tên hiển thị, ảnh đại diện (từ Google hoặc chữ cái
   đầu) hoặc múi giờ (mặc định Asia/Ho_Chi_Minh), **Then** thay đổi được lưu; email không đổi được trong
   MVP; Người dùng không có chức năng tự xoá tài khoản hay xuất dữ liệu cá nhân.
8. **Given** Người dùng có mật khẩu, **When** đổi mật khẩu thành công, **Then** các phiên khác bị thu hồi;
   Người dùng chỉ đăng nhập bằng Google không có mật khẩu thì không thấy yêu cầu đổi mật khẩu.

---

### User Story 7 - Ưa thích và Tủ kinh (Priority: P2)

Người dùng đánh dấu Ưa thích Kinh/Truyện/Thần chú, tạo và quản lý tối đa 20 Tủ kinh (tên tối đa 50 ký
tự), thêm Kinh/Truyện/Thần chú vào một hoặc nhiều tủ, gỡ khỏi tủ hoặc xoá tủ.

**Why this priority**: Là cách lưu trữ nội dung yêu thích hằng ngày, nền tảng cho việc tu học hằng ngày.

**Independent Test**: Với một Người dùng đã đăng nhập và các nội dung Xuất bản thuộc ba loại, thao tác
Ưa thích, tạo tủ, thêm mục vào nhiều tủ, kiểm tra chống trùng/giới hạn, xoá tủ và kiểm tra dữ liệu liên
quan không bị ảnh hưởng; kiểm tra Khách bị nhắc đăng nhập.

**Acceptance Scenarios**:

1. **Given** Người dùng đang xem Kinh/Truyện/Thần chú, **When** bật/tắt Ưa thích, **Then** trạng thái
   được lưu và phản ánh nhất quán ở mọi nơi hiển thị; Ưa thích không tự thêm vào Tủ kinh nào.
2. **Given** Người dùng đã có 20 Tủ kinh, **When** thử tạo tủ thứ 21, **Then** hệ thống từ chối kèm thông
   báo giới hạn; **When** nhập tên tủ dài hơn 50 ký tự, **Then** bị chặn và báo lỗi; tên tủ trùng nhau
   được chấp nhận; không có tủ mặc định tự tạo.
3. **Given** một mục nội dung, **When** Người dùng thêm vào nhiều tủ khác nhau, **Then** mục xuất hiện
   trong từng tủ đó; **When** thêm cùng mục vào cùng một tủ lần nữa, **Then** không nhân đôi bản ghi.
4. **Given** Người dùng xoá một Tủ kinh có chứa các mục, **When** xác nhận xoá, **Then** tủ bị xoá và
   các liên kết thành viên bị gỡ, trong khi Ưa thích, Lịch tụng và Tiến độ đọc của các mục đó không đổi.
5. **Given** Khách chưa đăng nhập, **When** bấm Ưa thích/thêm vào Tủ kinh, **Then** hệ thống nhắc đăng
   nhập và không tạo dữ liệu cá nhân.

---

### User Story 8 - Lịch tụng, Hôm nay và Bộ đếm Thần chú (Priority: P2)

Người dùng tạo Lịch tụng cho một Kinh hoặc một Thần chú với chu kỳ hằng ngày hoặc các thứ trong tuần,
xem danh sách Hôm nay theo múi giờ hồ sơ, đánh dấu Hoàn thành mục Kinh và dùng Bộ đếm (+1, Đánh dấu đã
tụng xong, Đặt lại) cho mục Thần chú.

**Why this priority**: Là trái tim của không gian tu học cá nhân — biến SutraApp thành công cụ đọc tụng
hằng ngày, đặc biệt với Thần chú trì tụng theo số lần.

**Independent Test**: Với Người dùng đã đăng nhập, tạo Lịch tụng Kinh và Lịch tụng Thần chú, kiểm tra
sinh mục Hôm nay theo các ngày/múi giờ, thao tác Bộ đếm vượt Mục tiêu, Đánh dấu đã tụng xong, Đặt lại,
sửa Mục tiêu/chu kỳ giữa chừng, tạm dừng/xoá mềm và hai lịch trùng nhau.

**Acceptance Scenarios**:

1. **Given** Người dùng tạo Lịch tụng cho một Thần chú, **When** chọn Mục tiêu (gợi ý 3/7/21/108 hoặc tự
   nhập, mặc định bằng Số lần gợi ý của Thần chú), chu kỳ Các thứ với ít nhất 1 thứ, ngày bắt đầu mặc định
   hôm tạo, **Then** lịch được lưu; **When** không chọn thứ nào hoặc chọn 0 thứ, **Then** hệ thống từ
   chối với thông báo lỗi.
2. **Given** Người dùng có hai Lịch tụng đang hoạt động cùng trỏ một Kinh/Thần chú, **When** mở Hôm nay,
   **Then** danh sách hiển thị hai dòng độc lập, việc đánh dấu/Bộ đếm của dòng này không làm thay đổi dòng
   kia.
3. **Given** Người dùng mở Hôm nay, **When** hệ thống sinh danh sách, **Then** chỉ gồm các Lịch tụng đang
   hoạt động có ngày hiện tại (theo múi giờ trong hồ sơ) khớp chu kỳ và không trước ngày bắt đầu; ngày
   được xác định theo múi giờ hồ sơ tại thời điểm thao tác.
4. **Given** mục Kinh trong Hôm nay, **When** Người dùng bấm đánh dấu, **Then** mục chuyển sang Hoàn thành
   (và bỏ đánh dấu được); không có Bộ đếm cho mục Kinh.
5. **Given** mục Thần chú trong Hôm nay có Mục tiêu 108, **When** Người dùng bấm +1 liên tiếp 120 lần,
   **Then** Bộ đếm hiển thị 120/108 (cho phép vượt Mục tiêu), mục tự động Hoàn thành khi Bộ đếm ≥ 108;
   **When** bấm "Đánh dấu đã tụng xong", **Then** Bộ đếm được đặt bằng Mục tiêu và mục Hoàn thành; **When**
   bấm "Đặt lại", **Then** Bộ đếm về 0 và mục không còn Hoàn thành trong ngày đó.
6. **Given** Người dùng đã có lịch sử ngày hôm qua của Lịch tụng Thần chú, **When** sửa Mục tiêu hoặc chu
   kỳ, **Then** thay đổi chỉ áp dụng từ hôm nay; Bộ đếm và trạng thái Hoàn thành các ngày trước giữ
   nguyên; **When** Admin sửa Số lần gợi ý của Thần chú, **Then** Mục tiêu của các Lịch tụng đã tạo không
   tự đổi.
7. **Given** Người dùng muốn đổi Kinh/Thần chú của một Lịch tụng đã tạo, **When** mở form sửa, **Then**
   mục nội dung không cho sửa (phải tạo lịch mới và xoá mềm lịch cũ); **When** tạm dừng hoặc xoá mềm lịch,
   **Then** lịch không sinh mục trong Hôm nay nhưng lịch sử các ngày đã có vẫn được giữ.
8. **Given** thiết bị gửi nhiều thao tác +1 đồng thời cho cùng một Lịch tụng trong ngày, **When** tất cả
   hoàn tất, **Then** không mất lượt bấm nào và Bộ đếm cuối cùng bằng tổng số lượt +1 hợp lệ.

---

### User Story 9 - Tiến độ đọc, Highlight và Ghi chú (Priority: P2)

Người dùng đã đăng nhập có Tiến độ đọc theo từng Kinh (mục con + Đoạn cuối đã xem + mốc đọc xong từng
mục con), bật/tắt Highlight trên toàn bộ Đoạn của Kinh/Truyện, và ghi tối đa một Ghi chú cho mỗi Đoạn;
các neo theo ID Đoạn ổn định được giữ lại và báo rõ khi Đoạn bị Admin xoá.

**Why this priority**: Cho phép người đọc quay lại đúng chỗ đang đọc, ghi dấu những đoạn tâm đắc và ghi
chú cá nhân — khác biệt so với đọc văn bản tĩnh.

**Independent Test**: Với Người dùng đã đăng nhập, đọc một Kinh nhiều mục con, kiểm tra lưu Đoạn cuối đã
xem, mốc đọc xong từng mục con, Highlight/Ghi chú trên Kinh và Truyện, sau đó Admin xoá một Đoạn và kiểm
tra dữ liệu mồ côi vẫn còn cùng thông báo "đoạn không còn trong nội dung".

**Acceptance Scenarios**:

1. **Given** Người dùng đang đọc Kinh ở mục con X, **When** cuộn/lật tới Đoạn Y, **Then** Tiến độ đọc ghi
   nhận mục con X + Đoạn Y; **When** mở lại `/kinh/{slug}`, **Then** hệ thống mở mục con đã đọc gần nhất;
   Tiến độ đọc không lưu số trang và không áp dụng cho Thần chú.
2. **Given** Người dùng ở trang cuối Phẩm/Tụng phẩm hoặc cuối Kinh chỉ có Toàn văn, **When** bấm nút "Đã
   đọc xong Phẩm"/"Đã đọc xong Tụng phẩm"/"Đã đọc xong Kinh", **Then** mục con đó được ghi nhận đã đọc
   xong kèm thời điểm; lật tới trang cuối không tự động ghi nhận.
3. **Given** Người dùng nhấn vào một Đoạn của Kinh hoặc Truyện ở cả chế độ Cuộn và Sách, **When** bong
   bóng kính mở ra, **Then** có các thao tác Highlight, Ghi chú, Sao chép trích dẫn; thao tác Highlight
   bật/tắt trên toàn bộ Đoạn (không chọn theo ký tự/câu).
4. **Given** Người dùng nhập Ghi chú cho một Đoạn, **When** lưu lần đầu, **Then** Ghi chú được tạo; **When**
   lưu lần nữa cho cùng Đoạn, **Then** Ghi chú cũ được cập nhật (tối đa 1 Ghi chú/Đoạn/Người dùng); Thần
   chú không có Highlight/Ghi chú.
5. **Given** Admin xoá một Đoạn đang có Highlight/Ghi chú của Người dùng, **When** Người dùng xem lại
   Highlight/Ghi chú mồ côi, **Then** dữ liệu cũ vẫn được giữ và hiển thị thông báo "đoạn không còn trong
   nội dung"; **When** Đoạn bị sửa nội dung nhưng chưa xoá, **Then** neo theo ID Đoạn vẫn giữ nguyên.

---

### User Story 10 - SEO, chia sẻ và lập chỉ mục công khai (Priority: P2)

Mỗi trang công khai đã Xuất bản có tiêu đề, mô tả, ảnh xem trước khi chia sẻ, dữ liệu có cấu trúc cho
máy tìm kiếm, sitemap.xml gồm đúng nội dung Xuất bản và robots.txt; slug ổn định, chỉ chuyển hướng khi
Admin chủ động đổi slug.

**Why this priority**: Giúp người đọc tìm thấy SutraApp qua công cụ tìm kiếm và chia sẻ nội dung đúng cách.

**Independent Test**: Xuất bản một Kinh/Truyện/Thần chú, kiểm tra metadata/chia sẻ/sitemap/structured data
của URL tương ứng; sau đó chuyển Lưu trữ và kiểm tra nội dung bị loại khỏi sitemap/metadata công khai;
đổi slug và kiểm tra chuyển hướng từ URL cũ.

**Acceptance Scenarios**:

1. **Given** một Kinh/Truyện/Thần chú đã Xuất bản, **When** mở URL công khai hoặc xem nguồn trang ban
   đầu, **Then** trang có tiêu đề, mô tả, ảnh xem trước được tạo theo nội dung và dữ liệu có cấu trúc cho
   công cụ tìm kiếm; nội dung Đoạn của mục con hiện tại có đầy đủ trong nguồn trang ban đầu.
2. **Given** sitemap.xml và robots.txt, **When** truy cập, **Then** sitemap chỉ liệt kê nội dung Xuất bản
   (không có Nháp/Lưu trữ) và robots.txt cho phép lập chỉ mục các trang công khai, không lập chỉ mục các
   trang cá nhân/admin.
3. **Given** Admin chủ động đổi slug của nội dung đã Xuất bản, **When** truy cập URL cũ, **Then** được
   chuyển hướng đến URL mới; **When** Admin đổi tiêu đề mà không đổi slug, **Then** URL giữ nguyên.

---

### User Story 11 - Admin import nội dung, quản trị Người dùng và Tổng quan (Priority: P3)

Admin import hàng loạt Kinh/Truyện/Thần chú từ tệp JSON/Markdown (kể cả cấu trúc Nhóm kinh/Tụng phẩm
cho nội dung Nam tông) với bước xem trước lỗi trước khi ghi; xem/tìm danh sách Người dùng, khoá/mở khoá,
đổi vai trò user/admin; xem Tổng quan số lượng nội dung và người dùng.

**Why this priority**: Tăng tốc nhập liệu nội dung thật và vận hành tài khoản; có thể làm sau khi luồng
CRUD cơ bản và đọc công khai đã ổn định.

**Independent Test**: Với tài khoản Admin, tải lên tệp import hợp lệ và tệp có lỗi (kể cả cấu trúc Nam
tông), kiểm tra xem trước lỗi chặn ghi; thực hiện khoá/mở/đổi vai trò Người dùng và kiểm tra chặn hạ
quyền Admin cuối cùng; kiểm tra số liệu Tổng quan khớp dữ liệu thực tế.

**Acceptance Scenarios**:

1. **Given** Admin tải tệp JSON/Markdown chứa Kinh (kể cả Nhóm kinh/Tụng phẩm), Truyện hoặc Thần chú,
   **When** hệ thống phân tích, **Then** hiển thị bản xem trước danh sách bản ghi sẽ tạo/cập nhật và mọi
   lỗi dữ liệu (thiếu trường bắt buộc, slug trùng, cấu trúc mục con không hợp lệ…); **When** còn lỗi
   chặn, **Then** không ghi bất kỳ bản ghi nào.
2. **Given** tệp import hợp lệ, **When** Admin xác nhận ghi, **Then** nội dung được tạo ở trạng thái Nháp
   (trừ khi tệp chỉ định trạng thái hợp lệ) và chưa xuất hiện công khai/tìm kiếm cho đến khi Xuất bản;
   cấu trúc Nhóm kinh/Tụng phẩm cho Nam tông — Kinh rời được tạo đúng mẫu trình bày.
3. **Given** Admin mở danh sách Người dùng, **When** tìm theo email hoặc tên, **Then** kết quả lọc đúng;
   **When** khoá/mở khoá một Người dùng, **Then** trạng thái có hiệu lực ngay với đăng nhập/phiên của
   người đó và dữ liệu vẫn giữ nguyên; không có thao tác xoá cứng Người dùng.
4. **Given** Admin đổi vai trò user ↔ admin, **When** lưu, **Then** vai trò cập nhật; **When** thao tác
   đó sẽ khiến hệ thống không còn Admin nào (kể cả tự hạ quyền chính mình khi là Admin cuối cùng),
   **Then** hệ thống từ chối với thông báo rõ ràng.
5. **Given** Admin mở Tổng quan, **When** xem các chỉ số đếm nội dung (Kinh, Truyện, Thần chú theo trạng
   thái) và người dùng, **Then** số liệu khớp với dữ liệu hiện có; Admin có thể đổi mật khẩu hồ sơ của
   mình.

---

### User Story 12 - Khởi tạo nền tảng, seed Admin và nội dung mẫu (Priority: P3)

Môi trường mới được khởi tạo có sẵn tài khoản Admin từ cấu hình triển khai và bộ nội dung mẫu tự soạn
ngắn gọn (Kinh đủ 2–3 Phẩm, Truyện, Thần chú, Bộ, Chủ đề) được ghi rõ là nội dung mẫu, không trích bản
dịch còn bản quyền.

**Why this priority**: Giúp dự án có thể chạy thử, kiểm thử và bàn giao ngay mà không phụ thuộc dữ liệu
bên ngoài.

**Independent Test**: Khởi tạo môi trường trống theo hướng dẫn bàn giao, kiểm tra tài khoản Admin seed
đăng nhập được, nội dung mẫu thuộc đủ ba loại hiển thị công khai (khi được Xuất bản) và ghi rõ nhãn nội
dung mẫu.

**Acceptance Scenarios**:

1. **Given** môi trường mới với cấu hình seed Admin, **When** khởi động lần đầu, **Then** tài khoản Admin
   được tạo với vai trò admin và đăng nhập được; khởi động lại không tạo trùng tài khoản Admin.
2. **Given** bộ nội dung mẫu, **When** xem dữ liệu mẫu, **Then** có ít nhất một Kinh mẫu đủ 2–3 Phẩm, một
   Truyện mẫu, một Thần chú mẫu, các Bộ và Chủ đề mẫu; nội dung mẫu được ghi rõ là nội dung tự soạn của
   dự án, không trích bản dịch còn bản quyền.

---

### Edge Cases

- Kinh chỉ có mục Toàn văn: URL chỉ `/kinh/{slug}`; lật/đọc hết trang cuối thì dừng, hiện liên kết "Kinh kế
  tiếp" nếu có; không tự nối sang Kinh khác.
- Kinh có nhiều mục con: ở mục con đầu, lùi trang không vượt sang Kinh trước; ở mục con cuối, lật tiếp tự
  sang mục con kế; URL đổi theo mục con; hash `#doan-<id>` giữ đúng khi đổi mục con hoặc về trang đầu khi
  không có hash.
- Đoạn dài hơn một trang bị cắt sang trang sau nhưng Highlight/Ghi chú vẫn áp dụng cho toàn bộ Đoạn; Đoạn
  ngắn hơn một trang không bao giờ bị tách giữa hai trang.
- Đổi cỡ chữ, kiểu chữ, xoay thiết bị hoặc kích thước cửa sổ khi đang ở chế độ Sách: phân trang lại, giữ
  Đoạn đầu tiên đang xem; nội dung không bị mất hoặc nhân đôi.
- Font tùy chỉnh tải xong sau khi trang đã hiển thị: phân trang phải chờ font sẵn sàng và đo lại khi font
  thay đổi, vẫn giữ Đoạn đang xem.
- `prefers-reduced-motion` bật, thiết bị yếu hoặc không hỗ trợ hiệu ứng lật 3D: chuyển trang tức thì/trượt
  nhẹ; không âm thanh; không chặn thao tác.
- Cử chỉ vuốt/kéo mép làm lật trang không được vô tình kích hoạt mở bong bóng Đoạn; bấm/chạm vào Đoạn vẫn
  mở bong bóng ở cả hai chế độ.
- Deep link `#doan-<id>` trỏ tới Đoạn không tồn tại, đã bị xoá hoặc không thuộc mục con hiện tại: hiển thị
  trạng thái phù hợp (về đầu mục con/thông báo Đoạn không còn) và không gây lỗi trang.
- Mục con/Đoạn đang là Tiến độ đọc bị Admin xoá: `/kinh/{slug}` mở mục con đầu tiên còn hiệu lực; dữ liệu
  tiến độ cũ được giữ nhưng mốc mồ côi bị bỏ qua khi hiển thị.
- Khách mở trang đọc khi tắt JavaScript: vẫn đọc được toàn bộ nội dung của mục con hiện tại trong nguồn
  trang ban đầu; các tính năng tương tác (lật trang, Highlight, Ghi chú, đăng nhập) có thể yêu cầu bật
  JavaScript.
- Tài khoản đăng ký email + mật khẩu chưa xác minh email: được đăng nhập ngay và dùng tính năng cá nhân bình thường kèm nhắc xác minh email; các luồng nhạy cảm được bảo vệ bằng giới hạn tần suất.
- Người dùng đăng nhập Google: email Google chưa xác minh (`email_verified=false`) không được dùng để tự
  liên kết; email trùng tài khoản chưa xác minh/có mật khẩu → vô hiệu hoá mật khẩu + thu hồi mọi phiên +
  gửi email thông báo; tài khoản đã liên kết `googleId` khác → báo lỗi, không ghi đè; người dùng Google
  không có mật khẩu không thấy chức năng đổi mật khẩu.
- Token xác minh email/đặt lại mật khẩu hết hạn, đã dùng hoặc bị dùng lại: bị từ chối với thông báo phù
  hợp; GET liên kết không tiêu thụ token, chỉ POST mới tiêu thụ; quên mật khẩu với email không tồn tại
  vẫn trả thông điệp chung và thời gian tương đương; sau khi đặt lại mật khẩu không tự đăng nhập và thu
  hồi phiên cũ.
- Refresh token bị dùng lại hoặc hai tab cùng làm mới một lúc: cơ chế xoay vòng + grace window/single-
  flight xử lý không đăng xuất oan người dùng hợp lệ; phát hiện dùng lại token đã bị thay thế thì thu hồi
  cả họ phiên.
- Tài khoản bị Admin khoá giữa phiên: request kế tiếp (kể cả làm mới phiên) bị từ chối ngay; dữ liệu cá
  nhân không bị xoá; khi mở khoá người dùng đăng nhập lại được.
- Tủ kinh: tạo tủ thứ 21 bị từ chối; tên > 50 ký tự bị từ chối; tên trùng được phép; thêm trùng một mục
  vào cùng tủ không nhân đôi; một mục nằm trong nhiều tủ; xoá tủ chỉ gỡ liên kết, không ảnh hưởng Ưa
  thích/Lịch tụng/Tiến độ đọc; tạo đồng thời nhiều tủ vẫn không vượt 20 tủ/Người dùng.
- Lịch tụng: không chọn thứ nào trong chu kỳ Các thứ bị từ chối; ngày bắt đầu ở quá khứ/tương lai hợp lệ
  theo quy tắc; tạm dừng/xoá mềm giữ lịch sử; không đổi Kinh/Thần chú sau khi tạo; sửa Mục tiêu/chu kỳ
  chỉ áp dụng từ hôm nay, không tính lại lịch sử; Admin sửa Số lần gợi ý không đổi Mục tiêu lịch đã tạo;
  hai lịch trùng nội dung vẫn là hai dòng độc lập.
- Hôm nay: sinh theo múi giờ hồ sơ; đổi múi giờ làm thay đổi ranh giới "ngày" của các thao tác từ thời
  điểm đổi trở đi nhưng không làm thay đổi bản ghi các ngày đã qua; lịch tạm dừng/xoá mềm không sinh mục.
- Bộ đếm Thần chú: +1 không giới hạn (hiển thị vd. 120/108); tự Hoàn thành khi Bộ đếm ≥ Mục tiêu; "Đánh
  dấu đã tụng xong" đặt Bộ đếm bằng Mục tiêu (khi mục chưa Hoàn thành); "Đặt lại" chỉ có ở mục Thần chú,
  đưa Bộ đếm về 0 và bỏ Hoàn thành ngày đó; mục Kinh chỉ đánh dấu/bỏ đánh dấu Hoàn thành thủ công; bấm +1
  đồng thời từ nhiều thiết bị không mất lượt; thao tác chỉ áp dụng cho ngày hiện tại theo múi giờ hồ sơ,
  không sửa được lịch sử ngày đã qua.
- Nội dung bị Lưu trữ hoặc xoá mềm trong khi đang được tham chiếu bởi Ưa thích/Tủ kinh/Lịch tụng/Tiến độ
  đọc/Highlight/Ghi chú: dữ liệu cá nhân được giữ nguyên; mục đã Lưu trữ/xoá vẫn hiện trong Ưa thích/Tủ
  kinh kèm nhãn "không còn công khai" và không mở đọc được; Lịch tụng vẫn giữ nhưng không sinh mục trong
  Hôm nay cho đến khi nội dung được Xuất bản lại.
- Đoạn bị Admin xoá (tombstone): Highlight/Ghi chú mồ côi vẫn được giữ và hiển thị "đoạn không còn trong
  nội dung"; Đoạn bị sửa nội dung nhưng chưa xoá vẫn giữ nguyên ID/neo.
- Thần chú: liên kết Kinh liên quan chỉ hiện khi Kinh Xuất bản; nếu Kinh bị Lưu trữ/Nháp/xoá thì ẩn liên
  kết; bộ đếm nhanh không lưu và reset khi tải lại; không có Phẩm/Đoạn/Tiến độ đọc/Highlight/Ghi chú.
- Import JSON/Markdown: tệp sai định dạng, thiếu trường bắt buộc, cấu trúc Nhóm kinh/Tụng phẩm không hợp
  lệ (ví dụ trộn Phẩm với Toàn văn, Tụng phẩm cho Bộ không phải Nam tông — Kinh rời) đều được liệt kê
  trong bước xem trước; có lỗi chặn thì không ghi bản ghi nào; slug trùng với nội dung đã có được liệt kê
  thành xung đột để Admin chọn cập nhật, bỏ qua hoặc tạo mới với slug khác, chưa giải quyết xong thì chưa
  ghi; bản ghi bị sửa giữa preview và commit bị từ chối (409) để xem lại; lỗi hệ thống giữa chừng dừng và
  báo cáo bản ghi đã ghi/chưa ghi, giữ nguyên bản ghi đã ghi.
- Admin Người dùng: thao tác khoá/hạ quyền khiến hệ thống không còn Admin nào bị từ chối; không xoá cứng
  Người dùng; không có chức năng tự xoá tài khoản/xuất dữ liệu cá nhân.
- Trang chủ khi chưa có nội dung: Câu kinh mỗi ngày ẩn; các khối còn lại hiển thị trạng thái rỗng hoặc ẩn
  gọn, không gây lỗi.
- Tìm kiếm: truy vấn rỗng/chỉ dấu câu/emoji trả về trạng thái gợi ý nhập từ khoá, không lỗi; truy vấn
  không dấu/sai chính tả nhẹ vẫn khớp; bộ lọc Hệ phái chỉ áp dụng cho nhóm Kinh; khi tìm kiếm lỗi, thông
  báo thân thiện xuất hiện và phần đọc vẫn chạy.
- Nội dung Nháp/Lưu trữ: không xuất hiện ở trang chủ, thư viện, tìm kiếm, sitemap, ảnh xem trước chia sẻ
  hay liên kết Kinh liên quan của Thần chú; truy cập URL công khai của nội dung Nháp/Lưu trữ trả về trạng
  thái không tìm thấy/không công khai.
- Slug: trùng slug trong cùng loại bị từ chối; đổi tiêu đề không tự đổi slug; chỉ khi Admin chủ động đổi
  slug của nội dung Xuất bản mới chuyển hướng URL cũ sang URL mới.

## Requirements *(mandatory)*

### Functional Requirements

#### Vai trò và quyền

- **FR-001**: Hệ thống MUST phân biệt ba tác nhân: Khách (chưa đăng nhập), Người dùng (đã đăng nhập) và
  Admin; Khách MUST đọc Kinh/Truyện/Thần chú đã Xuất bản và tìm kiếm mà không cần tài khoản.
- **FR-002**: Khách MUST được nhắc đăng nhập khi thực hiện bất kỳ thao tác cá nhân nào (Ưa thích, Tủ kinh,
  Lịch tụng, Highlight, Ghi chú, Tiến độ đọc); hệ thống KHÔNG được ghi nhận thao tác cá nhân ẩn danh.
- **FR-003**: Chỉ Admin được truy cập khu vực `/admin`; Người dùng thường và Khách bị chặn khỏi mọi màn
  hình/chức năng quản trị.
- **FR-004**: Tài khoản bị Admin khoá MUST không đăng nhập hoặc làm mới phiên được; mọi request xác thực
  kế tiếp của phiên đang mở MUST bị từ chối ngay và dữ liệu cá nhân của tài khoản đó MUST được giữ nguyên.
- **FR-005**: Admin KHÔNG được xoá cứng Người dùng; hệ thống MUST chặn mọi thao tác (khoá hoặc hạ quyền)
  khiến không còn Admin nào hoạt động. Người dùng KHÔNG có chức năng tự xoá tài khoản hay xuất dữ liệu cá
  nhân trong MVP.

#### Nội dung, Hệ phái và ba mẫu trình bày

- **FR-006**: Hệ thống MUST có đúng ba loại nội dung: Kinh, Truyện, Thần chú; mỗi nội dung có trạng thái
  Nháp, Xuất bản hoặc Lưu trữ. CHỈ nội dung Xuất bản được hiển thị công khai (trang chủ, thư viện, trang
  đọc, tìm kiếm, sitemap, ảnh chia sẻ); Nháp và Lưu trữ KHÔNG BAO GIỜ xuất hiện với người đọc.
- **FR-007**: Kinh MUST thuộc đúng một Bộ; Bộ MUST gắn Hệ phái (Đại thừa hoặc Nam tông) và mẫu trình bày
  (mặc định theo Hệ phái, riêng Bộ Tiểu Bộ Kinh dùng mẫu Tiểu Bộ); Kinh MUST thừa hưởng Hệ phái từ Bộ.
- **FR-008**: Với Bộ Đại thừa và Bộ Tiểu Bộ, Kinh MUST có cấu trúc `Bộ → Kinh → Phẩm → Đoạn` (một hoặc
  nhiều Phẩm); với Bộ Nam tông — Kinh rời, hệ thống MUST cho phép cây Nhóm kinh nhiều cấp tùy chọn giữa Bộ
  và Kinh, và bên trong mỗi Kinh có danh sách Tụng phẩm tùy chọn hoặc một mục Toàn văn ẩn nhãn (không có
  đồng thời Tụng phẩm và Toàn văn).
- **FR-009**: Nhãn số phẩm MUST tự sinh theo thứ tự Phẩm ("Phẩm Thứ Nhất", "Phẩm Thứ Hai"…); Admin chỉ
  nhập Tên Phẩm (không kèm chữ "Phẩm thứ…") và MAY nhập Nhãn số phẩm để ghi đè; ghi đè MUST giữ nguyên khi
  thay đổi thứ tự, còn nhãn mặc định MUST tự cập nhật khi chèn/xoá/kéo đổi thứ tự Phẩm.
- **FR-010**: Nhãn số kinh MUST tự sinh dạng "Kinh số N" theo thứ tự Kinh trong Nhóm kinh cha gần nhất
  (hoặc trong Bộ nếu Kinh nằm trực tiếp dưới Bộ); số thứ tự MUST tính trên toàn bộ Kinh chưa xoá (kể cả
  Nháp/Lưu trữ) trong cùng phạm vi để nhãn ổn định (Kinh không Xuất bản không hiển thị công khai nên số
  công khai có thể nhảy cóc); Admin MAY nhập Nhãn số kinh để ghi đè; ghi đè MUST giữ nguyên khi đổi thứ
  tự, còn nhãn mặc định MUST tự cập nhật khi thêm/xoá/kéo đổi thứ tự.
- **FR-011**: Mẫu trình bày Đại thừa MUST hiển thị khối đầu đề căn giữa theo thứ tự: Tên Kinh (cỡ lớn nhất)
  → Tên Phẩm (đậm vừa) → Nhãn số phẩm (chữ nhỏ in hoa giãn cách); thân bài các Đoạn căn trái, không thụt
  đầu dòng, các Đoạn cách nhau bằng khoảng dòng.
- **FR-012**: Mẫu trình bày Nam tông — Kinh rời MUST hiển thị khối đầu đề căn giữa: dòng nhỏ in hoa gồm
  tên Bộ và tên các Nhóm kinh tổ tiên từ ngoài vào trong (chỉ tên Bộ nếu Kinh nằm trực tiếp dưới Bộ) →
  Tên Kinh (cỡ lớn nhất) → Nhãn số kinh; mỗi Tụng phẩm MUST có tiêu đề riêng dạng "TỤNG PHẨM I", "TỤNG
  PHẨM II"… (không dùng nhãn "Phẩm Thứ Nhất"), Admin MAY ghi đè nhãn từng Tụng phẩm và ghi đè MUST giữ
  nguyên khi đổi thứ tự; Kinh không chia Tụng phẩm thì toàn bộ nội dung thuộc mục Toàn văn ẩn nhãn.
- **FR-013**: Mẫu trình bày Nam tông — Tiểu Bộ MUST hiển thị khối đầu đề căn giữa: dòng nhỏ "TIỂU BỘ KINH"
  → Tên Kinh → Tên Phẩm → Nhãn số phẩm; thân bài căn trái, không thụt đầu dòng.
- **FR-014**: Thân bài Kinh/Truyện MUST lưu và hiển thị định dạng văn bản nhẹ chỉ hỗ trợ đậm, nghiêng,
  trích dẫn; hệ thống KHÔNG chấp nhận HTML tự do, KHÔNG có trình soạn thảo WYSIWYG và KHÔNG nhận định dạng
  dán từ Word; tiêu đề tự đậm theo cấp bậc, không có công tắc in đậm riêng cho từng trường.
- **FR-015**: Ở chế độ Sách, từ trang thứ hai của mỗi Phẩm/Tụng phẩm, trang MUST có dải chạy mảnh trên đầu
  trang kiểu sách in (Tên Kinh/Tên Phẩm + "Trang x/…"); với Truyện dải chạy là tên truyện + "Trang x/…";
  trang đầu tiên của mục con hiển thị khối đầu đề đầy đủ và để trống trang trái như trang lót trên bố cục
  hai trang.
- **FR-016**: Truyện MUST có bố cục: Tên truyện (tiêu đề lớn, căn trái) → hàng Chủ đề + Nguồn/trích dẫn
  (nếu có) → thân bài các Đoạn (căn trái, cùng quy tắc thân bài Kinh); Truyện KHÔNG có Phẩm hay Nhãn số,
  chỉ dùng Chủ đề (không dùng Tag), và hỗ trợ công tắc Cuộn / Lật trang; đọc/lật hết truyện thì dừng.
- **FR-017**: Thần chú MUST là trang giấy tĩnh một trang, không áp dụng hiệu ứng lật, hiển thị theo thứ tự:
  Tên Thần chú → badge Loại chú + Tag → Lời chú (khối chữ lớn, căn giữa, cỡ lớn, giữ nguyên cách xuống
  dòng như Admin nhập) → bộ đếm nhanh không lưu (reset khi tải lại) + các nút Ưa thích/Tủ kinh/Tạo Lịch
  tụng → Ý nghĩa/công dụng → Cách tụng (kèm "Số lần gợi ý: …") → Nguồn → Kinh liên quan (nếu có).
- **FR-018**: Loại chú MUST là enum cố định gồm Thần chú (mặc định), Đà-la-ni, Chân ngôn; Thần chú KHÔNG
  có Phẩm/Đoạn/Tiến độ đọc/Highlight/Ghi chú và KHÔNG thuộc Bộ hay Chủ đề.
- **FR-019**: Thần chú MAY liên kết tới tối đa một Kinh (0..1); liên kết Kinh liên quan trên trang công khai
  CHỈ được hiển thị khi Kinh đó đang Xuất bản; nếu Kinh Nháp/Lưu trữ/bị xoá thì liên kết bị ẩn.
- **FR-020**: Tag MUST dùng chung cho Kinh và Thần chú (lọc/khám phá), KHÔNG dùng cho Truyện; Chủ đề MUST
  chỉ dùng cho Truyện (danh sách do Admin quản lý), KHÔNG dùng cho Kinh hay Thần chú.
- **FR-021**: Mỗi Kinh/Truyện/Thần chú MAY có ảnh bìa. Ảnh upload MUST chỉ nhận JPEG, PNG hoặc WebP, dung
  lượng tối đa 5 MB mỗi ảnh (KHÔNG nhận SVG/GIF); ảnh bìa MUST được chuẩn hoá hướng theo EXIF trước khi cắt
  giữa về tỉ lệ 16:9, KHÔNG phóng to ảnh nhỏ hơn 1200×675 (lưu tối đa 1200×675), làm phẳng nền trong suốt
  sang màu trắng khi mã hoá JPEG, từ chối ảnh hỏng hoặc nhỏ hơn 64×64, và tạo ảnh xem trước chia sẻ
  1200×630. Khi không có ảnh bìa, hệ thống MUST dùng ảnh
  mặc định riêng theo Bộ (cho Kinh), theo Chủ đề (cho Truyện), theo Loại chú (cho Thần chú) và có ảnh dự
  phòng chung để danh sách/thẻ chia sẻ không bị vỡ bố cục.
- **FR-022**: Slug của Bộ, Nhóm kinh, Kinh, Truyện, Thần chú, Chủ đề, Tag MUST duy nhất trong phạm vi cùng
  loại (và cùng Bộ đối với Nhóm kinh); slug ổn định, KHÔNG tự đổi khi đổi tiêu đề; chỉ đổi khi Admin chủ
  động đổi, và khi đổi slug của nội dung đang Xuất bản thì URL cũ MUST chuyển hướng đến URL mới.

#### Trang chủ, Thư viện, Tìm kiếm và SEO

- **FR-023**: Trang chủ MUST hiển thị các khối: giới thiệu ngắn, Câu kinh mỗi ngày, các Bộ, Kinh mới Xuất
  bản, Truyện mới, Thần chú, lời mời tạo tài khoản (ẩn khi đã đăng nhập); khối Câu kinh mỗi ngày MUST bị
  ẩn khi chưa có Đoạn nào của Kinh Xuất bản.
- **FR-024**: Câu kinh mỗi ngày MUST là một Đoạn từ Kinh đã Xuất bản, được chọn theo ngày giờ
  `Asia/Ho_Chi_Minh`, giống nhau cho mọi người đọc trong cùng ngày, có cache; KHÔNG lấy từ Thần chú hay
  Truyện; nếu Đoạn được chọn bị Lưu trữ/xoá, ngày hiện tại MUST chọn lại Đoạn khác còn Xuất bản hoặc ẩn
  khối nếu không còn.
- **FR-025**: Thư viện Kinh MUST lọc được theo Hệ phái (Đại thừa/Nam tông) và Tag; Bộ Đại thừa và Tiểu Bộ
  hiển thị danh sách Kinh; Bộ Nam tông — Kinh rời MUST hiển thị cây Nhóm kinh (thu gọn/mở từng
  nhóm) dẫn tới danh sách Kinh có Nhãn số kinh + Tên đúng thứ tự của bản kinh gốc; chỉ hiển thị nội dung Xuất
  bản.
- **FR-026**: Thư viện Truyện MUST lọc được theo Chủ đề; danh sách Thần chú MUST lọc được theo Tag và Loại
  chú; chỉ hiển thị nội dung Xuất bản (và Bộ/Chủ đề có nội dung công khai).
- **FR-027**: Hệ thống MUST có một ô tìm kiếm toàn văn chung cho Kinh, Truyện, Thần chú: gõ tiếng Việt
  không dấu vẫn khớp nội dung có dấu, không phân biệt hoa/thường, chịu được sai chính tả nhẹ, trả kết quả
  kèm trích đoạn tô đậm; kết quả MUST gom thành 3 nhóm Kinh / Truyện / Thần chú.
- **FR-028**: Tìm kiếm MUST có bộ lọc theo Hệ phái (chỉ áp dụng cho nhóm Kinh), Tag (Kinh/Thần chú), Chủ
  đề (Truyện), Loại chú (Thần chú); kết quả Kinh Nam tông — Kinh rời MUST kèm ngữ cảnh Bộ, Nhóm kinh,
  Nhãn số kinh và mở đúng Đoạn khi bấm vào.
- **FR-029**: CHỈ nội dung Xuất bản được đưa vào tìm kiếm; khi tìm kiếm gặp lỗi hoặc không khả dụng, hệ
  thống MUST hiển thị thông báo lỗi thân thiện bằng tiếng Việt và phần đọc Kinh/Truyện/Thần chú MUST vẫn
  hoạt động bình thường.
- **FR-030**: Slug/nội dung đã Xuất bản thay đổi trạng thái (Xuất bản, Lưu trữ, xoá mềm, sửa nội dung)
  MUST được phản ánh vào tìm kiếm và `sitemap.xml` trong vòng tối đa 10 giây; Nháp/Lưu trữ không bao giờ
  xuất hiện trong kết quả hoặc sitemap.
- **FR-031**: Mỗi trang công khai đã Xuất bản MUST có tiêu đề, mô tả, ảnh xem trước được tạo theo nội dung
  (cho chia sẻ mạng xã hội), dữ liệu có cấu trúc JSON-LD cho công cụ tìm kiếm: dùng schema.org `Book` cho
  Kinh, `CreativeWork` cho Truyện và Thần chú, với tối thiểu `name`, `url`, `image`, `description`,
  `inLanguage: "vi"` (thêm `datePublished`/`dateModified` khi có) và escape an toàn; `sitemap.xml` MUST chỉ
  liệt kê nội dung Xuất bản; `robots.txt` MUST cho phép lập chỉ mục trang công khai và không lập chỉ mục
  trang cá nhân hoặc `/admin`.
- **FR-032**: Trang đọc công khai của nội dung Xuất bản MUST chứa đầy đủ nội dung các Đoạn của mục con
  hiện tại ngay trong nguồn trang ban đầu, không phụ thuộc JavaScript để hiển thị nội dung cho người đọc
  và công cụ tìm kiếm; với chế độ Sách, HTML ban đầu MUST chứa toàn bộ Đoạn của mục con hiện tại (không cần
  JavaScript vẫn đọc được); sau khi client hydrate dựng các trang, mọi trang MUST được giữ trong DOM và
  trang không xem chỉ bị ẩn bằng CSS/`inert` (không yêu cầu khung trang có sẵn trước hydrate).

#### Trình đọc và định dạng trang

- **FR-033**: Trang đọc Kinh MUST dùng các URL `/kinh/{slug}` và `/kinh/{slug}/{muc-slug}` trong đó
  `muc-slug` là Phẩm hoặc Tụng phẩm; `/kinh/{slug}` mở mục con đã đọc gần nhất của Người dùng nếu có Tiến
  độ đọc, còn lại mở mục con đầu tiên; nếu mục con/Đoạn đã lưu không còn tồn tại hoặc đã bị xoá thì mở mục
  con đầu tiên còn hiệu lực (giữ dữ liệu tiến độ cũ nhưng bỏ qua mốc mồ côi khi hiển thị). Truyện dùng
  `/truyen/{slug}`; Thần chú dùng `/than-chu/{slug}`; nội dung không tồn tại/không công khai trả về trạng
  thái không tìm thấy/không công khai.
- **FR-034**: Trình đọc Kinh/Truyện MUST có hai chế độ: Cuộn (mặc định) và Sách — lật trang; công tắc
  trên thanh công cụ kính MUST nhớ lựa chọn theo trình duyệt. Chế độ Sách MUST dùng 1 trang trên mobile,
  2 trang mở như sách trên desktop, lật 3D khoảng 350ms, không âm thanh.
- **FR-035**: Chế độ Sách MUST hỗ trợ lật trang bằng vuốt ngang, kéo mép trang, nhấn nút/chạm vùng mép và
  phím ← → / Space; khi thiết bị bật thiết lập giảm chuyển động, thiết bị yếu hoặc không hỗ trợ hiệu ứng
  3D thì chuyển trang MUST tức thì hoặc trượt nhẹ.
- **FR-036**: Mỗi trang trong chế độ Sách MUST chứa trọn từng Đoạn (xếp các Đoạn vào trang đến khi đầy,
  chấp nhận khoảng trắng cuối trang); chỉ khi bản thân một Đoạn dài hơn một trang thì Đoạn đó mới được cắt
  sang trang sau (và vẫn giữ nguyên neo Highlight/Ghi chú theo cả Đoạn).
- **FR-037**: Khi Người dùng đổi cỡ chữ, kiểu chữ, xoay thiết bị hoặc kích thước màn hình ở chế độ Sách,
  hệ thống MUST đo lại phân trang và giữ nguyên Đoạn đầu tiên đang xem làm điểm neo; số trang hiển thị
  tương đối dạng "Trang 3/…".
- **FR-038**: Lật hết trang cuối của một Phẩm/Tụng phẩm MUST tự nối sang trang đầu của mục con kế tiếp (và
  lùi trang ở mục con đầu về mục con trước khi có), đồng thời URL đổi theo mục con; với Kinh chỉ có mục
  Toàn văn (`/kinh/{slug}`), lật hết trang cuối MUST dừng lại, KHÔNG tự nối sang Kinh khác và hiện liên
  kết "Kinh kế tiếp" nếu có Kinh Xuất bản kế tiếp trong cùng Nhóm kinh/Bộ để Người dùng bấm tay.
- **FR-039**: Ở trang cuối của mục con, nút đọc xong MUST luôn là thao tác thủ công với nhãn đổi theo mẫu:
  "Đã đọc xong Phẩm" (mẫu Đại thừa/Tiểu Bộ), "Đã đọc xong Tụng phẩm" (Kinh có Tụng phẩm), "Đã đọc xong
  Kinh" (Kinh chỉ có Toàn văn); việc chỉ lật tới trang cuối KHÔNG tự động đánh dấu đã đọc xong.
- **FR-040**: Mọi Đoạn của Kinh/Truyện MUST có ID ổn định và anchor `#doan-<id>`; mở URL có hash hoặc mở
  từ kết quả tìm kiếm/cây Nhóm kinh MUST mở đúng mục con và đúng trang chứa Đoạn đó ở cả chế độ Cuộn lẫn Sách;
  khi đổi Phẩm/Tụng phẩm trong chế độ Sách, nếu URL có hash thì mở trang chứa Đoạn neo, nếu không thì mở
  trang đầu của mục con.
- **FR-041**: Trang đọc MUST có thanh công cụ kính với các điều khiển: công tắc Cuộn/Sách, cỡ chữ (A-/A+),
  kiểu chữ, chế độ Sáng/Tối, Ưa thích, Tủ kinh, Lịch tụng; tuỳ chọn đọc (cỡ chữ, kiểu chữ, Sáng/Tối)
  MUST được lưu theo trình duyệt cho cả Khách và Người dùng.
- **FR-042**: Nhấn/chạm vào một Đoạn của Kinh hoặc Truyện ở cả hai chế độ đọc MUST mở bong bóng kính với
  các thao tác Highlight, Ghi chú, Sao chép trích dẫn; cử chỉ vuốt/kéo mép để lật trang KHÔNG được vô tình
  kích hoạt bong bóng Đoạn.
- **FR-043**: Trang Thần chú và trang `/admin` KHÔNG áp dụng hiệu ứng sách/lật trang; Thần chú là trang
  tĩnh một trang.

#### Tài khoản và xác thực

- **FR-044**: Khách MUST đăng ký được tài khoản bằng email + mật khẩu hoặc đăng nhập bằng tài khoản Google;
  đăng ký email + mật khẩu MUST gửi email xác minh chứa liên kết một lần dùng; liên kết GET chỉ hiển thị
  form, POST mới tiêu thụ token và đánh dấu email đã xác minh; token đã dùng/hết hạn bị từ chối. Mật
  khẩu MUST có tối thiểu 8 ký tự, tối đa 128 ký tự, gồm ít nhất 1 chữ cái và 1 chữ số và KHÔNG thuộc danh
  sách mật khẩu phổ biến; liên kết xác minh email MUST hết hạn sau 24 giờ.
- **FR-045**: Tài khoản email + mật khẩu chưa xác minh email MUST được đăng nhập ngay và dùng tính năng
  cá nhân bình thường, đồng thời hệ thống MUST hiển thị nhắc xác minh email; các luồng nhạy cảm (đăng
  nhập, quên mật khẩu, xác minh email, gửi lại email xác minh) MUST có giới hạn tần suất theo tài khoản/IP.
- **FR-046**: Đăng nhập bằng Google MUST tuân thủ: nếu email Google đã xác minh trùng tài khoản hiện có thì
  tự liên kết; nếu tài khoản hiện có chưa xác minh email hoặc có mật khẩu thì vô hiệu hoá mật khẩu, thu
  hồi mọi phiên cũ và gửi email thông báo cho chủ email; nếu tài khoản đã liên kết một tài khoản Google
  khác thì báo lỗi và không ghi đè; nếu email chưa có tài khoản thì tạo Người dùng mới vai trò user; email
  Google chưa xác minh KHÔNG được dùng để tự liên kết; danh tính Google được khóa theo mã định danh ổn
  định (`sub`), không theo email.
- **FR-047**: Khách MUST có luồng quên mật khẩu và đặt lại mật khẩu qua liên kết một lần dùng gửi qua
  email; mọi yêu cầu quên mật khẩu (kể cả email không tồn tại) MUST trả cùng thông điệp chung với thời
  gian tương đương; sau khi đặt lại mật khẩu, Người dùng KHÔNG được tự động đăng nhập và các phiên cũ MUST
  bị thu hồi. Liên kết đặt lại mật khẩu MUST hết hạn sau 1 giờ; mật khẩu mới MUST tuân thủ cùng chính sách
  mật khẩu tại FR-044.
- **FR-048**: Phiên đăng nhập MUST dùng access token 15 phút + refresh token 30 ngày xoay vòng, DB chỉ lưu
  bản băm của refresh token; token không được đọc bởi mã chạy trên trình duyệt và không lưu ở vùng lưu
  trữ công khai của trình duyệt; khi phát hiện refresh token cũ bị dùng lại, hệ thống MUST thu hồi toàn bộ
  họ phiên liên quan; đăng xuất MUST thu hồi phiên hiện tại; đổi mật khẩu MUST thu hồi các phiên khác.
- **FR-049**: Mọi request thay đổi trạng thái MUST được bảo vệ chống giả mạo yêu cầu từ trang khác
  (kiểm tra nguồn gửi/Origin, yêu cầu định dạng JSON/header phù hợp) và có giới hạn tần suất theo tài
  khoản/IP cho các luồng đăng nhập, quên mật khẩu, xác minh email.
- **FR-050**: Hồ sơ Người dùng MUST gồm tên hiển thị, email (hiển thị nhưng KHÔNG đổi được trong MVP), ảnh
  đại diện (lấy từ Google hoặc chữ cái đầu của tên), múi giờ (mặc định `Asia/Ho_Chi_Minh`); Người dùng có
  mật khẩu MUST đổi được mật khẩu; Người dùng chỉ đăng nhập bằng Google không có mật khẩu thì không hiển
  thị chức năng đổi mật khẩu; Người dùng KHÔNG tự xoá được tài khoản và chưa có xuất dữ liệu cá nhân.
- **FR-051**: Khách MUST được nhắc đăng nhập khi dùng Ưa thích, Tủ kinh, Lịch tụng, Highlight, Ghi chú
  hoặc bất kỳ thao tác cá nhân nào; sau khi đăng nhập thành công có thể tiếp tục thao tác (không mất ngữ
  cảnh trang đang xem).

#### Tu học cá nhân

- **FR-052**: Người dùng MUST bật/tắt Ưa thích cho Kinh, Truyện hoặc Thần chú; trạng thái Ưa thích độc lập
  với Tủ kinh và được lưu bền theo tài khoản.
- **FR-053**: Người dùng MUST tạo/xoá Tủ kinh với tên tối đa 50 ký tự (không cần duy nhất), tối đa 20 tủ
  cho mỗi Người dùng (kể cả khi tạo đồng thời), không tự tạo tủ mặc định.
- **FR-054**: Tủ kinh MUST chứa được Kinh, Truyện và Thần chú; một mục MAY nằm trong nhiều tủ; thêm cùng
  một mục vào cùng một tủ hai lần KHÔNG được nhân đôi; xoá tủ MUST chỉ gỡ liên kết thành viên và KHÔNG ảnh
  hưởng Ưa thích, Lịch tụng hay Tiến độ đọc của các mục đó.
- **FR-055**: Người dùng MUST tạo được Lịch tụng gắn đúng một Kinh hoặc một Thần chú; chu kỳ gồm Hằng ngày
  hoặc Các thứ trong tuần (chọn từ 1 đến 7 thứ; không chọn thứ nào bị từ chối); có ngày bắt đầu (mặc định
  là hôm tạo); lịch tạm dừng hoặc xoá mềm MUST không sinh mục trong Hôm nay nhưng vẫn giữ lịch sử.
- **FR-056**: Sau khi tạo Lịch tụng, Người dùng KHÔNG được đổi Kinh/Thần chú gắn với lịch (muốn đổi phải
  tạo lịch mới và xoá mềm lịch cũ); sửa Mục tiêu hoặc chu kỳ MUST chỉ áp dụng từ hôm nay, KHÔNG tính lại
  Bộ đếm và trạng thái Hoàn thành của các ngày trước.
- **FR-057**: Với Lịch tụng Thần chú, Người dùng MUST đặt Mục tiêu số lần/ngày (gợi ý 3, 7, 21, 108 hoặc
  tự nhập số nguyên dương; mặc định lấy Số lần gợi ý của Thần chú tại thời điểm tạo); Admin sửa Số lần gợi
  ý của Thần chú KHÔNG được tự động thay đổi Mục tiêu của các Lịch tụng đã tạo.
- **FR-058**: Hôm nay MUST sinh danh sách các mục cần tụng trong ngày hiện tại theo múi giờ trong hồ sơ,
  từ các Lịch tụng đang hoạt động khớp chu kỳ và ngày bắt đầu; hai Lịch tụng trùng nội dung MUST là hai
  dòng độc lập (thao tác trên dòng này không ảnh hưởng dòng kia); danh sách rỗng có trạng thái rỗng và
  lời mời tạo Lịch tụng.
- **FR-059**: Với mục Kinh trong Hôm nay, Người dùng MUST đánh dấu/bỏ đánh dấu Hoàn thành thủ công; không
  có Bộ đếm, Mục tiêu hay nút "Đặt lại" cho mục Kinh.
- **FR-060**: Với mục Thần chú trong Hôm nay, mỗi lần bấm +1 MUST tăng Bộ đếm thêm 1 không giới hạn (hiển
  thị dạng "120/108"), lưu theo cặp (Lịch tụng, ngày) và không làm mất lượt khi có nhiều thao tác đồng
  thời; mục MUST tự động Hoàn thành khi Bộ đếm ≥ Mục tiêu.
- **FR-061**: Trên mục Thần chú trong Hôm nay, nút "Đánh dấu đã tụng xong" MUST đặt Bộ đếm bằng Mục tiêu
  (áp dụng khi mục chưa Hoàn thành) và đánh dấu Hoàn thành; nút "Đặt lại" MUST chỉ áp dụng cho mục Thần
  chú, đưa Bộ đếm về 0 và bỏ Hoàn thành của ngày đó; thao tác chỉ áp dụng cho ngày hiện tại theo múi giờ
  hồ sơ, không sửa được lịch sử ngày đã qua.
- **FR-062**: Tiến độ đọc (chỉ Kinh) MUST lưu theo Người dùng + Kinh: mục con đang đọc gần nhất, Đoạn cuối
  đã xem và các mốc đã đọc xong từng mục con (với Kinh chỉ có Toàn văn thì mốc đọc xong tính theo Kinh);
  KHÔNG lưu số trang; Tiến độ đọc không áp dụng cho Truyện/Thần chú.
- **FR-063**: Highlight MUST bật/tắt trên toàn bộ một Đoạn của Kinh hoặc Truyện (không chọn theo ký tự/câu)
  và lưu theo Người dùng + Đoạn; Thần chú KHÔNG có Highlight.
- **FR-064**: Ghi chú MUST gắn với đúng một Đoạn của Kinh hoặc Truyện, tối đa 1 Ghi chú cho mỗi Đoạn/Người
  dùng (lưu lần sau là cập nhật Ghi chú cũ); Thần chú KHÔNG có Ghi chú.
- **FR-065**: Highlight/Ghi chú MUST neo theo ID Đoạn ổn định; khi Admin sửa nội dung Đoạn (không xoá), neo
  giữ nguyên; khi Admin xoá Đoạn, Highlight/Ghi chú mồ côi MUST được giữ lại và hiển thị thông báo "đoạn
  không còn trong nội dung" thay vì tự động xoá.
- **FR-066**: Khi Kinh/Truyện/Thần chú đang được tham chiếu chuyển sang Lưu trữ hoặc bị xoá mềm, dữ liệu
  cá nhân liên quan (Ưa thích, Tủ kinh, Lịch tụng, Tiến độ đọc, Highlight, Ghi chú) MUST được giữ nguyên.
  Mục nội dung đã Lưu trữ/xoá MUST vẫn hiển thị trong Ưa thích và Tủ kinh kèm nhãn "không còn công khai"
  và không mở đọc được; Lịch tụng vẫn được giữ nhưng MUST không sinh mục trong Hôm nay cho đến khi nội
  dung được Xuất bản lại; lịch sử các ngày đã có MUST giữ nguyên.

#### Quản trị Admin

- **FR-067**: `/admin` MUST chỉ dành cho Admin; Tổng quan MUST hiển thị số lượng nội dung (Kinh, Truyện,
  Thần chú theo trạng thái) và số lượng Người dùng khớp dữ liệu hiện có; Admin MUST đổi được mật khẩu hồ
  sơ của mình.
- **FR-068**: Admin MUST CRUD Bộ (tên, slug, Hệ phái Đại thừa/Nam tông, mẫu trình bày mặc định theo Hệ
  phái, thứ tự); riêng Bộ Tiểu Bộ Kinh dùng mẫu trình bày Tiểu Bộ.
- **FR-069**: Admin MUST CRUD cây Nhóm kinh cho Bộ Nam tông — Kinh rời gồm tên, thứ tự, cấp cha (lồng
  nhiều cấp), slug; hệ thống MUST chặn chu trình cây và chặn tham chiếu chéo sang Bộ khác.
- **FR-070**: Admin MUST CRUD Kinh bằng form cấu trúc có khung xem trước đúng như trang đọc; với Kinh Đại
  thừa/Tiểu Bộ: danh sách Phẩm (Tên Phẩm, Nhãn số phẩm ghi đè tùy chọn, Nội dung); với Kinh Nam tông —
  Kinh rời: chọn Nhóm kinh (hoặc trực tiếp dưới Bộ), Nhãn số kinh ghi đè tùy chọn, danh sách Tụng phẩm
  tùy chọn (Tên Tụng phẩm, Nhãn Tụng phẩm ghi đè tùy chọn, Nội dung; không có Tụng phẩm thì nhập Nội dung
  trực tiếp cho mục Toàn văn); ảnh bìa, Tag, trạng thái Nháp/Xuất bản/Lưu trữ, thứ tự sắp xếp.
- **FR-071**: Admin MUST CRUD Truyện (Tên, Nguồn/trích dẫn, Chủ đề, Nội dung, ảnh bìa, slug, trạng thái,
  thứ tự) và CRUD danh sách Chủ đề; Chủ đề chỉ gắn cho Truyện.
- **FR-072**: Admin MUST CRUD Thần chú (Tên, Loại chú thuộc enum cố định, Lời chú giữ nguyên xuống dòng,
  Ý nghĩa/công dụng, Cách tụng, Số lần gợi ý, Nguồn, liên kết 0..1 Kinh, Tag, ảnh bìa, trạng thái, thứ
  tự); danh sách chọn Kinh liên quan MUST cho phép bỏ trống.
- **FR-073**: Admin MUST xuất bản, gỡ về Lưu trữ và Xuất bản lại được nội dung; mọi thao tác xuất bản/lưu
  trữ/xoá mềm/sửa nội dung MUST được phản ánh vào hiển thị công khai và tìm kiếm; nội dung Nháp/Lưu trữ
  KHÔNG BAO GIỜ xuất hiện với người đọc.
- **FR-074**: Admin MUST import được Kinh, Truyện, Thần chú từ tệp JSON hoặc Markdown: tệp JSON MUST có
  trường `schemaVersion` theo từng loại nội dung và giữ đủ cấu trúc Nhóm kinh/Tụng phẩm cho nội dung Nam
  tông; tệp Markdown MUST dùng khối metadata đầu tệp (front matter) cho thông tin cơ bản, tiêu đề cấp 2
  cho Phẩm/Tụng phẩm và Đoạn tách bằng dòng trống. Mỗi tệp import tối đa 5 MB và 1.000 bản ghi. Hệ thống
  MUST hiển thị bản xem trước (bản ghi sẽ tạo/cập nhật + phiên bản hiện tại `phienBan` của bản ghi sẽ cập
  nhật + toàn bộ lỗi/xung đột theo dòng) trước khi ghi; nếu còn lỗi chặn hoặc xung đột slug chưa xử lý
  thì KHÔNG ghi bất kỳ bản ghi nào; nếu bản ghi đích đã thay đổi kể từ lúc xem trước thì commit MUST từ
  chối (`409 IMPORT_STALE_PREVIEW`) và yêu cầu xem lại trước khi ghi; nội dung import mặc định ở Nháp trừ
  khi tệp chỉ định trạng thái hợp lệ. Lỗi hệ thống giữa chừng khi commit MUST dừng ghi, giữ nguyên bản ghi
  đã ghi và trả báo cáo rõ bản ghi đã ghi/chưa ghi (`500 IMPORT_PARTIAL_FAILURE`); lần chạy tiếp theo dùng
  bản xem trước mới hoặc bỏ qua bản ghi đã ghi, không tạo trùng.
- **FR-075**: Khi tệp import có slug trùng với nội dung đã tồn tại, bước xem trước MUST liệt kê xung đột
  để Admin chọn cho từng dòng: cập nhật bản ghi cũ, bỏ qua, hoặc tạo bản ghi mới với slug khác; khi còn
  xung đột chưa được giải quyết, hệ thống MUST KHÔNG ghi bất kỳ bản ghi nào.
- **FR-076**: Admin MUST xem danh sách Người dùng, tìm theo email hoặc tên, khoá/mở khoá tài khoản và đổi
  vai trò user ↔ admin; KHÔNG có thao tác xoá cứng Người dùng; hệ thống MUST chặn thao tác khiến không còn
  Admin nào hoạt động (kể cả Admin cuối cùng tự khoá hoặc tự hạ quyền).

#### Khởi tạo, seed và bàn giao

- **FR-077**: Hệ thống MUST tạo sẵn tài khoản Admin từ cấu hình triển khai khi khởi động lần đầu (idempotent,
  không tạo trùng khi khởi động lại) và cho phép Admin đăng nhập bằng tài khoản đó.
- **FR-078**: Bộ nội dung mẫu MUST gồm: Bộ Kinh Đại thừa (Hệ phái Đại thừa), Trung Bộ Kinh (Hệ phái Nam
  tông — Kinh rời, kèm cây Nhóm kinh mẫu 2 cấp), Tiểu Bộ Kinh (Hệ phái Nam tông — Tiểu Bộ); các Chủ đề
  mẫu Nhân quả, Thiền, Đức Phật, Bồ Tát; các Tag mẫu Bát Nhã, Dược Sư, Tịnh Độ, Trì tụng hằng ngày; 3
  Kinh mẫu (1 Kinh Đại thừa đủ 2–3 Phẩm, 1 Kinh Nam tông — Kinh rời có Tụng phẩm hoặc Toàn văn, 1 Kinh
  Tiểu Bộ đủ 2–3 Phẩm), 2 Truyện mẫu và 3 Thần chú mẫu (mỗi Loại chú một bài, ít nhất 1 bài liên kết Kinh
  mẫu). Nội dung mẫu MUST do dự án tự soạn ngắn gọn, KHÔNG trích bản dịch còn bản quyền, và được ghi rõ là
  "Nội dung mẫu".
- **FR-079**: Hướng dẫn bàn giao MUST cho phép dựng toàn bộ hệ thống từ môi trường trống, seed Admin + nội
  dung mẫu và chạy các kiểm thử bắt buộc bằng quy trình được tài liệu hoá.
- **FR-080**: Giới hạn kích thước nội dung MUST được áp dụng khi Admin tạo/sửa/import: mỗi Kinh tối đa 500
  Phẩm/Tụng phẩm; mỗi mục con tối đa 5.000 Đoạn; mỗi Đoạn tối đa 20.000 ký tự; mỗi trường văn bản Thần
  chú (Lời chú, Ý nghĩa/công dụng, Cách tụng, Nguồn) tối đa 20.000 ký tự; mỗi Truyện tối đa 500 Đoạn và
  tổng 200.000 ký tự; vượt giới hạn MUST bị từ chối với thông báo lỗi rõ ràng và KHÔNG ghi dữ liệu.

### Key Entities *(include if feature involves data)*

- **Hệ phái**: Truyền thống Phật giáo mà một Bộ thuộc về; MVP gồm Đại thừa và Nam tông; Kinh thừa hưởng
  Hệ phái từ Bộ; quyết định mẫu trình bày và cách gọi cấp mục.
- **Bộ**: Nhóm lớn nhất phân loại Kinh, thuộc đúng một Hệ phái, có tên, slug, thứ tự, mẫu trình bày. Ví
  dụ Đại thừa: Kinh, Luật, Luận, Thiền, Tịnh Độ; Nam tông: Trường Bộ Kinh, Trung Bộ Kinh, Tương Ưng Bộ
  Kinh, Tăng Chi Bộ Kinh, Tiểu Bộ Kinh.
- **Nhóm kinh**: Nút trong cây nhiều cấp tùy chọn giữa Bộ và Kinh, chỉ dùng cho các Bộ Nam tông — Kinh
  rời; có tên (theo bản kinh gốc), thứ tự, cấp cha, slug; dùng để duyệt thư viện và làm ngữ cảnh đầu đề.
- **Kinh**: Tác phẩm kinh điển thuộc đúng một Bộ, thừa hưởng Hệ phái; có tên, slug, ảnh bìa, Tag, trạng
  thái, thứ tự, Nhãn số kinh ghi đè tùy chọn (với Kinh Nam tông — Kinh rời), ngày xuất bản và danh sách
  mục con. Là đơn vị đọc, lưu, Ưa thích, Tủ kinh, Lịch tụng và Tiến độ đọc.
- **Phẩm**: Đơn vị chia mục của Kinh trong mẫu Đại thừa và Tiểu Bộ; có Tên Phẩm, Nhãn số phẩm ghi đè tùy
  chọn, thứ tự, slug, danh sách Đoạn.
- **Tụng phẩm**: Mục con tùy chọn bên trong Kinh Nam tông — Kinh rời dùng cho Kinh dài; có nhãn dạng
  "TỤNG PHẨM I/II…" (ghi đè được), thứ tự, slug, danh sách Đoạn.
- **Toàn văn**: Mục con duy nhất của Kinh Nam tông — Kinh rời không chia Tụng phẩm; chứa toàn bộ Đoạn của
  Kinh, không hiển thị tiêu đề hay nhãn số.
- **Đoạn**: Đơn vị văn bản nhỏ nhất trong mục con của Kinh hoặc trong Truyện; có ID ổn định (ULID), thứ
  tự, nội dung văn bản nhẹ, trạng thái xoá mềm (tombstone); là nơi neo Highlight, Ghi chú và Tiến độ đọc.
- **Truyện**: Nội dung kể chuyện Phật giáo tách biệt với Kinh; có tên, slug, Nguồn/trích dẫn, Chủ đề, ảnh
  bìa, trạng thái, thứ tự, các Đoạn; không có Phẩm/Nhãn số/Tag/Hệ phái.
- **Chủ đề**: Danh sách phân loại chỉ dùng cho Truyện (ví dụ nhân quả, thiền, đức Phật, Bồ Tát).
- **Tag**: Nhãn tự do dùng chung cho Kinh và Thần chú để lọc/khám phá; không dùng cho Truyện.
- **Thần chú**: Loại nội dung thứ ba; có Tên, slug, Loại chú (enum cố định Thần chú/Đà-la-ni/Chân ngôn),
  Lời chú, Ý nghĩa/công dụng, Cách tụng, Số lần gợi ý, Nguồn, liên kết 0..1 tới Kinh, Tag, ảnh bìa, trạng
  thái; không có Phẩm/Đoạn/Tiến độ đọc/Highlight/Ghi chú.
- **Câu kinh mỗi ngày**: Bản ghi theo ngày `Asia/Ho_Chi_Minh` trỏ tới một Đoạn của Kinh Xuất bản, dùng
  chung cho mọi người đọc trong ngày đó.
- **Người dùng**: Tài khoản cá nhân với email (duy nhất, không đổi trong MVP), mật khẩu (nếu có), định
  danh Google (nếu liên kết), vai trò admin/user, trạng thái khoá, tên hiển thị, ảnh đại diện, múi giờ
  (mặc định Asia/Ho_Chi_Minh), email đã xác minh hay chưa.
- **Phiên đăng nhập / Token xác thực**: Phiên có access token ngắn hạn, refresh token xoay vòng lưu hash,
  họ phiên, trạng thái thu hồi; token xác minh email/đặt lại mật khẩu một lần dùng lưu hash, hạn dùng.
- **Ưa thích**: Đánh dấu của Người dùng lên Kinh, Truyện hoặc Thần chú; độc lập với Tủ kinh.
- **Tủ kinh**: Bộ sưu tập cá nhân có tên (≤ 50 ký tự, tối đa 20 tủ/Người dùng); chứa các mục Kinh/Truyện/
  Thần chú, một mục có thể thuộc nhiều tủ, không trùng trong cùng tủ.
- **Lịch tụng**: Kế hoạch đọc tụng của Người dùng gắn đúng một Kinh hoặc một Thần chú; có chu kỳ Hằng
  ngày/Các thứ, ngày bắt đầu, trạng thái hoạt động/tạm dừng, xoá mềm; với Thần chú có Mục tiêu số lần/ngày.
- **Bản ghi ngày của Lịch tụng**: Dữ liệu theo (Lịch tụng, ngày theo múi giờ hồ sơ): trạng thái Hoàn
  thành, Bộ đếm (với Thần chú, cho phép vượt Mục tiêu), cờ đánh dấu thủ công, Mục tiêu áp dụng của ngày.
- **Tiến độ đọc**: Vị trí đọc của Người dùng theo Kinh: mục con đang đọc, Đoạn cuối đã xem, mốc đã đọc
  xong từng mục con (không lưu số trang).
- **Highlight**: Dấu bật/tắt của Người dùng trên toàn bộ một Đoạn của Kinh/Truyện.
- **Ghi chú**: Nội dung ghi chú cá nhân của Người dùng gắn với đúng một Đoạn của Kinh/Truyện (tối đa 1
  Ghi chú/Đoạn/Người dùng).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% trang đọc công khai của nội dung Xuất bản hiển thị đầy đủ nội dung mục con hiện tại
  ngay trong nguồn trang ban đầu (kiểm chứng được khi tắt JavaScript); 0 lỗi hiển thị nội dung ở ba mẫu
  trình bày.
- **SC-002**: Với bộ dữ liệu kiểm thử gồm ba mẫu trình bày và một Kinh Tiểu Bộ, 100% trường hợp kiểm tra
  hiển thị đúng thứ tự, nhãn tự sinh/ghi đè và dải chạy theo quy định; 100% thao tác đổi thứ tự không làm
  thay đổi nhãn ghi đè đã đặt.
- **SC-003**: Ở chế độ Sách, 100% Đoạn ngắn hơn một trang nằm trọn trong một trang; sau mỗi lần đổi cỡ
  chữ, kiểu chữ hoặc kích thước màn hình, Đoạn đầu tiên đang xem vẫn được giữ làm điểm neo; việc lật qua
  biên mục con cập nhật URL và nối đúng mục kế/trước trong 100% lần kiểm tra.
- **SC-004**: Trên bộ dữ liệu kiểm thử, 100% truy vấn không dấu được thiết kế (ví dụ "kinh phap hoa",
  "than chu dai bi") trả về kết quả khớp nội dung có dấu; 0 kết quả thuộc nội dung Nháp/Lưu trữ; 95% truy
  vấn phổ biến trả kết quả trong vòng 2 giây; khi tìm kiếm gặp lỗi, thông báo thân thiện xuất hiện trong
  vòng 2 giây và trang đọc vẫn tải bình thường.
- **SC-005**: Trong vòng 10 giây sau khi Admin lưu thao tác xuất bản/lưu trữ/xoá mềm/sửa nội dung, kết quả
  tìm kiếm, sitemap và hiển thị công khai phản ánh đúng trạng thái mới; 0 lần nội dung Nháp/Lưu trữ xuất
  hiện công khai, trong tìm kiếm, sitemap hoặc ảnh chia sẻ.
- **SC-006**: 100% trang chi tiết nội dung Xuất bản có tiêu đề, mô tả, ảnh xem trước chia sẻ và dữ liệu có
  cấu trúc; `sitemap.xml` và `robots.txt` truy cập được và chỉ chứa nội dung Xuất bản; đổi slug chủ động
  của nội dung Xuất bản chuyển hướng được URL cũ sang URL mới.
- **SC-007**: Người dùng hoàn tất đăng ký email + mật khẩu trong tối đa 2 phút; đăng nhập bằng Google trong
  tối đa 30 giây; phiên được gia hạn tự động đến 30 ngày nếu không đăng xuất/đổi mật khẩu/bị khoá; đăng
  xuất, đổi mật khẩu hoặc bị khoá có hiệu lực ngay ở request kế tiếp (0 request thành công sau đó).
- **SC-008**: 100% Lịch tụng Thần chú vượt qua bộ kiểm thử hành vi: +1 không giới hạn (hiển thị 120/108),
  tự Hoàn thành khi ≥ Mục tiêu, "Đánh dấu đã tụng xong" đặt Bộ đếm = Mục tiêu, "Đặt lại" về 0 và bỏ Hoàn
  thành; 0 sai lệch khi hai lịch trùng nội dung; sửa Mục tiêu/chu kỳ chỉ áp dụng từ hôm nay và không làm
  thay đổi lịch sử ngày trước.
- **SC-009**: 0 trường hợp vượt quá 20 Tủ kinh/Người dùng hoặc tên tủ dài hơn 50 ký tự được lưu; 0 bản ghi
  trùng khi thêm cùng mục vào cùng tủ; xoá tủ không làm mất Ưa thích, Lịch tụng hay Tiến độ đọc của mục.
- **SC-010**: Sau khi Admin xoá một Đoạn đang được neo, 100% Highlight/Ghi chú liên quan vẫn còn trong dữ
  liệu người dùng và giao diện hiển thị "đoạn không còn trong nội dung"; 0 trường hợp Đoạn bị sửa nội dung
  (không xoá) làm mất neo.
- **SC-011**: Với tệp import kiểm thử hợp lệ và không hợp lệ (kể cả cấu trúc Nam tông), bước xem trước liệt
  kê đủ 100% lỗi dữ liệu trước khi ghi; khi còn lỗi chặn, 0 bản ghi nào được ghi; khi hợp lệ, nội dung
  được tạo ở trạng thái Nháp và chưa xuất hiện công khai cho đến khi Xuất bản.
- **SC-012**: 0 thao tác nào khiến hệ thống không còn Admin hoạt động; tài khoản bị khoá không thể đăng
  nhập/làm mới phiên (100% bị từ chối) và dữ liệu cá nhân của họ vẫn còn nguyên; 0 thao tác xoá cứng
  Người dùng.
- **SC-013**: Môi trường khởi tạo từ trống có sẵn 1 tài khoản Admin seed đăng nhập được, ít nhất 1 Kinh mẫu
  đủ 2–3 Phẩm, 1 Truyện mẫu, 1 Thần chú mẫu, các Bộ và Chủ đề mẫu; khởi động lại không tạo trùng Admin;
  100% nội dung mẫu ghi rõ là "nội dung mẫu".
- **SC-014**: 100% luồng chính (đọc công khai, tìm kiếm, đăng ký/đăng nhập, Ưa thích/Tủ kinh, Lịch tụng/
  Hôm nay, Highlight/Ghi chú, CRUD Admin, import) vượt qua kiểm thử e2e trên cả kích thước mobile lẫn
  desktop, có và không có thiết lập giảm chuyển động; các token màu Sáng/Tối đạt tương phản WCAG 2.2 AA.

## Assumptions

- **Phạm vi MVP và ngoài phạm vi**: MVP chỉ gồm các luồng được mô tả ở trên. Các tính năng sau thuộc giai
  đoạn 2 và KHÔNG được triển khai trong MVP: Hỏi SutraApp/AI, tìm kiếm ngữ nghĩa, audio tụng, thống kê tu
  học, xuất PDF/EPUB, bình luận, đa ngôn ngữ giao diện/đối chiếu bản dịch, cộng tác viên gửi Truyện, nhắc
  nhở email/push, streak, tự xoá tài khoản, xuất dữ liệu cá nhân. MVP chỉ chuẩn bị sẵn interface
  `AIProvider` + `MockProvider` và thiết kế pipeline embedding (tài liệu, chưa tạo collection/worker) cho
  Hỏi SutraApp giai đoạn 2; trang `/hoi-dap` là placeholder tĩnh, noindex, không gọi AI, không có nút nổi.
- **Thuật ngữ**: Mọi thuật ngữ dùng theo `GLOSSARY.md`; `GLOSSARY.md` và các ADR đã chấp nhận là nguồn sự
  thật. Không có thực thể Bản dịch hay trường ngôn ngữ; không thêm tên Pali/Hán vào nội dung hoặc đầu đề.
- **Cấu trúc nội dung**: Hệ phái là thuộc tính của Bộ (Đại thừa, Nam tông); ba mẫu trình bày được xác định
  theo Hệ phái/Bộ (riêng Bộ Tiểu Bộ Kinh dùng mẫu Tiểu Bộ). Chỉ Bộ Nam tông — Kinh rời dùng cây Nhóm kinh;
  Đại thừa và Tiểu Bộ đi thẳng Bộ → Kinh.
- **Quy tắc vận hành nội dung**: "Xoá" nội dung của Admin là xoá mềm; dữ liệu người dùng liên quan (Ưa
  thích, Tủ kinh, Lịch tụng, Tiến độ đọc, Highlight, Ghi chú) không bị xoá theo. Khi một Đoạn bị xoá, hệ
  thống giữ tombstone để nhận diện neo mồ côi. Khi một Kinh/Truyện/Thần chú bị Lưu trữ hoặc xoá mềm, nội
  dung đó không công khai/tìm kiếm được nhưng dữ liệu người dùng giữ nguyên; mục đã Lưu trữ/xoá vẫn hiện
  trong Ưa thích/Tủ kinh kèm nhãn "không còn công khai" (không mở đọc được) và Lịch tụng không sinh mục
  trong Hôm nay cho đến khi nội dung được Xuất bản lại (FR-066).
- **Thứ tự & hiển thị**: Thứ tự Bộ, Nhóm kinh, Kinh, Phẩm, Tụng phẩm, Truyện, Thần chú do Admin sắp xếp
  thủ công; "mới Xuất bản" sắp theo thời điểm Xuất bản gần nhất. Số lượng mục hiển thị mỗi khối trên trang
  chủ do thiết kế/kế hoạch kỹ thuật chốt, không làm thay đổi hành vi nghiệm thu. Khi khối không có nội
  dung, hiển thị trạng thái rỗng hoặc ẩn gọn (riêng Câu kinh mỗi ngày bắt buộc ẩn).
- **Tìm kiếm**: "Sai chính tả nhẹ" hiểu theo mức chịu lỗi mặc định của công cụ tìm kiếm (tối thiểu cho từ
  dài); bộ lọc Hệ phái chỉ áp dụng cho nhóm Kinh; truy vấn rỗng/chỉ dấu câu trả về trạng thái gợi ý nhập
  từ khoá. Hệ thống chịu được truy vấn tiếng Việt không dấu và có dấu, không phân biệt hoa/thường.
- **Trình đọc**: Các ngưỡng cử chỉ (khoảng kéo tối thiểu), breakpoint mobile/desktop, ngưỡng phát hiện máy
  yếu và chi tiết hành vi trên Safari/iOS chưa được chốt trong tài liệu; sẽ được quyết định trong
  `/speckit.plan` và kiểm chứng bằng e2e/thiết bị thật, miễn giữ đúng các ràng buộc FR-034–FR-043.
- **Tài khoản**: Người dùng đăng ký email + mật khẩu chưa xác minh email được đăng nhập ngay và dùng tính
  năng cá nhân bình thường kèm nhắc xác minh email (FR-045). Chính sách mật khẩu và thời hạn liên kết xác
  minh email/đặt lại mật khẩu theo FR-044/FR-047; giới hạn kích thước nội dung theo FR-080; ảnh bìa/upload
  theo FR-021; import theo FR-074/FR-075; nội dung mẫu theo FR-078. Lược đồ trường import chi tiết và câu
  chữ email cụ thể sẽ được chốt trong `/speckit.plan`.
- **Slug & tên tủ**: Slug gồm chữ thường không dấu, chữ số và dấu gạch ngang, bắt đầu/kết thúc bằng chữ hoặc
  số, tối đa 100 ký tự. Tên tủ cho phép chữ, số, khoảng trắng và dấu câu thông dụng tiếng Việt (tự cắt
  khoảng trắng đầu/cuối, không nhận ký tự điều khiển), tối đa 50 ký tự.
- **Phân trang**: Danh sách thư viện, tìm kiếm, admin và Người dùng được phân trang (mặc định 20 mục/trang,
  có tham số trang trên URL); cây Nhóm kinh tải đủ theo cây và thu gọn/mở tại chỗ; khi hết dữ liệu
  hiển thị trạng thái "không còn mục nào".
- **Email**: Email tiếng Việt, tiêu đề rõ ràng, liên kết dùng địa chỉ công khai cấu hình; liên kết xác minh
  email hết hạn sau 24 giờ, liên kết đặt lại mật khẩu hết hạn sau 1 giờ (FR-044/FR-047); khi liên kết hết
  hạn có hướng dẫn yêu cầu gửi lại; không ghi token vào log.
- **Thông báo lỗi tìm kiếm**: Khi tìm kiếm không khả dụng, hiển thị thông báo tiếng Việt thân thiện (ví dụ
  "Tìm kiếm tạm thời không khả dụng. Vui lòng thử lại sau; bạn vẫn có thể đọc nội dung bình thường.") và
  phần đọc vẫn hoạt động bình thường.
- **Ghi chú giai đoạn 2 — Hỏi SutraApp**: Chỉ là ghi chú, KHÔNG phải yêu cầu MVP: gợi ý hạn mức Khách 5–10
  câu/ngày/IP, Người dùng đăng nhập 50–100 câu/ngày; lịch sử hội thoại chỉ trong phiên trình duyệt; các chi
  tiết khác theo ADR 0007 khi triển khai giai đoạn 2.
- **Bảo mật & phiên**: Access token 15 phút + refresh token 30 ngày xoay vòng lưu bản băm, phát hiện dùng
  lại token cũ để thu hồi họ phiên, cookie `__Host-` HttpOnly/Secure/SameSite=Lax/Path=/ (theo ADR 0009);
  refresh chỉ do phía máy chủ Go xử lý trực tiếp, không tự làm mới trong SSR. Các chi tiết kỹ thuật này
  thuộc ADR và kế hoạch kỹ thuật, không lặp lại trong yêu cầu chức năng.
- **Thần chú**: Nút "Đánh dấu đã tụng xong" áp dụng khi mục chưa Hoàn thành; khi mục đã Hoàn thành, người
  dùng dùng "Đặt lại" để bắt đầu lại (không làm giảm Bộ đếm đang vượt Mục tiêu).
- **Chủ đề/Tag**: Xoá Chủ đề hoặc Tag đang được tham chiếu phải được xử lý an toàn (từ chối xoá khi còn
  tham chiếu hoặc gỡ liên kết có xác nhận) — chi tiết chốt trong `/speckit.plan`; việc này không làm thay
  đổi dữ liệu nội dung ngoài ý muốn.
- **Import**: Import hỗ trợ cấu trúc Nhóm kinh/Tụng phẩm cho nội dung Nam tông và mặc định tạo nội dung ở
  trạng thái Nháp; định dạng JSON (có `schemaVersion`) và Markdown (front matter + tiêu đề cấp 2 + Đoạn
  tách dòng trống), giới hạn 5 MB và 1.000 bản ghi mỗi tệp theo FR-074. Khi trùng slug với nội dung đã có,
  bước xem trước liệt kê xung đột để Admin chọn cập nhật, bỏ qua hoặc tạo mới với slug khác (FR-075);
  lược đồ trường chi tiết và ví dụ mẫu được đặc tả trong `/speckit.plan`.
- **Hạ tầng & vận hành**: Theo ADR/constitution: Go Gin REST API + Next.js App Router SSR sau Caddy cùng
  origin, MongoDB single-node replica set `rs0` + backup định kỳ, Meilisearch sidecar, Mailpit cho dev,
  Docker Compose self-host, interface `Storage` (local disk trước, S3 sau), `Mailer` SMTP qua biến môi
  trường, seed Admin qua biến môi trường; các chi tiết này thuộc kế hoạch kỹ thuật, không lặp lại trong
  yêu cầu chức năng.
- **Người dùng & ngôn ngữ**: Người đọc chủ yếu dùng tiếng Việt trên điện thoại và desktop hiện đại; không
  yêu cầu hỗ trợ trình duyệt lỗi thời ngoài mức fallback đã nêu (không 3D → lật tức thì/trượt nhẹ; không
  blur → nền gần đục).
