# DESIGN.md — Hệ thống thiết kế SutraApp (MVP giai đoạn 1)

- **Trạng thái**: Chốt hướng thiết kế trước `/speckit.plan`
- **Ngày**: 2026-12-18
- **Nguồn đầu vào**: `AGENTS.md`, `GLOSSARY.md`, `docs/adr/0004-trinh-doc-hai-che-do-cuon-va-sach-lat-trang.md`, `docs/adr/0005-dinh-dang-trang-doc-tu-form-cau-truc.md`, `docs/adr/0006-he-phai-va-bo-cuc-kinh-dien-nam-tong.md`, `docs/adr/0012-glass-ios-mac-dinh-gan-duc-giam-trong-suot.md`, `specs/001-sutraapp-mvp/spec.md`, `docs/research/03-trinh-doc-hai-che-do.md`, `docs/research/04-glass-ios-css.md`
- **Phạm vi**: tài liệu thiết kế (tokens, component, bố cục màn hình, khả dụng). Không chứa code sản phẩm; mọi tên biến CSS chỉ là hợp đồng token để `/speckit.plan` và triển khai CSS Modules thực thi.

## 0. Design Read & ba dial (theo skill `design-taste-frontend`)

**Reading this as**: nền tảng đọc Kinh điển và tu học cá nhân (bề mặt công khai, trình đọc, trang cá nhân và `/admin`) cho Phật tử Việt Nam và người đọc phổ thông, với ngôn ngữ "kính trong, ánh trà ấm" lấy cảm hứng từ glass iOS (đây là **web approximation** bằng CSS, không phải Apple Liquid Glass chính thức), đi theo CSS Modules + design tokens bằng CSS custom properties.

- **`DESIGN_VARIANCE: 5`** — điềm tĩnh, có bất đối xứng ở trang chủ và trang đọc nhưng không phá vỡ thói quen đọc; mobile luôn thu về một cột.
- **`MOTION_INTENSITY: 4`** — chuyển động CSS có mục đích (lật trang 3D ~350ms, modal/sheet, phản hồi nút); không animation vòng lặp vô hạn, không parallax.
- **`VISUAL_DENSITY: 4`** — bề mặt công khai/trang đọc thoáng; riêng `/admin` dùng mật độ cục bộ 6–7 để thao tác bảng biểu nhanh.

**Ghi đè ràng buộc dự án so với mặc định của skill** (ràng buộc dự án thắng):

- Không Tailwind, không CSS-in-JS, không UI kit ngoài; chỉ CSS Modules + CSS custom properties.
- Icon dùng bộ mã nguồn mở **Lucide** dạng SVG inline theo yêu cầu dự án (skill ưu tiên bộ khác, dự án đã chốt Lucide); một họ icon duy nhất, `stroke-width` chuẩn 1.75.
- Bảng màu ấm "kính trong, ánh trà ấm" là yêu cầu thương hiệu tường minh, không phải mặc định ngẫu nhiên; vẫn tránh gradient tím, emoji, thẻ kính vô hồn, badge/pill spam.
- Font serif cho **thân bài đọc** là ngoại lệ có lý do: ngữ cảnh đọc Kinh/Truyện dài kiểu văn bản cổ điển, phân biệt rõ với UI; không dùng Fraunces/Instrument Serif. UI dùng sans-serif thiết kế cho tiếng Việt.
- Skill tập trung vào landing/portfolio/editorial; với SutraApp, các nguyên tắc thị giác/trình bày được áp dụng cho trang chủ, thư viện, trang đọc và trang Thần chú; `/admin` tuân theo token + quy tắc khả dụng chung nhưng ưu tiên bảng biểu rõ ràng, không dùng thủ pháp "landing page".

---

## 1. Hướng thẩm mỹ & nguyên tắc thiết kế

### 1.1 Ý tưởng chủ đạo: "Kính trong, ánh trà ấm"

Một không gian đọc tĩnh tại, sạch và ấm: **khung giao diện là kính trong** (thanh điều hướng, sidebar, thẻ, modal, nút nổi, thanh tab đáy), còn **trang đọc là tờ giấy dịu** đục hoàn toàn để mắt nghỉ khi đọc lâu. Chất liệu kính gợi cảm giác thiết bị hiện đại; màu giấy ngà, mực nâu đậm và ánh trà gợi trang kinh truyền thống mà không rập khuôn vàng-đỏ chùa hay hiệu ứng khói nhang.

- **Glass là khung, không phải nội dung**: không đặt kính sau chữ của thân bài, không kính trên vùng đang lật trang 3D, không kính lồng kính.
- **Giấy dịu để đọc**: nền giấy đục (`--paper`), mực đậm (`--ink`), tương phản cao; Highlight dùng lớp phủ ấm nhẹ, không làm giảm tương phản chữ.
- **Một điểm nhấn duy nhất**: `--accent-tea` (ánh trà) cho hành động chính, liên kết, focus; không thêm màu nhấn thứ hai. Màu trạng thái (thành công, cảnh báo, lỗi, thông tin) chỉ dùng cho đúng ngữ nghĩa trạng thái và luôn kèm chữ/icon.
- **Mặc định gần đục, blur là lớp tăng cường** (ADR 0012): bề mặt kính luôn có nền gần đục + viền mảnh; chỉ bật `backdrop-filter` khi trình duyệt hỗ trợ và người dùng không bật "Giảm trong suốt".
- **Tĩnh tại, có nhịp**: khoảng trắng rộng ở trang chủ/trang đọc; không marquee, không parallax, không animation lặp vô hạn; chuyển động chỉ để phản hồi, chuyển trạng thái hoặc lật trang.
- **Tiếng Việt là công dân hạng nhất**: font self-host có đủ dấu tiếng Việt, cỡ chữ đọc linh hoạt, không cắt dấu, không xuống dòng xấu ở tiêu đề dài.

### 1.2 Nguyên tắc thị giác

1. **Tương phản trước, trang trí sau**: mọi cặp màu chữ/nền đạt WCAG 2.2 AA trên nền đặc (bảng kiểm ở §2.2 và §5.1); trên bề mặt kính bán trong suốt chỉ đặt chữ khi đã kiểm trường hợp xấu nhất, nếu không thì dùng nền gần đục.
2. **Bất đối xứng có chủ đích ở trang chủ**: hero chia 2 cột lệch (7/5) thay vì căn giữa; các khối nội dung dùng họ bố cục khác nhau, không lặp "3 thẻ bằng nhau".
3. **Bo góc có luật** (Shape Consistency Lock): badge/thumbnail 8px, control (nút, input, select) 12px, surface (card, modal, bottom sheet) 20px, khung lớn (hero panel, tờ giấy đọc trên desktop) 28px. Không dùng pill cho mọi thứ; pill chỉ cho công tắc phân đoạn (segmented control) và bộ đếm tròn.
4. **Một họ icon, một độ đậm nét**: Lucide, stroke 1.75, kích thước 16/20/24px; không tự vẽ SVG trang trí, không dùng emoji trong UI.
5. **Chữ Việt dễ đọc**: tiêu đề không quá 2 dòng ở desktop; thân bài đọc căn trái, không thụt đầu dòng, giãn dòng 1.75–1.78, dòng dài tối đa ~34rem.
6. **Không dấu gạch ngang dài (—) trong UI copy**: dùng gạch nối thường, dấu hai chấm, ngoặc đơn hoặc câu ngắn. Không dùng dấu ba chấm trang trí; không viết hoa toàn bộ câu.
7. **Trạng thái đầy đủ**: mọi màn hình/danh sách có loading (skeleton đúng hình dạng), rỗng (giải thích + hành động), lỗi (thông báo tiếng Việt + thử lại), không chỉ có trạng thái thành công.
8. **Thuật ngữ đúng `GLOSSARY.md`**: Bộ, Hệ phái, Nhóm kinh, Kinh, Phẩm, Tụng phẩm, Toàn văn, Nhãn số phẩm, Nhãn số kinh, Đoạn, Truyện, Chủ đề, Tag, Thần chú, Loại chú, Lời chú, Câu kinh mỗi ngày, Nháp/Xuất bản/Lưu trữ, Admin, Người dùng, Khách, Ưa thích, Tủ kinh, Lịch tụng, Hôm nay, Tiến độ đọc, Highlight, Ghi chú, Số lần gợi ý, Mục tiêu, Bộ đếm, Hoàn thành. Không dùng "chương", "mục lục" cho Nhóm kinh, "Mật chú/mantra", "câu chú", "bài kinh/Kinh sách".

### 1.3 Giọng điệu & copy UI

- Giọng bình tĩnh, trang nhã, rõ ràng; xưng "bạn" với người đọc, gọi vai trò "Quản trị" trên giao diện Admin (thuật ngữ miền vẫn là Admin).
- Nhãn nút bắt đầu bằng động từ cụ thể, tối đa 3 từ cho CTA chính: "Bắt đầu đọc", "Tạo tài khoản", "Đăng nhập", "Lưu thay đổi", "Xuất bản", "Tạo Lịch tụng".
- Mỗi ý định chỉ một nhãn CTA nhất quán trên toàn hệ thống (ví dụ "Bắt đầu đọc" không thay bằng "Đọc ngay" ở chỗ khác).
- Câu thông báo lỗi nói điều gì xảy ra và bước tiếp theo; không đổ lỗi kỹ thuật cho người dùng.
- Microcopy chuẩn:
  - Tìm kiếm lỗi: "Tìm kiếm tạm thời không khả dụng. Vui lòng thử lại sau; bạn vẫn có thể đọc nội dung bình thường."
  - Đoạn mồ côi: "đoạn không còn trong nội dung".
  - Nội dung đã Lưu trữ trong dữ liệu cá nhân: nhãn "không còn công khai".
  - Bộ đếm nhanh Thần chú: helper "Bộ đếm nhanh không được lưu; tải lại trang sẽ đặt về 0."
  - Giới hạn tủ: "Bạn đã có tối đa 20 tủ. Hãy xoá bớt một tủ trước khi tạo tủ mới."
  - Đăng nhập khi thao tác cá nhân: "Đăng nhập để lưu vào Tủ kinh và theo dõi việc đọc của bạn." kèm nút "Đăng nhập" và "Để sau".
- Không dùng emoji, không dùng từ thổi phồng ("tuyệt vời", "siêu", "thần tốc"), không dùng câu khẩu hiệu sáo rỗng trong sản phẩm.

---

## 2. Design tokens

Tất cả token khai báo một lần trong file toàn cục (gợi ý `web/app/styles/tokens.css`), component chỉ tham chiếu `var(--token)`. Theme mặc định theo hệ thống (`prefers-color-scheme`), ghi đè thủ công bằng `data-theme="light|dark"` trên `<html>`; "Giảm trong suốt" ghi bằng `data-reduced-transparency="true"`.

### 2.1 Bảng màu (semantic tokens)

**Sáng (mặc định)**

| Token | Giá trị | Vai trò | Tương phản đã kiểm |
|---|---|---|---|
| `--canvas` | `#F1E8D8` | Nền trang ngoài tờ giấy/kính | `--ink` trên `--canvas`: 14.07:1 |
| `--paper` | `#F7F1E3` | Nền giấy đục của trang đọc, tờ giấy chế độ Sách | `--ink`: 15.18:1; `--ink-muted`: 7.53:1; `--accent-tea`: 6.62:1 |
| `--ink` | `#231A12` | Chữ chính, mực | — |
| `--ink-muted` | `#5A4A3A` | Chữ phụ, meta, nguồn | 7.53:1 trên `--paper` |
| `--accent-tea` | `#7A4A16` | CTA chính, liên kết, focus, chỉ báo active | 6.62:1 trên `--paper`; 5.92:1 trên `--glass-fallback` |
| `--accent-tea-soft` | `#E9D3B4` | Nền nhấn rất nhạt (hover, selected row), không dùng làm nền chữ chính | chữ `--ink` trên nền này đạt > 10:1 |
| `--line` | `#D8C8AE` | Đường phân cách mảnh | chỉ trang trí/cấu trúc |
| `--glass-tint` | `255 248 236` | Kênh RGB cho bề mặt kính bán trong suốt | — |
| `--glass-alpha` | `0.72` | Độ đục của kính khi bật blur | — |
| `--glass-fallback` | `#EFE4D0` | Nền gần đục khi không blur / Giảm trong suốt | `--ink`: 13.58:1; `--ink-muted`: 6.74:1; `--accent-tea`: 5.92:1 |
| `--glass-border` | `rgb(255 255 255 / 0.55)` | Viền sáng mảnh bề mặt kính | — |
| `--glass-highlight` | `rgb(255 255 255 / 0.35)` | Highlight gradient phía trên | — |
| `--glass-shadow` | `0 10px 28px rgb(33 22 12 / 0.14)` | Bóng kính tint theo nền ấm | — |
| `--scrim` | `rgb(24 16 8 / 0.45)` | Lớp phủ modal/bottom sheet | — |
| `--success-text` | `#2E6B3B` | Trạng thái Hoàn thành/thành công | 5.68:1 trên `--paper`; 5.08:1 trên `--glass-fallback` |
| `--danger-text` | `#A3261B` | Lỗi, xoá, khoá | 6.54:1 trên `--paper`; 5.85:1 trên `--glass-fallback` |
| `--warning-text` | `#7A4A16` | Cảnh báo (dùng chung giá trị với `--accent-tea`) | 6.62:1 trên `--paper` |
| `--info-text` | `#2F5D7C` | Thông tin, gợi ý | 6.26:1 trên `--paper` |
| `--highlight-wash` | `rgb(224 179 116 / 0.32)` | Nền Highlight toàn Đoạn (không giảm tương phản chữ) | chữ `--ink` vẫn > 7:1 trên nền phủ |
| `--focus-color` | `var(--accent-tea)` | Vòng focus | 5.92:1 trên nền kính, 6.62:1 trên giấy |

