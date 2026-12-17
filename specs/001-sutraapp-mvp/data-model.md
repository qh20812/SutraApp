# Data Model (Phase 1) — SutraApp MVP giai đoạn 1

- **Ngày**: 2026-12-18
- **Nguồn**: `docs/research/05-mongodb-schema-index.md`, `GLOSSARY.md`, `docs/adr/0003`, `0005`, `0006`, `0008`, `0009`, `0010`, `0011`, `specs/001-sutraapp-mvp/spec.md`
- **Công nghệ**: MongoDB 8.x chạy single-node replica set `rs0` (ADR 0010), driver `go.mongodb.org/mongo-driver/v2`. Tên collection và trường dùng chữ thường tiếng Việt không dấu / camelCase (`ten`, `trangThai`, `daXoa`, `createdAt`, `updatedAt`).

## 1. Quy ước chung

- **Khoá chính**: `_id` là `ObjectId` cho hầu hết collection; riêng `doan._id` là **chuỗi ULID** (26 ký tự Crockford base32) ổn định, dùng làm anchor `#doan-<id>` và neo Highlight/Ghi chú/Tiến độ đọc.
- **Xoá mềm**: mọi collection nội dung, Chủ đề/Tag và cá nhân có trường `daXoa: boolean` luôn hiện diện (mặc định `false`); xoá mềm đặt `daXoa: true` + `deletedAt: Date`. Query đọc PHẢI kèm `daXoa: false` để dùng partial index. Riêng Người dùng không có xoá cứng/xoá mềm bởi Admin (chỉ khoá); không có trường `daXoa` bắt buộc trên `nguoi_dung`.
- **Partial unique/filtered index**: dùng `partialFilterExpression: { daXoa: false }` (không dùng `$exists: false`). Trường tùy chọn như `googleId` bỏ hẳn khỏi document khi không có và dùng partial index `{ googleId: { $type: "string" } }`.
- **Enum cố định** (validate bằng `$jsonSchema` nếu bật + kiểm tra tầng ứng dụng):
  - `hePhai`: `DaiThua`, `NamTong`
  - `mauTrinhBay`: `DaiThua`, `NamTongKinhRoi`, `NamTongTieuBo`
  - `trangThai` (nội dung): `Nhap`, `XuatBan`, `LuuTru`
  - `loaiMucCon`: `Pham`, `TungPham`, `ToanVan`
  - `loaiNoiDung`: `Kinh`, `Truyen`, `ThanChu`
  - `loaiChu`: `ThanChu` (mặc định), `DaLaNi`, `ChanNgon`
  - `vaiTro`: `admin`, `user`
  - `loaiToken`: `XacMinhEmail`, `DatLaiMatKhau`
  - `loaiChuKy`: `HangNgay`, `CacThu`
  - `trangThaiLichTung`: `HoatDong`, `TamDung`
  - `trangThaiOutbox`: `ChoXuLy`, `DangXuLy`, `Xong`, `Loi`
  - `loaiOutbox`: `TimKiem`, `Email`
- **Ngày nghiệp vụ**: `ngay` lưu chuỗi `"YYYY-MM-DD"` theo múi giờ trong hồ sơ Người dùng tại thời điểm thao tác (`muiGio`), không dùng `Date` UTC cho khoá "ngày của Người dùng". `cau_kinh_moi_ngay.ngay` cố định theo `Asia/Ho_Chi_Minh`. Các mốc thời gian kỹ thuật (`createdAt`, `updatedAt`, `hetHan`, `xuatBanLuc`, ...) là `Date` UTC.
- **Thời gian**: mọi document có `createdAt`, `updatedAt` (Date); document xoá mềm có thêm `deletedAt`.
- **Ràng buộc kích thước** (từ spec clarify/FR-080): Kinh ≤ 500 mục con; mục con ≤ 5.000 Đoạn; Đoạn ≤ 20.000 ký tự; trường văn bản Thần chú ≤ 20.000 ký tự; Truyện ≤ 500 Đoạn và tổng ≤ 200.000 ký tự; Tủ kinh ≤ 20/Người dùng; tên tủ ≤ 50 ký tự; slug ≤ 100 ký tự (chữ thường không dấu, số, `-`).
- **Transaction**: chỉ dùng cho thao tác nhiều document ngắn (ví dụ tạo Người dùng + phiên khi đăng ký, đăng ký + liên kết Google, cập nhật phiên khi refresh nếu cần). Import/ghi nội dung lớn thực hiện theo lô có thể phục hồi, không gói toàn bộ vào một transaction.

