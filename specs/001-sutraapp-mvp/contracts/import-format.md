# Contract — Định dạng import JSON/Markdown (Admin)

- **Ngày**: 2026-12-18
- **Căn cứ**: spec clarify (Q4), FR-074/FR-075, ADR 0005–0006; giới hạn ≤ 5 MB và ≤ 1.000 bản ghi/tệp; xem trước liệt kê mọi lỗi/xung đột theo dòng; còn lỗi chặn hoặc xung đột chưa xử lý thì không ghi.
- **Endpoint**: `POST /api/v1/admin/import/preview` và `POST /api/v1/admin/import/commit` (multipart/form-data: `file` + `loaiNoiDung?` + `resolutions?`; xem OpenAPI).
- **Quy ước chung**: giá trị enum trong tệp dùng snake_case thân thiện với người nhập; server ánh xạ sang enum nội bộ (`nhap` → `Nhap`, `pham` → `Pham`, ...). Trường `id` Đoạn (nếu có) phải là ULID 26 ký tự hợp lệ; trường `id` mục con (khi cập nhật Kinh đã có) là ObjectId hex 24 ký tự của `muc_con` hiện có (nếu không tìm thấy → lỗi chặn).

## 1. JSON

```json
{
  "schemaVersion": 1,
  "loaiNoiDung": "kinh",
  "items": [ { /* một bản ghi Kinh */ } ]
}
```

- `schemaVersion`: bắt buộc, hiện chỉ nhận `1`.
- `loaiNoiDung`: bắt buộc nếu tệp không khai báo; một tệp chỉ chứa **một** loại nội dung (`kinh` | `truyen` | `than_chu`). Nếu có `--form` `loaiNoiDung` khác tệp → lỗi.
- `items`: mảng 1..1000 object.

### 1.1 Item Kinh (`loaiNoiDung: "kinh"`)

```json
{
  "id": "665f1c2ab1e4d3a9c8f01234",
  "slug": "kinh-dia-tang",
  "ten": "Kinh Địa Tạng Bồ Tát Bổn Nguyện",
  "bo": "kinh-dai-thua",
  "nhomKinh": [
    { "ten": "Phần Căn Bản", "slug": "phan-can-ban" },
    { "ten": "Phẩm Pháp Môn Căn Bản", "slug": "pham-phap-mon-can-ban" }
  ],
  "nhanSoKinh": "Kinh số 10",
  "tag": ["bat-nha", "tung-hang-ngay"],
  "anhBia": "/media/anh-bia/mau-01.jpg",
  "trangThai": "nhap",
  "thuTu": 1,
  "mucCons": [
    {
      "id": "665f1c2ab1e4d3a9c8f05678",
      "loai": "pham",
      "ten": "Thần Thông Trên Cung Trời Đao Lợi",
      "nhanGhiDe": "Phẩm Thứ Nhất",
      "slug": "than-thong-tren-cung-troi-dao-loi",
      "thuTu": 1,
      "doan": [
        { "id": "01JQ8Z3K4M5N6P7Q8R9S0T1V2W", "noiDung": "Đoạn mở đầu **quan trọng**." },
        { "noiDung": "Đoạn mới, server sinh ULID." }
      ]
    }
  ]
}
```

- Cập nhật bản ghi cũ: nhận diện theo `id` (ưu tiên) hoặc `slug` (nếu xung đột slug và Admin chọn `cap_nhat`). Với Kinh, `nhomKinh` là đường dẫn Nhóm kinh từ gốc đến nhóm chứa Kinh; importer tạo Nhóm kinh còn thiếu trong Bộ Nam tông — Kinh rời (theo `slug` trong Bộ), báo lỗi nếu Bộ không phải `NamTongKinhRoi` mà vẫn có `nhomKinh`.
- `mucCons`:
  - Mẫu Đại thừa/Tiểu Bộ: `loai: "pham"`, `ten` bắt buộc, `nhanGhiDe?`, `slug?`, `doan[]`.
  - Mẫu Nam tông — Kinh rời: `loai: "tung_pham"` (mỗi Tụng phẩm có `nhanGhiDe?` mặc định tự sinh "TỤNG PHẨM I"…) hoặc `loai: "toan_van"` (đúng một mục, `slug` bỏ trống/không có, `doan[]`).
  - Không trộn `pham` với `tung_pham`/`toan_van` trong cùng Kinh; `toan_van` không đi cùng `tung_pham`; vi phạm → lỗi chặn theo đường dẫn `items[i].mucCons[j]`.
  - `doan[].noiDung` ≤ 20.000 ký tự, tổng số Đoạn/mục con ≤ 5.000; số mục con ≤ 500; mỗi Kinh sẽ kiểm tra theo `mucCons` cuối cùng sau import; vượt → lỗi chặn.
  - Khi cập nhật Kinh đã có: mục con gửi kèm `id` hiện có sẽ được cập nhật; mục con không gửi `id` được tạo mới; mục con cũ không còn trong tệp bị **xoá mềm** (không xoá cứng); Đoạn cũ không còn trong `doan[]` bị tombstone (`daXoa: true`) để giữ neo mồ côi.