**Tối**

| Token | Giá trị | Vai trò | Tương phản đã kiểm |
|---|---|---|---|
| `--canvas` | `#12100D` | Nền trang tối | `--ink`: 14.91:1 |
| `--paper` | `#1B1712` | Nền giấy đọc tối | `--ink`: 14.13:1; `--ink-muted`: 7.93:1; `--accent-tea`: 9.23:1 |
| `--ink` | `#EDE4D3` | Chữ chính | — |
| `--ink-muted` | `#B9AB97` | Chữ phụ, meta, nguồn | 7.93:1 trên `--paper` |
| `--accent-tea` | `#E0B374` | CTA chính, liên kết, focus | 9.23:1 trên `--paper`; 8.46:1 trên `--glass-fallback` |
| `--accent-tea-soft` | `#3A2F21` | Nền nhấn rất nhạt | chữ `--ink` trên nền này đạt > 8:1 |
| `--line` | `#3A3228` | Đường phân cách | — |
| `--glass-tint` | `28 24 19` | Kênh RGB kính tối | — |
| `--glass-alpha` | `0.68` | Độ đục của kính tối khi bật blur | — |
| `--glass-fallback` | `#241F19` | Nền gần đục khi không blur / Giảm trong suốt | `--ink`: 12.95:1; `--ink-muted`: 7.26:1; `--accent-tea`: 8.46:1 |
| `--glass-border` | `rgb(255 240 220 / 0.16)` | Viền kính tối | — |
| `--glass-highlight` | `rgb(255 244 225 / 0.08)` | Highlight trên | — |
| `--glass-shadow` | `0 10px 28px rgb(0 0 0 / 0.36)` | Bóng kính tối | — |
| `--scrim` | `rgb(8 6 4 / 0.60)` | Lớp phủ modal/bottom sheet | — |
| `--success-text` | `#8FD19E` | Thành công/Hoàn thành | 10.0:1 trên `--paper`; 9.17:1 trên `--glass-fallback` |
| `--danger-text` | `#FF9B8E` | Lỗi, xoá, khoá | 8.77:1 trên `--paper`; 8.04:1 trên `--glass-fallback` |
| `--warning-text` | `#E0B374` | Cảnh báo | 9.23:1 trên `--paper` |
| `--info-text` | `#9CCBEA` | Thông tin | 10.31:1 trên `--paper` |
| `--highlight-wash` | `rgb(224 179 116 / 0.22)` | Nền Highlight toàn Đoạn | chữ `--ink` vẫn > 8:1 |
| `--focus-color` | `var(--accent-tea)` | Vòng focus | 8.46:1 trên nền kính |

- Nền `--paper` và `--canvas` **không dùng trắng tuyệt đối/đen tuyệt đối** (`#fff`/`#000`).
- Trạng thái không bao giờ chỉ truyền đạt bằng màu: luôn kèm nhãn chữ hoặc icon Lucide phù hợp.
- Không dùng gradient làm nền chữ; chỉ cho phép một lớp ánh trà rất nhạt ở nền canvas trang chủ (radial nhẹ, không tím, không neon, không animation).

### 2.2 Token CSS tham chiếu (hợp đồng triển khai)

```css
:root {
  color-scheme: light dark;

  /* Font & đọc */
  --font-ui: "Be Vietnam Pro", system-ui, -apple-system, "Segoe UI", Roboto, "Noto Sans", sans-serif;
  --font-reading: "Noto Serif", Georgia, "Times New Roman", serif;
  --reader-size: 1.125rem;            /* 18px mặc định; các bước A-/A+ bên dưới */
  --reader-leading: 1.76;
  --reader-measure: 34rem;

  /* Spacing (4px base) */
  --space-0-5: 0.125rem; --space-1: 0.25rem; --space-1-5: 0.375rem; --space-2: 0.5rem;
  --space-3: 0.75rem; --space-4: 1rem; --space-5: 1.25rem; --space-6: 1.5rem;
  --space-8: 2rem; --space-10: 2.5rem; --space-12: 3rem; --space-16: 4rem; --space-20: 5rem;

  /* Radius (luật bo góc) */
  --radius-sm: 8px;     /* badge, thumbnail, ô nhỏ */
  --radius-md: 12px;    /* button, input, select, segmented */
  --radius-lg: 20px;    /* card, modal, bottom sheet */
  --radius-xl: 28px;    /* hero panel, tờ giấy đọc desktop */
  --radius-full: 999px; /* chỉ segmented control / bộ đếm tròn */

  /* Kính */
  --blur-glass: 14px;
  --blur-glass-strong: 20px;  /* tối đa; chỉ dùng cho tối đa 1 khối lớn mỗi màn hình */
  --saturate-glass: 130%;
  --glass-alpha: 0.72;
  --glass-fallback: #EFE4D0;
  --glass-border: rgb(255 255 255 / 0.55);
  --glass-highlight: rgb(255 255 255 / 0.35);
  --glass-shadow: 0 10px 28px rgb(33 22 12 / 0.14);

  /* Motion */
  --duration-fast: 140ms;
  --duration-base: 220ms;
  --duration-slow: 320ms;
  --duration-flip: 350ms;
  --ease-out: cubic-bezier(0.2, 0, 0, 1);
  --ease-flip: cubic-bezier(0.3, 0, 0.2, 1);

  /* Layout & z-index */
  --page-max: 1200px;
  --admin-max: 1320px;
  --nav-h: 64px;
  --bottom-tab-h: 56px;
  --z-sticky: 100; --z-nav: 200; --z-popover: 300; --z-modal: 400; --z-toast: 500; --z-skip: 600;

  --focus-width: 2px;
  --focus-offset: 2px;
  --touch-min: 44px;
}

/* Sáng */
:root, [data-theme="light"] {
  color-scheme: light;
  --canvas: #F1E8D8;
  --paper: #F7F1E3;
  --ink: #231A12;
  --ink-muted: #5A4A3A;
  --accent-tea: #7A4A16;
  --accent-tea-soft: #E9D3B4;
  --line: #D8C8AE;
  --glass-tint: 255 248 236;
  --glass-fallback: #EFE4D0;
  --glass-border: rgb(255 255 255 / 0.55);
  --glass-highlight: rgb(255 255 255 / 0.35);
  --glass-shadow: 0 10px 28px rgb(33 22 12 / 0.14);
  --scrim: rgb(24 16 8 / 0.45);
  --success-text: #2E6B3B;
  --danger-text: #A3261B;
  --warning-text: #7A4A16;
  --info-text: #2F5D7C;
  --highlight-wash: rgb(224 179 116 / 0.32);
  --focus-color: var(--accent-tea);
}

/* Tối theo hệ thống khi chưa có lựa chọn thủ công */
@media (prefers-color-scheme: dark) {
  :root:not([data-theme]) {
    color-scheme: dark;
    --canvas: #12100D;
    --paper: #1B1712;
    --ink: #EDE4D3;
    --ink-muted: #B9AB97;
    --accent-tea: #E0B374;
    --accent-tea-soft: #3A2F21;
    --line: #3A3228;
    --glass-tint: 28 24 19;
    --glass-alpha: 0.68;
    --glass-fallback: #241F19;
    --glass-border: rgb(255 240 220 / 0.16);
    --glass-highlight: rgb(255 244 225 / 0.08);
    --glass-shadow: 0 10px 28px rgb(0 0 0 / 0.36);
    --scrim: rgb(8 6 4 / 0.60);
    --success-text: #8FD19E;
    --danger-text: #FF9B8E;
    --warning-text: #E0B374;
    --info-text: #9CCBEA;
    --highlight-wash: rgb(224 179 116 / 0.22);
    --focus-color: var(--accent-tea);
  }
}

/* Tối ép thủ công */
[data-theme="dark"] {
  color-scheme: dark;
  --canvas: #12100D;
  --paper: #1B1712;
  --ink: #EDE4D3;
  --ink-muted: #B9AB97;
  --accent-tea: #E0B374;
  --accent-tea-soft: #3A2F21;
  --line: #3A3228;
  --glass-tint: 28 24 19;
  --glass-alpha: 0.68;
  --glass-fallback: #241F19;
  --glass-border: rgb(255 240 220 / 0.16);
  --glass-highlight: rgb(255 244 225 / 0.08);
  --glass-shadow: 0 10px 28px rgb(0 0 0 / 0.36);
  --scrim: rgb(8 6 4 / 0.60);
  --success-text: #8FD19E;
  --danger-text: #FF9B8E;
  --warning-text: #E0B374;
  --info-text: #9CCBEA;
  --highlight-wash: rgb(224 179 116 / 0.22);
  --focus-color: var(--accent-tea);
}
```

> Khối token tối lặp giữa media query và `[data-theme="dark"]` để đơn giản, dễ kiểm; khi triển khai có thể sinh tự động hoặc dùng `light-dark()` nếu trình duyệt đích hỗ trợ đầy đủ.

### 2.3 Typography

- **Font UI**: `Be Vietnam Pro` (self-host WOFF2, subset tiếng Việt + Latin, weight 400/500/600/700, `font-display: swap`). Dự phòng: `system-ui, "Segoe UI", Roboto, "Noto Sans", sans-serif`. Không dùng Inter làm mặc định.
- **Font thân bài đọc**: `Noto Serif` (self-host WOFF2, subset tiếng Việt + Latin, weight 400/600/700, italic 400 nếu có, `font-display: swap`). Dự phòng: `Georgia, "Times New Roman", serif`. Lý do: ngữ cảnh đọc Kinh/Truyện dài cần chất văn bản cổ điển, tách rõ với UI; không dùng Fraunces/Instrument Serif.
- **Kiểu chữ đọc** (tuỳ chọn người dùng trong thanh công cụ): "Có chân" (mặc định, `--font-reading`) và "Không chân" (`--font-ui`), lưu theo trình duyệt.
- **Cỡ chữ đọc** (A-/A+): 6 bước `16px → 18px (mặc định) → 20px → 22px → 26px → 30px`; mọi kích thước tiêu đề trong trang đọc dùng đơn vị `em` để co giãn theo cỡ chữ đọc.
- **Thang chữ UI**:

| Token | Cỡ / dòng | Dùng cho |
|---|---|---|
| `--text-xs` | 0.75rem / 1.4 | meta, helper, nhãn nhỏ |
| `--text-sm` | 0.875rem / 1.5 | phụ đề, bảng, mô tả ngắn |
| `--text-base` | 1rem / 1.6 | thân UI, input (tối thiểu 16px trên mobile) |
| `--text-lg` | 1.125rem / 1.55 | đoạn dẫn, tiêu đề thẻ |
| `--text-xl` | 1.25rem / 1.4 | tiêu đề khối nhỏ |
| `--text-2xl` | 1.5rem / 1.3 | H2 màn hình |
| `--text-3xl` | 1.875rem / 1.25 | H1 trang danh sách/trang con |
| `--text-4xl` | 2.25rem / 1.15 | H1 trang chủ (mobile: 2rem) |
| `--text-5xl` | 3rem / 1.1 | H1 trang chủ desktop (tối đa 2 dòng) |