## 2. Collection nội dung

### `bo` (Bộ)

| Trường | Kiểu | Ghi chú |
|---|---|---|
| `_id` | ObjectId | PK |
| `slug` | string | unique (partial active), ≤ 100 ký tự |
| `ten` | string | bắt buộc |
| `hePhai` | enum | `DaiThua` \| `NamTong`; gắn Hệ phái cho Bộ |
| `mauTrinhBay` | enum | `DaiThua` \| `NamTongKinhRoi` \| `NamTongTieuBo`; mặc định theo Hệ phái; riêng Bộ Tiểu Bộ Kinh dùng `NamTongTieuBo` |
| `thuTu` | int | thứ tự hiển thị |
| `daXoa` | bool | luôn hiện diện |
| `deletedAt?` | Date | |
| `createdAt`, `updatedAt` | Date | |

Index: `{slug:1}` unique partial `{daXoa:false}`; `{hePhai:1, thuTu:1}` partial `{daXoa:false}`.

### `nhom_kinh` (Nhóm kinh — cây chỉ cho Bộ Nam tông — Kinh rời)

| Trường | Kiểu | Ghi chú |
|---|---|---|
| `_id` | ObjectId | PK |
| `boId` | ObjectId | FK → `bo._id`; Nhóm kinh chỉ thuộc Bộ `mauTrinhBay = NamTongKinhRoi` |
| `chaId` | ObjectId? | FK tự thân → `nhom_kinh._id`; `null`/không có nếu gốc; phải cùng `boId`; cấm chu trình (kiểm ở app) |
| `ten` | string | tên nhóm theo bản kinh gốc (vd. "Phần Căn Bản") |
| `slug` | string | unique trong cùng Bộ (partial active) |
| `toTienIds` | ObjectId[] | materialized path tổ tiên (tùy chọn, dùng dựng breadcrumb `BỘ • NHÓM KINH…`) |
| `thuTu` | int | thứ tự trong cùng cha |
| `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | | |

Index: `{boId:1, chaId:1, thuTu:1}` partial active; `{boId:1, slug:1}` unique partial active; `{toTienIds:1}` multikey partial active.

### `kinh` (Kinh)

| Trường | Kiểu | Ghi chú |
|---|---|---|
| `_id` | ObjectId | PK |
| `slug` | string | unique toàn collection (partial active), ≤ 100 |
| `ten` | string | bắt buộc |
| `boId` | ObjectId | FK → `bo._id` |
| `nhomKinhId` | ObjectId? | FK → `nhom_kinh._id`; chỉ có khi Bộ là Nam tông — Kinh rời; có thể trực tiếp dưới Bộ |
| `nhanSoKinh?` | string | **chỉ lưu chuỗi ghi đè**; mặc định tính lúc đọc "Kinh số N" theo thứ tự toàn bộ Kinh chưa xoá (kể cả Nháp/Lưu trữ) trong Nhóm kinh cha gần nhất (hoặc Bộ nếu trực tiếp) để số ổn định; Kinh không Xuất bản không hiển thị công khai nên số công khai có thể nhảy cóc |
| `anhBia?` | string | URL ảnh bìa 16:9 (Storage); không có dùng ảnh mặc định theo Bộ |
| `tagIds` | ObjectId[] | tham chiếu `tag._id`; dùng chung kho Tag với Thần chú |
| `trangThai` | enum | `Nhap` \| `XuatBan` \| `LuuTru`; chỉ `XuatBan` công khai/tìm kiếm |
| `thuTu` | int | thứ tự trong Nhóm kinh/Bộ |
| `xuatBanLuc?` | Date | đặt khi chuyển sang `XuatBan` lần đầu/đổi trạng thái; sắp "Kinh mới Xuất bản" |
| `phienBan` | int | optimistic concurrency cho Admin (tăng mỗi lần ghi) |
| `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | | |

Quy tắc: Kinh thừa hưởng Hệ phái từ Bộ; không lưu `hePhai` trên Kinh. Với mẫu Đại thừa/Tiểu Bộ: mục con là các `Pham`; với Nam tông — Kinh rời: các `TungPham` hoặc đúng một `ToanVan` (không đồng thời; `ToanVan` có `slug = null` và không hiện nhãn).

Index: `{slug:1}` unique partial active; `{trangThai:1, boId:1, nhomKinhId:1, thuTu:1}`; `{boId:1, nhomKinhId:1, thuTu:1}`; `{trangThai:1, xuatBanLuc:-1}`; `{tagIds:1}` partial active.

### `muc_con` (Phẩm / Tụng phẩm / Toàn văn)

| Trường | Kiểu | Ghi chú |
|---|---|---|
| `_id` | ObjectId | PK |
| `kinhId` | ObjectId | FK → `kinh._id` |
| `loai` | enum | `Pham` \| `TungPham` \| `ToanVan` |
| `ten` | string | Tên Phẩm/Tụng phẩm; với `ToanVan` có thể rỗng/cố định "Toàn văn" nhưng không hiển thị |
| `nhanGhiDe?` | string | ghi đè Nhãn số phẩm (với `Pham`) hoặc nhãn Tụng phẩm (vd. "TỤNG PHẨM I") |
| `slug?` | string | slug mục con; `null`/không có với `ToanVan`; unique trong cùng Kinh (partial active) |
| `thuTu` | int | thứ tự Phẩm/Tụng phẩm |
| `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | | |

Index: `{kinhId:1, thuTu:1}` partial active; `{kinhId:1, slug:1}` unique partial active (chỉ document có `slug`).

### `doan` (Đoạn)

| Trường | Kiểu | Ghi chú |
|---|---|---|
| `_id` | string (ULID) | PK ổn định, anchor `#doan-<id>` |
| `loaiNoiDung` | enum | `Kinh` \| `Truyen` |
| `kinhId?` | ObjectId | FK → `kinh._id` (bắt buộc khi `loaiNoiDung = Kinh`) |
| `mucConId?` | ObjectId | FK → `muc_con._id` (bắt buộc khi `loaiNoiDung = Kinh`) |
| `truyenId?` | ObjectId | FK → `truyen._id` (bắt buộc khi `loaiNoiDung = Truyen`) |
| `thuTu` | int | thứ tự Đoạn trong mục con/Truyện |
| `noiDung` | string | Markdown nhẹ (đậm/nghiêng/trích dẫn), không HTML tự do; ≤ 20.000 ký tự |
| `daXoa` | bool | tombstone khi Admin xoá Đoạn |
| `deletedAt?`, `createdAt`, `updatedAt` | | |

Quy tắc: Đoạn thuộc đúng một mục con (Kinh) hoặc một Truyện; Đoạn tách theo dòng trống khi nhập từ form; ID Đoạn do server sinh ULID khi tạo mới, giữ nguyên khi sửa nội dung; khi Admin xoá Đoạn → `daXoa = true`, không xoá cứng để Highlight/Ghi chú/Tiến độ đọc phát hiện mồ côi.

Index: `{mucConId:1, thuTu:1}` partial active; `{truyenId:1, thuTu:1}` partial active; `{kinhId:1, mucConId:1}` partial active (nếu cần tải cả Kinh).

### `truyen` (Truyện)

| Trường | Kiểu | Ghi chú |
|---|---|---|
| `_id`, `slug` (unique partial active), `ten`, `nguonTrichDan?`, `chuDe` (`string[]`, slug Chủ đề), `anhBia?`, `trangThai`, `thuTu?`, `xuatBanLuc?`, `phienBan`, `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | | Không có Phẩm/Nhãn số/Tag/Hệ phái; Chủ đề chỉ dùng cho Truyện |
| ràng buộc | | ≤ 500 Đoạn & tổng ≤ 200.000 ký tự; `chuDe` phải thuộc danh sách Chủ đề hiện có |

Index: `{slug:1}` unique partial active; `{trangThai:1, xuatBanLuc:-1}`; `{trangThai:1, thuTu:1}`; `{trangThai:1, chuDe:1}`.

### `chu_de` (Chủ đề — chỉ dùng cho Truyện)

| Trường | Kiểu | Ghi chú |
|---|---|---|
| `_id` | ObjectId | PK |
| `slug` | string | unique partial active, ≤ 100 ký tự |
| `ten` | string | bắt buộc |
| `thuTu` | int | thứ tự hiển thị/lọc |
| `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | | |

Index: `{slug:1}` unique partial `{daXoa:false}`; `{daXoa:1, thuTu:1}`.

Quy tắc: `truyen.chuDe` lưu mảng **slug** Chủ đề (không lưu ObjectId) để lọc/tìm kiếm đơn giản; giá trị phải thuộc Chủ đề chưa xoá. Xoá mềm Chủ đề bị từ chối (`409 IN_USE`) nếu còn Truyện chưa xoá mềm tham chiếu slug; đổi `ten` không ảnh hưởng Truyện; đổi `slug` phải cập nhật `truyen.chuDe` (thay slug cũ bằng slug mới) trong cùng transaction với cập nhật `chu_de`. Chủ đề mới chỉ Admin tạo qua `/admin/chu-de` (seed 4 Chủ đề mẫu).

### `than_chu` (Thần chú)

| Trường | Kiểu | Ghi chú |
|---|---|---|
| `_id` | ObjectId | PK |
| `slug` | string | unique partial active |
| `ten` | string | |
| `loaiChu` | enum | `ThanChu` \| `DaLaNi` \| `ChanNgon`; mặc định `ThanChu` |
| `loiChu` | string | giữ nguyên xuống dòng; ≤ 20.000 ký tự |
| `yNghiaCongDung` | string | ≤ 20.000 ký tự |
| `cachTung` | string | ≤ 20.000 ký tự |
| `soLanGoiY` | int | Số lần gợi ý; số nguyên dương; không tự sửa Mục tiêu Lịch tụng đã tạo |
| `nguon` | string | ≤ 20.000 ký tự |
| `kinhLienQuanId?` | ObjectId | FK → `kinh._id`; 0..1; khi công khai chỉ hiện nếu Kinh Xuất bản |
| `tagIds` | ObjectId[] | chung kho Tag với Kinh |
| `anhBia?` | string | |
| `trangThai` | enum | Nháp/Xuất bản/Lưu trữ |
| `thuTu` | int | thứ tự hiển thị trong danh sách Thần chú |
| `xuatBanLuc?`, `phienBan`, `daXoa`, `deletedAt?`, `createdAt`, `updatedAt` | | Không có Phẩm/Đoạn/Tiến độ đọc/Highlight/Ghi chú |

Index: `{slug:1}` unique partial active; `{trangThai:1, xuatBanLuc:-1}`; `{trangThai:1, thuTu:1}`; `{loaiChu:1, trangThai:1}`; `{tagIds:1}` partial active; `{kinhLienQuanId:1}` partial active.

### `tag`

`_id` ObjectId; `slug` (string, unique partial active); `ten` (string); `daXoa` (bool), `deletedAt?`, `createdAt`, `updatedAt`. Index: `{slug:1}` unique partial `{daXoa:false}`; `{daXoa:1, ten:1}`. Kho Tag dùng chung cho Kinh & Thần chú; không dùng cho Truyện. Xoá mềm Tag bị từ chối (`409 IN_USE`) nếu còn Kinh/Thần chú chưa xoá mềm có `tagIds` chứa `_id`; đổi `ten`/`slug` Tag không cần cập nhật tham chiếu vì `tagIds` lưu `_id`.

### `cau_kinh_moi_ngay`

`_id` ObjectId, `ngay` (`"YYYY-MM-DD"` theo `Asia/Ho_Chi_Minh`; unique), `doanId` (string ULID), `kinhId`, `mucConId`, `chonLuc`, `createdAt`. Chỉ chọn Đoạn của Kinh `XuatBan`; mỗi ngày một document; job kiểm tra/chọn lại nếu Đoạn bị Lưu trữ/xoá. Index: `{ngay:1}` unique; `{doanId:1}`.

### `chuyen_huong_slug` (Chuyển hướng slug cũ)