### 1.2 Item Truyện (`loaiNoiDung: "truyen"`)

```json
{
  "slug": "chuyen-nguoi-an-thit-cho",
  "ten": "Chuyện người ăn thịt chó",
  "nguonTrichDan": "Nguồn: nội dung mẫu tự soạn",
  "chuDe": ["nhan-qua"],
  "anhBia": "/media/anh-bia/mau-truyen.jpg",
  "trangThai": "nhap",
  "thuTu": 1,
  "doan": [
    { "noiDung": "Đoạn mở đầu..." },
    { "noiDung": "Đoạn tiếp theo..." }
  ]
}
```

- `chuDe`: mảng slug (hoặc tên) Chủ đề **đã tồn tại** trong danh sách Chủ đề; không tự tạo Chủ đề khi import; giá trị không khớp → lỗi chặn.
- `doan[]`: 1..500 Đoạn, tổng ≤ 200.000 ký tự, mỗi Đoạn ≤ 20.000 ký tự.
- Không chấp nhận `tag`, `bo`, `mucCons`, `hePhai` cho Truyện (lỗi chặn nếu có).

### 1.3 Item Thần chú (`loaiNoiDung: "than_chu"`)

```json
{
  "slug": "chu-dai-bi",
  "ten": "Chú Đại Bi",
  "loaiChu": "than_chu",
  "loiChu": "Nam mô a di đa bà dạ...\nNam mô a di đa bà dạ...",
  "yNghiaCongDung": "Nội dung mẫu về ý nghĩa...",
  "cachTung": "Tụng 21 lần hoặc 108 lần mỗi ngày...",
  "soLanGoiY": 21,
  "nguon": "Nội dung mẫu tự soạn",
  "kinhLienQuan": "kinh-dai-thua-mau",
  "tag": ["tri-tung-hang-ngay"],
  "anhBia": "/media/anh-bia/mau-than-chu.jpg",
  "trangThai": "nhap",
  "thuTu": 1
}
```

- `loaiChu`: `than_chu` (mặc định) | `da_la_ni` | `chan_ngon`.
- `soLanGoiY`: số nguyên ≥ 1 (bắt buộc); `kinhLienQuan` là slug Kinh đã tồn tại (0..1; nếu không tìm thấy → lỗi chặn).
- Các trường văn bản (`loiChu`, `yNghiaCongDung`, `cachTung`, `nguon`) ≤ 20.000 ký tự; `loiChu` giữ nguyên xuống dòng.
- Không chấp nhận `mucCons`, `doan`, `chuDe`.

## 2. Markdown

### 2.1 Cấu trúc chung

- Mở đầu bằng khối front matter giữa hai dòng `---` (YAML đơn giản: chuỗi, số, danh sách `- item` hoặc `[a, b]`; không hỗ trợ object lồng sâu trừ `nhomKinh` dạng chuỗi phân tách `/`).
- Thân bài tách theo tiêu đề cấp 2 (`## `) khi loại nội dung yêu cầu mục con; các Đoạn tách bằng **một dòng trống**; không chấp nhận HTML tự do (thẻ HTML bị escape khi render, không làm định dạng).
- `loaiNoiDung` có thể khai báo trong front matter hoặc lấy từ form; nếu cả hai khác nhau → lỗi.
- Mỗi tệp Markdown = **một bản ghi** (1 item); giới hạn 1.000 bản ghi/tệp áp dụng cho JSON; Markdown vẫn giới hạn 5 MB.

### 2.2 Kinh

```markdown
---
loaiNoiDung: kinh
ten: Kinh Pháp Hoa (trích mẫu)
slug: kinh-phap-hoa-mau
bo: kinh-dai-thua
nhomKinh: Phần Căn Bản / Phẩm Pháp Môn Căn Bản   # tùy chọn, chỉ Bộ Nam tông — Kinh rời
tag: [bat-nha]
trangThai: nhap
thuTu: 1
---

## Phẩm Thứ Nhất: Phương Tiện

Đoạn mở đầu của phẩm...

Đoạn thứ hai của phẩm...
```