- **Khối đầu đề trang đọc** (dùng `em` theo cỡ đọc):
  - Dòng nhỏ Bộ/Nhóm kinh hoặc "TIỂU BỘ KINH": `0.68em`, in hoa, `letter-spacing: 0.08em`, weight 600, màu `--ink-muted`.
  - Tên Kinh: `1.55em`, weight 700, line-height 1.25, màu `--ink`, căn giữa.
  - Tên Phẩm: `1.15em`, weight 600, line-height 1.35, màu `--ink`, căn giữa.
  - Nhãn số phẩm / Nhãn số kinh: `0.75em`, in hoa, `letter-spacing: 0.12em`, weight 600, màu `--ink-muted`, căn giữa.
  - Tiêu đề "TỤNG PHẨM I": `1.02em`, in hoa, `letter-spacing: 0.1em`, weight 600, căn giữa, cách trên/dưới `1.6em`.
  - Dải chạy chế độ Sách: `0.68em` (tối thiểu 11px), in hoa nhẹ hoặc chữ thường nhỏ, màu `--ink-muted`, một dòng, bên trái Tên Kinh hoặc Tên Phẩm, bên phải "Trang x/y".
- **Thân bài đọc**: `font-family: var(--font-reading)`, `font-size: var(--reader-size)`, `line-height: var(--reader-leading)` (1.76), căn trái, không thụt đầu dòng, `hyphens: none`, `overflow-wrap: break-word`, `max-inline-size: var(--reader-measure)`. Các Đoạn cách nhau `1em` theo cỡ chữ đọc.
- **Lời chú**: `font-family: var(--font-reading)`, `font-size: 1.5em` theo cỡ đọc (tối thiểu 24px), `line-height: 1.9`, căn giữa, `white-space: pre-wrap` (giữ nguyên xuống dòng), weight 500, màu `--ink`, `max-inline-size: 30em`, khoảng đệm trên/dưới `var(--space-6)`.

### 2.4 Spacing, layout & breakpoints

- Thang spacing 4px: 2, 4, 6, 8, 12, 16, 20, 24, 32, 40, 48, 64, 80px (token `--space-*`).
- Container: public tối đa `1200px` (padding ngang 20px mobile, 32px ≥768px, 48px ≥1280px); admin tối đa `1320px`.
- Breakpoints mobile-first: `480px` (điện thoại lớn), `640px`, `768px` (chuyển nav trên ↔ bottom tab, bảng admin ↔ card), `1024px` (desktop), `1280px` (rộng). Mọi lưới nhiều cột phải khai báo rõ cách gộp dưới `768px` (mặc định 1 cột, padding 20px).
- Vùng chạm tối thiểu `44×44px`; khoảng cách giữa các nút hành động tối thiểu `8px`; input `font-size` tối thiểu `16px` trên mobile để tránh tự phóng to của iOS.
- Chiều cao khung chế độ Sách dùng `100svh` (không dùng `100dvh`/`100vh`) trừ hao thanh trên; không dùng `h-screen` cho hero.

### 2.5 Bề mặt kính, viền, bóng & hiệu năng

- **Bề mặt kính mặc định** (không phụ thuộc blur): nền `--glass-fallback`, viền `1px solid var(--glass-border)`, bo góc đặt **ngay trên phần tử kính**, bóng `--glass-shadow`, lớp highlight gradient phía trên bằng `::before` (`--glass-highlight` mờ dần đến 42%).
- **Bật blur có điều kiện**: trong `@supports ((backdrop-filter: blur(1px)) or (-webkit-backdrop-filter: blur(1px)))` và không bị người dùng tắt: nền `rgb(var(--glass-tint) / var(--glass-alpha))`, `backdrop-filter` + `-webkit-backdrop-filter: blur(var(--blur-glass)) saturate(var(--saturate-glass))`.
- **Tắt blur**: khi `prefers-reduced-transparency: reduce` hoặc `<html data-reduced-transparency="true">`: quay về nền `--glass-fallback`, bỏ `backdrop-filter`.
- **Ngân sách kính**: tối đa 3–4 khối kính lớn cùng lúc trên màn hình; `--blur-glass-strong` (20px) chỉ dùng cho tối đa 1 khối lớn (hero panel/modal); không kính lồng kính; không kính sau chữ thân bài; không kính trên vùng đang lật 3D.
- **Cấm kỹ thuật**: không animate `backdrop-filter`; không đặt `opacity < 1`, `filter`, `mask`, `clip-path`, `will-change` lên tổ tiên của khối kính (tránh backdrop root làm mất blur); không bọc khối kính trong `overflow: hidden` của cha để cắt bo góc; `border-radius` trên chính phần tử kính.
- **Render ngoài khung lật 3D**: thanh trên, bottom tab, modal, bottom sheet, nút nổi, bong bóng thao tác Đoạn dùng portal hoặc nằm ngoài cây biến đổi 3D; `backdrop-filter` tạo containing block cho hậu duệ fixed/absolute nên không đặt chúng bên trong khối kính.
- **Bóng**: luôn tint theo nền (nâu ấm khi sáng, đen mềm khi tối); không bóng đen thuần trên nền sáng.

### 2.6 Motion

| Token | Giá trị | Dùng cho |
|---|---|---|
| `--duration-fast` | 140ms | hover, nhấn nút, đổi trạng thái nhỏ |
| `--duration-base` | 220ms | mở/đóng popover, toast, bottom sheet |
| `--duration-slow` | 320ms | modal, chuyển nội dung lớn |
| `--duration-flip` | 350ms | lật trang 3D chế độ Sách (ADR 0004) |
| `--ease-out` | `cubic-bezier(0.2, 0, 0, 1)` | vào/ra UI |
| `--ease-flip` | `cubic-bezier(0.3, 0, 0.2, 1)` | lật trang |

- Chỉ animate `transform` và `opacity`; không animate `top/left/width/height`; `will-change: transform` chỉ gắn tạm trên lớp đang lật rồi gỡ sau `transitionend`.
- Không animation vòng lặp vô hạn, không parallax, không cuộn ngang tự động.
- `prefers-reduced-motion: reduce`: lật trang tức thì hoặc trượt nhẹ (không 3D), bỏ hiệu ứng vào của modal/toast (dùng hiện tức thì hoặc 0.01ms), giữ nguyên phản hồi trạng thái bằng màu/viền/nội dung; xử lý cả CSS và `matchMedia` trong JavaScript.
- Thiết bị yếu/không hỗ trợ 3D: JS phát hiện và chuyển sang lật tức thì/trượt nhẹ (ngưỡng cụ thể chốt trong `/speckit.plan`).

### 2.7 Theme & chống nhấp nháy

- Mặc định theo hệ thống; công tắc 3 lựa chọn "Sáng / Tối / Theo hệ thống" (segmented control) ở trang Hồ sơ và menu người dùng; lưu khóa `sutraapp-theme` (`light`/`dark`, xoá khi "Theo hệ thống").
- Chống FOUC: script inline nhỏ trong `<head>` đọc `localStorage` và đặt `data-theme` trước lần vẽ đầu; `<html lang="vi" suppressHydrationWarning>`; `<meta name="color-scheme" content="light dark">`. Không đặt sẵn `data-theme="light"` để không mất chế độ theo hệ thống.
- Công tắc "Giảm trong suốt" thủ công trong phần "Giao diện" (Hồ sơ và menu nhanh trên thanh công cụ đọc), lưu `sutraapp-reduced-transparency = "true" | "false"`, đặt `data-reduced-transparency="true"` trên `<html>`; mặc định tuân theo `prefers-reduced-transparency` khi trình duyệt hỗ trợ.

### 2.8 Font tiếng Việt self-host & phân trang

- File WOFF2 self-host, subset tiếng Việt + ASCII + dấu câu (một file/subset đủ dùng, tránh nhiều subset vì `preload` bỏ qua `unicode-range`); khai báo `@font-face` với `font-display: swap` cho cả UI và thân bài; fallback font hệ thống có điều chỉnh metric nếu có thể.
- Chế độ Sách chỉ bật sau khi `document.fonts.ready`; đo lại khi font thay đổi (`document.fonts.onloadingdone`) và giữ Đoạn đầu tiên đang xem.
- Không dùng font hệ thống thay thế làm lựa chọn duy nhất; không tải font từ Google Fonts CDN.

---

## 3. Bộ component

Quy ước chung: mọi component dùng CSS Modules + token; trạng thái tương tác đủ `default / hover / active / focus-visible / disabled / loading / error`; vùng chạm ≥ 44px; nhãn tiếng Việt; icon Lucide 16/20/24px, stroke 1.75.

### 3.1 Nút (Button)

- **Primary**: nền `--accent-tea`, chữ `--paper` (sáng) / chữ `--ink` trên nền `--accent-tea` (tối); cao 44px, padding ngang 20px, bo `--radius-md` (12px), font UI 600; active `translateY(1px)` + giảm nhẹ độ sáng; loading thay chữ bằng spinner nhỏ + giữ nguyên nhãn cho screen reader; disabled dùng nền `--line`, chữ `--ink-muted`.
- **Secondary**: nền `--glass-fallback`, viền 1px `--glass-border`, chữ `--ink`; hover nền sáng hơn/tối hơn 1 bậc; dùng cho hành động phụ ("Xem trước", "Đặt lại").
- **Ghost / text**: không nền, chữ `--accent-tea` hoặc `--ink-muted`, hover nền `--accent-tea-soft`; dùng cho hành động nhẹ, liên kết trong bảng.
- **Danger**: chữ/nền theo `--danger-text`; chỉ dùng cho xoá mềm, khoá tài khoản, đặt lại; luôn có hộp thoại xác nhận khi phá huỷ.
- **Icon button**: 44×44px, bo 12px, icon 20px; luôn có `aria-label`; trạng thái đang bật (ví dụ Ưa thích, Highlight) đổi sang `--accent-tea` + `aria-pressed="true"`.
- **Nút chính không bao giờ xuống 2 dòng ở desktop**; nhãn CTA chính tối đa 3 từ. Không lặp hai CTA cùng ý định trên một màn hình.

### 3.2 Input, Textarea, Select, Checkbox, Segmented control

- **Field**: nhãn nằm **trên** input (không dùng placeholder thay nhãn), helper dưới nhãn hoặc dưới input, lỗi dưới input màu `--danger-text` kèm icon cảnh báo; `aria-describedby` trỏ tới helper/lỗi; `aria-invalid` khi lỗi.
- **Input/Textarea**: nền `--paper` hoặc nền đục gần trắng trong form kính, viền 1px `--line`, bo 12px, cao 44px (textarea tự do), chữ 16px, màu `--ink`, placeholder `--ink-muted` đủ tương phản; focus viền `--accent-tea` 2px + ring ngoài 2px offset.
- **Select**: cùng kích thước input, icon chevron Lucide bên phải; menu chọn dùng bề mặt đục `--glass-fallback` (không blur) để chữ luôn rõ.
- **Checkbox/Radio**: ô 20px, vùng chạm 44px, trạng thái chọn dùng icon check Lucide + màu `--accent-tea`; không dựa vào màu đơn thuần.
- **Segmented control**: dùng cho bộ lọc ít lựa chọn (Hệ phái: Tất cả / Đại thừa / Nam tông; Loại chú; Thư viện Kinh/Truyện/Thần chú trên mobile; Sáng/Tối/Hệ thống; Cuộn/Sách). Nền `--glass-fallback`, bo full, mục đang chọn nền `--paper` + chữ `--accent-tea`, có `aria-pressed`/`role="tablist"` phù hợp.
- **Bộ đếm ký tự** (textarea admin): dạng `120/20.000` bên phải dưới field, màu `--ink-muted`, chuyển `--danger-text` khi vượt giới hạn.

### 3.3 Thẻ kính (Glass card)

- Dùng cho khối "Câu kinh mỗi ngày" ở hero, thẻ Lịch tụng trong Hôm nay, thẻ Thần chú, modal, bottom sheet, thanh công cụ nổi, panel đăng nhập.
- Cấu trúc: nền gần đục + viền mảnh + highlight trên + bóng mềm; padding `var(--space-6)` desktop, `var(--space-4)` mobile; bo `--radius-lg` (20px).
- **Không** dùng thẻ kính cho danh sách dài (dùng hàng có đường phân cách mảnh), không lồng thẻ kính trong thẻ kính, không đặt thẻ kính sau chữ thân bài đọc.
- Thẻ có thể tương tác (Thần chú, Truyện featured): hover nâng nhẹ `translateY(-2px)` + bóng tăng nhẹ; focus-visible ring; toàn bộ thẻ là một liên kết duy nhất khi phù hợp (không lồng nút bên trong liên kết).