`_id` ObjectId; `loaiNoiDung` (`Kinh` \| `Truyen` \| `ThanChu`); `slugCu` (string, slug cũ); `noiDungId` ObjectId; `slugMoi` (string, luôn là slug hiện tại của nội dung); `createdAt`. Index: `{loaiNoiDung:1, slugCu:1}` unique; `{loaiNoiDung:1, noiDungId:1}`. Quy tắc: chỉ ghi khi Admin chủ động đổi slug của nội dung đang `XuatBan`; nếu nội dung đổi slug lần nữa, cập nhật `slugMoi` cho mọi bản ghi chuyển hướng cũ của nội dung đó; khi Admin tạo slug mới trùng một `slugCu` đang có, xoá bản ghi chuyển hướng tương ứng. Public API tra bảng này khi không tìm thấy slug hiện tại; chỉ trả `301` nếu nội dung đích vẫn `XuatBan` và chưa xoá mềm, ngược lại `404`.

## 3. Collection người dùng, xác thực & outbox

### `nguoi_dung`

`_id` ObjectId; `email` (string, lowercase + trim, unique index thường); `matKhauHash?` (bcrypt/argon2id — chọn bcrypt cost 12 hoặc argon2id theo thư viện `golang.org/x/crypto`; không lưu khi chỉ đăng nhập Google); `googleId?` (string, bỏ hẳn trường khi không có, partial unique `{googleId: {$type:"string"}}`); `vaiTro` (`admin` \| `user`); `biKhoa` (bool); `emailDaXacMinh` (bool); `tenHienThi?`; `anhDaiDien?` (URL từ Google hoặc rỗng → UI chữ cái đầu); `muiGio` (IANA, mặc định `Asia/Ho_Chi_Minh`); `createdAt`, `updatedAt`.

Index: `{email:1}` unique; `{googleId:1}` unique partial `{googleId:{$type:"string"}}`; `{vaiTro:1, biKhoa:1}`.

### `phien` (Phiên đăng nhập / refresh token)

`_id` ObjectId; `nguoiDungId` FK → `nguoi_dung._id`; `tokenHash` (SHA-256 hex, unique); `familyId` (ULID/UUID chuỗi); `hetHan` (Date, +30 ngày); `daThuHoi` (bool); `thayTheBoiId?` (ObjectId); `thuHoiLuc?`; `taoLuc`; `lanDungCuoi?`; `createdAt`, `updatedAt`.

Index: `{tokenHash:1}` unique; `{nguoiDungId:1, daThuHoi:1}`; `{familyId:1}`; TTL `{hetHan:1}` (`expireAfterSeconds: 0`, chỉ dọn rác, code vẫn kiểm `hetHan`/`daThuHoi`).

### `token_xac_thuc` (Token xác minh email / đặt lại mật khẩu)

`_id` ObjectId; `nguoiDungId` FK; `loai` (`XacMinhEmail` \| `DatLaiMatKhau`); `tokenHash` (SHA-256 hex, unique); `hetHan` (Date: +24h cho xác minh, +1h cho đặt lại); `daDungLuc?`; `createdAt`.

Index: `{tokenHash:1}` unique; `{nguoiDungId:1, loai:1}`; TTL `{hetHan:1}` (xem ghi chú TTL).

### `outbox`

`_id` ObjectId; `loai` (`TimKiem` \| `Email`); `trangThai` (`ChoXuLy` \| `DangXuLy` \| `Xong` \| `Loi`); `duLieu` (object):
- Với `TimKiem`: `{ loaiNoiDung: "Kinh"|"Truyen"|"ThanChu", noiDungId: ObjectIdHex, hanhDong: "Upsert"|"Delete" }` (một sự kiện theo nội dung cha; worker tự đọc toàn bộ Đoạn/mục con khi Upsert và xoá theo `parentId` khi Delete).
- Với `Email`: `{ loaiEmail: "XacMinhEmail"|"DatLaiMatKhau"|"ThongBaoLienKetGoogle", nguoiDungId, email, ... }`; worker sinh raw token lúc gửi, lưu hash vào `token_xac_thuc` rồi gửi; không lưu raw token.

