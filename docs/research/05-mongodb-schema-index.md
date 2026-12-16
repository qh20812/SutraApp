# Nghiên cứu 05 — Thiết kế MongoDB (nguồn sự thật) cho SutraApp

> Chủ đề: mô hình collection, embed/reference, ID ổn định cho Đoạn, index, giao dịch và ràng buộc đồng thời.
> Nguồn: tài liệu chính thức MongoDB, MongoDB Go Driver v2, Meilisearch, đặc tả ULID; đối chiếu `GLOSSARY.md` và `docs/adr/0001`–`0007`.
> Ngày tra cứu nguồn: 2026-12-17. Những điểm không kiểm chứng được từ nguồn sơ cấp được ghi rõ **"Chưa xác minh"**.

## 1. Bối cảnh và ràng buộc từ ADR / GLOSSARY

- **ADR 0001**: chỉ tiếng Việt; mỗi Kinh là một văn bản duy nhất, không có thực thể đa ngữ/trường ngôn ngữ. Vì vậy khóa neo (Tiến độ đọc, Highlight, Ghi chú, Lịch tụng, URL) chỉ cần một trục nội dung, không có chiều ngôn ngữ.
- **ADR 0002**: **MongoDB là nguồn sự thật**; Meilisearch là sidecar đồng bộ **một chiều**, chỉ index nội dung **Xuất bản** (Kinh, Phẩm, Đoạn, Truyện), là dữ liệu phái sinh có thể rebuild, không backup riêng. Cần đồng bộ khi Admin xuất bản/lưu trữ/xoá nội dung và rebuild khi index trống lúc khởi động; Meilisearch lỗi thì tìm kiếm báo lỗi thân thiện, phần đọc vẫn chạy. Integration test phải kiểm cả đồng bộ Meilisearch.
- **ADR 0003**:
  - Ba loại nội dung: Kinh, Truyện, Thần chú.
  - **Thần chú** là thực thể riêng, không chia Phẩm/Đoạn, không thuộc Bộ/Chủ đề, không có Tiến độ đọc/Highlight/Ghi chú; **Loại chú** là enum cố định (`Thần chú`, `Đà-la-ni`, `Chân ngôn`; mặc định `Thần chú`); có Lời chú, Ý nghĩa/công dụng, Cách tụng, **Số lần gợi ý**, Nguồn, liên kết tùy chọn 0..1 tới một Kinh; dùng chung kho **Tag** với Kinh; là đối tượng của Ưa thích, Tủ kinh, tìm kiếm, Lịch tụng.
  - **Lịch tụng** gắn một Kinh hoặc một Thần chú; với Thần chú có **Mục tiêu** số lần mỗi ngày; **Hôm nay** có **Bộ đếm** (+1 không giới hạn), tự **Hoàn thành** khi đạt/vượt Mục tiêu, có "Đánh dấu đã tụng xong" và "Đặt lại"; dữ liệu đếm lưu theo **(Lịch tụng, ngày)**.
  - Sửa Mục tiêu/chu kỳ chỉ áp dụng từ hôm nay, không tính lại lịch sử; **không đổi Kinh/Thần chú của Lịch tụng đã tạo** (tạo lịch mới, xoá mềm lịch cũ); Admin sửa Số lần gợi ý của Thần chú không tự đổi Mục tiêu các Lịch tụng đã tạo.
  - Chỉ nội dung Xuất bản hiển thị công khai và vào tìm kiếm; liên kết tới Kinh chưa Xuất bản bị ẩn với người đọc.
  - **Câu kinh mỗi ngày** chỉ lấy từ Kinh, theo ngày giờ `Asia/Ho_Chi_Minh`, giống nhau cho mọi người đọc; không lấy từ Thần chú.
- **ADR 0004**: Tiến độ đọc lưu theo mục con + Đoạn cuối cùng hiển thị, **không lưu số trang**; nút đọc xong mục con luôn thủ công. Mọi trang vẫn render SSR đầy đủ, trang không xem chỉ ẩn bằng CSS.
- **ADR 0005**: thân bài lưu Markdown nhẹ (đậm/nghiêng/trích dẫn) trên nền văn bản thuần, Đoạn tách bằng dòng trống, không nhận HTML tự do. Nhãn số phẩm mặc định sinh theo thứ tự, Admin ghi đè được và **ghi đè giữ nguyên khi đổi thứ tự** → phải lưu phần ghi đè tách khỏi thứ tự.
- **ADR 0006**: **Hệ phái** (Đại thừa, Nam tông) gắn cho **Bộ**, mỗi Kinh thừa hưởng từ Bộ; Bộ có **mẫu trình bày** (Đại thừa; Nam tông — Kinh rời; Nam tông — Tiểu Bộ). Cây **Nhóm kinh** nhiều cấp tùy chọn chỉ dùng cho Bộ Nam tông — Kinh rời giữa Bộ và Kinh (tên, thứ tự, cha, slug). Kinh có thể thuộc một Nhóm kinh, có **Nhãn số kinh** ghi đè tùy chọn (mặc định sinh theo thứ tự trong Nhóm kinh cha gần nhất hoặc Bộ). Mục con của Kinh gồm **Phẩm**, **Tụng phẩm** hoặc một mục **Toàn văn** ẩn nhãn; **Đoạn vẫn thuộc đúng một mục con**. URL `/kinh/{slug}` và `/kinh/{slug}/{muc-slug}`. Tiến độ đọc neo theo mục con + Đoạn; tìm kiếm trả kết quả phẳng theo Kinh kèm ngữ cảnh nhóm + Nhãn số kinh. Import JSON/Markdown phải hỗ trợ cấu trúc Nhóm kinh/Tụng phẩm.
- **ADR 0007**: **Hỏi SutraApp** thuộc giai đoạn 2; MVP chỉ chuẩn bị interface `AIProvider` và thiết kế pipeline embedding, chưa triển khai AI. Khi làm: vector lưu trong MongoDB, chỉ dùng nội dung Xuất bản, trích dẫn tới Đoạn; giai đoạn đầu không lưu lịch sử hội thoại vào DB. Vì vậy MVP chỉ cần bảo đảm **ID Đoạn ổn định** để gắn embedding về sau (khuyến nghị không nhúng vector vào Đoạn ở MVP).
- **GLOSSARY**: Tiến độ đọc chỉ áp dụng cho Kinh; Truyện không có Tiến độ đọc; Thần chú không có Phẩm/Đoạn/Tiến độ đọc/Highlight/Ghi chú; Ghi chú tối đa một theo (Người dùng, Đoạn); Tủ kinh chứa Kinh, Truyện và/hoặc Thần chú, một mục có thể nằm trong nhiều Tủ kinh; Chủ đề chỉ cho Truyện, Tag chỉ cho Kinh/Thần chú; Số lần gợi ý (Thần chú) ≠ Mục tiêu (Lịch tụng); Nhãn số phẩm ≠ Nhãn số kinh.

## 2. Phát hiện chính từ nguồn sơ cấp