### 3.4 Badge / nhãn phân loại

- Hình chữ nhật bo `--radius-sm` (8px), nền `--accent-tea-soft` (hoặc nền giấy có viền), chữ `--ink`/`--accent-tea` 12px weight 600, cao 24px, padding ngang 8px. Không dùng pill tràn lan.
- Dùng cho: **Loại chú** (Thần chú, Đà-la-ni, Chân ngôn), **Trạng thái** (Nháp, Xuất bản, Lưu trữ, "không còn công khai"), **Hệ phái**, **Chủ đề** (Truyện), **Tag** (Kinh/Thần chú). Trạng thái luôn có chữ; có thể kèm icon 14px; không có chấm màu trang trí.
- Badge không thay thế tiêu đề; tối đa 2–3 nhãn cạnh một tiêu đề để tránh "badge spam".

### 3.5 Modal & Bottom sheet

- **Desktop**: modal giữa màn hình, rộng tối đa 520px (form ngắn) hoặc 720px (xác nhận import/preview), nền kính (hoặc nền đục khi Giảm trong suốt), bo 20px, scrim `--scrim`; tiêu đề + nút đóng icon X góc phải; hành động chính bên phải dưới cùng (primary), phụ bên trái (secondary); focus trap, Esc đóng, trả focus về phần tử mở.
- **Mobile (<768px)**: bottom sheet trượt từ đáy, bo trên 20px, kéo tay nắm nhỏ, tối đa 90svh, cuộn bên trong; an toàn vùng `env(safe-area-inset-bottom)`.
- Dùng cho: xác nhận xoá mềm/khoá tài khoản, tạo Tủ kinh, chọn Tủ kinh, tạo/sửa Lịch tụng, bộ lọc mobile, đổi mục con (bảng chọn mục con nhanh), cài đặt đọc mobile.
- Chuyển động 220–320ms `--ease-out`; reduced-motion hiện tức thì.

### 3.6 Toast

- Góc dưới phải desktop / trên bottom tab mobile; nền đục `--glass-fallback` (không phụ thuộc blur), viền mảnh, bo 12px, icon trạng thái + chữ; tự ẩn sau 4–5 giây, có nút đóng; `role="status"` / `aria-live="polite"` cho thông báo thường, `role="alert"` cho lỗi.
- Dùng cho phản hồi ngắn (đã lưu, đã sao chép trích dẫn, đã thêm vào Tủ kinh). Không dùng toast cho lỗi form (lỗi nằm cạnh field) hay thông báo cần người dùng quyết định (dùng modal/banner).

### 3.7 Thanh công cụ đọc (Reader toolbar)

- **Desktop**: thanh kính trên cùng cao 56px, sticky, chứa: nút quay lại, Tên Kinh (rút gọn, tối đa 1 dòng), nút chọn Phẩm/Tụng phẩm (mở popover danh sách mục con), chỉ báo tiến độ dạng "Phẩm 2/28" hoặc "Trang 3/…" (theo chế độ), segmented Cuộn/Sách, nút A-/A+, nút kiểu chữ, nút Sáng/Tối, Ưa thích, Tủ kinh, Lịch tụng, menu "…" (Giảm trong suốt, thông tin Đoạn? không).
- **Mobile**: thanh trên gọn (quay lại, tên rút gọn, nút "…" mở bottom sheet chứa danh sách mục con + hành động); thanh công cụ kính nổi dưới đáy (dock) gồm 4 điều khiển chính: Mục con, Cuộn/Sách, Cỡ chữ (mở panel A-/A+, kiểu chữ), Hành động (Ưa thích/Tủ kinh/Lịch tụng). Dock nằm ngoài khung lật 3D, không che chữ nhờ padding dưới cột đọc.
- Nút đang bật có `aria-pressed`; popover/panel đóng bằng Esc hoặc chạm ra ngoài.

### 3.8 Bong bóng thao tác Đoạn (Đoạn action bubble)

- Desktop: popover kính nhỏ (rộng ~220px) neo trên/dưới Đoạn được nhấn, mũi tên nhỏ chỉ vào Đoạn; render qua portal ngoài khung 3D; gồm: **Highlight** (toggle, có trạng thái bật), **Ghi chú** (mở ô nhập/xem ghi chú ngay trong popover hoặc bottom sheet trên mobile), **Sao chép trích dẫn**.
- Mobile: bottom sheet nhỏ thay cho popover để không bị cắt mép; cùng 3 hành động, nút đóng rõ ràng.
- Phân biệt tap Đoạn với vuốt/kéo lật trang: chỉ mở bong bóng khi không kéo quá ngưỡng; bong bóng không chặn cử chỉ lật khi đã đóng; Esc đóng và trả focus.
- Khi Đoạn mồ côi: không có bong bóng thao tác trên nội dung (Đoạn không còn); thẻ Highlight/Ghi chú mồ côi hiển thị nhãn "đoạn không còn trong nội dung" + nút xoá thủ công.

### 3.9 Cây Nhóm kinh (KinhLibraryTree)

- Dùng trong Thư viện Kinh (Bộ Nam tông — Kinh rời) và popover chọn mục con ở trình đọc (ở trình đọc có thể chỉ hiển thị mục con của Kinh hiện tại).
- Nút nhóm: hàng 44px, icon chevron Lucide xoay khi mở, tên Nhóm kinh, đếm số Kinh trong nhánh (chữ nhỏ `--ink-muted`), thụt lề 16px mỗi cấp; trạng thái mở/đóng có `aria-expanded`.
- Lá Kinh: hiển thị **Nhãn số kinh** (nếu có) + **Tên Kinh**, liên kết tới `/kinh/{slug}`; hàng đang đọc có nền `--accent-tea-soft` + viền trái 2px `--accent-tea`.
- Mobile: cùng cây, toàn bộ chiều ngang, không cần cột phụ; nhóm mặc định mở cấp 1, các cấp sâu đóng để gọn.
- Không dùng màu duy nhất để phân biệt cấp; dùng thụt lề + chevron + chữ.

### 3.10 Bảng Admin (Data table)

- Khung nền đục (`--paper` sáng / nền tối tương ứng), không dùng kính cho hàng bảng; tiêu đề cột 13px weight 600 màu `--ink-muted`, viền dưới `--line` 1px (không kẻ cả trên lẫn dưới mỗi hàng); hàng cao tối thiểu 52px, hover `--accent-tea-soft` nhạt; cột hành động dùng icon button (Sửa, Xem trước, Xoá mềm) có tooltip/aria-label.
- Cột điển hình: ảnh bìa nhỏ (48×32, 16:9), Tên, phân loại (Hệ phái/Bộ hoặc Chủ đề/Loại chú), Trạng thái (badge), Thứ tự, Cập nhật, Hành động.
- Thanh công cụ bảng: ô tìm kiếm, bộ lọc (select/segmented), nút "Thêm mới" primary; phân trang dưới bảng (20 mục/trang, nút Trước/Sau + "Trang x/y").
- Mobile (<768px): bảng chuyển thành danh sách thẻ hàng (mỗi hàng là một khối có tiêu đề, meta, badge trạng thái, nút hành động), không cuộn ngang; hoặc cuộn ngang có chỉ báo chỉ khi bảng so sánh nhiều cột ở màn hình rất nhỏ (ưu tiên card).

### 3.11 Phân trang (Pagination)

- Dùng cho Thư viện, Tìm kiếm (từng nhóm hoặc "Xem thêm" nếu phù hợp), danh sách Admin, Người dùng; mặc định 20 mục/trang; tham số trang rõ ràng trên URL.
- Kiểu: nút Trước / các số trang rút gọn (1 … 4 5 6 … 12) / Sau; trang hiện tại `aria-current="page"`, nền `--accent-tea-soft`, chữ `--accent-tea`; nút disabled khi ở đầu/cuối. Mobile rút gọn còn "Trang x/y" + Trước/Sau.

### 3.12 Trạng thái rỗng, tải, lỗi

- **Skeleton**: khối chữ nhật bo 8px màu `--line` nhạt (không shimmer lặp vô hạn; nếu có shimmer phải tôn trọng reduced-motion và chỉ chạy 1–2 nhịp hoặc tĩnh), đúng kích thước hàng/thẻ thật để tránh nhảy layout.
- **Empty state**: icon Lucide 24px màu `--ink-muted`, tiêu đề ngắn, một câu giải thích, một CTA chính (ví dụ "Khám phá thư viện", "Tạo tủ đầu tiên", "Tạo Lịch tụng"); không minh hoạ tự vẽ.
- **Error state**: khung viền `--danger-text` nhạt (hoặc nền giấy có icon cảnh báo), tiêu đề ngắn, câu giải thích tiếng Việt, nút "Thử lại"; với tìm kiếm dùng đúng câu ở §1.3 và vẫn giữ liên kết đọc.
- **Loading inline**: nút có spinner nhỏ; không dùng spinner toàn trang cho thao tác cục bộ.

### 3.13 Thành phần đặc thù khác

- **Bộ đếm Thần chú trong Hôm nay**: số lớn `--font-ui` 2rem weight 700 (`42/108`), nhãn "Mục tiêu 108 lần", nút "+1" primary lớn (cao 48–56px, rộng tối thiểu 120px), nút phụ "Đánh dấu đã tụng xong", nút text "Đặt lại"; khi Hoàn thành hiện badge "Hoàn thành" màu `--success-text` kèm icon check, "+1" vẫn bấm được để vượt Mục tiêu; không dùng vòng tròn progress nhiều màu.
- **Bộ đếm nhanh Thần chú** (trang Thần chú): cùng kiểu nhưng helper ghi rõ không lưu; không có nút "Đánh dấu đã tụng xong"/Mục tiêu áp dụng; chỉ +1 và Đặt lại.
- **Upload ảnh bìa**: vùng kéo thả 16:9 viền nét đứt `--line`, nút "Chọn ảnh" secondary, preview 16:9, helper "JPEG, PNG hoặc WebP, tối đa 5 MB. Ảnh được cắt giữa theo tỉ lệ 16:9."; lỗi định dạng/dung lượng màu `--danger-text`; khi không có ảnh hiển thị ảnh mặc định theo Bộ/Chủ đề/Loại chú.
- **Tag picker**: ô chọn nhiều Tag có tìm kiếm + nút "+ Tạo Tag mới"; Tag đã chọn hiển thị dạng nhãn 8px có nút x; không dùng quá 5 nhãn trên một hàng nếu dài, cho phép xuống dòng.
- **Thanh tiến độ đọc (admin/import)**: chỉ dùng thanh mảnh 4px không nền đậm hoặc chỉ số "Đang xử lý 3/10"; không dùng progress bar trang trí.

---

## 4. Bố cục & trạng thái từng màn hình

Quy ước chung: mọi màn hình có **skip link** "Bỏ qua tới nội dung chính"; vùng `<main id="main">`; thông báo lỗi form inline; nút quay lại ở trang con; `prefers-reduced-motion` và "Giảm trong suốt" áp dụng toàn cục.

### 4.1 Khung điều hướng chung

- **Desktop (≥768px)**: thanh trên kính cao 64px, sticky, container 1200px; bên trái logo chữ "SutraApp" (font UI 700, chữ thường/viết hoa nhẹ, không icon tự vẽ) + nav chính một dòng: "Trang chủ", "Kinh", "Truyện", "Thần chú", "Tìm kiếm". Bên phải: nếu Khách → nút "Đăng nhập" (ghost) + "Tạo tài khoản" (primary); nếu Người dùng → "Hôm nay", "Tủ kinh", nút Ưa thích (icon trái tim? icon heart/bookmark Lucide có aria-label), menu avatar (Hồ sơ, Cài đặt giao diện, Đăng xuất). Nếu Admin → thêm liên kết "Quản trị".
- **Mobile (<768px)**: thanh trên gọn 56px (logo, tìm kiếm icon, avatar/đăng nhập); **bottom tab kính nổi** cách đáy 12px + safe-area, 4 mục cho Khách (Trang chủ, Thư viện, Tìm kiếm, Đăng nhập) và 5 mục cho Người dùng (Trang chủ, Thư viện, Hôm nay, Tủ kinh, Tôi). Mục đang active có icon + chữ màu `--accent-tea` + nền `--accent-tea-soft`; vùng chạm 56px. "Thư viện" mở trang có segmented control "Kinh / Truyện / Thần chú".
- **Bố cục nhiều cột**: mobile luôn 1 cột, padding 20px; ≥768px mới mở cột phụ.
- **Nền canvas**: `--canvas` ấm nhạt, có thể có một lớp radial "ánh trà" rất nhạt ở góc trên trang chủ (không ở trang đọc/admin), không animation.

