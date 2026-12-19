---
Status: accepted
---

# Hệ phái và bố cục Kinh điển Nam tông

Đầu đề kiểu `Tên Kinh → Tên Phẩm → Nhãn số phẩm` (ADR 0005) là đặc trưng của Hán tạng/Đại thừa (và một phần Tiểu Bộ). Khi tra cứu danh sách các bản Kinh tạng Nam tông phổ biến ở Việt Nam (HT. Thích Minh Châu – Đại Tạng Kinh Việt Nam; đối chiếu Tàng Kinh Các, Tam Tạng Pāli–Việt, BuddhaSasana), bố cục Nam tông khác có hệ thống:

- **Trường Bộ Kinh**: 34 Kinh đánh số 1–34; bản in phổ biến liệt kê liên tục theo số Kinh, không đặt nhãn Phẩm trong danh sách. Kinh dài (ví dụ Kinh Đại Bát Niết Bàn) chia các **Tụng phẩm** I–VI bên trong Kinh.
- **Trung Bộ Kinh**: 152 Kinh, chia 3 phần (50/50/52), 15 Phẩm (mỗi Phẩm 10 Kinh, Phẩm cuối 12), mỗi Kinh là một bài (ví dụ "10. Kinh Niệm Xứ"), bên trong không có Phẩm.
- **Tương Ưng Bộ Kinh**: 5 Thiên → 56 Tương Ưng → Phẩm → các Kinh đánh số trong Phẩm.
- **Tăng Chi Bộ Kinh**: 11 Chương (nipāta) → nhiều Phẩm → các Kinh đánh số trong Phẩm.
- **Tiểu Bộ Kinh**: 15 tập; nhiều tập có cấu trúc Kinh → Phẩm → kệ/đoạn như Đại thừa (Kinh Pháp Cú 26 Phẩm/423 kệ, Kinh Phật Tự Thuyết 8 Phẩm/80 Kinh, Kinh Phật Thuyết Như Vậy 4 Phẩm, Kinh Tập 5 Phẩm…).

Vì vậy mô hình cố định `Bộ → Kinh → Phẩm → Đoạn` không diễn tả được "Phẩm nằm trên Kinh" của Nam tông. Dự án quyết định:

- Thêm khái niệm **Hệ phái** (MVP: Đại thừa, Nam tông; mở rộng giá trị sau), gắn cho **Bộ**; mỗi Kinh thừa hưởng Hệ phái từ Bộ; Truyện và Thần chú không mang Hệ phái. Thư viện có bộ lọc theo Hệ phái.
- Mỗi Bộ có một **mẫu trình bày** (mặc định theo Hệ phái; Bộ Tiểu Bộ Kinh dùng mẫu Tiểu Bộ) gồm cấu trúc mục và mẫu đầu đề:
  1. **Mẫu Đại thừa**: `Bộ → Kinh → Phẩm → Đoạn`; đầu đề căn giữa `Tên Kinh → Tên Phẩm → Nhãn số phẩm` (giữ như ADR 0005).
  2. **Mẫu Nam tông — Kinh rời** (Trường Bộ, Trung Bộ, Tương Ưng Bộ, Tăng Chi Bộ): thêm cây **Nhóm kinh** nhiều cấp tùy chọn giữa Bộ và Kinh (tên nhóm do Admin đặt theo bản kinh gốc, ví dụ "Phần Căn Bản", "Phẩm Pháp Môn Căn Bản", "Thiên Có Kệ", "Tương Ưng Chư Thiên", "Chương Một Pháp"); bên trong Kinh có **Tụng phẩm** tùy chọn (tiêu đề "TỤNG PHẨM I", "TỤNG PHẨM II"…; không dùng nhãn "Phẩm Thứ Nhất") hoặc không chia gì — khi đó toàn bộ Kinh là một mục **Toàn văn** ẩn nhãn. Đầu đề 3 dòng căn giữa: (1) dòng nhỏ in hoa `BỘ • TÊN CÁC NHÓM KINH TỔ TIÊN` (chỉ `BỘ` nếu Kinh nằm trực tiếp dưới Bộ); (2) Tên Kinh cỡ lớn; (3) dòng nhỏ `Nhãn số kinh`, mặc định "Kinh số N" sinh theo thứ tự Kinh trong Nhóm kinh cha gần nhất (hoặc trong Bộ nếu Kinh nằm trực tiếp dưới Bộ), Admin có thể ghi đè (ví dụ "I", "10") để khớp bản kinh gốc; thêm, xoá hay kéo đổi thứ tự không phải sửa nhãn mặc định.
  3. **Mẫu Nam tông — Tiểu Bộ** (Bộ Tiểu Bộ Kinh): `Bộ → Kinh → Phẩm → Đoạn` như Đại thừa, đầu đề thêm dòng nhỏ "TIỂU BỘ KINH" phía trên `Tên Kinh → Tên Phẩm → Nhãn số phẩm`.
