# AGENTS.md — SutraApp

## Trạng thái repo

- Hiện **chỉ có tài liệu**, chưa có code: `server/` và `web/` là thư mục rỗng, chưa có package/build/test/CI. Đừng giả định stack hay lệnh có sẵn; khi dựng code phải theo các quyết định trong ADR.
- `.codegraph/` là index cục bộ của CodeGraph; chỉ commit `.codegraph/.gitignore`, không commit DB.
- `SKILL-AND-PROMPT.md` là sổ tay thực thi cục bộ (đang bị `.gitignore` bỏ qua) — không commit, không coi là nguồn quyết định; ADR và `GLOSSARY.md` vẫn là nguồn sự thật.

## Nguồn sự thật

- `GLOSSARY.md`: ngôn ngữ miền nghiệp vụ (không chứa quyết định kỹ thuật).
- `docs/adr/*.md`: quyết định kỹ thuật đã chốt (`Status: accepted`). Đọc các ADR liên quan trước khi thiết kế/sửa tính năng; nếu mâu thuẫn với trí nhớ hay suy đoán, ADR thắng.
- Quyết định mới hoặc thay đổi quyết định cũ → thêm ADR mới đánh số tiếp (`0008-...`), không sửa âm thầm nội dung ADR cũ; giữ frontmatter `Status:` và viết bằng tiếng Việt. Thuật ngữ mới → thêm vào `GLOSSARY.md`.

## Thuật ngữ (bắt buộc)

- Dùng đúng thuật ngữ in đậm trong `GLOSSARY.md` cho code, UI, tài liệu; **không** dùng các từ ở dòng `_Avoid_`.
- Các cặp dễ nhầm: Bộ (không phải danh mục) · Phẩm (không phải chương) · Tụng phẩm (không phải chương/phần) · Nhóm kinh (không phải mục lục/chương) · Toàn văn · Nhãn số phẩm ≠ Nhãn số kinh · Hệ phái (không phải tông phái/truyền thống) · Đoạn (không phải câu) · Thần chú (không phải Mật chú/mantra) · Lời chú (không phải câu chú) · Chủ đề chỉ cho Truyện, Tag chỉ cho Kinh/Thần chú · Ưa thích ≠ Highlight ≠ Tủ kinh ≠ Tiến độ đọc · Số lần gợi ý (trên Thần chú) ≠ Mục tiêu (trên Lịch tụng) · Hỏi SutraApp (không phải chatbot/AI Phật giáo).

## Ràng buộc đã chốt (xem ADR để biết lý do)

- **ADR 0001**: chỉ tiếng Việt, không có thực thể Bản dịch/trường ngôn ngữ, không thêm tên Pali/Hán vào nội dung hay đầu đề.
- **ADR 0002**: MongoDB là nguồn sự thật; tìm kiếm bằng Meilisearch sidecar (Docker Compose), index một chiều, chỉ nội dung **Xuất bản**, chuẩn hoá bỏ dấu + viết thường cả khi index lẫn truy vấn; Meilisearch lỗi thì tìm kiếm báo lỗi thân thiện, phần đọc vẫn chạy. Integration test phải kiểm cả đồng bộ Meilisearch.
- **ADR 0003**: 3 loại nội dung (Kinh, Truyện, Thần chú). Thần chú không chia Phẩm/Đoạn, không có Tiến độ đọc/Highlight/Ghi chú; Loại chú là enum cố định (Thần chú, Đà-la-ni, Chân ngôn). "Câu kinh mỗi ngày" chỉ lấy từ Kinh, theo ngày giờ `Asia/Ho_Chi_Minh`. Sửa Mục tiêu/chu kỳ Lịch tụng chỉ áp dụng từ hôm nay; không đổi Kinh/Thần chú của Lịch tụng đã tạo.
- **ADR 0004**: trình đọc Kinh/Truyện có 2 chế độ — Cuộn (mặc định) và Sách lật trang; phân trang phía trình duyệt, trang chứa trọn Đoạn, nhưng **mọi trang vẫn render SSR đầy đủ**, trang không xem chỉ ẩn bằng CSS. Tiến độ đọc lưu theo mục con + Đoạn, không lưu số trang; nút đọc xong Phẩm/mục con luôn thủ công. Test e2e phủ tối thiểu mobile + desktop, có/không `prefers-reduced-motion`. Thần chú (trang tĩnh một trang) và trang admin không áp dụng hiệu ứng sách.
- **ADR 0005**: trang đọc định dạng do code kiểm soát từ **form cấu trúc** (có khung xem trước đúng trang đọc); thân bài lưu Markdown nhẹ (đậm/nghiêng/trích dẫn), **không** WYSIWYG, không HTML tự do, không dán từ Word. Khối đầu đề căn giữa; thân bài căn trái, không thụt đầu dòng; dải chạy mảnh ở chế độ Sách; Lời chú căn giữa, cỡ lớn, giữ nguyên xuống dòng. Nhãn số phẩm tự sinh theo thứ tự, Admin được ghi đè (ghi đè giữ nguyên khi đổi thứ tự).
- **ADR 0006** (thay thế một phần ADR 0005 về đầu đề): thêm **Hệ phái** (MVP: Đại thừa, Nam tông) gắn cho Bộ, Kinh thừa hưởng từ Bộ; ba **mẫu trình bày** theo Bộ: Đại thừa (`Bộ → Kinh → Phẩm → Đoạn`, đầu đề Tên Kinh → Tên Phẩm → Nhãn số phẩm), Nam tông — Kinh rời (cây **Nhóm kinh** nhiều cấp tùy chọn giữa Bộ và Kinh; bên trong Kinh có **Tụng phẩm** tùy chọn hoặc một mục **Toàn văn** ẩn nhãn; đầu đề `BỘ • NHÓM KINH…` → Tên Kinh → Nhãn số kinh), Nam tông — Tiểu Bộ (như Đại thừa, thêm dòng "TIỂU BỘ KINH"). URL `/kinh/{slug}` và `/kinh/{slug}/{muc-slug}` (muc-slug là Phẩm hoặc Tụng phẩm). Thư viện Nam tông dùng mục lục cây Nhóm kinh; tìm kiếm vẫn trả kết quả phẳng kèm ngữ cảnh nhóm + Nhãn số kinh. Tiến độ đọc neo theo mục con + Đoạn; nhãn đọc xong đổi theo mẫu.
- **ADR 0007**: **Hỏi SutraApp** là tính năng **giai đoạn 2** (sau MVP); MVP chỉ chuẩn bị interface `AIProvider` + thiết kế pipeline embedding, **không** triển khai AI. Khi làm: RAG + persona trên API model có sẵn (không huấn luyện/fine-tune), vector trong MongoDB, dev dùng mock, chỉ dùng nội dung **Xuất bản** (không lấy Nháp/Lưu trữ/Ghi chú/Tiến độ đọc/Tủ kinh/dữ liệu cá nhân), câu trả lời bắt buộc trích dẫn tới Đoạn và ghi chú "do AI tạo…", ngoài phạm vi thì từ chối lịch sự; trung lập Hệ phái (có bộ lọc Tất cả/Đại thừa/Nam tông, trình bày riêng từng Hệ phái), không dịch Kinh, không tạo lời Phật/Thần chú mới; nút nổi + trang `/hoi-dap` (SSR), hạn mức theo Khách/Người dùng, không lưu lịch sử hội thoại vào DB giai đoạn đầu.