### 4.2 Trang chủ (`/`)

- **Hero bất đối xứng 7/5**, nằm gọn trong viewport đầu (không padding top quá 96px), tối đa 4 phần tử chữ:
  1. Headline (font UI 700, `--text-4xl` → `--text-5xl`, tối đa 2 dòng): "Đọc Kinh. Tụng chú. Giữ một ngày an tịnh." (có thể thay bằng câu ngắn tương đương khi viết nội dung).
  2. Subtext ≤ 20 từ: "Không gian đọc Kinh điển, Thần chú và Truyện Phật giáo tiếng Việt, kèm Tủ kinh và Lịch tụng riêng."
  3. CTA: primary "Bắt đầu đọc" → `/kinh`; secondary "Tìm kiếm" → `/tim-kiem`.
  4. Không eyebrow, không tagline dưới CTA, không logo wall, không version label.
- **Cột phải (5/12)**: thẻ kính lớn "Câu kinh mỗi ngày" chứa Đoạn trích (font đọc, 1.25rem, tối đa ~4 dòng), dòng nguồn "Kinh {tên} • {Phẩm}" và liên kết "Đọc tiếp" → đúng Đoạn; nếu chưa có nội dung thì ẩn cả khối (hero vẫn cân bằng bằng nền giấy/ánh trà nhẹ, không để lỗ trống cảm giác lỗi).
- **Các khối dưới hero** (mỗi khối một họ bố cục khác nhau, không lặp 3 thẻ bằng nhau; tối đa 1 eyebrow trên toàn trang, tốt nhất không dùng eyebrow):
  1. **Các Bộ**: danh sách dạng chỉ mục 2 cột (desktop) hiển thị tên Bộ, Hệ phái, số Kinh; hàng có đường phân cách mảnh, hover `--accent-tea-soft`; mobile 1 cột. Ẩn Bộ không có Kinh Xuất bản.
  2. **Kinh mới Xuất bản**: danh sách biên tập 2 cột lệch (1 Kinh nổi bật với ảnh bìa 16:9 + 4–5 Kinh dạng hàng bên cạnh); mỗi hàng: thumbnail 56×32 bo 8px, Tên Kinh, meta Hệ phái/Bộ, mũi tên nhẹ; mobile: 1 cột danh sách hàng.
  3. **Truyện mới**: lưới bento 2 cột không đều (1 truyện lớn trái; 2 truyện xếp dọc phải), ảnh bìa 16:9 (ảnh mặc định nếu thiếu), Chủ đề, Tên; mobile 1 cột.
  4. **Thần chú**: dải 3 thẻ ngang cuộn snap trên mobile / 3 cột trên desktop nhưng nội dung khác biệt (Tên, badge Loại chú, 1–2 dòng Lời chú căn giữa, "Số lần gợi ý: …"); dùng thẻ kính nhẹ hoặc thẻ giấy; không lặp lại kiểu thẻ Truyện.
  5. **Lời mời tạo tài khoản** (ẩn khi đã đăng nhập): dải toàn chiều rộng nền `--accent-tea-soft`/kính nhạt, headline ngắn + một câu lợi ích (Tủ kinh, Lịch tụng, Highlight) + primary "Tạo tài khoản".
- **Trạng thái**: loading skeleton cho từng khối (hero giữ nguyên headline/subtext tĩnh); khối rỗng (không có Bộ/Kinh/Truyện/Thần chú) hiển thị tiêu đề + câu "Nội dung đang được cập nhật." (không hiện thẻ rỗng lẻ loi); Câu kinh ẩn khi trống; lỗi tải một khối không làm hỏng các khối khác (khối lỗi có nút "Thử lại").
- **SEO/OG**: ảnh OG mặc định của trang chủ dùng nền giấy ấm + tên SutraApp + câu giới thiệu ngắn, không chữ nhỏ li ti.

### 4.3 Thư viện Kinh (`/kinh`, `/bo/{slug}`)

- **Header mục**: H1 "Thư viện Kinh" (`--text-3xl`), một câu mô tả ngắn ≤ 20 từ; KHÔNG dùng split-header (headline trái + đoạn giải thích nhỏ bên phải).
- **Bộ lọc & bố cục**:
  - Desktop: cột trái 240px sticky (không kính hoặc kính nhẹ) gồm segmented Hệ phái ("Tất cả / Đại thừa / Nam tông"), danh sách Tag dạng checkbox/nút lọc (không pill tràn lan), nút "Xoá bộ lọc"; cột phải danh sách Bộ và Kinh.
  - Mobile: nút "Bộ lọc" mở bottom sheet chứa cùng bộ lọc; active filter hiển thị thành dòng chữ "Đang lọc: Nam tông, Bát Nhã ×" có thể bỏ.
  - Với **Bộ Đại thừa và Bộ Tiểu Bộ**: mỗi Bộ là một nhóm có tiêu đề Bộ + mô tả ngắn (nếu có), danh sách Kinh dạng hàng: ảnh bìa 64×36 (16:9, bo 8px), Tên Kinh, meta (số Phẩm, Tag), mũi tên; nhóm có thể thu gọn/mở.
  - Với **Bộ Nam tông — Kinh rời**: hiển thị **cây Nhóm kinh** (component §3.9): các Nhóm kinh lồng cấp thu gọn/mở; dưới nhóm lá là danh sách Kinh với **Nhãn số kinh + Tên Kinh** đúng thứ tự; không trộn Kinh với nhóm khác Bộ. Nếu Bộ có cả cây rỗng (chưa có Nhóm kinh) thì hiển thị danh sách Kinh trực tiếp dưới Bộ.
- **Trạng thái**: loading skeleton cây/hàng; rỗng "Chưa có Kinh nào trong Bộ này." hoặc "Không có Kinh phù hợp bộ lọc." + nút "Xoá bộ lọc"; lỗi tải: khung lỗi + "Thử lại"; không hiển thị Bộ/Kinh Nháp/Lưu trữ; lỗi phân trang giữ danh sách đã tải và nút thử lại.
- **Chuyển trang**: phân trang 20 mục/trang (component §3.11) ở cuối danh sách Bộ/Kinh; cây Nhóm kinh tải đủ theo Bộ, thu gọn/mở tại chỗ.

### 4.4 Thư viện Truyện (`/truyen`)

- H1 "Thư viện Truyện"; bộ lọc Chủ đề dạng select/dropdown (hoặc segmented nếu ít Chủ đề) + nút xoá lọc; không dùng Tag.
- Bố cục khác họ với Thư viện Kinh: **tạp chí**: 1 Truyện nổi bật lớn bên trái (ảnh bìa 16:9, tiêu đề lớn, tóm tắt 2 dòng, Chủ đề) + danh sách Truyện còn lại dạng hàng 2 cột bên phải (desktop) hoặc lưới 2 cột card ảnh trên chữ dưới (tablet), mobile 1 cột.
- Thẻ Truyện: ảnh bìa 16:9 (ảnh mặc định theo Chủ đề nếu thiếu), Tên truyện, badge Chủ đề, Nguồn/trích dẫn (nếu có) ở dòng nhỏ; toàn thẻ là liên kết `/truyen/{slug}`.
- Trạng thái rỗng/lỗi/loading như §4.3; phân trang 20 mục/trang.

### 4.5 Danh sách Thần chú (`/than-chu`)

- H1 "Thần chú"; bộ lọc Tag + Loại chú (segmented "Tất cả / Thần chú / Đà-la-ni / Chân ngôn") mobile gọn trong bottom sheet.
- Bố cục: danh sách thẻ dạng 2 cột lệch hoặc 3 cột với nội dung đặc thù: Tên Thần chú (font đọc 1.2rem), badge Loại chú, 2 dòng Lời chú căn giữa (rút gọn, không cắt giữa dòng nếu có thể), "Số lần gợi ý: …", liên kết "Xem Thần chú"; một thẻ có thể có nền giấy sáng thay vì kính để đa dạng vật liệu (không quá 2–3 thẻ kính trên màn hình cùng lúc).
- Không hiển thị Thần chú Nháp/Lưu trữ; trạng thái rỗng/lỗi/loading; phân trang 20 mục/trang.

### 4.6 Tìm kiếm (`/tim-kiem`)

- H1 "Tìm kiếm"; ô tìm kiếm lớn dạng kính/pill bo full (cao 52px, icon Lucide search bên trái, nút xoá từ khoá khi có chữ, nút "Tìm" primary hoặc submit bằng Enter), placeholder "Nhập tên Kinh, câu kinh hoặc từ khoá...".
- Hàng bộ lọc dưới ô tìm kiếm: Hệ phái (chỉ ảnh hưởng nhóm Kinh), Tag, Chủ đề, Loại chú; desktop hiển thị dạng select/dropdown gọn, mobile mở bottom sheet "Bộ lọc"; active filter hiện dòng chữ có nút x.
- **Trạng thái trước khi tìm**: lời nhắc ngắn + gợi ý từ khoá mẫu (liên kết text, không pill spam). **Không có kết quả**: "Không tìm thấy nội dung phù hợp." + gợi ý kiểm tra chính tả/bỏ bộ lọc + nút "Xoá bộ lọc".
- **Kết quả**: gom 3 nhóm theo thứ tự Kinh, Truyện, Thần chú; mỗi nhóm có tiêu đề nhóm + số kết quả; mỗi kết quả là hàng: tiêu đề (liên kết mở đúng Đoạn nếu là Kinh/Truyện), dòng ngữ cảnh (với Kinh Nam tông — Kinh rời: `Bộ • Nhóm kinh • Nhãn số kinh • Phẩm/Tụng phẩm`; với Kinh Đại thừa/Tiểu Bộ: `Tên Kinh • Tên Phẩm • Nhãn số phẩm`), trích đoạn tô đậm (dùng `<mark>` nền `--accent-tea-soft`/highlight, chữ `--ink`), có phân trang hoặc "Xem thêm" theo nhóm.
- **Loading**: skeleton 3–5 hàng mỗi nhóm; giữ kết quả cũ mờ nhẹ khi đang tải lại (nếu có).
- **Lỗi tìm kiếm**: thay vùng kết quả bằng khung lỗi thân thiện đúng câu microcopy §1.3 + nút "Thử lại"; không ẩn thanh nav hay liên kết đọc; phần đọc vẫn hoạt động.
- Mobile: kết quả 1 cột, trích đoạn tối đa 3 dòng, bộ lọc trong bottom sheet.

### 4.7 Trang đọc Kinh (`/kinh/{slug}`, `/kinh/{slug}/{muc-slug}`)

**Khung chung**
- Nền canvas ấm; giữa là "tờ giấy" `--paper` đục hoàn toàn: desktop rộng tối đa `calc(var(--reader-measure) + 2 * 48px)` bo `--radius-xl` (28px), padding 56px 48px, bóng mềm; mobile full-bleed không bo, padding 24px 20px + khoảng đệm dưới cho dock.
- Thanh công cụ đọc (component §3.7) nằm trên; không đặt bất kỳ khối kính nào sau chữ.
- **Khối đầu đề 3 mẫu** (đầu mỗi mục con/Phẩm/Tụng phẩm, render bằng code, căn giữa, dùng `em` theo cỡ đọc):
  1. **Đại thừa**: Tên Kinh (lớn, 700) → Tên Phẩm (600) → Nhãn số phẩm (in hoa nhỏ, giãn chữ) → đường nhấn ngắn 24px màu `--accent-tea` (trang trí tối giản, không bắt buộc nếu cần tiết chế) → thân bài.
  2. **Nam tông — Kinh rời**: dòng nhỏ in hoa `BỘ • TÊN CÁC NHÓM KINH TỔ TIÊN` (chỉ tên Bộ nếu trực tiếp) → Tên Kinh (lớn) → `KINH SỐ 10` (nhãn số kinh, in hoa nhỏ) → nội dung; nếu Kinh có Tụng phẩm: mỗi Tụng phẩm mở đầu bằng tiêu đề `TỤNG PHẨM I` (căn giữa, 600, có khoảng cách trên/dưới), không lặp lại khối 3 dòng; nếu không có Tụng phẩm: thân bài đi liền sau khối đầu đề (mục Toàn văn ẩn nhãn).
  3. **Nam tông — Tiểu Bộ**: dòng nhỏ "TIỂU BỘ KINH" → Tên Kinh → Tên Phẩm → Nhãn số phẩm → thân bài.
