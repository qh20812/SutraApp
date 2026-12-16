---
Status: accepted
---

# Trợ lý AI Hỏi SutraApp: RAG trên model có sẵn, triển khai giai đoạn 2

Người sở hữu dự án muốn ứng dụng AI riêng cho SutraApp, hiểu theo nghĩa đưa dữ liệu toàn dự án cho AI để nó trở thành "AI của SutraApp". Dự án quyết định hiểu "model AI riêng" là **RAG + persona SutraApp**: dùng model ngôn ngữ lớn có sẵn qua API, kèm kho tri thức riêng được truy hồi trước khi trả lời và trích dẫn nguồn tới Đoạn; không huấn luyện lại trọng số mô hình. Huấn luyện model mới từ đầu không khả thi (hàng trăm tỷ token, hàng chục–trăm GPU, đội nghiên cứu); fine-tune/LoRA trên dữ liệu dự án cần hàng nghìn cặp hỏi–đáp đã biên tập, GPU và quy trình đánh giá, vẫn dễ bịa Kinh nếu thiếu RAG và khó cập nhật khi nội dung thay đổi — chỉ cân nhắc sau để chỉnh giọng điệu/định dạng, không dùng để "nhớ Kinh". AI thuộc **giai đoạn 2**, sau khi MVP (nội dung, tài khoản, đọc, tủ kinh, lịch tụng, tìm kiếm từ khoá, admin) ổn định và đã có đủ nội dung Xuất bản làm kho tri thức; kiến trúc chuẩn bị sẵn interface `AIProvider` và pipeline embedding.

**Hạ tầng**: gọi API model lớn cho câu trả lời và API embedding cho vector; lưu vector trong MongoDB và tự tính tương đồng trong Go (corpus nhỏ–vừa); bọc trong interface `AIProvider` để đổi nhà cung cấp hoặc chuyển sang tự host sau mà không sửa tính năng; môi trường dev dùng mock, không cần GPU. Câu hỏi người dùng và nội dung công khai được gửi qua nhà cung cấp API; cần hạn mức/rate-limit, cache và kiểm soát chi phí.

**Tính năng đầu tiên**: **Hỏi SutraApp** — hỏi đáp có trích dẫn và **tìm kiếm ngữ nghĩa** bổ trợ tìm kiếm từ khoá Meilisearch. Các tính năng khác (gợi ý nội dung cá nhân hoá, trợ lý Admin, giải thích/tóm tắt có nhãn AI, sinh câu hỏi học tập) để giai đoạn sau.

**Kho tri thức & grounding**: chỉ gồm nội dung đã **Xuất bản** (Kinh, Truyện, Thần chú), chia theo **Đoạn** kèm metadata (Bộ, Hệ phái, Nhóm kinh, Nhãn số kinh, slug, mục con) và đồng bộ khi Admin xuất bản/lưu trữ/xoá tương tự index tìm kiếm. Câu trả lời chỉ dựa trên nội dung kho tri thức và trích dẫn tới Đoạn nguồn; không lấy Nháp/Lưu trữ; không lấy Ghi chú, Tiến độ đọc, Tủ kinh hay dữ liệu cá nhân nào khác; không dùng kiến thức ngoài kho dữ liệu. Ngoài phạm vi thì báo "chưa có trong dữ liệu" và gợi ý tìm kiếm. Hỏi SutraApp không tự dịch Kinh, không tạo lời Phật hay Thần chú mới, không thay thế Admin (giữ ADR 0001 và 0003).

**Trung lập Hệ phái & an toàn**: trả lời theo nội dung có trong dữ liệu và nêu rõ nguồn thuộc Hệ phái nào; nếu cả Đại thừa lẫn Nam tông đều có nội dung liên quan thì trình bày riêng từng Hệ phái, không trộn lẫn và không phán xét bên nào đúng; có bộ lọc "Tìm trong Hệ phái" (Tất cả / Đại thừa / Nam tông). Không đưa lời khuyên y tế, pháp lý hay tâm lý; câu hỏi ngoài phạm vi Phật giáo bị từ chối lịch sự.

**Giao diện, quyền dùng & hạn mức**: nút kính nổi "Hỏi SutraApp" ở góc màn hình (khung chat kính trên desktop, bottom sheet trên mobile) và trang riêng `/hoi-dap` (SSR cho SEO). Khách được hỏi thử với hạn mức thấp (ví dụ 5–10 câu/ngày/IP); Người dùng đã đăng nhập có hạn mức cao hơn. Lịch sử hội thoại chỉ giữ trong phiên trình duyệt, không lưu vào cơ sở dữ liệu ở giai đoạn đầu. Mọi câu trả lời có nguồn trích dẫn bấm tới Đoạn và ghi chú "do AI tạo, có thể sai sót, đối chiếu nguyên văn".

