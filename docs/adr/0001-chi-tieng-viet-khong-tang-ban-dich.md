---
Status: accepted
---

# Chỉ hỗ trợ nội dung tiếng Việt, không có tầng Bản dịch

Ban đầu dự án dự kiến mỗi Kinh có nhiều Bản dịch theo ngôn ngữ (tiếng Việt, Hán phồn thể, Pali IAST, tiếng Anh) và tìm kiếm xuyên ngôn ngữ. Khi chốt nguồn văn bản, người sở hữu dự án chỉ có bản Hán-Việt tiếng Việt; để AI tự dịch Kinh sang tiếng Hán/Pali/tiếng Anh bị loại vì rủi ro sai giáo lý, còn các bản dịch tiếng Việt khác còn bản quyền. Vì vậy mỗi Kinh là một văn bản tiếng Việt duy nhất (`Bộ → Kinh → Phẩm → Đoạn`), không có thực thể Bản dịch, không trường ngôn ngữ, không chuyển bản dịch trên trang đọc. Nếu sau này cần thêm bản dịch khác, tầng Bản dịch sẽ được đưa trở lại bằng migration dữ liệu.

## Considered Options

- **Giữ tầng Bản dịch (chỉ tiếng Việt)** — cho phép nhiều bản dịch tiếng Việt cho cùng một Kinh (vd. Hán-Việt và bản dịch nghĩa). Hoãn lại: chưa có nhu cầu và chưa có nguồn, tầng này chỉ thêm phức tạp cho mô hình, URL và giao diện.
- **Đa ngữ với nguồn ngoài** — SuttaCentral (Pali gốc + bản tiếng Anh CC0) và CBETA (Hán tạng Đại Chính, CC BY-NC-SA 4.0). Bị loại theo quyết định của người sở hữu dự án: chỉ hỗ trợ tiếng Việt.
- **AI tự dịch từ Hán-Việt** — bị loại vì dễ sai giáo lý và không đáng tin với ngôn ngữ cổ như Pali.

## Consequences

- Tiến độ đọc, Highlight, Ghi chú, Lịch tụng và URL đều neo theo `Kinh`/`Đoạn`, không có chiều ngôn ngữ.
- Khi thêm đa ngữ sau này, các neo (Tiến độ đọc, Highlight, Ghi chú, Lịch tụng) sẽ phải chuyển sang tầng Bản dịch; URL `/kinh/{slug}` cũng phải mở rộng để chỉ bản dịch.
- Tìm kiếm chuẩn hoá bỏ dấu chỉ cần xử lý tiếng Việt; không cần bẻ từ chữ Hán hay xử lý dấu Pali.
- Nội dung mẫu để phát triển do dự án tự soạn (ghi rõ là nội dung mẫu, không trích bản dịch còn bản quyền); nội dung thật do Admin import từ bản Hán-Việt của người sở hữu dự án.