- **Thân bài**: các Đoạn font đọc, căn trái, không thụt đầu dòng, khoảng cách Đoạn `1em`, Markdown nhẹ (đậm/nghiêng/trích dẫn) được render bằng token; Đoạn có `id="doan-<id>"`, `data-doan-id`; Đoạn mục tiêu từ hash có hiệu ứng nhấn nhẹ (nền `--highlight-wash` chuyển mờ dần 1.2s; tắt khi reduced-motion).
- **Chế độ Cuộn**: toàn bộ nội dung mục con chảy dọc; dải chạy không hiển thị; nút đọc xong ở cuối mục con; sau nút có liên kết "Mục con tiếp theo" / "Quay lại mục trước" (hoặc điều hướng tự nhiên).
- **Chế độ Sách**:
  - Mobile: 1 trang giấy chiếm khung `100svh` trừ thanh trên; desktop: 2 trang giấy mở như sách (gáy giữa có bóng mờ nhẹ), trang đầu tiên của mục con nằm bên phải và trang trái là trang lót trống (nền giấy hơi tối/không chữ).
  - Mỗi trang chứa trọn các Đoạn; nếu một Đoạn dài hơn một trang, phần tiếp theo sang trang sau nhưng vẫn là cùng một Đoạn (neo Highlight/Ghi chú theo toàn Đoạn). Không bao giờ tách Đoạn ngắn giữa hai trang.
  - Dải chạy mảnh đầu trang (từ trang thứ 2 của mục con): trái là Tên Phẩm hoặc Tên Kinh, phải là "Trang x/y" tương đối; màu `--ink-muted`, không đè lên khối đầu đề trang đầu.
  - Lật trang: 3D ~350ms từ mép phải sang trái (và ngược lại); không âm thanh; cử chỉ vuốt ngang, kéo mép, nhấn nút mũi tên kính đặt hai bên (desktop) hoặc vùng mép, phím ← → / Space; `prefers-reduced-motion` hoặc máy yếu → chuyển trang tức thì/trượt nhẹ.
  - Khung kính (thanh trên, dock, nút lật, bong bóng) render **ngoài** khối lật 3D; khi đang lật không hiển thị thêm khối kính mới.
  - Chuyển hết trang cuối Phẩm/Tụng phẩm tự nối sang trang đầu mục con kế (và lùi về trước khi có), URL đổi theo mục con; hết Kinh chỉ có Toàn văn thì dừng, hiện liên kết "Kinh kế tiếp" (nếu có) dạng nút secondary, không tự chuyển.
  - Cuối mục con: nút thủ công "Đã đọc xong Phẩm" / "Đã đọc xong Tụng phẩm" / "Đã đọc xong Kinh"; sau khi bấm đổi trạng thái đã đọc (icon check, chữ "Đã đọc xong") + ghi nhận mốc; lật tới trang cuối không tự đánh dấu.
- **Tương tác Đoạn**: nhấn Đoạn mở bong bóng/bottom sheet §3.8 với Highlight (toggle), Ghi chú (ô nhập 1 ghi chú/Đoạn; lưu xong toast "Đã lưu ghi chú"; hiển thị ghi chú hiện có khi mở lại), Sao chép trích dẫn (copy nội dung Đoạn, toast "Đã sao chép trích dẫn"). Khách bấm các thao tác này thấy hộp thoại nhắc đăng nhập (§1.3).
- **Đổi cỡ chữ/kiểu chữ/kích thước**: đo lại phân trang, giữ Đoạn đầu tiên đang xem; số trang cập nhật tương đối; không nhảy về đầu mục con. Khi đổi trong chế độ Sách, hiển thị lại từ trang chứa Đoạn neo.
- **Trạng thái**: skeleton tờ giấy (các dòng chữ xám đúng nhịp); lỗi không tìm thấy/không công khai: trang thông báo thân thiện + nút về Thư viện; khách xem bình thường; khi chưa có Tiến độ đọc mở mục đầu tiên; lỗi tải nội dung có nút "Thử lại".

### 4.8 Trang đọc Truyện (`/truyen/{slug}`)

- Cùng khung giấy đọc và thanh công cụ như trang đọc Kinh; khác biệt:
  - Khối đầu đề căn trái (không căn giữa): Tên truyện (font UI 700, 1.9em, line-height 1.25, tối đa 3 dòng) → hàng Chủ đề (badge) + Nguồn/trích dẫn (nếu có, chữ nhỏ `--ink-muted`) → thân bài các Đoạn font đọc.
  - Không có Phẩm, Nhãn số, Tụng phẩm, dải chạy theo Phẩm; ở chế độ Sách dải chạy là Tên truyện + "Trang x/y".
  - Công tắc Cuộn/Lật trang vẫn có; hết truyện dừng lại, hiện "Đã đọc xong" (không tự nối sang Truyện khác).
  - Nhấn Đoạn mở bong bóng Highlight/Ghi chú/Sao chép trích dẫn như Kinh; Ưa thích/Tủ kinh khả dụng; không có Lịch tụng/Tiến độ đọc cho Truyện (không hiển thị nút Lịch tụng trên thanh công cụ Truyện).
  - Ảnh bìa (nếu có) hiển thị ở đầu trang chi tiết? Không bắt buộc trong khung đọc; ảnh bìa hiển thị ở thư viện/trang chủ/OG; nếu hiển thị đầu trang chi tiết thì đặt trước tiêu đề với 16:9, không chèn giữa thân bài.

### 4.9 Trang Thần chú (`/than-chu/{slug}`)

- Trang giấy tĩnh một trang (không công tắc Cuộn/Sách, không hiệu ứng lật), nền canvas + tờ giấy `--paper` rộng tối đa 720px, bo 28px trên desktop, full-bleed trên mobile.
- Thứ tự từ trên xuống:
  1. Liên kết quay lại "Thần chú" (ghost).
  2. Tên Thần chú (font đọc hoặc UI 700, `--text-3xl`, căn giữa).
  3. Hàng badge Loại chú + các Tag (căn giữa, badge 8px; tối đa 3–4 tag hiển thị, còn lại dạng text +n).
  4. **Lời chú**: khối chữ lớn căn giữa theo §2.3 (giữ nguyên xuống dòng), đặt trong khoảng đệm rộng, có thể ngăn cách bằng đường mảnh hai bên hoặc khoảng trắng (không khung viền nặng).
  5. **Bộ đếm nhanh + hành động**: một cụm (trên giấy hoặc thẻ kính nhạt): số bộ đếm lớn `0`, nút "+1" primary, nút "Đặt lại" ghost; helper "Bộ đếm nhanh không được lưu; tải lại trang sẽ đặt về 0."; dưới là hàng nút: Ưa thích (toggle), Tủ kinh (mở bottom sheet chọn tủ), Tạo Lịch tụng (mở form Lịch tụng, Mục tiêu mặc định = Số lần gợi ý). Khách bấm bất kỳ nút nào → nhắc đăng nhập.
  6. **Ý nghĩa/công dụng**: tiêu đề mục nhỏ, đoạn văn font UI/đọc? dùng font UI cho phần giải thích để phân biệt với Lời chú; tối đa 65ch.
  7. **Cách tụng**: hướng dẫn + dòng "Số lần gợi ý: 108" (badge hoặc chữ đậm).
  8. **Nguồn**: chữ nhỏ `--ink-muted`.
  9. **Kinh liên quan**: thẻ liên kết (ảnh bìa nhỏ, tên Kinh, "Đọc Kinh") chỉ hiện khi Kinh liên quan đang Xuất bản; nếu không có hoặc Kinh bị ẩn thì bỏ cả mục.
- Trạng thái: loading skeleton; 404/không công khai; lỗi tải + thử lại; không có Highlight/Ghi chú/Tiến độ đọc trên trang này.

### 4.10 Hôm nay (`/hom-nay`)

- Yêu cầu đăng nhập; Khách thấy thẻ kính nhắc đăng nhập + nút "Đăng nhập" (và liên kết "Tạo tài khoản").
- Header: H1 "Hôm nay" + dòng ngày theo múi giờ hồ sơ (ví dụ "Thứ Năm, 18/12/2026") và nút "Quản lý Lịch tụng" (ghost) → danh sách/quản lý lịch.
- Danh sách mục cần tụng (1 cột, rộng tối đa 760px, khoảng cách 12–16px; mỗi mục là một thẻ giấy/kính nhạt, có đường phân cách rõ):
  - **Mục Kinh**: badge "Kinh", Tên Kinh, dòng chu kỳ/Nhãn mục con nếu có, nút đánh dấu Hoàn thành (checkbox lớn hoặc nút "Đánh dấu Hoàn thành" → "Đã Hoàn thành" màu `--success-text` + icon check), liên kết "Đọc" mở `/kinh/{slug}`.
  - **Mục Thần chú**: badge "Thần chú", Tên Thần chú, cụm Bộ đếm §3.13 ("42/108", "Mục tiêu 108 lần"), nút "+1" primary lớn, nút "Đánh dấu đã tụng xong" secondary, nút "Đặt lại" text; khi đạt/vượt Mục tiêu hiển thị badge "Hoàn thành" và cho phép +1 tiếp (hiển thị "120/108"); nút đánh dấu thủ công chỉ áp dụng khi chưa Hoàn thành; liên kết "Xem Thần chú".
  - Hai Lịch tụng trùng nội dung hiển thị hai thẻ riêng biệt, không gộp.
  - Nội dung đã Lưu trữ/xoá mềm không sinh mục trong Hôm nay; nếu có ghi chú nhỏ khi lịch sử còn? Không hiển thị mục không đọc được.
- Trạng thái rỗng: "Hôm nay bạn chưa có lịch tụng nào." + nút "Tạo Lịch tụng" (mở chọn Kinh/Thần chú hoặc về thư viện) + liên kết "Khám phá thư viện".
- Loading skeleton 3 thẻ; lỗi tải: khung lỗi + "Thử lại"; lỗi thao tác Bộ đếm: giữ số cũ, toast lỗi + cho phép thử lại (không âm thầm mất lượt).

### 4.11 Tủ kinh (`/tu-kinh`)

- Yêu cầu đăng nhập. Header H1 "Tủ kinh" + nút primary "Tạo tủ mới" (khi đã đủ 20 tủ: nút disabled + helper "Bạn đã có tối đa 20 tủ."). Không có tủ mặc định.
- Desktop: bố cục master-detail 2 cột (trái 280px danh sách tủ: tên tủ, số mục, menu xoá; phải danh sách mục của tủ đang chọn). Mobile: danh sách tủ → chạm mở màn/trang chi tiết tủ (hoặc accordion), có nút quay lại.
- Mỗi mục trong tủ: badge loại nội dung (Kinh/Truyện/Thần chú), tiêu đề liên kết tới nội dung, nút "Gỡ khỏi tủ" (icon/ghost); mục đã Lưu trữ/xoá mềm hiển thị kèm nhãn "không còn công khai" và không mở đọc được (không phải liên kết), vẫn cho phép gỡ khỏi tủ.
- Modal tạo tủ: nhãn "Tên tủ" trên input, đếm ký tự `0/50`, lỗi khi rỗng/quá 50 ký tự; nút "Tạo tủ" primary; trùng tên cho phép. Xoá tủ: modal xác nhận nêu rõ "Xoá tủ chỉ gỡ các mục khỏi tủ; Ưa thích, Lịch tụng và Tiến độ đọc không bị ảnh hưởng."
- Trạng thái rỗng: chưa có tủ → "Bạn chưa có Tủ kinh nào." + "Tạo tủ đầu tiên"; tủ trống → "Tủ này chưa có nội dung. Thêm Kinh, Truyện hoặc Thần chú từ trang đọc hoặc trang Thần chú." + liên kết thư viện. Loading skeleton; lỗi tải + thử lại.

### 4.12 Ưa thích (`/yeu-thich` hoặc `/ua-thich`)

- Yêu cầu đăng nhập. H1 "Ưa thích"; segmented lọc "Tất cả / Kinh / Truyện / Thần chú".
- Danh sách hàng (1 cột) hoặc lưới thẻ 2 cột desktop tùy loại: thumbnail 16:9 nhỏ, tiêu đề liên kết, meta Hệ phái/Bộ hoặc Chủ đề hoặc Loại chú, nút bỏ Ưa thích (icon trái tim đang bật, `aria-pressed`). Mục đã Lưu trữ/xoá mềm hiển thị nhãn "không còn công khai", không mở đọc được, vẫn bỏ Ưa thích được.
- Trạng thái rỗng: "Bạn chưa đánh dấu Ưa thích nội dung nào." + "Khám phá thư viện". Loading skeleton, lỗi + thử lại.