- Mỗi tiêu đề `## ` mở một mục con (`Pham` cho Đại thừa/Tiểu Bộ; `TungPham` cho Nam tông — Kinh rời); tên mục con là phần chữ sau `## ` (cắt khoảng trắng).
- Kinh chỉ có Toàn văn (Nam tông — Kinh rời): front matter thêm `mucCon: toan_van` và thân bài **không** có tiêu đề `## `; các Đoạn tách bằng dòng trống.
- Không hỗ trợ ghi đè `nhanGhiDe` từng mục con trong Markdown (dùng JSON nếu cần ghi đè; nhãn mặc định tự sinh theo thứ tự).
- Giới hạn: ≤ 500 mục con, ≤ 5.000 Đoạn/mục con, mỗi Đoạn ≤ 20.000 ký tự.

### 2.3 Truyện

```markdown
---
loaiNoiDung: truyen
ten: Chuyện người ăn thịt chó
slug: chuyen-nguoi-an-thit-cho
nguonTrichDan: Nội dung mẫu tự soạn
chuDe: [nhan-qua]
trangThai: nhap
thuTu: 1
---

Đoạn mở đầu...

Đoạn tiếp theo...
```

- Toàn bộ thân bài (sau front matter) được tách thành các Đoạn theo dòng trống; không có tiêu đề `## ` (nếu có → lỗi chặn).
- `chuDe` phải thuộc danh sách Chủ đề hiện có (slug hoặc tên); không tự tạo.

### 2.4 Thần chú

```markdown
---
loaiNoiDung: than_chu
ten: Chú Đại Bi
slug: chu-dai-bi
loaiChu: than_chu
soLanGoiY: 21
nguon: Nội dung mẫu tự soạn
tag: [tri-tung-hang-ngay]
trangThai: nhap
thuTu: 1
---

## Lời chú

Nam mô a di đa bà dạ...
Nam mô a di đa bà dạ...

## Ý nghĩa/công dụng

Nội dung mẫu...

## Cách tụng

Tụng 21 lần hoặc 108 lần...
```

- Tiêu đề cấp 2 được nhận theo đúng tên: `## Lời chú` (bắt buộc), `## Ý nghĩa/công dụng` (tùy chọn), `## Cách tụng` (tùy chọn); khối Lời chú giữ nguyên xuống dòng (không tách Đoạn); thứ tự khuyến nghị như trên.

## 3. Xem trước, xung đột & ghi dữ liệu

### 3.1 `POST /api/v1/admin/import/preview`

- Request: `multipart/form-data` gồm `file` (bắt buộc), `loaiNoiDung?` (`kinh|truyen|than_chu`).
- Response `200`:

```json
{
  "preview": {
    "dinhDang": "json",
    "loaiNoiDung": "kinh",
    "tongBanGhi": 2,
    "seTaoMoi": 1,
    "seCapNhat": 1,
    "seBoQua": 0,
    "items": [
      { "thuTu": 0, "khoa": "kinh-dai-thua-mau", "hanhDong": "tao_moi", "phienBan": null },
      { "thuTu": 1, "id": "665f1c2ab1e4d3a9c8f01234", "khoa": "kinh-dia-tang", "hanhDong": "cap_nhat", "phienBan": 7, "xungDotSlug": true, "slugHienCo": "kinh-dia-tang" }
    ],
    "loi": [
      { "thuTu": 0, "duongDan": "items[0].mucCons[0].loai", "ma": "INVALID_ENUM", "thongDiep": "loại mục con không hợp lệ." }
    ],
    "xungDot": [
      { "thuTu": 1, "slug": "kinh-dia-tang", "loaiNoiDung": "kinh", "idHienCo": "665f1c2ab1e4d3a9c8f01234", "luaChon": ["cap_nhat", "bo_qua", "tao_moi"] }
    ],
    "coTheGhi": false
  }
}
```