- **Kinh vẫn là đơn vị đọc, lưu, Ưa thích, Tủ kinh, Lịch tụng và Tiến độ đọc** ở mọi Hệ phái. Với Kinh Nam tông, Tiến độ đọc lưu theo mục con (Tụng phẩm, hoặc Toàn văn nếu không chia) + Đoạn cuối đã xem, kèm mốc đã đọc xong từng mục con; nút đọc xong ở trang cuối mục con vẫn thủ công và đổi nhãn theo mẫu ("Đã đọc xong Phẩm" / "Đã đọc xong Tụng phẩm" / "Đã đọc xong Kinh"). URL giữ nguyên dạng: `/kinh/{slug}` cho Kinh (Kinh nhiều mục con mở mục đầu tiên hoặc mục đã đọc gần nhất) và `/kinh/{slug}/{muc-slug}` cho Phẩm hoặc Tụng phẩm.
- **Thư viện `/kinh`**: Bộ Đại thừa và Tiểu Bộ giữ danh sách Kinh như cũ; Bộ Nam tông — Kinh rời hiển thị cây Nhóm kinh (thu gọn/mở từng nhóm) dẫn tới danh sách Kinh có Nhãn số kinh + Tên theo đúng thứ tự truyền thống. Tìm kiếm vẫn trả kết quả phẳng theo Kinh kèm ngữ cảnh `Bộ • nhóm… • Nhãn số kinh` và trích đoạn tô đậm.
- **Chế độ Sách**: dải chạy mảnh trên đầu trang với Kinh Nam tông là Tên Kinh + Tụng phẩm (nếu có) + "Trang x/…"; Kinh không chia Tụng phẩm dùng Tên Kinh + "Trang x/…". Các quy tắc còn lại của ADR 0004 (Cuộn mặc định, trang chứa trọn Đoạn, SSR đầy đủ, prefers-reduced-motion) giữ nguyên.
- **Admin**: form Bộ có Hệ phái (và mẫu trình bày mặc định theo Hệ phái, riêng Tiểu Bộ Kinh dùng mẫu Tiểu Bộ); form Kinh Nam tông — Kinh rời có trường Tên Kinh, Nhóm kinh (chọn từ cây), Nhãn số kinh (tùy chọn ghi đè), danh sách Tụng phẩm tùy chọn (mỗi Tụng phẩm có nhãn/nội dung; không có Tụng phẩm thì nhập Nội dung trực tiếp cho mục Toàn văn); Admin CRUD cây Nhóm kinh theo Bộ (tên, thứ tự, lồng cấp). Các mẫu Đại thừa/Tiểu Bộ vẫn dùng form Phẩm như ADR 0005.
- Theo ADR 0001, không thêm tên Pali vào đầu đề; nội dung vẫn chỉ tiếng Việt.

## Considered Options