### 4.13 Đăng nhập, đăng ký, quên/đặt lại mật khẩu, xác minh email, Hồ sơ

- **Khung xác thực**: nền canvas ấm, một thẻ giấy/kính (rộng tối đa 420px) căn giữa màn hình trên desktop, full-bleed trên mobile; phía trên có logo chữ "SutraApp"; H1 rõ ràng; dưới cùng liên kết chuyển luồng.
- **Đăng nhập**: fields Email, Mật khẩu (có nút hiện/ẩn), nút primary "Đăng nhập", liên kết "Quên mật khẩu?", phân cách "hoặc", nút secondary "Tiếp tục với Google" (logo Google theo bộ nhận diện chính thức), dòng "Chưa có tài khoản? Tạo tài khoản". Lỗi đăng nhập chung dưới form ("Email hoặc mật khẩu không đúng."), không lộ chi tiết; tài khoản bị khoá báo "Tài khoản của bạn đã bị tạm khoá. Vui lòng liên hệ quản trị viên."; sau khi đăng nhập quay lại trang trước.
- **Đăng ký**: fields Tên hiển thị (tùy chọn), Email, Mật khẩu (helper "Tối thiểu 8 ký tự, gồm chữ và số." + đếm/độ mạnh đơn giản không màu mè), nút "Tạo tài khoản", nút "Tiếp tục với Google"; sau khi đăng ký hiện thông báo kiểm tra email + vẫn đăng nhập được (nhắc xác minh email bằng banner mềm đầu trang khi đã đăng nhập); lỗi trùng email hướng dẫn đăng nhập/quên mật khẩu.
- **Quên mật khẩu**: field Email, nút "Gửi liên kết đặt lại"; sau khi gửi luôn hiện thông điệp chung ("Nếu email này có tài khoản, chúng tôi đã gửi liên kết đặt lại mật khẩu.") bất kể email tồn tại hay không; nút quay lại đăng nhập.
- **Đặt lại mật khẩu** (`/dat-lai-mat-khau?token=...`): form Mật khẩu mới + Nhập lại; cùng quy tắc mật khẩu; trạng thái token hết hạn/đã dùng hiển thị thông báo riêng + nút "Yêu cầu liên kết mới"; thành công thông báo "Đã đặt lại mật khẩu. Vui lòng đăng nhập." và chuyển tới đăng nhập (không tự đăng nhập).
- **Xác minh email**: trạng thái thành công ("Email đã được xác minh.") + nút "Tiếp tục"; trạng thái lỗi/hết hạn có nút "Gửi lại email xác minh" (nếu đã đăng nhập) hoặc hướng dẫn đăng nhập; không tiêu thụ token khi mở liên kết GET? Về UX: màn hình xác nhận hiển thị sau POST; GET hiển thị trang có nút "Xác minh email" (POST) rõ ràng.
- **Hồ sơ** (`/ho-so`): các nhóm mục theo chiều dọc:
  - Thông tin cá nhân: ảnh đại diện (tròn 64px, từ Google hoặc chữ cái đầu), Tên hiển thị (input), Email (read-only kèm ghi chú "Email không thay đổi được trong phiên bản này."), Múi giờ (select, mặc định Asia/Ho_Chi_Minh); nút "Lưu thay đổi".
  - Bảo mật: nút "Đổi mật khẩu" (mở form cũ/mới/nhập lại; ẩn nếu tài khoản chỉ đăng nhập Google) kèm ghi chú "Đổi mật khẩu sẽ đăng xuất các phiên khác."; trạng thái liên kết Google; nút "Đăng xuất".
  - Giao diện: segmented Sáng/Tối/Theo hệ thống + công tắc "Giảm trong suốt" kèm ghi chú ngắn.
  - Không có mục tự xoá tài khoản/xuất dữ liệu; không có mục Hỏi SutraApp trong MVP.
- **Banner nhắc xác minh email**: dải mềm đầu trang khi Người dùng chưa xác minh email: "Email của bạn chưa được xác minh." + nút "Gửi lại email" (disabled với đếm ngược khi vừa gửi).

### 4.14 Khu vực Admin (`/admin/*`)

**Khung chung**
- Chỉ Admin truy cập; Người dùng thường/Khách bị chuyển hướng hoặc trả trang 403 thân thiện.
- Desktop: sidebar kính trái rộng 240px cố định (logo SutraApp + nhãn "Quản trị"), nav: Tổng quan, Bộ, Nhóm kinh, Kinh, Truyện, Chủ đề, Thần chú, Import, Người dùng; nhóm phụ cuối: "Xem trang công khai" (mở tab mới), "Hồ sơ", "Đăng xuất". Topbar mỏng phía trên vùng nội dung: breadcrumb + tên Admin + nút "Giảm trong suốt"/Sáng-Tối nhanh nếu cần. Nền nội dung `--canvas`; bảng/biểu mẫu trên nền đục `--paper` (không kính hoá bảng).
- Mobile: topbar với nút menu mở drawer sidebar; nội dung 1 cột, bảng chuyển thành danh sách card.
- Mật độ: chữ bảng 14px, hàng ≥52px, padding vùng nội dung 24–32px; khoảng cách giữa form field 16–20px.
- Chuyển động: chỉ chuyển state nhẹ 140–220ms; không hiệu ứng sách/lật trang.

**Tổng quan (`/admin`)**
- H1 "Tổng quan"; dải chỉ số dạng text-lớn + nhãn (không bọc 4 thẻ kính bằng nhau): Kinh (tổng, kèm phân rã Nháp/Xuất bản/Lưu trữ), Truyện (tổng + phân rã), Thần chú (tổng + phân rã), Người dùng (tổng, đang hoạt động/bị khoá). Bấm mỗi chỉ số mở danh sách đã lọc tương ứng.
- Dưới: hai cột "Việc nhanh" (nút Thêm Kinh, Thêm Truyện, Thêm Thần chú, Import) và "Nội dung cập nhật gần đây" (5–8 dòng: loại, tên, trạng thái, thời gian); trạng thái rỗng có hướng dẫn tạo nội dung đầu tiên; loading skeleton; lỗi tải khối nào báo khối đó.

**Bộ (`/admin/bo`)**
- Danh sách bảng/hàng: Tên Bộ, Hệ phái, Mẫu trình bày, Thứ tự, số Kinh, hành động (Sửa, Xoá mềm nếu không còn Kinh). Nút "Thêm Bộ" primary.
- Form tạo/sửa (trang riêng hoặc drawer rộng 560px): Tên Bộ, slug, Hệ phái (segmented Đại thừa/Nam tông), Mẫu trình bày (select; mặc định theo Hệ phái; khi Hệ phái Nam tông và Bộ là Tiểu Bộ Kinh thì khoá mẫu Nam tông — Tiểu Bộ), Thứ tự (số, hoặc nút lên/xuống trong danh sách); nút "Lưu" primary, "Huỷ" ghost. Không cho xoá cứng Bộ còn Kinh; cảnh báo rõ.

**Nhóm kinh (`/admin/nhom-kinh`)**
- Chọn Bộ Nam tông — Kinh rời (select); nếu chưa có Bộ nào phù hợp hiển thị empty state hướng dẫn tạo Bộ trước.
- Trình sửa cây: danh sách thụt cấp, nút mở/đóng, nút "Thêm nhóm con" (trong mỗi hàng), lên/xuống đổi thứ tự, sửa (mở drawer: Tên nhóm, slug, thứ tự, cấp cha select), xoá mềm (chặn nếu còn nhóm con/Kinh tham chiếu hoặc hỏi xác nhận). Hiển thị số Kinh trong mỗi nhánh; kéo thả không bắt buộc, dùng nút lên/xuống dễ tiếp cận hơn.

**Kinh (`/admin/kinh`, `/admin/kinh/[id]`)**
- Danh sách: thanh công cụ (ô tìm kiếm theo tên/slug, lọc Hệ phái, Bộ, Trạng thái, Tag; nút "Thêm Kinh" primary); bảng theo §3.10; phân trang 20 mục; hàng có hành động Sửa, Xem trước (mở trang công khai nếu Xuất bản hoặc preview admin), Xoá mềm (xác nhận).
- Trình soạn Kinh: desktop 2 cột (form 7/12, khung xem trước 5/12 sticky hiển thị đúng khối đầu đề + typography trang đọc, chọn tab Phẩm/Tụng phẩm/Toàn văn); mobile 2 tab "Soạn" / "Xem trước". Gồm:
  - Thông tin chung: Tên Kinh, slug (nút "Đổi slug" riêng kèm cảnh báo chuyển hướng URL cũ; đổi tiêu đề không tự đổi slug), Bộ (select), Nhóm kinh (chỉ hiện với Bộ Nam tông — Kinh rời, cho phép "Trực tiếp dưới Bộ"), Nhãn số kinh (ô ghi đè, placeholder "Tự động: Kinh số N"), Tag (picker), Ảnh bìa (upload §3.13), Trạng thái (segmented Nháp/Xuất bản/Lưu trữ kèm mô tả ngắn tác động hiển thị/tìm kiếm), Thứ tự.
  - Nội dung theo mẫu:
    - **Đại thừa / Tiểu Bộ**: danh sách Phẩm (thêm Phẩm; mỗi Phẩm: Tên Phẩm, Nhãn số phẩm ghi đè tùy chọn với placeholder "Tự động: Phẩm Thứ Nhất", Nội dung textarea có thanh công cụ B/I/Trích dẫn + đếm ký tự/Đoạn; lên/xuống/xoá Phẩm; không có nút in đậm cho tiêu đề vì tiêu đề tự định dạng).
    - **Nam tông — Kinh rời**: công tắc "Chia Tụng phẩm" (bật: danh sách Tụng phẩm mỗi mục có Nhãn hiển thị placeholder "TỤNG PHẨM I" + Nội dung; tắt: một ô Nội dung duy nhất cho mục Toàn văn, ghi chú "Mục Toàn văn ẩn nhãn, URL chỉ dùng /kinh/{slug}").
  - Nút lưu: "Lưu" (giữ trạng thái hiện tại), "Lưu và Xuất bản" (nếu hợp lệ), "Huỷ"; kiểm tra giới hạn kích thước (FR-080) và báo lỗi cạnh field; cảnh báo khi rời trang có thay đổi chưa lưu.

**Truyện (`/admin/truyen`, `/admin/truyen/[id]`)**
- Danh sách: tìm kiếm, lọc Chủ đề, Trạng thái; bảng: ảnh bìa nhỏ, Tên, Chủ đề, Trạng thái, Thứ tự, hành động; nút "Thêm Truyện".
- Form: Tên, slug (quy tắc đổi slug như Kinh), Nguồn/trích dẫn, Chủ đề (chọn nhiều từ danh mục), Ảnh bìa, Trạng thái, Thứ tự, Nội dung các Đoạn (textarea + thanh công cụ B/I/Trích dẫn, đếm ký tự/Đoạn); khung xem trước bố cục trang Truyện (đầu đề căn trái, Chủ đề + Nguồn, thân bài).

**Chủ đề (`/admin/chu-de`)**
- Bảng đơn giản: Tên, slug, Thứ tự, số Truyện, hành động; modal thêm/sửa nhỏ (Tên, slug, thứ tự); xoá phải kiểm tra ràng buộc (từ chối khi còn Truyện tham chiếu, kèm thông báo rõ).

**Thần chú (`/admin/than-chu`, `/admin/than-chu/[id]`)**
- Danh sách: tìm kiếm, lọc Loại chú, Tag, Trạng thái; bảng: Tên, Loại chú (badge), Số lần gợi ý, Tag, Trạng thái, Thứ tự, hành động; nút "Thêm Thần chú".
- Form 2 cột (form trái, preview trang Thần chú bên phải): Tên, slug, Loại chú (segmented 3 giá trị cố định, mặc định Thần chú), Lời chú (textarea giữ nguyên xuống dòng, đếm ký tự, preview căn giữa), Ý nghĩa/công dụng, Cách tụng, Số lần gợi ý (number, gợi ý nhanh 3/7/21/108), Nguồn, Kinh liên quan (combobox tìm kiếm Kinh, cho phép trống; ghi chú liên kết chỉ hiện công khai khi Kinh Xuất bản), Tag, Ảnh bìa, Trạng thái, Thứ tự.

