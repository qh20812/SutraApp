---
Status: accepted
---

# Trình đọc hai chế độ: Cuộn (mặc định) và Sách — lật trang

Người sở hữu dự án muốn trang đọc Kinh có hiệu ứng lật trang như cầm cuốn kinh vật lý thay vì chỉ cuộn. Trang đọc dùng hai chế độ: "Cuộn" (mặc định) và "Sách — lật trang", công tắc trên thanh công cụ kính, lựa chọn được nhớ theo trình duyệt. Mặc định Cuộn vì Kinh thường dài, phân trang phụ thuộc cỡ chữ/kiểu chữ/kích thước màn hình, và các tính năng đã chốt (Highlight, Ghi chú, Tiến độ đọc, tìm kiếm nhảy tới Đoạn, Ctrl+F, screen reader) đều dựa trên dòng chữ liên tục; chế độ Sách đáp ứng mong muốn "cầm cuốn kinh" mà không đánh đổi khả dụng của mặc định. Ở chế độ Sách: mobile một trang, desktop hai trang mở như sách (gáy giữa; trang đầu Phẩm để trống trang trái kiểu trang lót, trang lẻ nằm bên phải); lật 3D CSS ~350ms, không âm thanh; cử chỉ vuốt ngang, kéo mép trang, nhấn nút/chạm vùng mép, phím ← → / Space; prefers-reduced-motion hoặc máy yếu/không hỗ trợ 3D thì chuyển trang tức thì hoặc trượt nhẹ. Trang luôn chứa trọn từng Đoạn (chấp nhận khoảng trắng cuối trang), chỉ cắt Đoạn khi bản thân Đoạn dài hơn một trang; trang được đo lại khi đổi cỡ chữ, kiểu chữ, xoay/kích thước màn hình và giữ Đoạn đầu tiên đang xem; số trang hiển thị tương đối ("Trang 3/…"). Lật hết trang cuối Phẩm tự nối sang Phẩm kế (lùi về Phẩm trước), URL đổi theo Phẩm `/kinh/{slug}/{pham-slug}`, Tiến độ đọc vẫn lưu Phẩm + Đoạn cuối cùng hiển thị, nút "Đã đọc xong Phẩm" vẫn thủ công ở trang cuối Phẩm; tìm kiếm/danh sách mục con mở đúng trang chứa Đoạn. Phạm vi: Kinh và Truyện đều có công tắc Cuộn / Lật trang (Truyện không có Phẩm, trang chảy hết các Đoạn và dừng ở cuối truyện); Thần chú là trang giấy tĩnh một trang, không lật, giữ bộ đếm nhanh; trang admin không áp dụng hiệu ứng sách.

## Considered Options

- **Chỉ Lật trang, bỏ hẳn Cuộn** — đúng ý tưởng ban đầu nhưng rủi ro với Kinh dài, cỡ chữ lớn, màn hình nhỏ, screen reader, Ctrl+F; bị loại.
- **Mặc định Lật trang, có công tắc chuyển Cuộn** — vẫn phải làm đủ hai chế độ nhưng mọi người dùng mới đều gặp rủi ro phân trang trước; bị loại để lấy Cuộn làm mặc định an toàn.
- **Chỉ Cuộn nhưng trình bày kiểu trang sách** — đơn giản nhất nhưng không có trải nghiệm lật trang vật lý; bị loại.
- **Trang đầy kiểu sách thật, cắt Đoạn tự do** — chữ lấp kín trang hơn nhưng một Đoạn có thể trải qua hai trang, Highlight/Ghi chú phải vẽ theo phần Đoạn trên từng trang; bị loại.
- **Một trang cho mọi thiết bị / trượt ngang nhẹ không 3D / không animation** — ít rủi ro hơn nhưng mất cảm giác sách mở và "lật trang vật lý"; bị loại.

## Consequences

- Trình đọc Kinh/Truyện phải hỗ trợ cả hai chế độ với cùng bộ thao tác: nhấn Đoạn mở bong bóng Highlight/Ghi chú/Sao chép tách biệt với cử chỉ vuốt/kéo mép lật trang; Ưa thích, Tủ kinh, Lịch tụng, danh sách mục con vẫn hoạt động ở cả hai chế độ.
- Phân trang thực hiện phía trình duyệt sau khi tải font/đo DOM; đổi cỡ chữ, kiểu chữ hoặc kích thước màn hình phải đo lại và neo về Đoạn đầu tiên đang xem. Test e2e cần phủ ít nhất một cỡ mobile và một cỡ desktop, có/không prefers-reduced-motion.
- Nội dung của mọi trang vẫn được render SSR đầy đủ trong HTML, trang không xem chỉ ẩn bằng CSS, để SEO và deep link không phụ thuộc chế độ đọc.
- Ưu tiên ổn định và khả dụng: animation không bao giờ chặn thao tác; trên máy yếu/không hỗ trợ 3D hoặc prefers-reduced-motion thì lật tức thì hoặc trượt nhẹ.
- Tiến độ đọc vẫn lưu theo Phẩm + Đoạn (không lưu số trang); "Đã đọc xong Phẩm" vẫn do người dùng bấm ở trang cuối Phẩm, không tự đánh dấu khi chỉ lật tới trang cuối.
- Thần chú và trang admin không bị ảnh hưởng; Thần chú giữ bố cục trang giấy tĩnh một trang với bộ đếm nhanh.