Trường vận hành: `soLanThu` (int), `lanThuSauLuc` (Date), `leaseHetLuc?` (Date), `loiCuoi?` (string), `createdAt`, `updatedAt`, `hoanThanhLuc?`. Index: `{trangThai:1, lanThuSauLuc:1}`; `{loai:1, trangThai:1}`; `{leaseHetLuc:1}` (partial `{trangThai:"DangXuLy"}`).

## 4. Collection tu học cá nhân

### `ua_thich` (Ưa thích)

`_id` ObjectId; `nguoiDungId` FK; `loaiNoiDung` (`Kinh` \| `Truyen` \| `ThanChu`); `noiDungId` ObjectId; `createdAt`. Index: `{nguoiDungId:1, loaiNoiDung:1, noiDungId:1}` unique; `{nguoiDungId:1, createdAt:-1}`.

### `tu_kinh` (Tủ kinh)

`_id` ObjectId; `nguoiDungId` FK; `ten` (string ≤ 50 ký tự, không cần duy nhất); `viTri?` (slot 1..20 nếu dùng chiến lược chặn trần 20); `daXoa` (bool), `deletedAt?`, `createdAt`, `updatedAt`. Index: `{nguoiDungId:1, daXoa:1}`; unique partial `{nguoiDungId:1, viTri:1}` với `{daXoa:false, viTri:{$type:"number"}}` để chặn trần 20 đồng thời.

### `tu_kinh_muc` (Mục trong Tủ kinh)

`_id` ObjectId; `tuKinhId` FK; `nguoiDungId` (denormalize); `loaiNoiDung` (`Kinh` \| `Truyen` \| `ThanChu`); `noiDungId` ObjectId; `themLuc`. Index: `{tuKinhId:1, loaiNoiDung:1, noiDungId:1}` unique; `{nguoiDungId:1, tuKinhId:1}`.

### `lich_tung` (Lịch tụng)

`_id` ObjectId; `nguoiDungId` FK; `loaiNoiDung` (`Kinh` \| `ThanChu` — **bất biến**); `noiDungId` ObjectId (**bất biến** sau khi tạo); `mucTieu?` (int ≥ 1, chỉ Thần chú; mặc định chép từ `soLanGoiY` lúc tạo); `chuKy` `{ loai: "HangNgay"|"CacThu", cacThu: [1..7] }` (chọn ≥ 1 thứ khi `CacThu`); `ngayBatDau` (`"YYYY-MM-DD"` theo `muiGio` lúc tạo); `trangThai` (`HoatDong` \| `TamDung`); `daXoa`, `deletedAt?`, `createdAt`, `updatedAt`.

Index: `{nguoiDungId:1, daXoa:1}`; `{nguoiDungId:1, trangThai:1}`; `{noiDungId:1}` (kiểm tra tham chiếu khi Lưu trữ/xoá nội dung).

### `lich_tung_ngay` (Bản ghi ngày của Lịch tụng)

`_id` ObjectId; `lichTungId` FK; `nguoiDungId` FK; `ngay` (`"YYYY-MM-DD"` theo `muiGio` hồ sơ tại thời điểm thao tác); `boDem` (int, mặc định 0; chỉ Thần chú); `hoanThanh` (bool); `hoanThanhLuc?` (Date); `danhDauThuCong` (bool — cho "Đánh dấu đã tụng xong"); `mucTieuApDung?` (int — snapshot Mục tiêu của ngày, chỉ Thần chú); `createdAt`, `updatedAt`.

Index: `{lichTungId:1, ngay:1}` unique; `{nguoiDungId:1, ngay:1}`.

Quy tắc nghiệp vụ: tăng Bộ đếm bằng `findOneAndUpdate` upsert + `$inc` (retry khi đụng unique index nếu hai request đồng thời tạo document ngày); tự Hoàn thành khi `boDem ≥ mucTieuApDung`; "Đánh dấu đã tụng xong" đặt `boDem = mucTieuApDung` và `hoanThanh=true` khi chưa Hoàn thành; "Đặt lại" **chỉ áp dụng cho Thần chú**, đặt `boDem=0`, `hoanThanh=false`, `danhDauThuCong=false`; mục Kinh chỉ đánh dấu/bỏ đánh dấu `hoanThanh` thủ công (`DanhDauXong`/`BoDanhDau`), không có Đặt lại; sửa Mục tiêu/chu kỳ chỉ áp dụng từ hôm nay (không cập nhật bản ghi ngày cũ; snapshot ngày hôm nay cập nhật theo); lịch tạm dừng/xoá mềm không sinh mục mới nhưng giữ bản ghi cũ.