**Import (`/admin/import`)**
- Bố cục theo bước (stepper ngang đơn giản không đánh số trang trí; nhãn bước: "Chọn tệp", "Xem trước", "Hoàn tất"):
  1. Chọn tệp: dropzone nhận `.json`/`.md`, tối đa 5 MB, tối đa 1.000 bản ghi; chọn loại nội dung (Kinh/Truyện/Thần chú) hoặc tự nhận từ tệp; tải tệp mẫu (link).
  2. Xem trước: bảng/tóm tắt số bản ghi sẽ tạo/cập nhật; danh sách lỗi theo dòng (dòng, trường, thông điệp); danh sách xung đột slug với lựa chọn từng dòng "Cập nhật bản cũ / Bỏ qua / Tạo mới với slug khác" (nếu "Tạo mới" bắt buộc nhập slug mới hợp lệ); nút "Ghi vào hệ thống" disabled khi còn lỗi chặn/xung đột chưa xử lý, kèm lý do rõ.
  3. Hoàn tất: tóm tắt đã tạo/cập nhật/bỏ qua, liên kết tới danh sách nội dung Nháp tương ứng.
- Trạng thái đang phân tích: tiến trình + không cho bấm đúp; lỗi tệp sai định dạng/quá dung lượng: thông báo rõ ngay tại dropzone.

**Người dùng (`/admin/nguoi-dung`)**
- Bảng: Email, Tên hiển thị, Vai trò (Admin/Người dùng), Trạng thái (Đang hoạt động/Bị khoá), Ngày tham gia, hành động (Khoá/Mở khoá, Đổi vai trò). Tìm kiếm theo email/tên; lọc vai trò/trạng thái; phân trang 20 mục.
- Khoá/mở khoá và đổi vai trò mở modal xác nhận nêu rõ hậu quả (ví dụ "Người dùng sẽ bị đăng xuất khỏi mọi phiên và không đăng nhập được cho đến khi mở khoá."; "Admin cuối cùng không thể bị hạ quyền hoặc khoá."). Không có nút xoá Người dùng. Lỗi khi vi phạm quy tắc Admin cuối cùng hiển thị inline/toast rõ ràng.

---

## 5. Quy tắc khả dụng & chất lượng

### 5.1 Tương phản màu (WCAG 2.2 AA)

- Chữ thường cần ≥ 4.5:1, chữ lớn (≥18.66px bold hoặc ≥24px) và thành phần UI/icon/focus cần ≥ 3:1.
- Bảng token ở §2.1 đã kiểm cho các cặp màu đặc (paper, glass-fallback, canvas): mọi cặp `ink`, `ink-muted`, `accent-tea`, `success/danger/warning/info-text` đều ≥ 5.0:1 trên nền tương ứng.
- Bề mặt kính bán trong suốt: chỉ đặt chữ trên nền kính khi đã kiểm trường hợp xấu nhất trên nội dung phía sau (hoặc tăng `--glass-alpha`/dùng nền đục cho vùng chứa chữ quan trọng như modal, dropdown, thanh công cụ đọc); không đặt chữ nhỏ trên kính mỏng phủ ảnh động.
- Không dùng màu làm tín hiệu duy nhất: trạng thái có nhãn chữ/icon; liên kết có gạch chân khi nằm trong đoạn văn; lỗi có icon + chữ.
- Kiểm tra tự động trong CI/Playwright bằng script tính tỷ lệ tương phản cho token Sáng/Tối và kiểm tra DOM thực tế; kiểm tra thủ công trên thiết bị thật cho bề mặt kính.

### 5.2 Focus & bàn phím

- Mọi phần tử tương tác có `:focus-visible` rõ ràng: viền ngoài 2px `--focus-color`, offset 2px, bo theo phần tử; không bao giờ `outline: none` nếu không có thay thế tương đương; focus ring không bị thanh kính sticky che (cuộn phần tử vào vùng nhìn thấy khi focus).
- Thứ tự tab logic theo DOM; skip link "Bỏ qua tới nội dung chính" hiển thị khi focus; vùng bấm tối thiểu 44×44px; khoảng cách mục tiêu ≥ 8px.
- Modal/bottom sheet: `role="dialog"`, `aria-modal="true"`, tiêu đề liên kết `aria-labelledby`, focus trap, Esc đóng, trả focus về phần tử đã mở.
- Điều hướng chế độ Sách: `←`/`→` lật trang, `Space`/`PageDown` trang sau, `PageUp` trang trước, `Home`/`End` đầu/cuối mục con; không cướp phím khi focus đang ở input/textarea/select hoặc trong hộp thoại đang mở; có `aria-live="polite"` thông báo "Trang 3 trên 12, Phẩm ..." (hoặc vùng trạng thái tương đương) cho trình đọc màn hình; vùng lật trang có nhãn truy cập phù hợp; các trang ẩn dùng `display:none`/`inert` để không nhiễu screen reader/tab order (theo ADR 0004/0011).
- Cây Nhóm kinh: điều khiển bằng bàn phím (Enter/Space mở đóng, phím mũi tên nếu triển khai tree view chuẩn), `aria-expanded`.

### 5.3 Reduced motion & hiệu năng

- `prefers-reduced-motion: reduce`: lật trang tức thì/trượt nhẹ không 3D; bỏ hiệu ứng vào/ra của modal, toast, thẻ; tắt hiệu ứng nhấn Đoạn từ hash; giữ phản hồi trạng thái bằng thay đổi tức thì; xử lý bằng cả CSS `@media` và JS `matchMedia` + lắng nghe thay đổi.
- Thiết bị yếu/không hỗ trợ 3D: JS phát hiện và chuyển sang lật tức thì/trượt nhẹ; benchmark bắt buộc trên thiết bị tầm trung trước khi chốt ngân sách kính (mục tiêu: lật trang ≥ 50–60fps, không giật khi có kính; nếu giật, tạm tắt blur trên khung trong lúc lật).
- Không animate `backdrop-filter`; chỉ animate `transform`/`opacity`; `will-change` chỉ gắn tạm trên lá đang lật rồi gỡ; tránh layout thrash khi đo phân trang (đo trong container mirror `visibility:hidden`, batch đọc/ghi).
- Core Web Vitals mục tiêu: LCP < 2.5s, INP < 200ms, CLS < 0.1; ảnh bìa có kích thước cố định 16:9 (reserve chỗ), font preload file thực dùng, không tải JS nặng không cần thiết cho trang đọc công khai.

### 5.4 Fallback kính & giảm trong suốt

- Luôn có nền gần đục + viền mảnh làm mặc định (không phụ thuộc `backdrop-filter`); `@supports` chỉ bật blur khi hỗ trợ (kèm `-webkit-`).
- `prefers-reduced-transparency: reduce` và công tắc thủ công "Giảm trong suốt" đều đưa mọi bề mặt kính về nền đục, bỏ blur; công tắc thủ công hoạt động trên mọi trình duyệt (kể cả Safari/iOS chưa hỗ trợ media query này), nhớ theo trình duyệt.
- Không đặt khu vực kính chỉ trong nhánh `prefers-reduced-transparency: no-preference`; không polyfill blur bằng ảnh.
- Thử tối thiểu: Chrome/Edge/Firefox/Safari desktop hiện đại, Safari iOS (kể cả bản <18 cần tiền tố), có/không blur, Sáng/Tối/Hệ thống/thủ công, Giảm trong suốt bật/tắt.

### 5.5 Cỡ chữ lớn trên mobile & phóng đại

- Cỡ chữ đọc tối đa 30px; mọi container trong trang đọc dùng chiều cao tự nhiên, không cắt chữ, không cố định chiều cao trang Cuộn; số trang tương đối tính lại sau khi đo.
- Hỗ trợ zoom trình duyệt 200% và cỡ chữ hệ thống lớn: bố cục không cuộn ngang (trừ vùng bảng admin có chỉ báo cuộn ngang chủ động nếu buộc phải giữ bảng), không cắt dấu tiếng Việt, nút và vùng chạm đủ lớn.
- Input dùng `font-size` ≥ 16px trên mobile; nhãn không bị cắt; dòng tiêu đề cho phép xuống dòng tự nhiên, không `nowrap` với tiêu đề dài (chỉ nav desktop một dòng theo yêu cầu).
- Vùng an toàn (safe-area-inset) cho bottom tab, bottom sheet, dock đọc trên iOS.

### 5.6 Checklist trước khi bàn giao giao diện (rút từ Pre-Flight Check của skill)

- [ ] Đã tuyên bố Design Read & dial; không dùng Tailwind/CSS-in-JS/UI kit ngoài; chỉ CSS Modules + custom properties.
- [ ] Không emoji, không gradient tím/neon, không glow, không pill/badge spam, không dấu gạch ngang dài (—) trong UI copy.
- [ ] Một màu nhấn `--accent-tea`; một luật bo góc; Sáng/Tối đồng nhất toàn trang (không đảo theme giữa trang).
- [ ] Không đặt kính sau chữ thân bài đọc; tối đa 3–4 khối kính lớn/màn hình; khung kính render ngoài khối lật 3D; không kính lồng kính.
- [ ] Mọi cặp màu chữ/nền đạt WCAG AA (đã kiểm token + DOM); nút/CTA và form đủ tương phản; CTA chính không xuống dòng ở desktop; mỗi ý định một nhãn CTA.
- [ ] Trang chủ: hero ở dạng split bất đối xứng, không eyebrow/version/tagline thừa, không quá 4 phần tử chữ, nằm gọn viewport đầu; các khối dưới dùng họ bố cục khác nhau, không "3 thẻ bằng nhau".
- [ ] Mọi màn hình/danh sách có trạng thái loading skeleton, rỗng, lỗi; form có lỗi inline; toast chỉ cho phản hồi ngắn.
- [ ] Bàn phím: Tab/focus-visible/Esc/← → Space hoạt động; focus trap modal; skip link; `aria-live` cho lật trang; `aria-pressed`/`aria-expanded`/`aria-current` đúng.
- [ ] Reduced motion (CSS + JS) hoạt động; "Giảm trong suốt" thủ công + prefers-reduced-transparency; fallback không backdrop-filter; thiết bị yếu chuyển trang không 3D.
- [ ] Cỡ chữ đọc 16–30px, zoom 200% không cuộn ngang; vùng chạm ≥ 44px; safe-area iOS; input ≥ 16px.
- [ ] Thuật ngữ đúng `GLOSSARY.md`; không hiển thị Hỏi SutraApp trong MVP (chỉ định nghĩa sẵn khuôn kính cho giai đoạn 2).

---

## Phụ lục A — Ghi chú triển khai cho `/speckit.plan`

- Cấu trúc file gợi ý: `web/app/styles/tokens.css` (token + theme), `web/app/styles/surfaces.module.css` hoặc lớp tiện ích toàn cục cho bề mặt kính, mỗi component một file `*.module.css` cùng thư mục; không import CSS toàn cục tùy tiện ngoài `layout.tsx`.
- Thứ tự import trong root layout: `tokens.css` → reset/base → `surfaces.css` → CSS Modules của component; script chống FOUC đặt trong `<head>` trước khi CSS hiển thị nội dung; `<html lang="vi" suppressHydrationWarning>`.
- Bộ icon Lucide cài qua package chính thức và import theo nhu cầu (tree-shaking); `strokeWidth={1.75}` thống nhất qua wrapper component.
- Ảnh bìa/OG xử lý qua interface `Storage`; ảnh mặc định theo Bộ/Chủ đề/Loại chú cần bộ asset tĩnh đặt trong `web/public/images/defaults/` (kích thước 16:9, tối ưu WebP/AVIF kèm fallback).
- Danh sách màn hình cần e2e/visual kiểm: Trang chủ, Thư viện Kinh (3 mẫu), Thư viện Truyện, Thần chú, Tìm kiếm (kết quả/lỗi/rỗng), Trang đọc Kinh (Cuộn/Sách mobile + desktop, reduced motion, Sáng/Tối, cỡ chữ lớn), Trang đọc Truyện, Thần chú chi tiết, Hôm nay, Tủ kinh, Ưa thích, Đăng nhập/Đăng ký/Quên mật khẩu/Xác minh/Hồ sơ, `/admin` các mục chính, `Giảm trong suốt` bật/tắt.
- Không tạo trang mẫu tĩnh trong bước này; khi triển khai code có thể tạo route thử nghiệm trong môi trường dev để duyệt hướng nhìn trước khi áp dụng toàn bộ.