- **Gắn Hệ phái cho từng Kinh** — linh hoạt khi một Bộ có Kinh khác hệ nhưng lặp dữ liệu ở mọi Kinh và dễ quên khi tạo mới; bị loại.
- **Gọi khái niệm là "Truyền thống"** — cùng mô hình nhưng tránh nhầm với "hệ phái" nội bộ Bắc tông; người sở hữu dự án chọn "Hệ phái".
- **Giữ 4 cấp, chỉ thêm trường văn bản "Thuộc nhóm" + "Nhãn số kinh" trên Kinh** — ít sửa DB/UI nhất nhưng nhóm chỉ là text, dễ sai chính tả/lệch, không sửa/kéo thứ tự hay lồng cấp được, khó quản trị 15 Phẩm/56 Tương Ưng; bị loại.
- **Cây Mục tổng quát thay Phẩm con** — phản ánh mọi cấu trúc nhưng phá vỡ nhiều quyết định đã chốt (URL, form Phẩm, Tiến độ đọc theo Phẩm, khối đầu đề), công lớn và rủi ro cao cho MVP; bị loại.
- **Tách mô hình riêng "Kinh Nam tông"** — Đại thừa không đụng nhưng nhân đôi form/admin/URL/tìm kiếm/Ưa thích và người dùng thấy hai loại "Kinh"; bị loại.
- **Dòng 1 đầu đề chỉ ghi Bộ/Nikāya, không kèm Nhóm kinh; hoặc không dùng Nhãn số kinh; hoặc dùng chung mẫu Đại thừa cho mọi Hệ phái** — gọn hơn nhưng mất quen thuộc với Phật tử Nam tông hoặc khó phân biệt các Kinh trùng tên; bị loại.
- **Tụng phẩm chỉ hiển thị (Tiến độ đọc tính cả Kinh), hoặc không hỗ trợ Tụng phẩm trong MVP** — đơn giản hơn nhưng mất mốc tiến độ chi tiết cho Kinh dài như Đại Bát Niết Bàn hoặc không quen với người đọc bản in; bị loại.
- **Thư viện Nam tông dạng danh sách phẳng có nhãn nhóm** — 152 Kinh Trung Bộ/34 Kinh Trường Bộ thành danh sách dài khó định vị; bị loại để dùng cây Nhóm kinh.

## Consequences

- Thay thế một phần ADR 0005: mẫu đầu đề `Tên Kinh → Tên Phẩm → Nhãn số phẩm` trước đây áp dụng chung nay chỉ áp dụng cho mẫu Đại thừa và Tiểu Bộ; mẫu Nam tông — Kinh rời theo ADR này. ADR 0005 vẫn giữ hiệu lực cho form cấu trúc, Markdown nhẹ, khối đầu đề căn giữa, dải chạy, căn chữ thân bài và quy tắc trang chứa trọn Đoạn.
- Dữ liệu bổ sung: Bộ có Hệ phái và mẫu trình bày; cây Nhóm kinh theo Bộ Nam tông (tên, thứ tự, cha, slug); Kinh có Nhãn số kinh tùy chọn; mục con loại Tụng phẩm/Toàn văn bên cạnh Phẩm. Đoạn vẫn thuộc đúng một mục con.
- Admin phải quản trị thêm cây Nhóm kinh và trường Nhãn số kinh; import JSON/Markdown cần hỗ trợ cấu trúc Nhóm kinh/Tụng phẩm cho nội dung Nam tông.
- Tìm kiếm (Meilisearch), Tiến độ đọc, Highlight, Ghi chú, Tủ kinh, Lịch tụng vẫn neo theo Kinh/mục con/Đoạn ánh xạ từ khóa `Kinh` ổn định; kết quả tìm kiếm Nam tông cần kèm ngữ cảnh nhóm + Nhãn số kinh.
- Test cần phủ ba mẫu trình bày (Đại thừa, Nam tông — Kinh rời có/không Tụng phẩm, Tiểu Bộ), nhãn số kinh tự sinh/ghi đè khi đổi thứ tự, cây Nhóm kinh thu gọn/mở, dải chạy theo Tụng phẩm và deep link `/kinh/{slug}/{muc-slug}`.
- Các thuật ngữ mới `Hệ phái`, `Nhóm kinh`, `Tụng phẩm`, `Toàn văn`, `Nhãn số kinh` là thuật ngữ chính thức trong `GLOSSARY.md`; code, UI và tài liệu dùng đúng các thuật ngữ này (không gọi Nhóm kinh là Chương hay Phẩm; không gọi Tụng phẩm là Chương).