### `tien_do_doc` (Tiến độ đọc)

`_id` ObjectId; `nguoiDungId` FK; `kinhId` FK; `mucConId` (mục con đang xem gần nhất); `doanId` (string ULID Đoạn cuối đã xem); `mucConDaXong: [{ mucConId: ObjectId, xongLuc: Date }]`; `createdAt`, `updatedAt`. Một document / (Người dùng, Kinh). Index: `{nguoiDungId:1, kinhId:1}` unique; `{kinhId:1}`. Không lưu số trang; không áp dụng cho Truyện/Thần chú. Nếu `mucConId`/`doanId` đã lưu không còn tồn tại hoặc bị tombstone, `/kinh/{slug}` mở mục con đầu tiên còn hiệu lực; các mốc `mucConDaXong` mồ côi được bỏ qua khi hiển thị nhưng dữ liệu cũ giữ nguyên.

### `highlight`

`_id` ObjectId; `nguoiDungId` FK; `doanId` (string ULID); `createdAt`. Index: `{nguoiDungId:1, doanId:1}` unique; `{doanId:1}`. Chỉ Đoạn của Kinh/Truyện.

### `ghi_chu`

`_id` ObjectId; `nguoiDungId` FK; `doanId` (string ULID); `noiDung` (string ≤ 5.000 ký tự); `createdAt`, `updatedAt`. Index: `{nguoiDungId:1, doanId:1}` unique (tối đa 1 Ghi chú/Đoạn/Người dùng); `{doanId:1}`.

Ghi chú: khi trả dữ liệu cá nhân của trình đọc (`/me/kinh/{kinhId}/trang-thai`), API kiểm tra `doan.daXoa`/tồn tại và trả kèm `conTonTai: boolean` + `thongBao: "đoạn không còn trong nội dung"` cho Highlight/Ghi chú mồ côi; không xoá dữ liệu cá nhân đó.

## 5. Trạng thái nội dung & chuyển trạng thái

```
Nhap ──(Xuất bản)──▶ XuatBan ──(Gỡ công khai)──▶ LuuTru
  ▲                                                   │
  └──────────────(không có luồng trực tiếp)             │
LuuTru ──(Xuất bản lại)──▶ XuatBan
```

- Mọi chuyển trạng thái của Kinh (và ảnh hưởng lan tới Đoạn), Truyện, Thần chú đều ghi outbox `TimKiem` trong cùng transaction/ghi với thay đổi trạng thái.
- `Nhap`/`LuuTru`: không công khai, không vào tìm kiếm, không vào sitemap/OG công khai, không được chọn Câu kinh mỗi ngày.
- `XuatBan`: công khai theo mẫu trình bày; hành động sửa nội dung khi đang Xuất bản cũng ghi outbox `Upsert` để cập nhật index.
- Xoá mềm nội dung (`daXoa=true`): xử lý như Lưu trữ đối với công khai/tìm kiếm; dữ liệu cá nhân (Ưa thích, Tủ kinh, Lịch tụng, Tiến độ đọc, Highlight, Ghi chú) giữ nguyên. Mục đã Lưu trữ/xoá hiển thị trong Ưa thích/Tủ kinh kèm nhãn "không còn công khai" và không mở đọc được; Lịch tụng không sinh mục trong Hôm nay cho đến khi Xuất bản lại.
- Xoá Đoạn: `doan.daXoa=true` + `deletedAt`; Highlight/Ghi chú/Tiến độ đọc giữ nguyên và UI hiển thị "đoạn không còn trong nội dung".

## 6. Giai đoạn 2 (chỉ dự kiến, chưa tạo trong MVP)

- `doan_embedding`: `_id`, `doanId` (unique), `model`, `vector`, `updatedAt`, metadata nguồn; chỉ dành cho nội dung Xuất bản; KHÔNG tạo collection này trong MVP (ADR 0007). Không lưu lịch sử hội thoại vào DB ở giai đoạn đầu.