- `loi` gồm lỗi chặn (cấu trúc, enum, thiếu trường, vượt giới hạn, tham chiếu không hợp lệ, trùng slug **trong cùng tệp**, ...). `xungDot` là các slug trùng với nội dung đã có trong hệ thống (theo cùng loại nội dung). `coTheGhi` chỉ `true` khi `loi` rỗng và `xungDot` rỗng (commit mới áp dụng resolutions). Mỗi phần tử `items[]` trả `phienBan` hiện tại của bản ghi sẽ cập nhật (`null` nếu tạo mới) cùng `id`/`khoa`/`hanhDong` để client gửi lại trong `expectedVersions` khi commit.
- Mã lỗi theo field nằm trong `loi[].ma`: `REQUIRED_FIELD`, `INVALID_TYPE`, `INVALID_ENUM`, `INVALID_SLUG`, `INVALID_DATE`, `INVALID_ULID`, `UNKNOWN_BO`, `UNKNOWN_CHU_DE`, `UNKNOWN_KINH`, `INVALID_MUC_CON`, `LIMIT_EXCEEDED`, `DUPLICATE_SLUG_IN_FILE`, `HTML_NOT_ALLOWED` (nếu phát hiện thẻ HTML trong nội dung — hoặc tự escape; chọn báo lỗi để Admin biết), `VALIDATION_ERROR`.
- Với Markdown: `thuTu` là số bản ghi (0); `duongDan`/lỗi có thể kèm `dong` (số dòng trong tệp) trong `loi[]` khi xác định được.

### 3.2 `POST /api/v1/admin/import/commit`

- Request: `multipart/form-data`: `file` (bắt buộc, cùng tệp đã xem trước), `loaiNoiDung?`, `resolutions?` (JSON string), `expectedVersions?` (JSON string lấy từ preview — bắt buộc trong luồng preview → commit):

```json
{
  "resolutions": [
    { "slug": "kinh-dia-tang", "hanhDong": "cap_nhat" },
    { "slug": "kinh-khac", "hanhDong": "bo_qua" },
    { "slug": "kinh-trung", "hanhDong": "tao_moi", "slugMoi": "kinh-trung-moi" }
  ],
  "expectedVersions": [
    { "id": "665f1c2ab1e4d3a9c8f01234", "slug": "kinh-dia-tang", "phienBan": 7 },
    { "slug": "kinh-dai-thua-mau", "phienBan": null }
  ]
}
```

- Server kiểm tra `expectedVersions` cho mọi bản ghi sẽ tạo/cập nhật (bỏ qua bản ghi `bo_qua`) **trước khi ghi**: nếu thiếu, bản ghi đích đã bị sửa/xoá hoặc đã xuất hiện so với preview → trả `409 IMPORT_STALE_PREVIEW` kèm `details` các dòng lệch, **không ghi bất kỳ bản ghi nào**; yêu cầu Admin xem trước lại.

- Server **phân tích lại toàn bộ tệp**, áp dụng `resolutions`:
  - `cap_nhat`: cập nhật bản ghi hiện có theo slug (giữ `_id`; với Kinh/Truyện cập nhật Đoạn theo `id` ULID như mục 1.1; Đoạn cũ không còn bị tombstone).
  - `bo_qua`: bỏ qua bản ghi, không tạo/cập nhật.
  - `tao_moi`: yêu cầu `slugMoi` hợp lệ, không trùng trong hệ thống/tệp; tạo bản ghi mới với slug mới.
- Nếu còn lỗi chặn → `422 IMPORT_VALIDATION_FAILED` kèm `details` (không ghi bất kỳ bản ghi nào). Nếu còn xung đột chưa có resolution hợp lệ → `409 IMPORT_CONFLICT_UNRESOLVED`.
- Khi hợp lệ: ghi tuần tự từng bản ghi trong transaction riêng (kèm điều kiện `phienBan` cho bản ghi cập nhật); mọi bản ghi mặc định `trangThai = Nhap` trừ khi tệp chỉ định `xuat_ban`/`luu_tru`; ghi outbox `TimKiem` cho các bản ghi `XuatBan`; trả `200 { created, updated, skipped, items: [{id, slug, hanhDong, trangThai, phienBan}] }`.
- **Lỗi giữa chừng**: nếu lỗi hệ thống (DB/outbox) xảy ra sau khi đã ghi một số bản ghi → dừng ngay, giữ nguyên các bản ghi đã ghi, trả `500 IMPORT_PARTIAL_FAILURE` với `details` gồm danh sách `daGhi` (id, slug, `phienBan` mới) và `chuaGhi` (thứ tự, khoá, lý do). Lần chạy tiếp theo phải xem trước lại (hoặc chọn `bo_qua` cho các bản ghi đã ghi) rồi commit phần còn lại với `expectedVersions` mới; không tạo bản ghi trùng.