- **F1 — Giới hạn kích thước và mô hình nhúng.** Kích thước BSON document tối đa **16 MiB**; document lồng nhau tối đa 100 cấp; muốn lớn hơn phải dùng GridFS. ([MongoDB Limits](https://www.mongodb.com/docs/manual/reference/limits/))
- **F2 — Khi nào nhúng, khi nào tham chiếu.** Tài liệu MongoDB khuyến nghị: nhúng khi quan hệ "contains"/"has-a", dữ liệu hay truy vấn cùng nhau, hay cập nhật cùng nhau; **tham chiếu** khi phía con có cardinality cao, dữ liệu nhúng **tăng không giới hạn**, ghi rải rác, hoặc tổng kích thước vượt RAM/băng thông. Cảnh báo rõ chống **mảng không giới hạn** (unbounded array) vì có thể vượt 16 MB và làm giảm hiệu năng index. ([Best Practices for Data Modeling](https://www.mongodb.com/docs/manual/data-modeling/best-practices/), [Avoid Unbounded Arrays](https://www.mongodb.com/docs/manual/data-modeling/design-antipatterns/unbounded-arrays), [Embedded Data](https://www.mongodb.com/docs/manual/data-modeling/embedding/))
- **F3 — Ghi một document là nguyên tử; nhiều document cần giao dịch.** Mọi thao tác ghi trên một document là atomic; khi nhiều lệnh cập nhật chạy song song, mỗi lệnh kiểm tra điều kiện lọc vẫn còn khớp. Các phép cập nhật dạng `$set` trên cùng trường có thể ghi đè nhau, còn `$inc` thì không mất cập nhật. Muốn atomic trên nhiều document phải dùng transaction; tài liệu cảnh báo transaction thường tốn chi phí hơn ghi một document và **không thay thế thiết kế schema tốt** — nên giảm nhu cầu transaction bằng mô hình dữ liệu phù hợp. ([Atomicity and Transactions](https://www.mongodb.com/docs/manual/core/write-operations-atomicity/), [Transactions](https://www.mongodb.com/docs/manual/core/transactions/))
- **F4 — Transaction chỉ chạy trên replica set / sharded cluster; standalone không hỗ trợ.** Tài liệu Production Considerations ghi rõ: standalone **không hỗ trợ transaction**; muốn dùng transaction deployment phải là replica set nhiều node. Tài liệu "Convert a Standalone ... to a Replica Set" cho thấy khởi động `mongod` với `replSetName` rồi chạy `rs.initiate()` tạo replica set **một primary** (single-node). Transaction mặc định phải chạy **dưới 60 giây** (`transactionLifetimeLimitSeconds`), chờ khóa mặc định **5 ms** rồi abort, xung đột ghi sẽ abort transaction; callback API của driver tự retry lỗi `TransientTransactionError`/`UnknownTransactionCommitResult`; mọi thao tác trong transaction phải truyền session/context, không chạy thao tác song song trong một transaction. ([Production Considerations](https://www.mongodb.com/docs/manual/core/transactions-production-consideration/), [Convert a Standalone to a Replica Set](https://www.mongodb.com/docs/manual/tutorial/convert-standalone-to-replica-set/), [rs.initiate()](https://www.mongodb.com/docs/manual/reference/method/rs.initiate/), [Transactions — MongoDB Manual](https://www.mongodb.com/docs/manual/core/transactions/), [Go Driver — Transactions](https://www.mongodb.com/docs/drivers/go/current/crud/transactions/))
- **F5 — Single-node replica set và Docker Compose self-host.** Tài liệu MongoDB nói standalone chỉ nên dùng cho test/dev và "luôn dùng replica set trong production"; khi cần transaction, chuyển standalone sang replica set bằng `replSetName` + `rs.initiate()` (single primary). Tài liệu Production Considerations diễn đạt "multiple node replica set" để phân biệt với standalone; một single-node replica set vẫn là replica set một primary (theo quy trình Convert), nên về nguyên tắc thuộc diện replica set — còn **xác nhận thực nghiệm transaction/retryable writes trên đúng phiên bản MongoDB và Docker Compose của SutraApp: Chưa xác minh**. Replica set một node không có dự phòng/failover. Đây là lựa chọn khả thi về mặt kỹ thuật cho self-host Docker Compose; **hiệu năng/độ ổn định thực tế của Docker Compose single-node replica set trên phần cứng mục tiêu của SutraApp: Chưa xác minh**. ([Convert a Standalone to a Replica Set](https://www.mongodb.com/docs/manual/tutorial/convert-standalone-to-replica-set/), [Deploy a Self-Managed Replica Set for Testing and Development](https://www.mongodb.com/docs/manual/tutorial/deploy-replica-set-for-testing/))
- **F6 — Unique index, null/missing và partial unique index.** Unique index bảo đảm các giá trị khóa không trùng giữa các document; với unique index một trường, document **thiếu trường hoặc `null` đều được index là `null`**, nên chỉ có **một** document được phép thiếu/null. Partial unique index chỉ áp dụng ràng buộc cho các document khớp `partialFilterExpression`. `partialFilterExpression` hỗ trợ biểu thức **equality, `$exists: true`, `$gt/$gte/$lt/$lte`, `$type`, `$and`, `$or`, `$in`** — tài liệu chỉ liệt kê `$exists: true`, không có `$exists: false`; muốn index "document đang hoạt động" nên dùng cờ boolean hiện diện luôn (ví dụ `daXoa: false`) làm equality. Query chỉ dùng được partial index khi điều kiện query bao hàm filter expression (ví dụ phải có `daXoa: false`). Với unique multikey index, ràng buộc chỉ tính **giữa các document khác nhau**; một document có phần tử mảng trùng lặp không bị chặn bởi chính unique index đó. ([Unique Indexes](https://www.mongodb.com/docs/manual/core/index-unique/), [Partial Indexes](https://www.mongodb.com/docs/manual/core/index-partial/), [createIndex()](https://www.mongodb.com/docs/manual/reference/method/db.collection.createIndex/))
- **F7 — TTL index.** TTL index là **single-field**; compound index bỏ qua `expireAfterSeconds`. Trường được index phải là kiểu Date hoặc mảng Date; nếu là mảng, MongoDB dùng **ngày nhỏ nhất (sớm nhất)**; document **không có trường** hoặc không có Date sẽ **không hết hạn**. Background thread chạy **mỗi 60 giây**, xoá 0–60 giây sau khi hết hạn và có thể lâu hơn khi tải cao, đồng thời là tác vụ một luồng. Vì vậy **không được dựa vào TTL để bảo đảm hết hạn tức thời**: token/phiên vẫn phải kiểm tra `hetHan` trong code. ([TTL Indexes](https://www.mongodb.com/docs/manual/core/index-ttl/))
- **F8 — Retryable writes và change streams cũng cần replica set.** Retryable writes yêu cầu replica set/sharded cluster (không hỗ trợ standalone), áp dụng cho các thao tác ghi một document như `insertOne`, `updateOne`, `findOneAndUpdate`, `bulkWrite` gồm các thao tác single-document; ghi bên trong transaction **không** tự retry riêng lẻ (commit/abort thì có). Change streams chỉ khả dụng trên replica set/sharded cluster (WiredTiger, pv1) — có thể dùng như phương án phát hiện thay đổi cho đồng bộ Meilisearch, nhưng ADR 0002 vẫn yêu cầu index một chiều và rebuild được từ MongoDB. ([Retryable Writes](https://www.mongodb.com/docs/manual/core/retryable-writes/), [Change Streams](https://www.mongodb.com/docs/manual/changeStreams/))
- **F9 — Upsert và `findOneAndUpdate`.** Khi dùng `upsert: true`, cần bảo đảm trường lọc được index duy nhất để tránh nhiều upsert đồng thời; `findOneAndUpdate` cập nhật document đầu tiên khớp filter và có `returnDocument: "after"` để lấy document sau cập nhật. Retryable writes với `findOneAndUpdate` phải copy document vào collection phụ trên mỗi node replica set nên tốn kém hơn với document lớn — doc Đoạn nên gọn. ([findOneAndUpdate](https://www.mongodb.com/docs/manual/reference/method/db.collection.findOneAndUpdate/))
- **F10 — Schema validation.** MongoDB hỗ trợ `$jsonSchema`/validator để kiểm tra kiểu, trường bắt buộc và tập giá trị `enum`; mặc định insert/update tạo document không hợp lệ bị từ chối. Đây là validation trong một collection, không thay thế kiểm tra quan hệ/khóa ngoại giữa collection hay ràng buộc nghiệp vụ nhiều document. ([Schema Validation](https://www.mongodb.com/docs/manual/core/schema-validation/), [Specify Allowed Field Values](https://www.mongodb.com/docs/manual/core/schema-validation/specify-json-schema/specify-allowed-field-values/))
- **F11 — Go Driver v2 hiện hành.** Import `go.mongodb.org/mongo-driver/v2/...`. `mongo.Connect(options.Client().ApplyURI(uri))` **không nhận context** (context đặt ở từng thao tác); `NewClient` bị bỏ, gói `bson/primitive` gộp vào `bson` (`bson.ObjectId`). Tạo index bằng `mongo.IndexModel{Keys: bson.D{{"truong", 1}}, Options: options.Index().SetUnique(true).SetPartialFilterExpression(...).SetExpireAfterSeconds(...)}` và `coll.Indexes().CreateMany(ctx, models)`; `Keys` phải là kiểu giữ thứ tự như `bson.D`, không dùng `bson.M`. Transaction dùng `client.StartSession()` + `session.WithTransaction(ctx, fn, opts)`; không dùng session song song từ nhiều goroutine. Gọi `CreateIndexes` với cùng options nhiều lần không tạo lại index; muốn đổi options phải drop rồi tạo lại. Theo pkg.go.dev tại ngày tra cứu, module driver v2 yêu cầu Go 1.25+. ([pkg.go.dev mongo](https://pkg.go.dev/go.mongodb.org/mongo-driver/v2/mongo), [pkg.go.dev options](https://pkg.go.dev/go.mongodb.org/mongo-driver/v2/mongo/options), [Go Driver Indexes](https://www.mongodb.com/docs/drivers/go/current/indexes/), [Go Driver Transactions](https://www.mongodb.com/docs/drivers/go/current/crud/transactions/), [Migration 1.x → 2.0](https://github.com/mongodb/mongo-go-driver/blob/master/docs/migration-2.0.md), [Upgrade Driver Versions](https://www.mongodb.com/docs/drivers/go/current/reference/upgrade/), [createIndex behaviors](https://www.mongodb.com/docs/manual/reference/method/db.collection.createIndex/))
- **F12 — Meilisearch: document ID và ghi đè.** Mỗi index Meilisearch có một primary key; document id phải là số nguyên hoặc chuỗi chỉ gồm chữ/số `a-zA-Z0-9`, dấu gạch nối `-`, gạch dưới `_`. Hai document cùng id được coi là một và document sau **ghi đè** document trước. Nếu một document trong batch thiếu/sai định dạng primary key, cả batch không được index. Các thao tác index là bất đồng bộ (task queue). ([Meilisearch Primary key](https://www.meilisearch.com/docs/resources/internals/primary_key), [Meilisearch Indexing](https://www.meilisearch.com/docs/learn/core_concepts/documents), [Meilisearch Indexes](https://www.meilisearch.com/docs/learn/core_concepts/indexes))
- **F13 — ULID và `_id`.** ULID là định danh 128-bit gồm 48-bit timestamp tính bằng mili giây + 80-bit ngẫu nhiên; biểu diễn chuẩn 26 ký tự Crockford Base32 (không phân biệt hoa/thường, không ký tự đặc biệt, an toàn URL, sắp xếp được theo thứ tự từ điển; trong cùng mili giây cần monotonic factory mới bảo đảm thứ tự). MongoDB cho phép `_id` là **bất kỳ kiểu BSON nào trừ array/regex**, `_id` là duy nhất trong collection và **không đổi được**; mặc định MongoDB tạo unique index trên `_id`. Chuỗi ULID chỉ gồm chữ và số nên cũng hợp lệ làm document id của Meilisearch nếu cần index trực tiếp theo Đoạn. ([ULID spec](https://github.com/ulid/spec), [MongoDB Limits — `_id`](https://www.mongodb.com/docs/manual/reference/limits/), [Unique Indexes](https://www.mongodb.com/docs/manual/core/index-unique/))
- **F14 — Ghi chú về mảng nhúng và nhãn tự sinh.** Vì unique multikey không chặn trùng trong cùng một document (F6), không thể vững chắc ràng buộc `slug` duy nhất của Phẩm/Tụng phẩm bên trong mảng nhúng của Kinh bằng unique index trên mảng; tách mục con thành collection riêng với unique `(kinhId, slug)` là cách kiểm soát bằng index. Nhãn số phẩm/Nhãn số kinh mặc định **không nên lưu thành số thứ tự sinh dần** (dễ lệch khi kéo đổi thứ tự hoặc chen/xoá): chỉ lưu trường ghi đè (`nhanGhiDe`/`nhanSoKinh`) và tính nhãn mặc định lúc đọc từ thứ tự đã sắp xếp; đúng với ADR 0005/0006 ("ghi đè giữ nguyên khi đổi thứ tự", "thêm, xoá hay kéo đổi thứ tự không phải sửa nhãn mặc định").

## 3. Quyết định embed vs reference, kích thước document

### 3.1. Kết luận theo nhóm dữ liệu

| Nhóm dữ liệu | Quyết định | Lý do chính (nguồn) |
| --- | --- | --- |
| Bộ, Nhóm kinh | Collection riêng; Kinh tham chiếu `boId`, `nhomKinhId` | Bộ/Nhóm kinh ít document, được Admin CRUD cây, đổi thứ tự, đổi tên; tham chiếu tránh cập nhật toàn bộ Kinh khi đổi. Hệ phái/mẫu trình bày suy ra từ Bộ, không nhân bản vào Kinh để tránh lệch (F2). |
| Phẩm / Tụng phẩm / Toàn văn (mục con) | Collection riêng `muc_con`; Đoạn tham chiếu `mucConId` | Mỗi mục con có `_id` ổn định, `slug` duy nhất theo Kinh, thứ tự và nhãn ghi đè; tách riêng cho phép unique `(kinhId, slug)` và truy cập theo URL `/kinh/{slug}/{muc-slug}`. Nhúng mảng trong Kinh không ràng buộc được slug duy nhất trong cùng document bằng unique multikey (F6, F14). Toàn văn vẫn là **một** document `muc_con` ẩn nhãn để mọi Kinh có cùng mô hình "Đoạn thuộc đúng một mục con". |
| **Đoạn** của Kinh và Truyện | **Collection riêng `doan`** cho cả Kinh và Truyện | (1) Tránh nguy cơ vượt 16 MiB với Kinh dài/ngoại lai (F1; kích thước corpus thực tế của SutraApp: **Chưa xác minh**). (2) Tránh mảng không giới hạn và ghi lại toàn bộ tài liệu lớn khi sửa một Đoạn (F2, F3). (3) Cho phép index/ truy vấn theo Đoạn: đọc một mục con, neo Tiến độ đọc/Highlight/Ghi chú, Câu kinh mỗi ngày, đồng bộ Meilisearch, trích dẫn Hỏi SutraApp. (4) Document Đoạn gọn để `findOneAndUpdate`/retryable write không tốn kém (F9). Đánh đổi: đọc trang Kinh/Truyện cần 2–3 truy vấn có index (Kinh + mục con + Đoạn), chấp nhận được. |
| Thần chú | Một document trong `than_chu`, không có collection con | Không chia Phẩm/Đoạn; mọi trường là văn bản ngắn có giới hạn (Lời chú giữ nguyên xuống dòng bằng chuỗi; MongoDB lưu chuỗi bảo toàn newline). |
| Người dùng và dữ liệu cá nhân | Collection riêng: `nguoi_dung`, `phien`, `token_xac_thuc`, `ua_thich`, `tu_kinh`, `tu_kinh_muc`, `lich_tung`, `lich_tung_ngay`, `tien_do_doc`, `highlight`, `ghi_chu` | Không nhúng mảng Ưa thích/Highlight/Ghi chú/Lịch tụng/phiên vào `nguoi_dung` để tránh mảng không giới hạn và vượt 16 MB (F1, F2). Token tách collection để TTL index hoạt động đúng (TTL là single-field, F7) và tránh mảng ngày trong document người dùng (TTL lấy ngày nhỏ nhất trong mảng, F7). |
| Tủ kinh | `tu_kinh` + `tu_kinh_muc` (mục trong tủ) | Tủ kinh tối đa 20/Người dùng (có giới hạn) nhưng số mục trong tủ tăng không giới hạn; tách mục để không thành mảng không giới hạn. Có thể nhúng metadata 20 tủ vào `nguoi_dung` nếu muốn một document nguyên tử, nhưng phương án collection riêng + ràng buộc trần 20 dễ index/truy vấn hơn (xem mục 6). |
| `mucConDaXong` trong Tiến độ đọc | **Nhúng** mảng/map nhỏ trong `tien_do_doc` | Số mục con của một Kinh do Admin kiểm soát, có giới hạn thực tế (thường vài chục); đây là mảng có biên, không phải unbounded array toàn cục, nên nhúng để một document nguyên tử cho vị trí đọc + mốc từng mục con. |
| Bản ghi đếm theo (Lịch tụng, ngày) | Collection riêng `lich_tung_ngay` | Tăng không giới hạn theo thời gian nếu nhúng vào `lich_tung` (F2); cần unique `(lichTungId, ngay)` để chống nhân bản khi +1 đồng thời. |
| Vector embedding giai đoạn 2 | Để dành collection riêng `doan_embedding` (chưa tạo ở MVP) | ADR 0007: chỉ nội dung Xuất bản, tái tính khi đổi model; tách khỏi `doan` để document đọc không phình to và đổi model không ghi đè nội dung (chưa triển khai ở MVP). |

### 3.2. Kích thước, sửa nội dung, xoá Đoạn, import hàng loạt

- Giới hạn cứng 16 MiB/document và 100 cấp lồng (F1). Với `doan` tách riêng, mỗi document chỉ chứa một Đoạn Markdown nhẹ nên gần như chắc chắn dưới giới hạn; **chưa xác minh** kích thước Kinh/Truyện thật lớn nhất sẽ import, nên bộ import vẫn phải kiểm tra kích thước Đoạn/từng document.
- **Sửa một Đoạn**: `updateOne({_id, ...})` trên document nhỏ, nguyên tử; cập nhật `updatedAt` của Đoạn và của Kinh/Truyện cha (phục vụ đồng bộ Meilisearch).
- **Sửa cả mục con/Kinh hàng loạt**: dùng `BulkWrite` theo lô; không cần ghi lại toàn bộ Kinh như khi nhúng mảng Đoạn.
- **Xoá Đoạn**: không hard delete ngay; chuyển tombstone (`daXoa: true`, `deletedAt`, giữ `_id` + `mucConId`/`truyenId` + `thuTu` cũ) để Highlight/Ghi chú/Tiến độ đọc trỏ tới `doanId` phát hiện được "Đoạn đã bị xoá" thay vì mồ côi im lặng; đọc công khai lọc `daXoa: false`.
- **Import hàng loạt**: không gói toàn bộ import vào một transaction vì transaction mặc định < 60 giây, giới hạn khóa/cache và xung đột ghi (F4); ghi theo lô idempotent (xem mục 4), cập nhật `updatedAt`, rồi kích hoạt đồng bộ Meilisearch bất đồng bộ; nếu Meilisearch lỗi thì MongoDB vẫn là nguồn sự thật và có thể rebuild (ADR 0002).

## 4. ID ổn định cho Đoạn, import lại và tombstone

### 4.1. Sinh và giữ ID

- **Đề xuất**: `doan._id` là **chuỗi ULID** (26 ký tự Crockford Base32, ví dụ `01J...`), dùng trực tiếp làm neo URL `#doan-{id}` (cho cả chế độ Cuộn/Sách và trích dẫn Hỏi SutraApp sau này) và khóa tham chiếu trong Highlight, Ghi chú, Tiến độ đọc, Câu kinh mỗi ngày. ULID hợp lệ làm `_id` MongoDB (bất kỳ kiểu BSON trừ array/regex, F13), sắp xếp theo thời gian, chỉ chứa chữ/số nên hợp lệ làm document id Meilisearch (F12).
- Các collection khác dùng `ObjectId` mặc định (12 byte, đã có unique index `_id`) cho gọn; `muc_con` giữ `_id` ObjectId ổn định (URL dùng `slug`, Tiến độ đọc/Tiến độ neo theo `mucConId` chứ không theo slug, nên đổi slug không làm mất Tiến độ đọc).
- **Không dùng số thứ tự làm ID** cho Đoạn vì chèn/xoá giữa sẽ làm lệch toàn bộ neo.

### 4.2. So sánh chiến lược giữ ID khi Admin sửa/import lại

| Chiến lược | Cách làm | Ưu | Nhược / rủi ro |
| --- | --- | --- | --- |
| **A. ID tường minh trong dữ liệu import (khuyến nghị chính)** | Payload JSON của Kinh/Truyện có trường `id` (ULID) cho từng Đoạn (export ra rồi import lại giữ nguyên `id`). Nếu `id` tồn tại trong cùng Kinh/Truyện → cập nhật tại chỗ; nếu mới → sinh ULID mới. | Chính xác tuyệt đối khi sửa chữ, đổi thứ tự, chèn/xoá giữa; giữ Highlight/Ghi chú/Tiến độ đọc; idempotent khi retry import. | Admin/nguồn import phải mang ID; payload cũ không có ID cần fallback B/C; phải kiểm tra `id` không bị dùng ở Kinh/Truyện khác. |
| **B. Khớp theo vị trí (fallback đơn giản)** | Trong từng mục con (hoặc từng Truyện), sắp theo `thuTu`; vị trí thứ i của danh sách mới khớp Đoạn thứ i hiện có → giữ ID, cập nhật `noiDung`; vị trí thừa → sinh ID mới; vị trí thiếu → tombstone. | Dễ cài đặt, phù hợp import Markdown lần đầu/không có ID khi nội dung gần như không đổi. | **Chèn/xoá ở giữa làm lệch vị trí**: Highlight/Ghi chú/Tiến độ đọc bám sang văn bản khác nghĩa. Nguy hiểm cho dữ liệu người dùng. |
| **C. Khớp theo nội dung (hash/LCS) + vị trí** | Chuẩn hoá Markdown (khoảng trắng, xuống dòng), băm nội dung; khớp Đoạn cũ–mới theo chuỗi khớp dài nhất (LCS) hoặc hash trùng là chắc chắn, còn lại ghép theo vị trí gần nhất trong cùng mục con. | Giảm mạnh rủi ro lệch khi chèn/xoá giữa mà không có ID; sửa typo nhỏ trong Đoạn vẫn có thể giữ ID nếu vị trí/cấu trúc không đổi. | Phức tạp hơn; sửa nhiều Đoạn tương tự nhau có thể khớp nhầm; cần test kỹ; vẫn nên khuyến khích ID tường minh. |
| **D. Khoá nghiệp vụ `maDoan` riêng** | Mỗi Đoạn có `maDoan` (slug/định danh ổn định do nguồn quản lý) tách khỏi `_id`; import ánh xạ `maDoan` → `_id`. | Tách khỏi ID kỹ thuật, hữu ích khi đối chiếu nguồn ngoài. | Phải duy nhất trong Kinh/Truyện; thêm một khái niệm cho Admin; chỉ cần nếu nguồn import thực sự có mã ổn định. |

**Đề xuất**: chọn **A là chuẩn import/export**, cài **C** làm fallback khi payload không có `id` (bắt đầu bằng hash nội dung + LCS trong cùng mục con), **không dùng B thuần** làm mặc định. Khi import:
1. Khớp mục con trước: ưu tiên `id` tường minh nếu có, nếu không thì khớp `slug` trong cùng Kinh (giữ `_id` mục con khi đổi tên); mục con mới sinh `_id` mới.
2. Upsert Đoạn khớp (cập nhật `noiDung`, `thuTu`, `mucConId` nếu chuyển mục con, `updatedAt`); chèn Đoạn mới với ULID mới.
3. Chỉ sau khi upsert/chèn thành công mới đánh dấu tombstone các Đoạn cũ không khớp (`daXoa: true`, `deletedAt`, cập nhật `updatedAt`); nếu một Đoạn đã tombstone được import lại với cùng `id` → khôi phục (`daXoa: false`, xoá `deletedAt`).
4. Toàn bộ thao tác theo lô idempotent: chạy lại cùng payload cho cùng kết quả ID; không cần transaction toàn bộ import.

### 4.3. Tombstone và neo mồ côi

- Neo (Highlight/Ghi chú) lưu `doanId`; Tiến độ đọc lưu `mucConId` + `doanId`. Khi xoá mềm Đoạn, document `doan` vẫn còn (`daXoa: true`) nên truy vấn theo `_id` phân biệt được "đã xoá" với "ID không hợp lệ".
- Khi hiển thị: ẩn Highlight/Ghi chú gắn với Đoạn tombstone (hoặc hiện thông báo "Đoạn gốc đã bị xoá" và cho phép Người dùng xoá Ghi chú/Highlight); nếu Đoạn đang là vị trí đọc cuối, UI có thể neo về Đoạn hoạt động gần nhất trong cùng mục con (đọc theo `thuTu` + index `(mucConId, thuTu)`).
- Không nên xoá dây chuyền Highlight/Ghi chú khi Admin xoá Đoạn: giữ lại dữ liệu người dùng để có thể khôi phục nếu Admin import lại Đoạn cũ (cùng `_id`), và tránh mất dữ liệu do thao tác Admin. Nếu cần dọn dữ liệu mồ côi, làm job báo cáo riêng.
- Có thể dọn tombstone rất cũ sau thời gian dài (hard delete) nếu chấp nhận mất dấu vết; khi đó cần xử lý Highlight/Ghi chú trỏ tới trước. Đây là lựa chọn vận hành, không bắt buộc ở MVP.

## 5. Đề xuất collection, trường chính và index

### 5.1. Quy ước chung

- Tên collection: chữ thường không dấu (`bo`, `nhom_kinh`, `kinh`, `muc_con`, `doan`, `truyen`, `than_chu`, `tag`, `cau_kinh_moi_ngay`, `nguoi_dung`, `phien`, `token_xac_thuc`, `ua_thich`, `tu_kinh`, `tu_kinh_muc`, `lich_tung`, `lich_tung_ngay`, `tien_do_doc`, `highlight`, `ghi_chu`).
- Trường dùng camelCase tiếng Việt không dấu (`ten`, `trangThai`, `thuTu`, `updatedAt`, `createdAt`, `deletedAt`, `daXoa`).
- **Quy ước xoá mềm**: mọi document có `daXoa: false` (boolean luôn hiện diện); khi xoá mềm đặt `daXoa: true` + `deletedAt: Date`. Partial index "đang hoạt động" dùng `partialFilterExpression: { daXoa: false }`; query đọc phải kèm `daXoa: false` để dùng được partial index (F6). Không dùng `partialFilterExpression: { deletedAt: { $exists: false } }` vì `$exists: false` không có trong danh sách biểu thức được tài liệu hỗ trợ (F6).
- **Enum cố định** (có thể validate bằng `$jsonSchema` và kiểm tra ở tầng ứng dụng, F10):
  - `hePhai`: `DaiThua`, `NamTong`.
  - `mauTrinhBay`: `DaiThua`, `NamTongKinhRoi`, `NamTongTieuBo`.
  - `trangThai`: `Nhap`, `XuatBan`, `LuuTru`.
  - `loaiMucCon`: `Pham`, `TungPham`, `ToanVan`.
  - `loaiNoiDung`: `Kinh`, `Truyen`, `ThanChu`.
  - `loaiChu`: `ThanChu` (mặc định), `DaLaNi`, `ChanNgon`.
  - `vaiTro`: `admin`, `user`.
  - `loaiToken`: `XacMinhEmail`, `DatLaiMatKhau`.
  - `loaiChuKy`: `HangNgay`, `CacThu`.
  - `trangThaiLichTung`: `HoatDong`, `TamDung`.
- **Ngày trong lịch cá nhân**: lưu `ngay` dạng chuỗi `"YYYY-MM-DD"` theo múi giờ hồ sơ (`muiGio`) tại thời điểm thao tác (không dùng Date UTC cho khóa "ngày của Người dùng") để tránh lệch ngày khi đổi múi giờ/DST. **Câu kinh mỗi ngày** cũng dùng chuỗi ngày `"YYYY-MM-DD"` nhưng cố định theo `Asia/Ho_Chi_Minh` (ADR 0003).
- **Đơn vị so sánh trạng thái**: `trangThai` chỉ lưu trên Kinh/Truyện/Thần chú (nguồn sự thật). Trong `doan`, có thể lưu bản sao phái sinh `trangThai`/`updatedAt` để đồng bộ Meilisearch và phục vụ Câu kinh mỗi ngày; khi đổi trạng thái Kinh/Truyện phải cập nhật hàng loạt Đoạn (xem cảnh báo ở mục 8). Phương án thay thế: không lưu `trangThai` trên `doan`, sync worker join theo Kinh/Truyện cha (chậm hơn nhưng không lệch dữ liệu). Chọn một phương án và ghi rõ trong plan.

### 5.2. Bảng 1 — Collection và trường chính

#### A. Nội dung

| Collection | Trường chính | Ghi chú nghiệp vụ |
| --- | --- | --- |
| `bo` | `_id`, `slug`, `ten`, `hePhai`, `mauTrinhBay`, `thuTu`, `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | Hệ phái gắn cho Bộ; mẫu trình bày mặc định theo Hệ phái, riêng Bộ Tiểu Bộ Kinh dùng `NamTongTieuBo` (ADR 0006). Kinh thừa hưởng Hệ phái từ Bộ, không lưu Hệ phái trên Kinh. |
| `nhom_kinh` | `_id`, `boId`, `chaId` (null nếu gốc), `ten`, `slug`, `thuTu`, `toTienIds: [ObjectId]` (tùy chọn, materialized path), `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | Chỉ dùng cho Bộ Nam tông — Kinh rời; cây nhiều cấp; `chaId` phải cùng `boId`, chống chu trình ở tầng ứng dụng. `toTienIds` giúp lấy tổ tiên/nhánh con nhanh và dựng dòng đầu đề `BỘ • TÊN CÁC NHÓM KINH TỔ TIÊN`; đổi tên Nhóm kinh chỉ sửa document này vì nơi khác tham chiếu ID. |
| `kinh` | `_id`, `slug`, `ten`, `boId`, `nhomKinhId` (null nếu trực tiếp dưới Bộ), `nhanSoKinh?` (chỉ lưu chuỗi ghi đè), `anhBia?`, `tagIds: [ObjectId]`, `trangThai`, `thuTu`, `xuatBanLuc?`, `phienBan` (int, optimistic concurrency cho Admin), `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | `nhanSoKinh` chỉ là ghi đè; nhãn mặc định "Kinh số N" tính lúc đọc theo thứ tự Kinh trong `nhomKinhId` gần nhất hoặc trong `boId`; kéo đổi thứ tự không sửa `nhanSoKinh` (ADR 0006, F14). `xuatBanLuc` đặt khi chuyển sang Xuất bản để sắp "mới Xuất bản". `tagIds` dùng chung kho Tag với Thần chú. |
| `muc_con` | `_id`, `kinhId`, `loai` (`Pham`/`TungPham`/`ToanVan`), `ten`, `nhanGhiDe?`, `slug?` (không có với `ToanVan`), `thuTu`, `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | `nhanGhiDe` là ghi đè Nhãn số phẩm (với `Pham`) hoặc nhãn Tụng phẩm (với `TungPham`); `ToanVan` ẩn nhãn, URL chỉ `/kinh/{slug}`. Mỗi Kinh có các mục con Phẩm, hoặc các Tụng phẩm, hoặc đúng một Toàn văn. Đoạn thuộc đúng một `muc_con` (ADR 0006). |
| `doan` | `_id` (**chuỗi ULID**), `loaiNoiDung` (`Kinh`/`Truyen`), `kinhId?`, `mucConId?`, `truyenId?`, `thuTu`, `noiDung` (Markdown nhẹ), `trangThai?` (bản sao phái sinh nếu chọn), `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | Với Kinh: bắt buộc `kinhId` + `mucConId`; với Truyện: bắt buộc `truyenId` (app/schema validation kiểm tra đúng một nhánh). Không chứa HTML tự do; Đoạn tách theo dòng trống khi nhập từ form (ADR 0005). Tombstone khi Admin xoá Đoạn. |
| `truyen` | `_id`, `slug`, `ten`, `nguonTrichDan?`, `chuDe: [string]` (giá trị cố định), `anhBia?`, `trangThai`, `thuTu?`, `xuatBanLuc?`, `phienBan`, `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | Chủ đề chỉ dùng cho Truyện; không có Tag, không có Bộ/Hệ phái/Phẩm/Nhãn số phẩm; các Đoạn nằm trong `doan` qua `truyenId`; giai đoạn đầu chỉ Admin đăng. |
| `than_chu` | `_id`, `slug`, `ten`, `loaiChu` (mặc định `ThanChu`), `loiChu`, `yNghiaCongDung`, `cachTung`, `soLanGoiY` (int), `nguon`, `kinhLienQuanId?`, `tagIds: [ObjectId]`, `anhBia?`, `trangThai`, `xuatBanLuc?`, `phienBan`, `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | `loiChu` giữ nguyên xuống dòng (chuỗi). Không có Phẩm/Đoạn/Tiến độ đọc/Highlight/Ghi chú; không thuộc Bộ/Chủ đề. `kinhLienQuanId` tùy chọn 0..1; khi hiển thị công khai phải kiểm tra Kinh liên quan đang Xuất bản (ADR 0003). `soLanGoiY` là gợi ý mặc định, không tự sửa Mục tiêu Lịch tụng đã tạo. |
| `tag` | `_id`, `slug`, `ten`, `createdAt`, `updatedAt` | Kho Tag chung cho Kinh và Thần chú; Kinh/Thần chú lưu `tagIds` để đổi tên Tag không phải cập nhật nội dung. |
| `cau_kinh_moi_ngay` | `_id`, `ngay` (`"YYYY-MM-DD"` theo `Asia/Ho_Chi_Minh`), `doanId`, `kinhId`, `mucConId`, `chonLuc`, `createdAt` | Mỗi ngày một document để mọi người đọc nhận cùng một Đoạn của Kinh Xuất bản; chỉ chọn từ Kinh, không chọn Thần chú (ADR 0003). Khi Đoạn bị xoá/lưu trữ, job kiểm tra và chọn lại cho ngày hiện tại; có thể giữ lịch sử các ngày cũ. |

#### B. Người dùng và xác thực

| Collection | Trường chính | Ghi chú nghiệp vụ |
| --- | --- | --- |
| `nguoi_dung` | `_id`, `email` (đã lowercase + trim), `matKhauHash?`, `googleId?` (**không ghi `null`; bỏ hẳn trường khi không có**), `vaiTro`, `biKhoa` (bool), `emailDaXacMinh` (bool), `tenHienThi?`, `anhDaiDien?`, `muiGio` (IANA, mặc định `Asia/Ho_Chi_Minh`), `createdAt`, `updatedAt` | Email lưu lowercase để unique index một trường đủ chống trùng; `googleId` tùy chọn dùng partial unique `{ googleId: { $type: "string" } }` vì nếu để `null`/thiếu ở nhiều document thì unique một trường chỉ cho phép một document null (F6). Vai trò `admin`/`user`; `biKhoa` chặn đăng nhập/phiên. |
| `phien` | `_id`, `nguoiDungId`, `tokenHash` (SHA-256 hex của refresh token), `familyId` (ULID/UUID chuỗi), `hetHan` (Date), `daThuHoi` (bool), `thayTheBoiId?`, `thuHoiLuc?`, `taoLuc`, `lanDungCuoi?` | Chỉ lưu hash token, không lưu token thô. Rotate: tạo document mới cùng `familyId`, thu hồi document cũ; nếu phát hiện dùng lại token đã thu hồi → thu hồi cả `familyId` (`updateMany`). TTL xoá sau `hetHan` nhưng code vẫn kiểm tra `hetHan > now` và `daThuHoi = false` vì TTL trễ (F7). |
| `token_xac_thuc` | `_id`, `nguoiDungId`, `loai` (`XacMinhEmail`/`DatLaiMatKhau`), `tokenHash`, `hetHan` (Date), `daDungLuc?`, `createdAt` | Một collection cho hai loại token, phân biệt `loai`; lưu hash; dùng một lần (atomic `findOneAndUpdate` điều kiện chưa dùng + còn hạn); TTL trên `hetHan`. Không nhúng mảng token vào `nguoi_dung`. |

#### C. Tu học cá nhân

| Collection | Trường chính | Ghi chú nghiệp vụ |
| --- | --- | --- |
| `ua_thich` | `_id`, `nguoiDungId`, `loaiNoiDung` (`Kinh`/`Truyen`/`ThanChu`), `noiDungId`, `createdAt` | Một Người dùng ưa thích một nội dung tối đa một lần; độc lập với Tủ kinh. |
| `tu_kinh` | `_id`, `nguoiDungId`, `ten` (chuỗi ≤ 50 ký tự), `viTri?` (số 1..20 nếu dùng chiến lược slot để chặn trần 20), `createdAt`, `updatedAt`, `daXoa`, `deletedAt?` | Tối đa 20 Tủ kinh/Người dùng; `ten` ≤ 50 ký tự kiểm tra ở app + schema validation; xem mục 6 về chặn trần 20 đồng thời. |
| `tu_kinh_muc` | `_id`, `tuKinhId`, `nguoiDungId` (denormalize để kiểm tra quyền/truy vấn theo Người dùng), `loaiNoiDung` (`Kinh`/`Truyen`/`ThanChu`), `noiDungId`, `themLuc` | Một mục nội dung chỉ xuất hiện một lần trong một Tủ kinh (unique); có thể nằm trong nhiều Tủ kinh khác nhau. |
| `lich_tung` | `_id`, `nguoiDungId`, `loaiNoiDung` (`Kinh`/`ThanChu`, **bất biến**), `noiDungId` (**bất biến**), `mucTieu?` (int ≥ 1, chỉ Thần chú; mặc định chép từ `soLanGoiY` lúc tạo), `chuKy: { loai: HangNgay/CacThu, cacThu: [1..7] }`, `ngayBatDau` (`"YYYY-MM-DD"` theo `muiGio` lúc tạo), `trangThai` (`HoatDong`/`TamDung`), `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | Không cho sửa `loaiNoiDung`/`noiDungId` sau khi tạo — muốn đổi thì tạo Lịch tụng mới + xoá mềm lịch cũ (ADR 0003). Sửa Mục tiêu/chu kỳ chỉ áp dụng từ hôm nay; không lưu trạng thái "lịch sử" trong chính document này (lịch sử nằm ở `lich_tung_ngay`). |
| `lich_tung_ngay` | `_id`, `lichTungId`, `nguoiDungId`, `ngay` (`"YYYY-MM-DD"` theo `muiGio` trong hồ sơ), `boDem` (int, mặc định 0; chỉ Thần chú), `hoanThanh` (bool), `hoanThanhLuc?`, `danhDauThuCong` (bool, cho "Đánh dấu đã tụng xong"), `mucTieuApDung?` (int, snapshot Mục tiêu của ngày với Thần chú), `createdAt`, `updatedAt` | Bản ghi theo (Lịch tụng, ngày); Kinh chỉ có `hoanThanh` thủ công; Thần chú có Bộ đếm +1 không giới hạn, Hoàn thành khi `boDem ≥ Mục tiêu` hoặc đánh dấu thủ công; "Đặt lại" đưa `boDem` về 0 và bỏ đánh dấu. Snapshot `mucTieuApDung`/`hoanThanh` giữ lịch sử không bị tính lại khi sửa Mục tiêu hôm nay; cập nhật snapshot của **hôm nay** khi Mục tiêu đổi (hoặc tính động cho hôm nay từ `lich_tung.mucTieu` và chốt vào record khi sang ngày mới). |
| `tien_do_doc` | `_id`, `nguoiDungId`, `kinhId`, `mucConId` (mục con đang xem gần nhất), `doanId` (Đoạn cuối đã xem), `mucConDaXong: [{ mucConId, xongLuc }]` (hoặc map `mucConId -> Date`), `createdAt`, `updatedAt` | Chỉ cho Kinh (không có Truyện/Thần chú). Một document/người dùng/Kinh. Không lưu số trang (ADR 0004); "đã đọc xong mục con" là thao tác thủ công. Khi `doanId` hoặc mục con tombstone, UI dùng tombstone để fallback/ẩn. |
| `highlight` | `_id`, `nguoiDungId`, `doanId`, `createdAt` | Chỉ cho Đoạn của Kinh/Truyện; bật/tắt toàn bộ Đoạn (không chọn ký tự); unique (Người dùng, Đoạn). Không dùng cho Thần chú. |
| `ghi_chu` | `_id`, `nguoiDungId`, `doanId`, `noiDung`, `createdAt`, `updatedAt` | Tối đa một Ghi chú/Người dùng/Đoạn (unique); không dùng cho Thần chú. |

> Giai đoạn 2 (ADR 0007): dự kiến `doan_embedding` (`_id`, `doanId` unique, `model`, `vector`, `updatedAt`, metadata nguồn) — **chưa tạo ở MVP**; chỉ Đoạn của nội dung Xuất bản; không lưu lịch sử hội thoại vào DB giai đoạn đầu.

### 5.3. Bảng 2 — Index đề xuất

> Ký hiệu: **partial active** = `partialFilterExpression: { daXoa: false }`; query muốn dùng partial index phải có `daXoa: false` trong filter (F6). `TTL` = `expireAfterSeconds: 0` trên trường Date `hetHan` (F7). Danh sách nên được đối chiếu bằng `explain()` khi có dữ liệu thật; tránh thêm index không phục vụ truy vấn (mỗi index tốn RAM/ghi).

| Collection | Khóa index | Loại / tùy chọn | Phục vụ |
| --- | --- | --- | --- |
| `bo` | `{slug: 1}` | unique, partial active | Slug Bộ |
| `bo` | `{hePhai: 1, thuTu: 1}` | partial active | Lọc thư viện theo Hệ phái, sắp thứ tự Bộ |
| `nhom_kinh` | `{boId: 1, chaId: 1, thuTu: 1}` | partial active | Dựng cây Nhóm kinh theo Bộ/cấp cha, sắp thứ tự |
| `nhom_kinh` | `{boId: 1, slug: 1}` | unique, partial active | Slug Nhóm kinh duy nhất trong Bộ |
| `nhom_kinh` | `{toTienIds: 1}` | multikey, partial active | Truy vấn tổ tiên/nhánh con, breadcrumb (nếu dùng materialized path) |
| `kinh` | `{slug: 1}` | unique, partial active | URL `/kinh/{slug}`; slug duy nhất toàn collection |
| `kinh` | `{trangThai: 1, boId: 1, nhomKinhId: 1, thuTu: 1}` | — | Danh sách Kinh công khai theo trạng thái + Bộ + Nhóm kinh, sắp thứ tự theo bản kinh gốc (equality 3 trường đầu, sort `thuTu`) |
| `kinh` | `{boId: 1, nhomKinhId: 1, thuTu: 1}` | — | Danh sách Admin không lọc `trangThai`; tính thứ tự/Nhãn số kinh mặc định |
| `kinh` | `{trangThai: 1, xuatBanLuc: -1}` | — | Trang chủ: Kinh mới Xuất bản |
| `kinh` | `{tagIds: 1, trangThai: 1}` | multikey | Lọc Kinh theo Tag (kết hợp trạng thái; sắp xếp bằng `xuatBanLuc` có thể cần cân nhắc thêm index/cấu trúc nếu dữ liệu lớn) |
| `kinh` | `{trangThai: 1, updatedAt: 1}` | — | Đồng bộ Meilisearch theo trạng thái + thời điểm cập nhật; rebuild |
| `muc_con` | `{kinhId: 1, slug: 1}` | unique, partial active + `slug` phải tồn tại (chỉ Phẩm/Tụng phẩm) | URL `/kinh/{slug}/{muc-slug}`; slug duy nhất trong Kinh; Toàn văn không có slug |
| `muc_con` | `{kinhId: 1, thuTu: 1}` | partial active | Lấy danh sách mục con theo thứ tự, tính nhãn mặc định |
| `doan` | `{mucConId: 1, thuTu: 1}` | partial active | Đọc Đoạn của một mục con, fallback khi tombstone, Tiến độ đọc |
| `doan` | `{truyenId: 1, thuTu: 1}` | partial active | Đọc Đoạn của một Truyện |
| `doan` | `{kinhId: 1}` | partial active | Cập nhật hàng loạt Đoạn khi xuất bản/lưu trữ/đổi slug/sửa ngữ cảnh Kinh |
| `doan` | `{trangThai: 1, updatedAt: 1}` | — (không partial, để thấy cả tombstone/đổi trạng thái) | Đồng bộ Meilisearch; chọn ứng viên Câu kinh mỗi ngày (kèm `loaiNoiDung: Kinh`) |
| `doan` | `{loaiNoiDung: 1, trangThai: 1}` | — | Lọc Đoạn Kinh/Truyện theo trạng thái phái sinh; chọn Câu kinh mỗi ngày nếu không dùng snapshot |
| `truyen` | `{slug: 1}` | unique, partial active | URL `/truyen/{slug}` |
| `truyen` | `{trangThai: 1, xuatBanLuc: -1}` | — | Trang chủ: Truyện mới Xuất bản |
| `truyen` | `{chuDe: 1, trangThai: 1}` | multikey | Lọc Truyện theo Chủ đề |
| `truyen` | `{trangThai: 1, updatedAt: 1}` | — | Đồng bộ Meilisearch |
| `than_chu` | `{slug: 1}` | unique, partial active | URL `/than-chu/{slug}` |
| `than_chu` | `{trangThai: 1, xuatBanLuc: -1}` | — | Trang chủ: Thần chú mới Xuất bản |
| `than_chu` | `{tagIds: 1, trangThai: 1}` | multikey | Lọc Thần chú theo Tag chung với Kinh |
| `than_chu` | `{kinhLienQuanId: 1}` | — | Tìm Thần chú liên quan tới một Kinh (và kiểm tra ẩn khi Kinh chưa Xuất bản) |
| `than_chu` | `{trangThai: 1, updatedAt: 1}` | — | Đồng bộ Meilisearch |
| `tag` | `{slug: 1}` | unique | Kho Tag chung |
| `cau_kinh_moi_ngay` | `{ngay: 1}` | unique | Tra Câu kinh mỗi ngày theo ngày `Asia/Ho_Chi_Minh` |
| `nguoi_dung` | `{email: 1}` | unique | Đăng nhập/đăng ký, chống trùng email |
| `nguoi_dung` | `{googleId: 1}` | unique, partial `{ googleId: { $type: "string" } }` | Liên kết Google; nhiều tài khoản không có `googleId` không bị coi là trùng `null` (F6) |
| `phien` | `{tokenHash: 1}` | unique | Xác thực refresh token |
| `phien` | `{familyId: 1}` | — | Thu hồi cả family khi phát hiện tái sử dụng token |
| `phien` | `{nguoiDungId: 1, daThuHoi: 1}` | — | Thu hồi mọi phiên của Người dùng (đổi mật khẩu, khóa tài khoản) |
| `phien` | `{hetHan: 1}` | TTL `expireAfterSeconds: 0` | Dọn phiên hết hạn (vẫn kiểm tra hạn trong code, F7) |
| `token_xac_thuc` | `{tokenHash: 1}` | unique | Tra token xác minh email/đặt lại mật khẩu |
| `token_xac_thuc` | `{nguoiDungId: 1, loai: 1}` | — | Thu hồi/kiểm tra token cũ theo Người dùng + loại |
| `token_xac_thuc` | `{hetHan: 1}` | TTL `expireAfterSeconds: 0` | Dọn token hết hạn (vẫn kiểm tra `hetHan` + `daDungLuc` trong code) |
| `ua_thich` | `{nguoiDungId: 1, loaiNoiDung: 1, noiDungId: 1}` | unique | Chống trùng Ưa thích, toggle idempotent |
| `ua_thich` | `{nguoiDungId: 1, createdAt: -1}` | — | Danh sách Ưa thích của Người dùng |
| `ua_thich` | `{loaiNoiDung: 1, noiDungId: 1}` | — | Thống kê/dọn khi nội dung bị xoá |
| `tu_kinh` | `{nguoiDungId: 1, createdAt: 1}` | partial active | Liệt kê Tủ kinh của Người dùng |
| `tu_kinh` | `{nguoiDungId: 1, viTri: 1}` | unique, partial active (nếu dùng slot 1..20) | Chặn cứng quá 20 Tủ kinh/Người dùng bằng unique index + schema `minimum/maximum` |
| `tu_kinh_muc` | `{tuKinhId: 1, loaiNoiDung: 1, noiDungId: 1}` | unique | Một nội dung không trùng trong cùng Tủ kinh |
| `tu_kinh_muc` | `{tuKinhId: 1, themLuc: -1}` | — | Liệt kê mục trong Tủ kinh |
| `tu_kinh_muc` | `{nguoiDungId: 1, loaiNoiDung: 1, noiDungId: 1}` | — | Kiểm tra một nội dung thuộc những Tủ kinh nào của Người dùng |
| `tu_kinh_muc` | `{loaiNoiDung: 1, noiDungId: 1}` | — | Dọn tham chiếu khi nội dung bị xoá cứng (nếu có) |
| `lich_tung` | `{nguoiDungId: 1, trangThai: 1}` | partial active | Lấy Lịch tụng đang hoạt động/tạm dừng để dựng **Hôm nay** |
| `lich_tung` | `{noiDungId: 1, loaiNoiDung: 1}` | — | Tìm Lịch tụng tham chiếu Kinh/Thần chú (kiểm tra trước khi xoá nội dung, thống kê) |
| `lich_tung_ngay` | `{lichTungId: 1, ngay: 1}` | unique | Khóa chống nhân bản bản ghi ngày; nền cho upsert + `$inc` Bộ đếm đồng thời |
| `lich_tung_ngay` | `{nguoiDungId: 1, ngay: 1}` | — | Tổng hợp/lịch sử theo Người dùng + ngày |
| `tien_do_doc` | `{nguoiDungId: 1, kinhId: 1}` | unique | Một Tiến độ đọc/Người dùng/Kinh; upsert nguyên tử |
| `tien_do_doc` | `{nguoiDungId: 1, updatedAt: -1}` | — | "Đọc tiếp" / danh sách Tiến độ gần đây |
| `highlight` | `{nguoiDungId: 1, doanId: 1}` | unique | Mỗi Người dùng bật Highlight tối đa một lần trên một Đoạn; toggle idempotent |
| `highlight` | `{doanId: 1}` | — | Phát hiện Highlight mồ côi/tombstone, dọn theo Đoạn |
| `ghi_chu` | `{nguoiDungId: 1, doanId: 1}` | unique | Tối đa một Ghi chú/Người dùng/Đoạn; upsert |
| `ghi_chu` | `{doanId: 1}` | — | Phát hiện Ghi chú mồ côi/tombstone |

## 6. Giao dịch, ràng buộc đồng thời và kiểm soát nghiệp vụ

### 6.1. Docker Compose self-host: standalone hay single-node replica set?

- **Khuyến nghị: chạy MongoDB dưới dạng single-node replica set** (`mongod --replSet rs0`, một init step chạy `rs.initiate({_id:"rs0", members:[{_id:0, host:"mongo:27017"}]})`, connection string có `replicaSet=rs0`). Lý do: standalone **không hỗ trợ transaction, retryable writes, change streams** (F4, F8); single-node replica set mở các tính năng này mà vẫn chỉ một container dữ liệu. Tài liệu MongoDB xác nhận `rs.initiate()` không truyền cấu hình sẽ dùng cấu hình mặc định và tạo replica set một primary; cấu hình single-member cũng xuất hiện trong quy trình restore backup. ([Convert a Standalone to a Replica Set](https://www.mongodb.com/docs/manual/tutorial/convert-standalone-to-replica-set/), [rs.initiate()](https://www.mongodb.com/docs/manual/reference/method/rs.initiate/), [Deploy a Self-Managed Replica Set for Testing and Development](https://www.mongodb.com/docs/manual/tutorial/deploy-replica-set-for-testing/), [Retryable Writes](https://www.mongodb.com/docs/manual/core/retryable-writes/), [Change Streams](https://www.mongodb.com/docs/manual/changeStreams/))
- Lưu ý vận hành: init `rs.initiate()` phải idempotent/chỉ chạy khi chưa initiate; tên host trong config phải phân giải được từ ứng dụng (ví dụ `mongo:27017`) và client nên dùng cùng tên; single-node replica set không có bản sao dự phòng nên backup vẫn là trách nhiệm của dự án (`mongodump`/volume snapshot). Hiệu năng Docker cụ thể: **Chưa xác minh**.
- Chi phí transaction: chỉ dùng cho thao tác nhiều document thực sự cần atomic; transaction mặc định < 60 giây, chờ khóa 5 ms rồi abort, xung đột ghi abort; nên giữ transaction ngắn, không gọi HTTP/Meilisearch bên trong, dùng callback API của driver để tự retry lỗi transient (F4).

### 6.2. Những thao tác nào thực sự cần transaction?

| Thao tác | Cần transaction? | Cách thiết kế |
| --- | --- | --- |
| Tạo Người dùng + phiên (đăng ký tự đăng nhập) | **Không bắt buộc** | `insertOne` Người dùng là atomic + unique `email`; tạo phiên là thao tác phụ. Nếu tạo phiên lỗi, Người dùng vẫn tồn tại và có thể đăng nhập lại; không vi phạm bất biến. Transaction chỉ để tránh trạng thái "đã tạo user nhưng lỗi hiếm" — không đáng chi phí. |
| Đăng ký + tạo token xác minh email | Không bắt buộc | Tương tự: token hỏng thì cho gửi lại. |
| Tiêu thụ token xác minh email + đặt `emailDaXacMinh = true` | **Nên dùng** (hoặc thiết kế idempotent) | 2 document (`token_xac_thuc` + `nguoi_dung`); transaction ngắn bảo đảm token dùng một lần và email được đánh dấu cùng lúc. Nếu không transaction: đánh dấu token đã dùng trước rồi cập nhật user; lỗi giữa chừng phải cho gửi token mới. |
| Tiêu thụ token đặt lại mật khẩu + đổi `matKhauHash` + thu hồi mọi phiên | **Nên dùng** | 3 bước nhiều document (`token_xac_thuc`, `nguoi_dung`, `phien.updateMany`); transaction ngắn đảm bảo không có cửa sổ token đã dùng mà mật khẩu chưa đổi / phiên cũ chưa thu hồi. |
| Rotate refresh token (thu hồi token cũ + tạo token mới) | **Nên dùng** (hoặc chấp nhận retry) | 2 document `phien`; transaction tránh trạng thái mất phiên khi lỗi giữa chừng và thu hẹp cửa sổ tái sử dụng. Phát hiện token cũ đã thu hồi → `updateMany` thu hồi cả `familyId`. |
| Tủ kinh ≤ 20 tủ/Người dùng | **Cần transaction có khóa document dùng chung, hoặc unique slot** | Không dựa vào `countDocuments` đơn thuần: hai request đồng thời có thể cùng đếm 19 rồi cùng chèn. Hai cách an toàn: (a) transaction cập nhật bộ đếm `soTuKinh` trên `nguoi_dung` với filter `{_id: userId, soTuKinh: {$lt: 20}}` + `$inc: 1`, nếu không khớp thì từ chối, rồi insert `tu_kinh`; xung đột ghi trên user doc sẽ abort một transaction; (b) unique slot `{nguoiDungId, viTri}` với `viTri` trong 1..20 (schema validation `minimum: 1, maximum: 20`) — chọn slot trống, trùng slot thì thử slot khác; không cần transaction. |
| Bộ đếm +1 đồng thời trong Hôm nay | **Không** | Một document `(lichTungId, ngay)`; dùng `findOneAndUpdate` với `upsert: true`, `$inc: { boDem: 1 }`, `$setOnInsert` các trường ngày/lịch; unique `(lichTungId, ngay)` chống tạo trùng, nếu hai upsert đồng thời đụng unique thì retry (F3, F6, F9). Không bao giờ đọc-sửa-ghi `boDem` kiểu `$set` để tránh mất cập nhật. Hoàn thành có thể suy ra `boDem >= mucTieu` hoặc cập nhật cùng lúc bằng update pipeline/đọc lại sau increment. |
| Đổi Mục tiêu/chu kỳ Lịch tụng + cập nhật snapshot hôm nay | **Không bắt buộc** nếu tính động; cần nếu lưu snapshot hôm nay tách document | Cách đơn giản: sửa `lich_tung` (một document) là atomic; "Hôm nay" tính từ cấu hình hiện tại, còn các bản ghi `lich_tung_ngay` của ngày cũ đã chốt `hoanThanh`/`mucTieuApDung` nên không bị tính lại. Nếu muốn cập nhật `mucTieuApDung` của bản ghi hôm nay ngay khi đổi, dùng transaction 2 document hoặc chấp nhận cập nhật bất đồng bộ/idempotent. |
| Kéo đổi thứ tự Phẩm/Tụng phẩm, Nhóm kinh, Kinh | **Nên dùng transaction + optimistic concurrency** | Reorder cập nhật nhiều document `thuTu`; dùng `phienBan` trên document cha (Kinh/Nhóm kinh/Bộ) kiểm tra `findOneAndUpdate({_id, phienBan: v}, {$inc:{phienBan:1}})` để chặn hai Admin sửa đồng thời, rồi `bulkWrite` trong transaction (số document nhỏ, transaction ngắn dưới 60s) để tránh người đọc thấy thứ tự dở dang. Không dựa vào unique `(chaId, thuTu)` khi reorder (dễ đụng trùng tạm thời); kiểm soát thứ tự ở tầng ứng dụng. |
| Chuyển trạng thái Kinh/Truyện + cập nhật bản sao `trangThai` trên toàn bộ Đoạn | **Không nên gói transaction lớn** | Nguồn sự thật là `trangThai` trên Kinh/Truyện. Nếu lưu mirror trên `doan`, thực hiện cập nhật Kinh trước rồi `updateMany` Đoạn (idempotent, có thể retry/đối soát); đọc công khai có thể kiểm tra thêm trạng thái cha để tránh lộ trong lúc đồng bộ dở dang. Transaction nhiều Đoạn dễ vượt 60 giây/khóa/cache (F4). |
| Import hàng loạt Đoạn | **Không** | BulkWrite theo lô idempotent + khớp ID (mục 4); không transaction toàn bộ. |
| Xoá Tủ kinh + các mục trong tủ | Tùy chọn | Có thể `deleteOne` tủ rồi `deleteMany` mục; nếu lỗi giữa chừng, mục mồ côi được lọc khi đọc/ dọn job, hoặc dùng transaction ngắn 2 lệnh nếu muốn sạch ngay. |
| Xoá Kinh/Truyện/Thần chú | **Không** (xoá mềm nội dung) | Chỉ đổi trạng thái/xoá mềm document nội dung; không xoá dây chuyền dữ liệu người dùng; Job dọn tham chiếu nếu cần (ngoài luồng). |

### 6.3. Ràng buộc cần kiểm soát bằng unique index / optimistic concurrency / app

- **Unique index**: email; slug theo collection (`bo`, `nhom_kinh`, `kinh`, `muc_con` theo Kinh, `truyen`, `than_chu`); `(nguoiDungId, doanId)` cho Highlight và Ghi chú; `(lichTungId, ngay)`; `(nguoiDungId, kinhId)`; `(tuKinhId, loaiNoiDung, noiDungId)`; `(nguoiDungId, loaiNoiDung, noiDungId)` cho Ưa thích; `tokenHash`; `(nguoiDungId, viTri)` slot tủ kinh; partial unique `{googleId: {$type: "string"}}`.
- **Optimistic concurrency**: trường `phienBan` trên Kinh/Nhóm kinh/Bộ/Truyện/Thần chú; mọi lệnh sửa/nhập của Admin lọc theo `{_id, phienBan: v}` và `$inc: {phienBan: 1}`; nếu không khớp (MatchedCount = 0) báo xung đột cho Admin tải lại (F3). Đặc biệt cần cho kéo đổi thứ tự và sửa cấu trúc mục con.
- **Nhãn mặc định**: không cấp phát số thứ tự bằng bộ đếm dùng chung; tính "Phẩm Thứ Nhất…", "Kinh số N" từ danh sách đã sắp xếp `thuTu` tại thời điểm render; trường ghi đè (`nhanGhiDe`, `nhanSoKinh`) giữ nguyên khi đổi thứ tự (ADR 0005/0006, F14). Khi hai Admin cùng kéo đổi thứ tự, `phienBan` chặn ghi đè lẫn nhau.
- **Trần 20 tủ / tên ≤ 50 ký tự**: schema validation `maxLength: 50` cho `ten` (và kiểm tra độ dài ký tự theo code point/chuẩn hoá trước khi lưu); trần 20 dùng transaction có khóa user counter hoặc unique slot (mục 6.2); không dùng count đơn thuần.
- **Không đổi Kinh/Thần chú của Lịch tụng đã tạo**: tầng ứng dụng cấm cập nhật `loaiNoiDung`/`noiDungId`; schema validation có thể đánh dấu nhưng validator không so sánh giá trị cũ/mới, nên bắt buộc kiểm tra ở service (chỉ cho `$set` các trường được phép).
- **Không tự đổi Mục tiêu khi Admin sửa Số lần gợi ý**: `lich_tung.mucTieu` là bản sao độc lập lúc tạo; không dùng aggregation lookup `soLanGoiY` thay cho `mucTieu` khi hiển thị Mục tiêu.
- **Đánh số 1..7 cho `cacThu`** và quy ước múi giờ cần chốt trong plan (đề xuất ISO-8601: 1 = Thứ Hai … 7 = Chủ Nhật; lưu `ngay` chuỗi `YYYY-MM-DD` theo `muiGio` của Người dùng; **Câu kinh mỗi ngày** luôn theo `Asia/Ho_Chi_Minh`).

## 7. Go Driver v2, schema validation, soft delete và Meilisearch (tóm tắt ngắn)

- **Driver**: dùng `go.mongodb.org/mongo-driver/v2`; tạo client `mongo.Connect(options.Client().ApplyURI(uri).SetReplicaSet("rs0"))` (không truyền context vào `Connect`, dùng context ở từng thao tác); khởi tạo index tập trung một lần khi khởi động/migration bằng `CreateMany(ctx, []mongo.IndexModel{...})` với `Keys: bson.D{...}` và `options.Index().SetUnique(true).SetPartialFilterExpression(bson.D{{"daXoa", false}}).SetExpireAfterSeconds(0).SetName("...")`; gọi lại cùng options là no-op, đổi options phải drop/tạo lại (F11). Transaction: `session, _ := client.StartSession(); defer session.EndSession(ctx); session.WithTransaction(ctx, func(sctx context.Context) (any, error) { ... }, options.Transaction().SetReadConcern(readconcern.Majority()).SetWriteConcern(writeconcern.Majority()))`; mọi thao tác trong callback phải dùng `sctx`; không dùng session song song (F4, F11).
- **Schema validation (tùy chọn nhưng nên dùng cho enum/giới hạn)**: validator `$jsonSchema` trên `than_chu` (`loaiChu` enum, `soLanGoiY` integer ≥ 1), `muc_con` (`loai` enum), `kinh`/`truyen` (`trangThai` enum), `lich_tung` (`chuKy.loai`, `cacThu` array integer 1..7, `mucTieu` integer ≥ 1), `tu_kinh` (`ten` maxLength 50, `viTri` 1..20), `doan` (kiểu chuỗi `noiDung`, `_id` string). Validator không thay thế kiểm tra quan hệ (Đoạn thuộc đúng một mục con, `kinhLienQuanId` trỏ Kinh tồn tại, `chaId` cùng `boId`, không chu trình) — kiểm tra ở service (F10).
- **Soft delete/tombstone**: boolean `daXoa` luôn hiện diện + `deletedAt` khi xoá; partial index unique/đọc dùng `{daXoa: false}`; query đọc luôn kèm `daXoa: false` (F6). Với `googleId` dùng partial `{ googleId: { $type: "string" } }` và không ghi `null`.
- **Meilisearch**: document id là chuỗi chỉ chứa chữ/số/`-`/`_`; có thể dùng ULID của Đoạn trực tiếp, còn ID `ObjectId` dạng hex cũng hợp lệ; không dùng dấu `:` trong document id (F12). Đồng bộ một chiều từ MongoDB: index chỉ chứa nội dung Xuất bản; khi chuyển sang Nháp/Lưu trữ/xoá mềm phải **xoá document khỏi Meilisearch** (không chỉ upsert), nên cần cơ chế phát hiện thay đổi/xoá (outbox collection hoặc change stream/đối soát theo `updatedAt`, kèm `daXoa`), và rebuild toàn bộ khi index trống lúc khởi động (ADR 0002). Batch có một document id sai định dạng sẽ làm cả batch lỗi (F12) → validate trước khi gửi. Meilisearch lỗi không được chặn đọc nội dung (ADR 0002).

## 8. Rủi ro, lưu ý và điểm chưa xác minh

1. **Single-node replica set không có dự phòng**: mất container/volume là mất dữ liệu nếu không backup; `rs.initiate()` phải chạy đúng một lần và idempotent khi container khởi động lại; cần healthcheck chờ trạng thái PRIMARY trước khi app nhận request. Hiệu năng/độ ổn định thực tế trong Docker Compose của SutraApp: **Chưa xác minh**.
2. **Transaction dễ lỗi nếu lạm dụng**: giới hạn 60 giây, chờ khóa 5 ms mặc định, xung đột ghi abort; không gọi mạng/Meilisearch/import lớn trong transaction; callback API tự retry nhưng callback phải idempotent và không gây side effect ngoài DB (F4).
3. **Mảng nhúng**: `mucConDaXong` trong Tiến độ đọc là mảng có biên (số mục con/Kinh do Admin kiểm soát); nếu tương lai cho phép Kinh có hàng nghìn mục con thì cần chuyển sang collection riêng. Không nhúng danh sách Đoạn, Highlight, Ghi chú, Ưa thích, phiên, token hay bản ghi đếm ngày vào document cha.
4. **Đồng bộ trạng thái phái sinh trên `doan`**: nếu lưu `trangThai` mirror trên `doan`, một lỗi giữa chừng khi publish/lưu trữ có thể để lại Đoạn lệch trạng thái cha; đọc công khai phải xác minh trạng thái Kinh/Truyện cha hoặc có job đối soát; cân nhắc bỏ mirror nếu chưa cần tối ưu.
5. **Đồng bộ Meilisearch bằng polling `updatedAt`**: dễ bỏ sót xoá cứng/đổi trạng thái nếu không ghi nhận event; cần xử lý tombstone/xoá document khỏi index, chống race khi cập nhật liên tiếp, và có lệnh rebuild toàn bộ. Outbox collection hoặc change stream (chỉ có khi chạy replica set) giảm rủi ro này.
6. **Không đủ nguồn xác nhận kích thước thực tế**: kích thước lớn nhất của Kinh/Truyện sẽ import (tiếng Việt) và số mục con lớn nhất thực tế **Chưa xác minh**; thiết kế tách Đoạn giảm rủi ro 16 MiB nhưng vẫn nên kiểm tra khi import.
7. **Xoá mềm và slug**: nếu dùng partial unique `{daXoa: false}` cho slug, một slug của Kinh/Truyện/Thần chú đã xoá mềm có thể được dùng lại cho nội dung mới; link cũ có thể trỏ sang nội dung khác. Nếu muốn cấm dùng lại slug, dùng unique không partial hoặc kiểm tra thêm trong service — cần chốt chính sách ở plan.
8. **Partial index không được dùng nếu thiếu điều kiện**: mọi truy vấn đọc phải thêm `daXoa: false` mới dùng được partial index; nếu quên, MongoDB có thể không chọn index hoặc quét collection; kiểm tra bằng `explain()` và test repository.
9. **TTL trễ**: token/phiên hết hạn có thể còn trong DB tới hơn 60 giây; code phải luôn kiểm tra `hetHan`/`daThuHoi`/`daDungLuc`, và không giả định xoá khỏi DB là xoá khỏi cache/log.
10. **Ràng buộc nghiệp vụ nhiều document**: schema validation và unique index không thay thế được kiểm tra `chaId` cùng Bộ, chống chu trình cây Nhóm kinh, Đoạn thuộc đúng một mục con, `kinhLienQuanId` hợp lệ, trần 20 Tủ kinh; các kiểm tra này phải nằm trong service + test.
11. **Đồng bộ múi giờ**: "Hôm nay" theo `muiGio` trong hồ sơ Người dùng, còn **Câu kinh mỗi ngày** cố định `Asia/Ho_Chi_Minh` (ADR 0003); không dùng giờ server hay UTC để cắt ngày. Việc đổi múi giờ hồ sơ giữa ngày có thể làm "hôm nay" khác ngày của bản ghi cũ — cần quy ước rõ trong plan (đề xuất ghi theo ngày local tại thời điểm thao tác).
12. **Go driver v2** thay đổi API so với v1 (`Connect` không context, `bson/primitive` gộp vào `bson`, `NewClient` bị bỏ); tài liệu Go driver hiện tại vẫn đúng cú pháp v2 (`WithTransaction` nhận callback `func(context.Context)`), tránh chép code v1 từ ví dụ cũ.

## Khuyến nghị cho SutraApp

- **Chạy MongoDB Docker Compose dưới dạng single-node replica set** (`--replSet rs0` + init `rs.initiate()` idempotent, healthcheck PRIMARY, URI `replicaSet=rs0`) ngay từ đầu thay vì standalone: mở transaction, retryable writes, change streams và TTL hoạt động đúng; chấp nhận không có failover và phải tự backup.
- **Tách `doan` thành collection riêng** cho cả Kinh và Truyện; `doan._id` là **ULID string** dùng làm neo URL/Tiến độ đọc/Highlight/Ghi chú/Câu kinh mỗi ngày; giữ tombstone (`daXoa: true`, `deletedAt`) khi xoá Đoạn thay vì hard delete.
- **Tách `muc_con` thành collection riêng** (Phẩm/Tụng phẩm/Toàn văn) để có unique `(kinhId, slug)` và giữ `_id` ổn định; không nhúng mảng mục con/Đoạn vào Kinh/Truyện.
- **Import/export có `id` tường minh cho Đoạn**; fallback khớp theo hash nội dung + LCS vị trí trong cùng mục con (không dùng khớp vị trí thuần); import theo lô idempotent, không transaction toàn bộ, chỉ tombstone sau khi upsert thành công.
- **Quy ước xoá mềm `daXoa: false/true` + `deletedAt`**; partial unique/đọc dùng `partialFilterExpression: { daXoa: false }` (không dùng `$exists: false`); unique `googleId` dùng partial `{ $type: "string" }`; query đọc luôn kèm `daXoa: false`.
- **Tách token/phiên khỏi `nguoi_dung`** (`phien`, `token_xac_thuc`) với TTL `expireAfterSeconds: 0` trên `hetHan`, lưu hash, family/rotate/thu hồi; vẫn kiểm tra hạn/sử dụng trong code vì TTL trễ.
- **Chỉ dùng transaction cho thao tác nhiều document ngắn** (đặt lại mật khẩu + thu hồi phiên, tiêu thụ token xác minh, rotate refresh token, tủ kinh chặn trần 20 bằng counter có khóa hoặc slot unique, reorder nếu cần). **Không** dùng transaction cho Bộ đếm +1 (dùng `$inc` + upsert unique `(lichTungId, ngay)`), import hàng loạt, hay cập nhật trạng thái hàng loạt Đoạn.
- **Lịch tụng bất biến `loaiNoiDung`/`noiDungId`**; lưu lịch sử ở `lich_tung_ngay` với snapshot `mucTieuApDung`/`hoanThanh`; "Hôm nay" tính theo `muiGio` hồ sơ và ngày local `YYYY-MM-DD`.
- **Nhãn mặc định tính lúc đọc** từ thứ tự đã sắp xếp; chỉ lưu ghi đè (`nhanGhiDe`, `nhanSoKinh`); dùng `phienBan` để chống ghi đè khi nhiều Admin sửa/kéo thả.
- **Schema validation** cho enum/giới hạn (Loại chú, loại mục con, trạng thái, `ten` tủ kinh ≤ 50, `mucTieu`/`soLanGoiY` ≥ 1, `viTri` 1..20), còn kiểm tra quan hệ/chu trình/trần 20 làm ở service.
- **Đồng bộ Meilisearch** dựa trên document id hợp lệ (ULID/ObjectId hex, không dấu `:`), index chỉ nội dung Xuất bản, có cơ chế phát hiện xoá/chuyển trạng thái (outbox hoặc polling `updatedAt` + `daXoa`), rebuild khi index trống, không chặn đọc khi Meilisearch lỗi.

## Điểm cần đưa vào /speckit.plan

- Docker Compose: service MongoDB chạy `--replSet rs0`; init container/script idempotent `rs.initiate()` single-member với host phân giải được từ app; healthcheck chờ PRIMARY; connection string `replicaSet=rs0`; kế hoạch backup/restore; ghi rõ không có HA.
- Danh sách collection và quy ước đặt tên/kiểu/enum trong mục 5; hằng số enum dùng chung giữa Go và JSON; quy ước `daXoa`/`deletedAt`; quy ước ID (`doan._id` ULID string; còn lại ObjectId); quy ước ngày `YYYY-MM-DD` (local theo `muiGio`, riêng Câu kinh mỗi ngày theo `Asia/Ho_Chi_Minh`).
- Migration/khởi tạo index bằng Go driver v2 (`CreateMany`, `bson.D`, `options.Index()...`), có test kiểm tra danh sách index/idempotency; các index ở Bảng 2; quy tắc bắt buộc `daXoa: false` trong mọi query đọc; test `explain()` cho các truy vấn chính (trang đọc, thư viện, Hôm nay, Tiến độ đọc, tìm theo Tag/Chủ đề).
- Thiết kế import/export JSON/Markdown: hợp đồng có `id` ULID cho Đoạn và `id`/`slug` cho mục con; thuật toán fallback hash+LCS; thứ tự upsert → chèn → tombstone; idempotency khi retry; kiểm tra kích thước document/Đoạn; cách xử lý Đoạn chuyển mục con; test giữ ID khi chèn/xoá giữa và khi sửa chữ.
- Tombstone Đoạn + xử lý ở UI/repository: ẩn Highlight/Ghi chú gắn tombstone, fallback vị trí đọc cuối, khôi phục khi import lại cùng ID; chính sách dọn tombstone cũ (nếu có).
- Transaction/đồng thời: danh sách thao tác dùng transaction (token xác minh, đặt lại mật khẩu + thu hồi phiên, rotate refresh token, tủ kinh chặn trần 20, reorder) và không dùng (Bộ đếm `$inc` upsert, import, cập nhật trạng thái hàng loạt); retry lỗi transient/duplicate key; trường `phienBan` optimistic concurrency cho Admin; cơ chế chặn trần 20 Tủ kinh (counter có điều kiện hoặc slot unique); kiểm tra ≤ 50 ký tự ở app + validator.
- Lịch tụng & Hôm nay: mô hình `lich_tung` + `lich_tung_ngay`; bất biến `loaiNoiDung`/`noiDungId`; quy tắc sửa Mục tiêu/chu kỳ chỉ từ hôm nay và snapshot ngày; luồng +1/Bộ đếm đồng thời, "Đánh dấu đã tụng xong", "Đặt lại", tự Hoàn thành; quy ước `cacThu` 1..7; test đổi múi giờ/qua ngày.
- Token/phiên: collection `phien`/`token_xac_thuc`, hash, family/rotate/thu hồi, TTL `expireAfterSeconds: 0`, kiểm tra hạn trong code; test token hết hạn/dùng lại.
- Schema validation: bộ validator `$jsonSchema` tối thiểu cho enum/giới hạn; quyết định hành vi khi document không hợp lệ (reject) và test; không dựa vào validator cho quan hệ nhiều collection.
- Đồng bộ Meilisearch (ADR 0002): hợp đồng document id (chỉ chữ/số/`-`/`_`), trường/khóa nguồn từ MongoDB, cơ chế phát hiện thay đổi/xoá/đổi trạng thái (outbox hay change stream/polling `updatedAt`), xử lý khi Meilisearch lỗi/khởi động index trống, rebuild toàn bộ, integration test kiểm cả MongoDB và Meilisearch.
- Giai đoạn 2 Hỏi SutraApp (ADR 0007): chỉ ghi nhận trường `doan._id` ổn định là neo trích dẫn/embedding; chưa tạo collection vector, chưa lưu lịch sử hội thoại ở MVP.
- Các điểm cần chốt kèm người sở hữu sản phẩm khi lập plan: có dùng partial unique cho slug (slug xoá mềm được tái sử dụng hay không); `doan` có lưu mirror `trangThai` hay không; `Chủ đề` là enum cố định trong code hay collection seed (khuyến nghị enum/seed cố định, seed bảng hiển thị); Tủ kinh xoá cứng hay xoá mềm; có cần xoá tài khoản Người dùng (thêm `daXoa`/`deletedAt` cho `nguoi_dung` nếu có); chính sách lưu ảnh bìa (chỉ lưu URL/đường dẫn, không lưu binary trong MongoDB); giới hạn kích thước Đoạn khi import.

## Nguồn tham khảo

- MongoDB, *Limits and Thresholds*: https://www.mongodb.com/docs/manual/reference/limits/
- MongoDB, *Best Practices for Data Modeling*: https://www.mongodb.com/docs/manual/data-modeling/best-practices/
- MongoDB, *Avoid Unbounded Arrays*: https://www.mongodb.com/docs/manual/data-modeling/design-antipatterns/unbounded-arrays
- MongoDB, *Embedded Data*: https://www.mongodb.com/docs/manual/data-modeling/embedding/
- MongoDB, *Atomicity and Transactions*: https://www.mongodb.com/docs/manual/core/write-operations-atomicity/
- MongoDB, *Transactions*: https://www.mongodb.com/docs/manual/core/transactions/
- MongoDB, *Transactions — Production Considerations*: https://www.mongodb.com/docs/manual/core/transactions-production-consideration/
- MongoDB, *Convert a Standalone Self-Managed mongod to a Replica Set*: https://www.mongodb.com/docs/manual/tutorial/convert-standalone-to-replica-set/
- MongoDB, *Deploy a Self-Managed Replica Set for Testing and Development*: https://www.mongodb.com/docs/manual/tutorial/deploy-replica-set-for-testing/
- MongoDB, *rs.initiate()*: https://www.mongodb.com/docs/manual/reference/method/rs.initiate/
- MongoDB, *Partial Indexes*: https://www.mongodb.com/docs/manual/core/index-partial/
- MongoDB, *Unique Indexes*: https://www.mongodb.com/docs/manual/core/index-unique/
- MongoDB, *TTL Indexes*: https://www.mongodb.com/docs/manual/core/index-ttl/
- MongoDB, *Retryable Writes*: https://www.mongodb.com/docs/manual/core/retryable-writes/
- MongoDB, *Change Streams*: https://www.mongodb.com/docs/manual/changeStreams/
- MongoDB, *Schema Validation*: https://www.mongodb.com/docs/manual/core/schema-validation/
- MongoDB, *Specify Allowed Field Values*: https://www.mongodb.com/docs/manual/core/schema-validation/specify-json-schema/specify-allowed-field-values/
- MongoDB, *db.collection.createIndex()*: https://www.mongodb.com/docs/manual/reference/method/db.collection.createIndex/
- MongoDB, *db.collection.findOneAndUpdate()*: https://www.mongodb.com/docs/manual/reference/method/db.collection.findOneAndUpdate/
- MongoDB Go Driver, *Indexes*: https://www.mongodb.com/docs/drivers/go/current/indexes/
- MongoDB Go Driver, *Transactions*: https://www.mongodb.com/docs/drivers/go/current/crud/transactions/
- MongoDB Go Driver, *Upgrade Driver Versions*: https://www.mongodb.com/docs/drivers/go/current/reference/upgrade/
- Go Package, `go.mongodb.org/mongo-driver/v2/mongo`: https://pkg.go.dev/go.mongodb.org/mongo-driver/v2/mongo
- Go Package, `go.mongodb.org/mongo-driver/v2/mongo/options`: https://pkg.go.dev/go.mongodb.org/mongo-driver/v2/mongo/options
- MongoDB Go Driver, *Migrating from 1.x to 2.0*: https://github.com/mongodb/mongo-go-driver/blob/master/docs/migration-2.0.md
- Meilisearch, *Primary key*: https://www.meilisearch.com/docs/resources/internals/primary_key
- Meilisearch, *Indexing / Indexes*: https://www.meilisearch.com/docs/learn/core_concepts/indexes
- Meilisearch, *Documents (Indexing)*: https://www.meilisearch.com/docs/learn/core_concepts/documents
- ULID, *Universally Unique Lexicographically Sortable Identifier*: https://github.com/ulid/spec