## Considered Options

- **Huấn luyện model mới từ đầu** — không khả thi với nguồn lực dự án; bị loại.
- **Fine-tune/LoRA trên dữ liệu dự án (kèm RAG hay không)** — cần bộ dữ liệu hỏi–đáp lớn đã biên tập, GPU, đánh giá chất lượng; không bảo đảm trích dẫn đúng nguyên văn, dễ bịa Kinh khi thiếu RAG, khó cập nhật khi nội dung thay đổi; hoãn lại, chỉ cân nhắc sau cho giọng điệu/định dạng.
- **Tự host model mở trên GPU + vector DB riêng (Qdrant)** — dữ liệu không ra ngoài, không phí token, nhưng cần GPU/VRAM và vận hành nặng hơn, chất lượng tiếng Việt/lập luận thường thấp hơn API hàng đầu; bị loại cho giai đoạn 2, có thể chuyển sang sau nhờ interface `AIProvider`.
- **Hybrid: API trả lời + tự host embedding** — nhiều thành phần phải vận hành hơn; bị loại cho giai đoạn đầu.
- **Chỉ tìm kiếm ngữ nghĩa, chưa có chatbot; hoặc chưa làm tính năng AI nào** — ít rủi ro hơn nhưng không có trải nghiệm hỏi đáp; bị loại.
- **Thêm gợi ý cá nhân hoá + trợ lý Admin ngay** — nhiều việc hơn, có thêm dữ liệu cá nhân tham gia; để giai đoạn sau.
- **Cho phép kiến thức Phật học chung ngoài kho dữ liệu / dùng Ghi chú, Tủ kinh của người dùng / cho AI tạo bản nháp nội dung cho Admin duyệt** — dễ sai, khó kiểm chứng, lẫn với lời Kinh hoặc mâu thuẫn quyết định không để AI tạo nội dung Kinh/Truyện/Thần chú chính thức; bị loại.
- **Không trung lập Hệ phái (so sánh/đánh giá đúng sai) hoặc không từ chối câu hỏi ngoài phạm vi** — dễ gây tranh cãi, thiên lệch, tốn chi phí và loãng định vị; bị loại.
- **Chỉ Người dùng đăng nhập mới được hỏi / chỉ trang `/hoi-dap` không nút nổi / lưu lịch sử hỏi đáp vào tài khoản** — giảm tiếp cận, kém tự nhiên khi đang đọc, hoặc thêm dữ liệu cá nhân phải bảo mật và cho phép xoá; bị loại ở giai đoạn đầu.
- **Đưa AI vào MVP ngay** — tăng khối lượng, hạ tầng (embedding, vector, hạn mức, chi phí) và rủi ro chất lượng khi kho nội dung chưa đủ; bị loại.

## Consequences

- Cần pipeline embedding & đồng bộ kho tri thức khi nội dung Xuất bản thay đổi (xuất bản, lưu trữ, xoá, sửa Đoạn) — độc lập với đồng bộ Meilisearch nhưng cùng nguyên tắc "chỉ nội dung Xuất bản"; cần chiến lược tính lại embedding khi đổi model embedding.
- Dữ liệu bổ sung: vector embedding theo Đoạn (và metadata nguồn), cấu hình hạn mức/cache; giai đoạn đầu không lưu lịch sử hội thoại vào cơ sở dữ liệu.
- Trích dẫn phải trỏ đúng tới Đoạn nguồn (deep link tới `/kinh/{slug}/{muc-slug}` hoặc `/truyen/{slug}`/`/than-chu/{slug}` kèm neo Đoạn, hoạt động ở cả chế độ Cuộn và Sách); câu trả lời thiếu trích dẫn hợp lệ bị coi là lỗi.
- Hạn mức theo IP/tài khoản, cache câu hỏi phổ biến, chọn model theo chi phí/chất lượng, ghi log lỗi không chứa dữ liệu cá nhân; test cần phủ grounding (câu trả lời ngoài kho dữ liệu phải từ chối), trích dẫn, bộ lọc Hệ phái và hạn mức.
- Thuật ngữ `Hỏi SutraApp` là thuật ngữ chính thức trong `GLOSSARY.md`; UI, code và tài liệu dùng đúng thuật ngữ này, không gọi là chatbot hay AI Phật giáo.
