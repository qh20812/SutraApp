# Implementation Plan: SutraApp MVP giai đoạn 1 — Nền tảng đọc Kinh điển & tu học cá nhân

**Branch**: `001-sutraapp-mvp` | **Date**: 2026-12-18 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/001-sutraapp-mvp/spec.md`

## Summary

Xây dựng SutraApp MVP giai đoạn 1: nền tảng đọc **Kinh**, **Truyện** và **Thần chú** tiếng Việt, có không gian tu học cá nhân (Ưa thích, Tủ kinh, Lịch tụng/Hôm nay, Tiến độ đọc, Highlight, Ghi chú) và khu vực `/admin` cho Admin quản trị toàn bộ nội dung, người dùng, import và đồng bộ tìm kiếm.

Cách tiếp cận kỹ thuật: monolith Go 1.25 (Gin REST API `/api/v1`) + Next.js 16 App Router SSR (CSS Modules + design tokens, không Tailwind/CSS-in-JS/UI kit) đặt sau Caddy cùng origin; MongoDB 8 single-node replica set `rs0` là nguồn sự thật; Meilisearch v1.60.1 là sidecar tìm kiếm một chiều (chỉ nội dung Xuất bản, chuẩn hoá dấu tích hợp của Meilisearch, outbox worker); Mailpit cho dev qua interface `Mailer` SMTP; upload qua interface `Storage` (local disk trước); Docker Compose self-host; seed Admin + nội dung mẫu tự soạn; TDD + integration test với MongoDB/Meilisearch thật + Playwright e2e; CI GitHub Actions. Toàn bộ thiết kế tuân thủ constitution và ADR 0001–0012; **không phát sinh quyết định mới cần ADR** (xem cuối plan).

## Technical Context

**Language/Version**: Go **1.25+** (Gin yêu cầu ≥ 1.25; pin minor trong `go.mod`), TypeScript 5.x trên **Node.js 24 LTS**, **Next.js 16.x** (App Router, React 19), MongoDB **8.x**, Meilisearch **v1.60.1**, Caddy **2.x**, Mailpit (image pin digest trong Docker Compose), Playwright (phiên bản pin trong `web/package.json`).

**Primary Dependencies**:
- Go: `github.com/gin-gonic/gin`, `go.mongodb.org/mongo-driver/v2`, `github.com/meilisearch/meilisearch-go v0.37.0`, `github.com/golang-jwt/jwt/v5 v5.4.0`, `golang.org/x/oauth2`, `github.com/coreos/go-oidc/v3` (và/hoặc `google.golang.org/api/idtoken` — tự kiểm tra bổ sung `nonce`/`iss`/`iat`/`email_verified`), `github.com/wneessen/go-mail v0.8.2`, `github.com/oklog/ulid/v2`, `golang.org/x/text v0.45.0`, `golang.org/x/crypto` (bcrypt/argon2id), `github.com/disintegration/imaging` (resize ảnh bìa), `golang.org/x/image/webp` (decode WebP), `gopkg.in/yaml.v3` (front matter Markdown import), `log/slog` (stdlib) cho log; test: `testing`, `net/http/httptest` (không bắt buộc testify).
- Web: `next@16`, `react@19`, `react-dom@19`, `typescript`, `lucide-react` (SVG inline), `eslint` + `eslint-config-next`; e2e `@playwright/test`; **không** Tailwind, không CSS-in-JS, không UI kit ngoài.
- Hạ tầng: Caddy 2 (`caddy:2.x`), MongoDB 8 (replica set), Meilisearch v1.60.1, Mailpit (dev), Docker Compose v2, GitHub Actions.

**Storage**: MongoDB 8 single-node replica set `rs0` (nguồn sự thật; volume `mongo-data`; backup/snapshot định kỳ — ADR 0010); Meilisearch index `sutraapp` (volume `meili-data`, có thể rebuild từ MongoDB — ADR 0002/0008); ảnh bìa lưu qua `Storage` local disk (volume `uploads`, Caddy phục vụ `/media/*`); outbox trong MongoDB cho đồng bộ Meilisearch và gửi email; không dùng Redis/cache ngoài (cache Câu kinh mỗi ngày trong bộ nhớ + bản ghi `cau_kinh_moi_ngay` trong MongoDB).

**Testing**: Go unit test cho logic nghiệp vụ (nhãn số phẩm/kinh, parser import, tính ngày theo múi giờ, Bộ đếm, pagination helper, render Markdown nhẹ); Go integration test với MongoDB replica set thật + Meilisearch thật (Docker Compose test profile, biến `TEST_MONGO_URI`, `TEST_MEILI_URL`); Playwright e2e trên stack Docker Compose đã seed, 2 project mobile (390×844) + desktop (1440×900), có/không `prefers-reduced-motion`; CI GitHub Actions chạy lint, unit, integration, build, e2e.

**Target Platform**: Linux server self-host chạy Docker Compose (một VPS/máy); trình duyệt hiện đại Chrome/Edge/Firefox/Safari desktop và Safari iOS/Chrome Android (hỗ trợ tối thiểu Safari/iOS 16+ với fallback không 3D/không blur; `backdrop-filter` có tiền tố `-webkit-`).

**Project Type**: Web application monolith (Go REST API + Next.js SSR frontend + MongoDB + Meilisearch sidecar trong một Docker Compose stack).

**Performance Goals**:
- Trang đọc công khai SSR: TTFB mục tiêu ≤ 500ms p95 trong mạng Docker/local; LCP < 2.5s, INP < 200ms, CLS < 0.1 trên 4G mô phỏng.
- Tìm kiếm: 95% truy vấn phổ biến trả kết quả < 2s (timeout Meili 1,2–1,5s; lỗi trả nhanh); kết quả phản ánh thay đổi nội dung ≤ 10s.
- Chế độ Sách: 50–60fps trên thiết bị tầm trung khi lật trang có bối cảnh kính (benchmark thực tế khi triển khai; fallback không 3D/không blur nếu không đạt).
- API đọc công khai p95 ≤ 300ms (không tính mạng); ghi nội dung admin p95 ≤ 500ms (không chờ Meilisearch).

**Constraints**:
- Chỉ tiếng Việt; không thực thể Bản dịch/trường ngôn ngữ; không tên Pali/Hán trong nội dung/đầu đề; thuật ngữ đúng `GLOSSARY.md` (ADR 0001 + constitution).
- Frontend bắt buộc CSS Modules + CSS custom properties; cấm Tailwind, CSS-in-JS, UI kit ngoài; icon SVG inline Lucide; font self-host tiếng Việt; glass theo ADR 0012 (mặc định gần đục + viền mảnh, blur có điều kiện, công tắc "Giảm trong suốt").
- Hợp đồng dữ liệu/API theo `data-model.md`, `contracts/openapi.yaml`, `contracts/error-catalog.md`; giới hạn kích thước theo FR-080; upload theo FR-021; import theo `contracts/import-format.md`.
- Không triển khai Hỏi SutraApp/AI hay bất kỳ tính năng giai đoạn 2 nào trong MVP; chỉ chuẩn bị interface `AIProvider` + thiết kế pipeline embedding.
- Múi giờ `Asia/Ho_Chi_Minh` cho Câu kinh mỗi ngày; ngày cá nhân theo `muiGio` hồ sơ (chuỗi `YYYY-MM-DD`).

**Scale/Scope**: Nền tảng đơn (single-tenant), một vài Admin; MVP dự kiến hàng nghìn đến hàng chục nghìn Đoạn, hàng trăm đến vài nghìn Người dùng, 1 instance Go + 1 instance Next + 1 MongoDB single-node + 1 Meilisearch; 12 User Story (P1–P3), ~80 Functional Requirements, ~40 màn hình/trạng thái (bao gồm `/admin`), 5 nhóm collection chính (23 collection nghiệp vụ, chưa gồm `doan_embedding` của giai đoạn 2).

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Nguyên tắc / Ràng buộc | Trạng thái | Bằng chứng trong kế hoạch |
|---|---|---|
| I. Nội dung Tiếng Việt & Thuật ngữ Chuẩn | PASS | Toàn bộ UI copy, email, thông báo lỗi tiếng Việt (`contracts/error-catalog.md`); không có trường ngôn ngữ/Bản dịch trong `data-model.md`; enum Hệ phái/Loại chú/Trạng thái đúng ADR 0001/0003/0006; thuật ngữ đúng GLOSSARY; Câu kinh mỗi ngày chỉ từ Kinh Xuất bản theo `Asia/Ho_Chi_Minh`. |
| II. Trình đọc & Định dạng Do Code Kiểm soát | PASS | Form cấu trúc + preview ở `/admin/kinh`; Markdown nhẹ, escape HTML; 3 mẫu đầu đề + dải chạy + căn chữ theo DESIGN.md; reader 2 chế độ: SSR đầy đủ, phân trang client giữ trọn Đoạn, giữ Đoạn neo, deep link, `100svh`, reduced-motion fallback (R-05; ADR 0004/0005/0006/0011). |
| III. Kiến trúc Monolith, Dữ liệu & Tìm kiếm | PASS | Caddy cùng origin → Go Gin `/api/v1` + Next.js SSR; MongoDB `rs0` + backup; outbox worker; Meilisearch v1.60.1 chỉ index nội dung Xuất bản, chuẩn hoá tích hợp Charabia, giữ văn bản có dấu (R-01, R-04; ADR 0002/0008/0010); AIProvider interface only, không triển khai Hỏi SutraApp (R-09; ADR 0007). |
| IV. Frontend CSS Thuần & Glass iOS | PASS | CSS Modules + tokens custom properties; không Tailwind/CSS-in-JS/UI kit; Lucide SVG inline; Be Vietnam Pro + Noto Serif self-host; glass mặc định gần đục, `@supports`, `prefers-reduced-transparency` + công tắc thủ công, ngân sách kính, WCAG AA (R-06; DESIGN.md; ADR 0012). |
| V. Chất lượng, TDD & Kiểm chứng | PASS | Kế hoạch TDD theo slice; Go unit + integration MongoDB/Meilisearch thật; Playwright mobile/desktop × reduced-motion; CI GitHub Actions lint/test/build/e2e; code review 2 trục Standards & Spec. |
| Additional Constraints — Xác thực & An toàn | PASS | `__Host-` cookie, refresh chỉ Go trên phản hồi trực tiếp, rotation SHA-256 + reuse detection, Origin/CSRF, rate-limit, Google OAuth PKCE/state/nonce + kiểm ID token đầy đủ, chính sách auto-link ADR 0009, token một lần dùng, Mailer SMTP + outbox. |
| Additional Constraints — Phạm vi ngoài MVP | PASS | Không có route/API/UI cho Hỏi SutraApp, audio, thống kê, PDF/EPUB, bình luận, đa ngữ, cộng tác viên, nhắc nhở, streak, tự xoá/xuất dữ liệu; `/hoi-dap` chỉ là placeholder tĩnh; `AI_PROVIDER=mock`. |
| Development Workflow & Quality Gates | PASS | Artifacts Spec Kit đầy đủ (`research.md`, `data-model.md`, `contracts/*`, `quickstart.md`); không sửa ADR cũ; không có quyết định mới trái ADR; nếu thay đổi lớn sẽ tạo ADR 0013+. |

**Kết quả gate trước Phase 0**: PASS, không có vi phạm cần biện minh.
**Kết quả gate sau Phase 1**: PASS, không có vi phạm mới (xem lại bảng sau khi hoàn tất thiết kế chi tiết bên dưới).

## Project Structure

### Documentation (this feature)

```text
specs/001-sutraapp-mvp/
├── plan.md              # File này (/speckit.plan)
├── research.md          # Phase 0 — tổng hợp quyết định nghiên cứu
├── data-model.md        # Phase 1 — mô hình dữ liệu & index MongoDB
├── quickstart.md        # Phase 1 — hướng dẫn dựng/chạy/validation
├── contracts/           # Phase 1 — hợp đồng API & định dạng
│   ├── openapi.yaml
│   ├── error-catalog.md
│   ├── import-format.md
│   └── interfaces.md
├── checklists/
│   └── requirements.md  # Checklist chất lượng spec (18/18 đạt)
└── tasks.md             # Phase 2 (/speckit.tasks — chưa tạo)
```

### Source Code (repository root)

```text
.
├── docker-compose.yml           # Caddy, server, web, mongodb, mongodb-init, meilisearch, mailpit (dev)
├── docker-compose.test.yml      # Hạ tầng test integration (MongoDB rs0 + Meilisearch + Mailpit)
├── Caddyfile                    # Một origin: /api/* → server:8080, /media/* → uploads, còn lại → web:3000
├── .env.example
├── Makefile                     # up, down, logs, seed, test-unit, test-integration, test-e2e, lint, build, backup
├── README.md                    # Cài đặt, vận hành, backup/restore, khắc phục
├── .github/workflows/ci.yml     # lint → test → build → e2e
├── server/                      # Go module `sutraapp/server`
│   ├── go.mod / go.sum
│   ├── cmd/
│   │   ├── server/main.go       # HTTP server + outbox worker + index/settings init + seed-if-empty
│   │   └── seed/main.go         # lệnh seed Admin + nội dung mẫu (idempotent)
│   ├── internal/
│   │   ├── config/              # đọc env, validate cấu hình, danh sách mật khẩu phổ biến
│   │   ├── app/                 # khởi tạo dependency, router, graceful shutdown
│   │   ├── httpapi/             # handler Gin, middleware (auth, role, CSRF/Origin, rate-limit, requestID, recover, error render)
│   │   ├── auth/                # JWT access, phiên/refresh rotation + reuse, OAuth Google, one-time tokens, password hashing
│   │   ├── users/               # hồ sơ, đổi mật khẩu, admin quản trị Người dùng
│   │   ├── content/             # Bộ, Nhóm kinh, Kinh, mục con, Đoạn, Truyện, Chủ đề, Thần chú, Tag; nhãn hiển thị 3 mẫu; Markdown nhẹ + escape
│   │   ├── personal/            # Ưa thích, Tủ kinh, Lịch tụng/Hôm nay/Bộ đếm, Tiến độ đọc, Highlight, Ghi chú
│   │   ├── search/              # Meili client (timeout ngắn, DisableRetries), index settings, outbox worker, rebuild+swap, search service
│   │   ├── importer/            # parser JSON/Markdown, validate, preview report, commit + resolutions
│   │   ├── mailer/              # interface Mailer + SMTPMailer (go-mail) + template tiếng Việt
│   │   ├── storage/             # interface Storage + LocalStorage (+ khung S3Storage sau)
│   │   ├── ai/                  # interface AIProvider + MockProvider (không route, giai đoạn 2)
│   │   ├── seed/                # Admin seed + nội dung mẫu tự soạn ("Nội dung mẫu")
│   │   ├── ratelimit/           # rate limiter trong bộ nhớ (bounded map, cửa sổ trượt)
│   │   └── ids/                 # ULID, slugify tiếng Việt
│   └── test/
│       ├── integration/         # test API + Mongo thật + Meili thật (build tag `integration`)
│       └── testutil/            # fixture, seed test, HTTP client helpers
├── web/                         # Next.js 16 App Router, TypeScript, npm
│   ├── package.json / package-lock.json / tsconfig.json / next.config.ts / eslint.config.*
│   ├── app/
│   │   ├── layout.tsx           # <html lang="vi" suppressHydrationWarning>, script chống FOUC, skip link
│   │   ├── page.tsx             # Trang chủ
│   │   ├── kinh/page.tsx, kinh/[slug]/page.tsx, kinh/[slug]/[mucSlug]/page.tsx
│   │   ├── bo/[slug]/page.tsx
│   │   ├── truyen/page.tsx, truyen/[slug]/page.tsx
│   │   ├── than-chu/page.tsx, than-chu/[slug]/page.tsx
│   │   ├── tim-kiem/page.tsx
│   │   ├── hom-nay/page.tsx, tu-kinh/page.tsx, ua-thich/page.tsx, ho-so/page.tsx
│   │   ├── dang-nhap/page.tsx, dang-ky/page.tsx, quen-mat-khau/page.tsx,
│   │   │   dat-lai-mat-khau/page.tsx, xac-minh-email/page.tsx
│   │   ├── hoi-dap/page.tsx     # placeholder tĩnh giai đoạn 2
│   │   ├── admin/               # layout + page + bo, nhom-kinh, kinh, kinh/[id], truyen, truyen/[id], chu-de, than-chu, than-chu/[id], import, nguoi-dung
│   │   ├── og/[...slug]/route.tsx  # OG image động bằng next/og (ImageResponse)
│   │   ├── sitemap.ts, robots.ts, not-found.tsx, error.tsx
│   ├── components/
│   │   ├── ui/                  # Button, Input, Select, Modal, Sheet, Toast, Badge, Tabs/Segmented, Pagination, Skeleton, EmptyState, ErrorState
│   │   ├── layout/              # TopNav, MobileBottomTabs, UserMenu, AdminSidebar, ThemeToggle, ReducedTransparencyToggle
│   │   ├── reader/              # ReaderShell (Cuộn/Sách), BookView, PageFlip, ReaderToolbar, TocPopover, DoanBubble, NoteEditor, FinishButton
│   │   ├── library/             # KinhTree, KinhList, TruyenGrid, ThanChuGrid, Filters
│   │   ├── personal/            # HomNayList, ThanChuBoDemNhanh, TuKinhPicker, ScheduleForm, FavoriteButton
│   │   └── admin/               # DataTable, KinhEditorForm, KinhPreview, TruyenEditorForm, ThanChuEditorForm, ImportWizard, CoverUpload, TagPicker, TreeEditor
│   ├── lib/
│   │   ├── api/                 # fetch client (browser: /api/v1; SSR: API_INTERNAL_URL + forward cookie), typed per OpenAPI
│   │   ├── auth/                # AuthProvider/AuthGate, requireLogin/pending-action, single-flight refresh (Web Locks/BroadcastChannel fallback)
│   │   ├── reader/              # measure/pagination (mirror, Range.crop), anchors, localStorage prefs, mode state
│   │   └── format.ts, labels.ts # ngày/múi giờ, nhãn hiển thị, markdown render an toàn
│   ├── styles/
│   │   ├── tokens.css, globals.css, surfaces.css
│   ├── public/
│   │   ├── fonts/               # Be Vietnam Pro, Noto Serif (WOFF2 tiếng Việt + Latin)
│   │   └── images/defaults/     # ảnh mặc định theo Bộ, Chủ đề, Loại chú + fallback
│   └── tests/e2e/               # Playwright specs + fixtures
└── docs/                        # tài liệu hiện có (ADR, research, design, diagrams)
```

**Structure Decision**: Giữ đúng hai thư mục mã nguồn có sẵn `server/` và `web/` (monolith Go Gin + Next.js SSR), không tách thêm package/service ngoài trừ tiến trình `server` kiêm outbox worker và lệnh `seed`; hợp đồng API đặt trong `specs/001-sutraapp-mvp/contracts/` để FE/BE dùng chung; tài liệu thiết kế trong `docs/design/DESIGN.md`; nghiên cứu trong `docs/research/`. Không thêm công nghệ ngoài ADR/constitution.

## Complexity Tracking

> **Không có vi phạm hiến pháp cần biện minh.**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|---|---|---|
| Không có | — | — |

---

## Phase 0 — Research Summary

Chi tiết đầy đủ ở [research.md](./research.md). Các quyết định chính:

| Mã | Quyết định | Nguồn |
|---|---|---|
| R-01 | Meilisearch v1.60.1 + `meilisearch-go v0.37.0`; 1 index `sutraapp`, document = Đoạn/Thần chú, `parentId` + `distinctAttribute`; index văn bản gốc có dấu, dựa vào chuẩn hoá Charabia; highlight `_formatted` escape; timeout ngắn + `DisableRetries`; outbox + rebuild/swap | `docs/research/01`, ADR 0002/0008 |
| R-02 | Cookie `__Host-` access 15' + refresh 30 ngày; refresh chỉ Go trên phản hồi trực tiếp; Next SSR chỉ đọc access cookie, trang cá nhân dùng `AuthGate` client + single-flight refresh; JWT `golang-jwt/jwt/v5 v5.4.0`; Google OAuth Code + PKCE S256 + state + nonce + tự kiểm ID token; auto-link ADR 0009 | `docs/research/02`, `06`, ADR 0009 |
| R-03 | `go-mail v0.8.2` qua interface `Mailer`; Mailpit dev; outbox worker sinh raw token lúc gửi, DB chỉ giữ hash | `docs/research/06`, ADR 0009 |
| R-04 | MongoDB 8 single-node replica set `rs0` + backup; driver v2; tách collection; `doan._id` ULID + tombstone; partial index `daXoa:false`; Bộ đếm `findOneAndUpdate` + `$inc`; TTL chỉ dọn rác | `docs/research/05`, ADR 0010 |
| R-05 | Trình đọc: SSR toàn bộ nội dung; đo phân trang trong mirror `visibility:hidden` sau `document.fonts.ready`; `Range.getClientRects` cắt Đoạn dài; 1 trang mobile/2 trang desktop; `100svh`; ẩn trang `display:none`+`inert`; 3D CSS + reduced-motion fallback | `docs/research/03`, ADR 0004/0011 |
| R-06 | CSS Modules + tokens; glass mặc định gần đục + `@supports` blur; công tắc "Giảm trong suốt"; theme script chống FOUC; font self-host swap; Lucide stroke 1.75 | `docs/research/04`, `docs/design/DESIGN.md`, ADR 0012 |
| R-07 | Import JSON `schemaVersion` + Markdown front matter/`##`/Đoạn dòng trống; ≤ 5 MB & ≤ 1.000 bản ghi; preview/commit + resolutions | Clarify spec + `contracts/import-format.md` |
| R-08 | Go 1.25+, Node 24 LTS + Next 16, MongoDB 8, Meili v1.60.1, Caddy 2, Mailpit; Docker Compose self-host; CI GitHub Actions | ADR/constitution + research |
| R-09 | `AIProvider` interface + `MockProvider`; pipeline embedding thiết kế sẵn cho giai đoạn 2; `/hoi-dap` placeholder; không AI trong MVP | ADR 0007 |
| R-10 | Mặc định clarify: mật khẩu 8–128 (chữ+số), token 24h/1h; giới hạn nội dung FR-080; upload/OG; phân trang 20; slug/tên tủ; email; thông báo lỗi tìm kiếm; ghi chú hạn mức Hỏi SutraApp giai đoạn 2 | spec Clarifications |

**Không còn `NEEDS CLARIFICATION`** ở cấp kế hoạch. Các điểm "Chưa xác minh" từ research (FPS thực tế, minor version mới nhất, cấu hình SMTP nhà cung cấp, hành vi `_formatted`/distinct) là **kiểm chứng khi triển khai**, có test tương ứng.

## Phase 1 — Design Artifacts

- [data-model.md](./data-model.md) — 23 collection, trường, enum, index (unique/partial/TTL/multikey), transaction, quy tắc nghiệp vụ & chuyển trạng thái, ghi chú giai đoạn 2 (`doan_embedding` chưa tạo).
- [contracts/openapi.yaml](./contracts/openapi.yaml) — hợp đồng REST `/api/v1`: Auth, Public, Search, Me, Admin; schema request/response; cookie auth; lỗi.
- [contracts/error-catalog.md](./contracts/error-catalog.md) — envelope lỗi, bảng mã HTTP/mã lỗi, quy ước cookie/CSRF/rate-limit, phân quyền, validation & giới hạn.
- [contracts/import-format.md](./contracts/import-format.md) — định dạng JSON (`schemaVersion`) & Markdown (front matter/`##`/Đoạn), preview/commit, xung đột slug, quy tắc ghi.
- [contracts/interfaces.md](./contracts/interfaces.md) — interface `Storage`, `Mailer`, `AIProvider` + thiết kế pipeline embedding giai đoạn 2 + tóm tắt interface nội bộ.
- [quickstart.md](./quickstart.md) — cấu hình env, `docker compose up`, seed, lệnh test, kịch bản validation end-to-end, khắc phục sự cố.

## Architecture & Runtime Topology

```text
                    Internet / Trình duyệt
                              │ HTTPS (một origin)
                              ▼
                     ┌──────────────────┐
                     │  Caddy :80/:443  │
                     │  /api/* → api    │
                     │  /media/* → disk │
                     │  còn lại → web   │
                     └───┬──────────┬───┘
                         │          │
              ┌──────────▼──┐   ┌───▼──────────────┐
              │ Go Gin API  │   │ Next.js 16 SSR   │
              │ `/api/v1`   │◀──│ (RSC + client)   │
              │ :8080       │   │ :3000            │
              │ + worker    │   │ API_INTERNAL_URL │
              └──┬───┬───┬──┘   └──────────────────┘
                 │   │   │
     ┌───────────▼┐ ┌▼───▼──────────┐   ┌──────────────┐
     │ MongoDB 8  │ │ Meilisearch   │   │ Mailpit (dev)│
     │ rs0 + vols │ │ v1.60.1 :7700 │   │ SMTP 1025    │
     └────────────┘ └───────────────┘   └──────────────┘
        ▲ volume mongo-data   ▲ volume meili-data     ▲ external Google OAuth (HTTPS)
        └── volume uploads (đọc bởi Caddy /media/*) ──┘
```

- **Một origin duy nhất**: trình duyệt luôn gọi `/api/v1/*` (Caddy → Go) và trang Next trên cùng origin; cookie `__Host-` hoạt động không cần CORS. Next SSR gọi nội bộ `API_INTERNAL_URL=http://server:8080/api/v1` (mạng Docker), chuyển tiếp `Cookie` của request khi cần; không chia sẻ cookie qua domain khác.
- **Tiến trình Go**: HTTP server + outbox worker (goroutine, graceful shutdown) + khởi tạo index/settings Meilisearch idempotent + seed nếu bật. Không cần worker service riêng trong MVP (monolith).
- **Caddy**: `handle /api/*` → `reverse_proxy server:8080`; `handle_path /media/*` → `root * /srv/uploads` + `file_server` (volume `uploads` mount read-only vào Caddy); mọi request khác → `reverse_proxy web:3000`; HTTPS local (`SITE_ADDRESS=localhost` dùng CA nội bộ Caddy; production dùng domain thật tự động Let's Encrypt); header chuyển tiếp `X-Forwarded-For/Proto`; giới hạn body upload (ví dụ 6 MB) cho route admin upload/import, body mặc định 1 MB.
- **Healthchecks**: Go `/api/v1/healthz` (process sống) + `/api/v1/readyz` (báo trạng thái từng phụ thuộc: Mongo ping + Meili health; trả `503 SERVICE_UNAVAILABLE` nếu Mongo không sẵn sàng, Meili lỗi không chặn phần đọc); MongoDB `mongosh --eval "db.adminCommand('ping')"`; Meili `/health`; web HTTP 200; Caddy phụ thuộc healthy của web/api.

## Backend Design (Go 1.25 + Gin)

### Cấu hình & biến môi trường

- `internal/config`: đọc env, validate bắt buộc (JWT_SECRET ≥ 32 byte, MEILI_MASTER_KEY, MONGO_URI, APP_BASE_URL, SEED_ADMIN_EMAIL/PASSWORD khi seed bật, SMTP_*...), fail-fast khi thiếu; log cấu hình đã che bí mật.
- Các nhóm biến: Site/Caddy (`SITE_ADDRESS`, `ALLOWED_ORIGINS`, `APP_BASE_URL`), Mongo (`MONGO_URI`, `MONGO_DATABASE`), Meili (`MEILI_URL`, `MEILI_MASTER_KEY`, `MEILI_INDEX=sutraapp`), Auth (`JWT_SECRET`, `ACCESS_TOKEN_TTL=15m`, `REFRESH_TOKEN_TTL=720h`, `GOOGLE_CLIENT_ID/SECRET/REDIRECT_URL`, `COOKIE_SECURE`, `TRUSTED_PROXIES`), Mail (`MAILER_DRIVER`, `SMTP_HOST/PORT/USERNAME/PASSWORD/FROM/TLS_MODE/TIMEOUT`), Storage (`STORAGE_DRIVER`, `UPLOAD_DIR`, `MAX_COVER_BYTES`), Seed (`SEED_ADMIN_*`, `SEED_SAMPLE_CONTENT`), Rate limit, AI (`AI_PROVIDER=mock`).
- Log: `log/slog` JSON/text (theo env), mỗi request có `requestId`; không log mật khẩu, token, cookie, raw verification token.

### Middleware Gin (thứ tự)

1. `RequestID` (dùng `X-Request-ID` hoặc sinh ULID) → 2. `Recovery` (trả `INTERNAL_ERROR`, log stack nội bộ) → 3. `Logger` (method, path, status, latency, requestId) → 4. `SecurityHeaders` (X-Content-Type-Options, Referrer-Policy, X-Frame-Options, Permissions-Policy; không set CSP ở API) → 5. `SetTrustedProxies` (khởi tạo engine, `TRUSTED_PROXIES`) → 6. `RateLimit` (theo route nhóm & IP/tài khoản) → 7. `OriginCSRF` cho method thay đổi trạng thái (kiểm `Origin`/`Referer`/`Sec-Fetch-Site` + `X-Requested-With` + content-type; bỏ qua callback Google GET) → 8. `OptionalAuth` / `RequireAuth` / `RequireAdmin` (đọc `__Host-sutraapp-access`, verify JWT, kiểm `sid` trong `phien` + `nguoi_dung.biKhoa`; gắn user vào context) → handler.

- `RequireAuth` trả `401 UNAUTHENTICATED`; `RequireAdmin` trả `403 FORBIDDEN`; tài khoản bị khoá trả `403 ACCOUNT_LOCKED` (khi login/refresh; request thường với phiên bị khoá → `401` hoặc `403 ACCOUNT_LOCKED` nhất quán theo error catalog: dùng `403 ACCOUNT_LOCKED` khi xác định được user bị khoá, còn lại `401 UNAUTHENTICATED`).
- **Origin/CSRF**: `ALLOWED_ORIGINS` danh sách domain; kiểm `Origin` hợp lệ hoặc `Sec-Fetch-Site: same-origin`; yêu cầu `X-Requested-With: sutraapp-web` cho JSON/multipart; không chấp nhận `application/x-www-form-urlencoded`/`text/plain` cho API thay đổi trạng thái.
- **Rate limit**: `internal/ratelimit` bounded map key (tiền tố route + IP hoặc email/tài khoản), cửa sổ trượt; dọn dẹp định kỳ; trả `429 RATE_LIMITED` + `Retry-After`.

### Auth & phiên (`internal/auth`)

- **Đăng ký**: validate email/password (8–128, ≥1 chữ + ≥1 số, không trong danh sách phổ biến); kiểm email unique; hash mật khẩu (`bcrypt` cost 12 hoặc argon2id theo `golang.org/x/crypto`); tạo Người dùng `emailDaXacMinh=false`, `vaiTro=user`; tạo phiên + cookie; trong cùng transaction/ghi: tạo outbox `Email` loại `XacMinhEmail`; trả `AuthResponse` (tự đăng nhập ngay, nhắc xác minh email).
- **Đăng nhập email**: tìm theo email lowercase; so hash constant-time; sai → `401 INVALID_CREDENTIALS` chung; `biKhoa` → `403 ACCOUNT_LOCKED`; tạo phiên (family mới) + cookie; cập nhật `lanDungCuoi`.
- **Refresh**: đọc cookie refresh; hash SHA-256 tìm `phien`; nếu không thấy/bị thu hồi/`hetHan`:
  - **Không tìm thấy `tokenHash`**: `401 UNAUTHENTICATED`, xoá cookie phiên.
  - **Phiên còn hiệu lực** (`daThuHoi=false`, chưa hết hạn, tài khoản không bị khoá): rotate nguyên tử — tạo phiên mới cùng `familyId` với `hetHan = now + 30 ngày` (trượt theo lần refresh gần nhất), đánh dấu phiên cũ `daThuHoi=true`, `thuHoiLuc=now`, `thayTheBoiId=phiên mới`; cấp access JWT mới (gắn `sid` = phiên mới) + set cả hai cookie. Kiểm `biKhoa` → `403 ACCOUNT_LOCKED`, thu hồi phiên.
  - **Token vừa rotate được dùng lại trong grace window** (mặc định 10 giây, cấu hình được): nếu phiên cũ `daThuHoi=true`, `now - thuHoiLuc ≤ grace`, phiên kế nhiệm cùng family còn hiệu lực và chưa bị thu hồi → trả `200` + cấp access cookie mới gắn `sid` của phiên kế nhiệm, **không** cấp/ghi đè refresh cookie (DB chỉ lưu hash, không thể phát lại raw token kế nhiệm). Xử lý an toàn cho hai tab gửi cùng một token cũ.
  - **Token cũ bị dùng lại ngoài grace window hoặc phiên kế nhiệm đã bị thu hồi/hết hạn**: coi là reuse — thu hồi toàn bộ phiên cùng `familyId`, xoá cookie, trả `401 REFRESH_REUSE_DETECTED`. Client dùng single-flight + Web Locks để giảm tình huống này.
- **Logout**: không yêu cầu `RequireAuth` chặt nhưng yêu cầu Origin/CSRF; đọc refresh cookie để thu hồi phiên hiện tại (nếu tìm thấy), xoá cả hai cookie phiên và cookie OAuth tạm (`Max-Age=0`), trả `200` kể cả khi token đã hết hạn.
- **Đổi mật khẩu**: `RequireAuth` + xác minh mật khẩu hiện tại; cập nhật hash; thu hồi mọi phiên khác của Người dùng (giữ phiên hiện tại); ghi outbox email thông báo bảo mật (không bắt buộc).
- **Quên/đặt lại mật khẩu**: forgot luôn trả `202` với cùng thông điệp; nếu email tồn tại và tài khoản không bị khoá → ghi outbox `Email` loại `DatLaiMatKhau`; worker sinh raw token, lưu SHA-256 vào `token_xac_thuc` loại `DatLaiMatKhau` (hạn 1 giờ), gửi link `APP_BASE_URL/dat-lai-mat-khau?token=...`. Reset: hash token, tiêu thụ nguyên tử bằng `findOneAndUpdate` với điều kiện chưa dùng + còn hạn; cập nhật mật khẩu; thu hồi mọi phiên; không tự đăng nhập; xoá cookie phiên trên response.
- **Xác minh email**: tiêu thụ token nguyên tử (loại `XacMinhEmail`, hạn 24 giờ) → `emailDaXacMinh=true`; chỉ `POST` mới tiêu thụ. Resend yêu cầu đăng nhập + tài khoản chưa xác minh + rate-limit; nếu đã xác minh trả `202` không gửi thêm.
- **Google OAuth**:
  - `GET /auth/google`: sinh `state` (32 byte), `nonce` (32 byte), `code_verifier` (PKCE 43–128 ký tự), lưu gói đã ký/mã hoá hoặc ID phiên ngắn hạn trong cookie `__Host-sutraapp-oauth-state` (HttpOnly, Secure, SameSite=Lax, Max-Age=600); redirect tới Google với `client_id`, `redirect_uri`, `response_type=code`, `scope=openid email profile`, `state`, `nonce`, `code_challenge`, `code_challenge_method=S256`.
  - `GET /auth/google/callback`: xác minh cookie state khớp + chưa dùng + xoá cookie; đổi code tại token endpoint (gửi `code_verifier`); xác minh ID token (chữ ký JWKS, `iss` = accounts.google.com/https://accounts.google.com, `aud` = client_id, `exp`, `iat`, `nonce`, `email_verified === true`); lấy `sub`, `email`, `name`, `picture`.
  - Tìm theo `googleId`: nếu có → đăng nhập (kiểm `biKhoa`); nếu chưa có → tìm theo email lowercase:
    - có tài khoản: nếu `email` Google đã xác minh → tự liên kết; nếu tài khoản chưa xác minh email hoặc có `matKhauHash` → `matKhauHash` bị xoá (vô hiệu hoá mật khẩu), thu hồi mọi phiên cũ, ghi outbox email `ThongBaoLienKetGoogle`, đặt `googleId`, `emailDaXacMinh=true`; gửi email thông báo; nếu tài khoản đã có `googleId` khác → chuyển hướng `/dang-nhap?error=google_conflict` (hoặc trả lỗi trang thân thiện), không ghi đè.
    - chưa có → tạo Người dùng mới `vaiTro=user`, `emailDaXacMinh=true`, `googleId`, `tenHienThi`, `anhDaiDien`, `matKhauHash` rỗng; tạo phiên.
  - Tạo phiên + cookie; redirect về `APP_BASE_URL` (hoặc `next` an toàn chỉ path nội bộ đã whitelist).
- **Băm & token**: `bcrypt` cost 12 (hoặc argon2id); refresh/one-time token sinh `crypto/rand` 32 byte → base64url; DB lưu SHA-256 hex; so sánh constant-time khi cần.

### Content & quy tắc nghiệp vụ (`internal/content`)

- **Nhãn hiển thị**: hàm thuần `BuildKinhLabels` trả cấu trúc đầu đề cho 3 mẫu:
  - Đại thừa: `{mau:"DaiThua", dongNho:null, tenKinh, tenPham, nhanSoPham}`.
  - Nam tông — Kinh rời: `{mau:"NamTongKinhRoi", dongNho: "BỘ • tổ tiên...", tenKinh, nhanSoKinh, mucCon:{loai, tieuDe}}`.
  - Nam tông — Tiểu Bộ: `{mau:"NamTongTieuBo", dongNho:"TIỂU BỘ KINH", tenKinh, tenPham, nhanSoPham}`.
  - Sinh nhãn số phẩm: số thứ tự 1..500 → chữ số tiếng Việt "Phẩm Thứ Nhất", "Phẩm Thứ Hai", …, "Phẩm Thứ Hai Mươi", ... (hàm `SoThanhChuVN(n)` hỗ trợ tới 500, có test đơn vị); nhãn Tụng phẩm mặc định "TỤNG PHẨM I/II/…" (số La Mã) trừ khi có `nhanGhiDe`.
  - Sinh nhãn số kinh mặc định: "Kinh số N" theo thứ tự Kinh trong Nhóm kinh cha gần nhất (hoặc Bộ nếu trực tiếp), tính trên toàn bộ Kinh `daXoa:false` sắp theo `thuTu`, không phụ thuộc trạng thái xuất bản để số thứ tự ổn định theo thứ tự của bản kinh gốc; nếu một Kinh đang Nháp/Lưu trữ không hiển thị công khai thì số thứ tự công khai có thể nhảy cóc — chấp nhận, có test.
- **Markdown nhẹ**: parser/escape: chỉ chấp nhận `**đậm**`, `*nghiêng*`, dòng bắt đầu `> ` (trích dẫn); escape mọi `<`, `>`, `&` trước khi render; không nhận HTML; hàm `SplitDoan(text)` tách theo dòng trống, trim, bỏ Đoạn rỗng; preview admin và trang đọc dùng cùng hàm render.
- **Ghi Kinh (PUT /admin/kinh/{id})**: kiểm `phienBan` (optimistic concurrency; tăng `phienBan`); kiểm mẫu trình bày theo Bộ (Đại thừa/Tiểu Bộ: chỉ `Pham`; Nam tông — Kinh rời: chỉ `TungPham` hoặc đúng 1 `ToanVan`, `ToanVan` không có slug); kiểm giới hạn FR-080; xử lý mục con: giữ `_id` khi có `id`, tạo mới khi không; mục con cũ không còn → `daXoa=true` (và Đoạn của nó tombstone); xử lý Đoạn: giữ ULID khi client gửi `id` hợp lệ thuộc mục con, tạo ULID mới nếu thiếu, Đoạn cũ không còn → tombstone (`daXoa=true`, `deletedAt`); ghi `outbox TimKiem` trong cùng transaction/ghi khi Kinh cũ hoặc mới đang/đã `XuatBan` (worker tự đối chiếu trạng thái hiện tại để upsert/xoá); transaction ngắn nếu thao tác nhiều document.
  - **Slug & chuyển hướng**: slug tự sinh từ tên bằng `ids.Slugify` khi tạo mới nếu Admin để trống; khi Admin nhập slug thì kiểm regex/unique; đổi tiêu đề không tự đổi slug. Nếu Admin chủ động đổi slug của nội dung đang `XuatBan`, ghi `chuyen_huong_slug` (slug cũ → `loaiNoiDung`, `noiDungId`, `slugMoi`), cập nhật `slugMoi` cho mọi redirect cũ của nội dung đó; nếu slug mới trùng một `slugCu` đang có thì xoá redirect tương ứng. UI cảnh báo trước khi lưu rằng URL cũ sẽ chuyển hướng 301.
- **Truyện/Thần chú/Tag/Chủ đề/Bộ/Nhóm kinh**: CRUD tương tự; kiểm ràng buộc `IN_USE` khi xoá Chủ đề/Tag/Bộ/Nhóm kinh; Thần chú kiểm `kinhLienQuanId` tồn tại; khi tạo/sửa Thần chú không đụng `lich_tung.mucTieu`; Bộ `mauTrinhBay` mặc định theo Hệ phái, Tiểu Bộ Kinh tự dùng `NamTongTieuBo`; Nhóm kinh cấm chu trình, `chaId` cùng `boId`, cập nhật `toTienIds`.
- **Đổi trạng thái**: helper `SetTrangThai(ctx, loai, id, trangThai)` dùng chung cho Xuất bản/Gỡ công khai/Xuất bản lại/xoá mềm: cập nhật `trangThai`, đặt `xuatBanLuc=now` mỗi lần chuyển sang `XuatBan` (để "Kinh mới Xuất bản" phản ánh lần xuất bản gần nhất), tăng `phienBan`, ghi outbox `TimKiem` trong cùng transaction/ghi.
- **Public content**: query chỉ `trangThai=XuatBan`, `daXoa=false`; ẩn liên kết Kinh liên quan nếu Kinh không Xuất bản; không trả `daXoa`/nhãn nội bộ cho public (trừ `daXoa` tombstone có thể trả trong reader admin/preview).
- **Câu kinh mỗi ngày**: service chọn Đoạn: tìm bản ghi `cau_kinh_moi_ngay` theo `ngay` (Asia/Ho_Chi_Minh, `time.LoadLocation("Asia/Ho_Chi_Minh")`); nếu chưa có: lấy danh sách Đoạn của Kinh `XuatBan` (ưu tiên Đoạn không rỗng), chọn xác định theo băm SHA-256(`ngay`) mod tổng số (hoặc chọn ngẫu nhiên có seed theo ngày), lưu document unique `ngay` (retry nếu đua); nếu bản ghi hiện có trỏ Đoạn bị tombstone/không còn Xuất bản → chọn lại và cập nhật; cache trong bộ nhớ theo ngày + bản ghi Mongo; ẩn nếu không có Đoạn hợp lệ.
- **Public API shapes**: xem `contracts/openapi.yaml`. Search service gọi Meili 3 nhóm khi không có `group`; khi có `group` chỉ gọi nhóm đó cho "Xem thêm". `snippetHtml` tạo từ `_formatted` của Meili (sentinel marker → escape phần còn lại → thay marker bằng `<mark>`), không trả `_formatted` thô.

### Personal (`internal/personal`)

- **Ưa thích**: bật/tắt idempotent; khi bật mới kiểm nội dung tồn tại và đang `XuatBan` (nếu không → `404`); GET list kèm trạng thái công khai hiện tại của nội dung — nội dung đã Lưu trữ/xoá vẫn giữ trong danh sách với `conCongKhai=false`, `href=null`, `nhanTrangThai="không còn công khai"` và không bấm mở đọc được.
- **Tủ kinh**: tạo tủ dùng unique slot `viTri` 1..20 (tìm slot trống, insert, retry khi trùng) để chặn trần 20 tủ/Người dùng kể cả khi tạo đồng thời; tên trim 1..50, không cần duy nhất; xoá mềm tủ + giải phóng `viTri`; thêm mục chỉ khi Tủ thuộc Người dùng và nội dung đang `XuatBan` (tại thời điểm thêm), giữ mục cũ nếu nội dung sau đó bị Lưu trữ/xoá; unique index chống nhân đôi; xoá tủ chỉ xoá mềm tủ và các `tu_kinh_muc` của tủ đó (không đụng dữ liệu khác).
- **Lịch tụng**:
  - Tạo: `loaiNoiDung` Kinh/Thần chú; `noiDungId` phải đang Xuất bản (tại thời điểm tạo); `chuKy` validate; `ngayBatDau` mặc định hôm nay theo `muiGio`; với Thần chú `mucTieu` mặc định `than_chu.soLanGoiY`, với Kinh cấm `mucTieu`; lưu `lich_tung`.
  - Sửa: chỉ `chuKy`, `mucTieu` (Thần chú), `trangThai`; cấm đổi `loaiNoiDung`/`noiDungId` (`400 VALIDATION_ERROR` nếu gửi); cập nhật bản ghi ngày hôm nay: `mucTieuApDung` của hôm nay = Mục tiêu mới (nếu hôm nay đã có bản ghi) và tính lại `hoanThanh` hôm nay nếu `boDem >= mucTieuApDung` (chỉ hôm nay); không sửa bản ghi ngày quá khứ.
  - Tạm dừng/xoá mềm: cập nhật `trangThai`/`daXoa`; `HomNay` chỉ lấy lịch `HoatDong`, `daXoa=false`, `ngayBatDau <= hôm nay`, khớp chu kỳ (HangNgay luôn; CacThu theo ISO weekday của ngày hôm nay theo `muiGio`).
  - **Hôm nay**: xác định `ngay = now.In(muiGio).Format("2006-01-02")`; lấy các lịch phù hợp; với mỗi lịch lấy/tạo `lich_tung_ngay` (upsert `$setOnInsert` với `boDem=0`, `hoanThanh=false`, `mucTieuApDung=mucTieu` cho Thần chú); trả items theo thứ tự ổn định (ví dụ theo `createdAt` lịch); nội dung đã Lưu trữ/xoá: lịch tương ứng **không** sinh mục (lọc bỏ khỏi Hôm nay vì nội dung không công khai; lịch sử cũ giữ trong DB); nếu một Lịch tụng Kinh/Thần chú bị lưu trữ nội dung thì không xuất hiện cho đến khi Xuất bản lại.
  - **Thao tác Bộ đếm** (`POST /me/hom-nay/{lichTungId}/bo-dem`): xác định Lịch tụng thuộc Người dùng, đang `HoatDong`, chưa xoá mềm và có trong hôm nay (khớp chu kỳ/ngày bắt đầu theo `muiGio`), đồng thời nội dung còn `XuatBan`; nếu không → `404 NOT_FOUND`. Đảm bảo bản ghi ngày tồn tại (upsert `$setOnInsert`). `Tang`: chỉ với Thần chú (Kinh → `400 VALIDATION_ERROR`); dùng `findOneAndUpdate` với aggregation pipeline update (MongoDB 8): tăng `boDem` thêm 1, đặt `hoanThanh=true` khi `boDem mới ≥ mucTieuApDung` (hoặc đã `danhDauThuCong`), đặt `hoanThanhLuc` khi vừa hoàn thành — nguyên tử, không mất lượt, cho phép vượt Mục tiêu (ví dụ 120/108). `DanhDauXong`: với Kinh đặt `hoanThanh=true` thủ công; với Thần chú nếu chưa Hoàn thành đặt `boDem=mucTieuApDung`, `hoanThanh=true`, `danhDauThuCong=true`; nếu đã Hoàn thành giữ nguyên `boDem` (idempotent). `BoDanhDau`: chỉ với Kinh, đặt `hoanThanh=false`, `hoanThanhLuc=null`. `DatLai`: chỉ với Thần chú, đặt `boDem=0`, `hoanThanh=false`, `danhDauThuCong=false`, `hoanThanhLuc=null`. Gửi `Tang`/`DatLai` cho Kinh hoặc `BoDanhDau` cho Thần chú → `400 VALIDATION_ERROR`. Chỉ thao tác ngày hôm nay; không sửa bản ghi ngày quá khứ.
- **Tiến độ đọc**: `PUT /me/kinh/{kinhId}/tien-do` kiểm Kinh/Đoạn thuộc Kinh và Kinh đang công khai; upsert `tien_do_doc` (`mucConId`, `doanId`); `POST .../muc-con/{mucConId}/doc-xong` thêm/cập nhật `mucConDaXong`; `GET /me/kinh/{kinhId}/trang-thai` trả tiến độ + Highlight + Ghi chú của Người dùng cho Kinh đó. Khi mục con/Đoạn đã lưu trong Tiến độ đọc không còn tồn tại hoặc bị tombstone, `/kinh/{slug}` mở mục con đầu tiên còn hiệu lực; các mốc `mucConDaXong` mồ côi được bỏ qua khi hiển thị, dữ liệu cũ giữ nguyên. Với Highlight/Ghi chú mồ côi (Đoạn đã tombstone hoặc không còn tồn tại), API trả kèm `conTonTai: false` và `thongBao: "đoạn không còn trong nội dung"` để UI hiển thị kèm nút xoá; dữ liệu cá nhân không bị xoá tự động.
- **Highlight/Ghi chú**: `PUT /me/highlight/{doanId}` `{bat}` kiểm Đoạn thuộc Kinh/Truyện (không phải Thần chú); Đoạn tombstone → chặn tạo mới (`404`) nhưng cho tắt/xoá; `DELETE` tắt Highlight; `PUT /me/ghi-chu/{doanId}` upsert 1 Ghi chú (tối đa 1/Đoạn/Người dùng, `noiDung` ≤ 5.000 ký tự); `DELETE` xoá Ghi chú.

### Search & outbox (`internal/search`)

- **Index init** khi khởi động: `CreateIndex` nếu chưa có (uid `sutraapp`, primaryKey `id`), `UpdateSettings` với cấu hình ở R-01; chờ task xong (log lỗi nhưng không crash server nếu Meili chưa sẵn sàng; worker/retry sẽ thử lại).
- **Outbox worker**: vòng lặp tick 1s (cấu hình); nhận batch tối đa N (ví dụ 20) bản ghi `ChoXuLy` có `lanThuSauLuc <= now` bằng `findOneAndUpdate` đặt `DangXuLy`, `leaseHetLuc=now+60s`; xử lý:
  - `TimKiem`: đọc trạng thái hiện tại của nội dung cha (Kinh/Truyện/Thần chú) trong Mongo. Nếu `XuatBan` và chưa xoá mềm → dựng danh sách document (toàn bộ Đoạn của các mục con chưa tombstone; Kinh/Truyện kèm nhãn hiển thị/context, Thần chú một document) → lấy danh sách id hiện có trong index theo `filter=parentId="<id>"` (phân trang) → gửi batch `AddDocuments`/`UpdateDocuments` theo chunk và chờ task xong → xoá các id cũ không còn trong tập mới. Nếu không `XuatBan`/đã xoá mềm → `DeleteDocumentsByFilter` theo `parentId` (hoặc xoá id `thanchu_<id>` với Thần chú).
  - `Email`: render template tiếng Việt, gửi qua `Mailer`; với email xác minh/đặt lại: sinh raw token 32 byte bằng `crypto/rand`, lưu SHA-256 vào `token_xac_thuc` (hạn 24h/1h), vô hiệu hoá/xoá token chưa dùng cũ cùng `nguoiDungId + loại` rồi gửi liên kết bằng `APP_BASE_URL`; mỗi lần retry sinh token mới và vô hiệu hoá token cũ; không lưu/log raw token.
  - Thành công: `trangThai=Xong`, `hoanThanhLuc`; lỗi: tăng `soLanThu`, `loiCuoi`, nếu `< maxRetry` (mặc định 10) → `trangThai=ChoXuLy`, `lanThuSauLuc = now + backoff` (1s, 5s, 30s, 2m, 10m, 30m, 1h, ... có jitter); hết → `Loi`.
  - Lease hết hạn (`DangXuLy` + `leaseHetLuc < now`) → worker khác/chu kỳ sau nhận lại.
- **Search API**: parse q (trim, ≤ 200 ký tự; rỗng → trả 3 nhóm rỗng + `q=""`), filters; client Meili timeout; nếu `group` có → một truy vấn nhóm đó; nếu không → 3 truy vấn song song (`errgroup` hoặc goroutine + WaitGroup + context) cho `type = kinh|truyen|thanchu` với filter tương ứng; `attributesToHighlight`, `attributesToCrop`, `cropLength`, `highlightPreTag/PostTag` sentinel; escape HTML và chuyển sentinel thành `<mark>`; map hit → `href` dùng field `href` lưu trong document; `total` lấy từ `estimatedTotalHits`; lỗi mạng/timeout/5xx → `503 SEARCH_UNAVAILABLE`; request lỗi 400 do query → log + `503`/`400` thân thiện (không lộ chi tiết).
- **Rebuild**: chỉ operator chạy lệnh CLI `server reindex` trên máy chủ (không thêm UI/endpoint admin trong MVP): tạo index tạm `sutraapp_tmp_<ULID>`, nạp settings + toàn bộ nội dung Xuất bản theo batch, chờ task, `SwapIndexes`, xoá index cũ; dùng file lock cục bộ để tránh chạy song song; nếu lỗi giữa chừng, giữ nguyên index cũ, xoá index tạm và ghi log lỗi có `requestId`/tên index tạm.

### Import, upload, seed

- **Importer**: `internal/importer` dùng `encoding/json` decoder và kiểm tra field lạ; parser Markdown front matter bằng `gopkg.in/yaml.v3`; validation theo `contracts/import-format.md`; report preview/commit; giới hạn file 5 MB / 1.000 bản ghi; JSON/Markdown; `id` Đoạn ULID; `resolutions` xử lý trùng slug. Validate toàn bộ tệp trước; còn lỗi chặn hoặc xung đột chưa xử lý → không ghi bản ghi nào. Preview trả `phienBan` hiện tại của từng bản ghi sẽ cập nhật; commit nhận `expectedVersions` lấy từ preview và kiểm tra trước khi ghi — lệch → `409 IMPORT_STALE_PREVIEW`, không ghi gì. Khi hợp lệ, ghi tuần tự từng bản ghi trong transaction riêng (Kinh/Truyện/Thần chú + mục con + Đoạn + outbox) kèm điều kiện `phienBan`; lỗi DB giữa chừng dừng ngay, giữ nguyên bản ghi đã ghi và trả `500 IMPORT_PARTIAL_FAILURE` kèm danh sách `daGhi`/`chuaGhi`; lần chạy tiếp dùng preview mới hoặc `bo_qua` bản ghi đã ghi, không tạo trùng.
- **Uploads**: `POST /admin/uploads/anh-bia` — giới hạn body Caddy 6 MB, Go `http.MaxBytesReader` 5 MB; decode ảnh thật bằng `image/jpeg`, `image/png`, `golang.org/x/image/webp` (không tin `Content-Type`); chuẩn hoá hướng theo EXIF trước khi cắt, từ chối ảnh hỏng hoặc `< 64×64`; cắt giữa 16:9, **không phóng to** ảnh nhỏ hơn 1200×675, resize tối đa 1200×675; làm phẳng alpha lên nền trắng `#FFFFFF`; mã hoá lại **JPEG chất lượng 85** (không cần encoder WebP), lưu qua `Storage` với tên `<ULID>.jpg`, trả `{url, width, height}`.
- **Seed**: `internal/seed`: `EnsureAdmin` (theo email, nếu chưa có tạo với `vaiTro=admin`, `emailDaXacMinh=true`; không ghi đè mật khẩu nếu đã tồn tại), `EnsureSampleContent` (kiểm marker slug/`nguon` chứa "Nội dung mẫu"; tạo Bộ/Chủ đề/Tag/Nhóm kinh/Kinh/Truyện/Thần chú mẫu đúng FR-078; tự soạn ngắn; nếu đã có thì bỏ qua; có thể chạy qua lệnh `seed`). Admin seed mặc định khi `SEED_SAMPLE_CONTENT=true`; production có thể tắt.

### Testing backend

- Unit: `labels` (số thành chữ, nhãn 3 mẫu, thứ tự/ghi đè), `ids.Slugify`, `importer` parser/validator (JSON/Markdown fixtures hợp lệ/lỗi), `markdown` escape/render, `personal` ngày/múi giờ/chu kỳ, `auth` password policy, JWT/cookie helpers, `search` snippet marker escape, `ratelimit`.
- Integration (`//go:build integration`): dùng MongoDB replica set + Meili thật qua `TEST_MONGO_URI`/`TEST_MEILI_URL`, khởi động bằng compose test profile (`docker compose -f docker-compose.test.yml up -d`) do Makefile/CI điều phối (tránh phụ thuộc Docker socket trong test runner); reset DB/index giữa các test; test API qua `httptest.Server` với middleware thật; bao phủ các mục trong `quickstart.md` §4 (MongoDB, sync/search, auth, import, personal).

## Frontend Design (Next.js 16 App Router + CSS Modules)

### Định tuyến & chiến lược render

| Route | Render | Ghi chú |
|---|---|---|
| `/` | RSC SSR (fetch `/home` nội bộ, `revalidate = 10`) | Câu kinh mỗi ngày và nội dung mới cập nhật trong ≤10s; metadata + OG mặc định |
| `/kinh`, `/bo/[slug]` | RSC SSR + client filter/tree (searchParams) | Dữ liệu từ `/kinh`, `/bo/{slug}`; tree tương tác client |
| `/kinh/[slug]`, `/kinh/[slug]/[mucSlug]` | RSC SSR (`cache: 'no-store'`, fetch nội dung đầy đủ + chuyển tiếp cookie để `/kinh/{slug}` mở mục con đã đọc gần nhất hoặc mục con đầu tiên nếu không có/không còn tồn tại) + client Reader island | HTML chứa toàn bộ Đoạn của mục con; client hydrate dựng chế độ Sách, bong bóng, tiến độ, Highlight/Ghi chú (gọi `/me/...` nếu đăng nhập); phản ánh Xuất bản/Lưu trữ ngay sau khi ghi |
| `/truyen`, `/truyen/[slug]` | RSC SSR + client reader island | Tương tự đọc Kinh, không có Phẩm |
| `/than-chu`, `/than-chu/[slug]` | RSC SSR + client island cho bộ đếm nhanh/actions | Trang tĩnh 1 trang |
| `/tim-kiem` | Client component (searchParams) | Gọi qua trình duyệt `/api/v1/tim-kiem` (không cần SSR kết quả; metadata tĩnh) |
| `/hom-nay`, `/tu-kinh`, `/ua-thich`, `/ho-so` | Client shell + `AuthGate` | SSR trả khung trang + metadata noindex; AuthGate bootstrap `/auth/me` + refresh single-flight; Go API kiểm quyền |
| `/dang-nhap`, `/dang-ky`, `/quen-mat-khau`, `/dat-lai-mat-khau`, `/xac-minh-email` | RSC tĩnh + client form | Không cache; meta noindex |
| `/admin`, `/admin/*` | Client shell + `AuthGate` (yêu cầu `vaiTro=admin`) | SSR metadata noindex; dữ liệu gọi API qua trình duyệt; nếu chưa đăng nhập → chuyển `/dang-nhap?next=...`; không phải Admin → trang 403 thân thiện |
| `/hoi-dap` | RSC tĩnh placeholder | "Hỏi SutraApp sẽ có ở giai đoạn 2", noindex, không gọi AI |
| `/og/[...slug]`, `/sitemap.xml`, `/robots.txt` | Route handler / metadata files | Ảnh OG động bằng `next/og` `ImageResponse` (font Be Vietnam Pro/Noto Serif self-host đọc từ file), chỉ cho nội dung Xuất bản (slug Nháp/Lưu trữ → 404); sitemap gọi API nội bộ danh sách slug Xuất bản với cache/revalidate ≤10 giây (FR-030); robots chặn `/admin`, `/hom-nay`, `/tu-kinh`, `/ua-thich`, `/ho-so`, `/hoi-dap` |
| Redirect slug cũ | RSC page gọi API nội bộ với `redirect: 'manual'`; nhận `301` → `permanentRedirect(Location)` | Go API trả `301` + `Location` khi slug hiện tại không tồn tại nhưng có `chuyen_huong_slug` trỏ tới nội dung còn `XuatBan`; giữ `mucSlug`/hash nếu hợp lệ; nội dung đích không công khai → `404` |

- **Không dùng `proxy.ts`/middleware cho auth, refresh hoặc redirect slug trong MVP**: mọi kiểm soát quyền nằm ở Go API + `AuthGate` client cho trang cá nhân/admin; redirect slug xử lý ở page-level như bảng trên để tránh logic ẩn.
- **Fetch nội bộ**: helper `serverApi(path, { cookie })` gọi `API_INTERNAL_URL` + chuyển `cookie` header; timeout hợp lý; lỗi mạng → `error.tsx`/`notFound`; không gọi qua Caddy từ trong container (tránh vòng).
- **Browser API client**: `fetch('/api/v1/...', { credentials: 'include', headers: { 'X-Requested-With': 'sutraapp-web', 'Content-Type': 'application/json' } })`; xử lý 401 → single-flight refresh → retry 1 lần → nếu vẫn 401 → `AuthProvider` chuyển trạng thái khách/nhắc đăng nhập; không tự động redirect ngoài trang cá nhân.
- **AuthProvider/AuthGate**: gọi `/auth/me` khi mount; lưu user trong context; `refreshPromise` dùng chung (module-level + Web Locks nếu có, BroadcastChannel thông báo tab khác reload user); khi tab focus lại sau thời gian dài → gọi `/auth/me`/refresh nếu cần; xử lý `ACCOUNT_LOCKED`/`REFRESH_REUSE_DETECTED` → xoá trạng thái, hiện thông báo.
- **Metadata/SEO**: `generateMetadata` cho các trang chi tiết (title/description/OG image `/og/...`, canonical, OpenGraph, Twitter card); JSON-LD dùng schema.org `Book` cho Kinh, `CreativeWork` cho Truyện và Thần chú với tối thiểu `name`, `url`, `image`, `description`, `inLanguage: "vi"` (thêm `datePublished`/`dateModified` khi có), chèn bằng `<script type="application/ld+json">` đã escape an toàn; `alternates.canonical`; `robots` noindex cho trang cá nhân/admin/`/hoi-dap`; sitemap từ API nội bộ chỉ gồm nội dung Xuất bản, làm mới ≤10 giây sau khi Xuất bản/Lưu trữ.

### CSS, theme & component triển khai

- Import trong `app/layout.tsx`: `styles/tokens.css`, `styles/globals.css`, `styles/surfaces.css`; mỗi component có `*.module.css` riêng; không dùng class toàn cục ngoài `globals/surfaces` được quy ước.
- Script inline trong `<head>` đọc `localStorage` (`sutraapp-theme`, `sutraapp-reduced-transparency`, `sutraapp-reader-mode` nếu cần) set `data-theme`/`data-reduced-transparency`/`data-reader-mode` trên `<html>` trước paint; `suppressHydrationWarning` trên `<html lang="vi">`; `<meta name="color-scheme" content="light dark">`. Tránh hydration mismatch bằng cách đọc localStorage trong `useEffect`/lazy state cho các giá trị không set trên `<html>`.
- `surfaces.css`: lớp `.glass`, `.glassStrong` (tối đa 1 khối/màn hình, `blur(20px)`), `.glassFallback` khi không hỗ trợ/giảm trong suốt; dùng `@supports ((backdrop-filter: blur(1px)) or (-webkit-backdrop-filter: blur(1px)))`; `-webkit-` luôn đi kèm; `prefers-reduced-transparency: reduce` và `:root[data-reduced-transparency="true"]` tắt blur; không animate `backdrop-filter`; không đặt kính trong khối preserve-3d.
- Font: self-host `BeVietnamPro-Variable.woff2`/`NotoSerif-Variable.woff2` (subset tiếng Việt + Latin), `@font-face` với `font-display: swap`, `preload` trong layout; `reader` chờ `document.fonts.ready` trước khi phân trang; đo lại khi `document.fonts.onloadingdone`.
- Icon wrapper `Icon` dùng `lucide-react` truyền `strokeWidth={1.75}`, `aria-hidden` mặc định, `size` 16/20/24.
- Component theo `docs/design/DESIGN.md` §3–§4; ưu tiên Server Components, chỉ các leaf tương tác (reader, form, auth provider, theme toggle, filter/tree, toast) có `'use client'`.
- Toast provider nhẹ (context + portal), không thư viện ngoài; modal/sheet dùng `<dialog>` native hoặc custom portal với focus trap; accessible.

### Trình đọc — thiết kế triển khai

- **Cấu trúc component**:
  - `ReaderShell` (client): nhận dữ liệu Kinh/mục con/Đoạn từ server component; quản lý chế độ (`cuon`/`sach`), tuỳ chọn đọc (cỡ chữ, kiểu chữ, theme dùng chung), vị trí Đoạn đang xem, tiến độ, dữ liệu cá nhân (fetch `/me/kinh/{id}/trang-thai` nếu đăng nhập), điều hướng mục con.
  - `ScrollView`: render các Đoạn trong cột đọc; `IntersectionObserver` xác định Đoạn đầu tiên đang xem để lưu tiến độ (debounce ~1–2s, gửi `PUT .../tien-do` khi đổi Đoạn đáng kể, và gửi khi rời trang `visibilitychange`/`beforeunload` nếu có thể); deep link `#doan-<id>` cuộn tới Đoạn (scrollIntoView, highlight nhấn nhẹ nếu không reduced-motion).
  - `BookView`: server component render toàn bộ Đoạn của mục con vào `ReaderContent` (không có JS vẫn đọc được như luồng Cuộn; toàn bộ nội dung có mặt trong HTML SSR). **Đây là cách hiểu nghiệm thu "SSR đầy đủ" ở chế độ Sách (FR-032):** HTML ban đầu chứa mọi Đoạn, không yêu cầu khung trang vật lý trước hydrate. Sau hydrate và khi `document.fonts.ready`, client đo và dựng các trang từ chính dữ liệu Đoạn; tất cả trang được giữ trong DOM, trang không xem ẩn bằng `display:none` + `inert` (không unmount, giữ Ctrl+F/SEO/back-forward; ghi chú đánh đổi `inert` với find-in-page theo nghiên cứu 03). Trước khi phân trang xong vẫn hiển thị luồng Cuộn để tránh nháy.
  - **Đo trang**: mirror container (absolute, `visibility:hidden`, `aria-hidden`, cùng width/font/padding với trang thật, `pointer-events:none`, đặt ngoài luồng nhìn thấy); đo chiều cao từng Đoạn (hoặc dùng hàm `paginateDoan(doan[], pageHeight, styles)`); greedy xếp Đoạn vào trang; Đoạn dài hơn pageHeight: cắt theo ranh giới dòng bằng `Range.getClientRects()` trên text node (dò ký tự/vị trí bằng binary search hoặc `caretPositionFromPoint`), tạo các "phần" của cùng Đoạn với `doanId` + `phanThuTu` + `tiepTheo`; đo lại trên `ResizeObserver` của khung (debounce/rAF), khi đổi cỡ chữ/kiểu chữ, sau `document.fonts.ready`/`onloadingdone`, khi orientation/resize; giữ Đoạn đầu tiên đang xem: trước khi đo lại ghi nhận `anchorDoanId` (Đoạn đầu tiên của spread hiện tại), sau khi đo xong tìm trang chứa Đoạn đó và đặt spread hiện tại.
  - **Bố cục spread**: mobile (< 768px hoặc theo container): 1 trang/spread; desktop: 2 trang/spread; trang đầu mục con ở bên phải + trang trái trống ("trang lót"); ghép cặp trang sau đó (trang 2 bên trái, 3 bên phải…). Hiển thị "Trang x/y" theo chỉ số trang trong mục con hiện tại (trang duy nhất trên mobile; trang phải của spread trên desktop).
  - **Lật trang**: state `spreadIndex`, `flipping` (hướng, tiến độ 0..1 nếu kéo); `PageFlip` render trang hiện tại + bản sao trang đích; CSS 3D trên `.leaf` (`transform-style: preserve-3d; perspective` trên khung; `rotateY` 0 → -180deg; `backface-visibility: hidden` trên `.face` trước/sau; clip/bo góc/bóng trên `.face`; không `overflow` trên khối preserve-3d); transition 350ms `--ease-flip`; khi reduced-motion/máy yếu: không render 3D, đổi `spreadIndex` trực tiếp hoặc trượt `translateX/opacity` ≤140ms. Pointer events: `pointerdown` ghi vị trí; di chuyển > ngưỡng 10–12px theo chiều ngang → bắt đầu kéo (chỉ khi không bắt đầu trên phần tử tương tác); `pointerup`: nếu kéo đủ xa (> 25% chiều rộng hoặc vận tốc đủ) → lật trang, ngược lại đóng; tap không kéo → mở bong bóng Đoạn tại Đoạn được chạm (dùng `data-doan-id` gần nhất). `setPointerCapture`.
  - **Bàn phím**: listener ở container (không khi focus input/textarea/select/contenteditable/dialog mở): `ArrowLeft/PageUp` → trang trước (hoặc mục con trước nếu ở trang đầu), `ArrowRight/Space/PageDown` → trang sau (hoặc mục con kế nếu ở trang cuối), `Home/End` → đầu/cuối mục con.
  - **Tự nối mục con & cuối Kinh**: ở trang cuối mục con, lật tiếp → `router.push` tới `/kinh/{slug}/{mucKeSlug}` khi mục kế tồn tại; ở trang cuối mục con cuối cùng của Kinh (hoặc Kinh chỉ có Toàn văn) → dừng, không tự nối sang Kinh khác và hiện liên kết "Kinh kế tiếp" nếu API trả `kinhKeTiep`; lùi ở trang đầu mục con đầu tiên → dừng, không vượt sang Kinh trước.
  - **URL/history**: `history.pushState`/`router.push` chỉ gọi khi qua biên mục con (hoặc chọn Phẩm/Tụng phẩm trong danh sách mục con), URL `/kinh/{slug}/{mucSlug}`; `history.state` chỉ lưu `mucSlug` + `doanId` neo, không lưu số trang. Trong chế độ Sách, đổi trang trong cùng mục con không đổi URL; cập nhật neo bằng `history.replaceState({ mucSlug, doanId })`. Khi mở URL có hash `#doan-<id>` → sau khi phân trang tìm trang chứa Đoạn và đặt spread tương ứng.
  - **Tiến độ & đánh dấu**: khi Đoạn đầu tiên đang xem thay đổi (debounce) gọi `PUT /me/kinh/{kinhId}/tien-do` nếu đăng nhập; trạng thái `dangLuu` hiển thị nhẹ; nút "Đã đọc xong Phẩm/Tụng phẩm/Kinh" gọi `POST .../doc-xong` (thêm mục con vào `mucConDaXong`); nếu đã xong đổi nhãn "Đã đọc xong" + icon check, có thể đọc lại. Khi mục con/Đoạn đã lưu trong tiến độ bị xoá, server/trang mở lại Kinh theo quy tắc FR-033 (mục con đầu tiên còn hiệu lực); UI bỏ qua mốc mồ côi khi hiển thị.
  - **Highlight/Ghi chú**: sau hydrate gọi `/me/kinh/{kinhId}/trang-thai` (nếu đăng nhập) để lấy highlights/notes; Đoạn có Highlight hiển thị nền `--highlight-wash` + viền trái; bong bóng/sheet cập nhật lạc quan, gọi API, rollback + toast lỗi nếu lỗi; ghi chú lưu debounce hoặc nút "Lưu ghi chú"; Đoạn mồ côi (API trả trong `ghiChu`/`highlights` có `conTonTai=false`) hiển thị trong mục "Neo đã mất" ở cuối/đầu trang hoặc popover thông báo "đoạn không còn trong nội dung" kèm nút xoá.
  - **Truyện**: dùng cùng `ReaderShell` nhưng không có danh sách mục con, không tiến độ/đọc xong, không Lịch tụng; hydrate Highlight/Ghi chú qua `GET /me/truyen/{truyenId}/trang-thai`; dải chạy tên truyện; dừng ở cuối Truyện.
  - **Thần chú**: trang riêng (không ReaderShell sách); `ThanChuBoDemNhanh` state cục bộ reset khi mount/reload; `FavoriteButton`, `AddToTuKinhButton` (mở sheet chọn tủ), `ScheduleForm` (modal; Mục tiêu mặc định `soLanGoiY`, gợi ý nhanh 3/7/21/108). Mọi hành động cá nhân khi Khách dùng `requireLogin` để mở nhắc đăng nhập, không gửi request `/me` ẩn danh và tiếp tục hành động sau đăng nhập.

### Admin UI (client components)

- Dùng chung `DataTable`, `Pagination`, `FilterBar`, `ConfirmDialog`, `Toast`; form theo `docs/design/DESIGN.md` §4.14; `KinhEditorForm` quản lý state phức tạp (danh sách mục con + Đoạn; thêm/xoá/đổi thứ tự; giữ `id` Đoạn hiện có; khi lưu gửi `PUT /admin/kinh/{id}` kèm `phienBan`; xử lý 409 conflict → thông báo tải lại; preview render từ cùng dữ liệu form, tái dùng component trình bày đầu đề/Đoạn của reader ở chế độ tĩnh).
- `ThanChuEditorForm` preview khối Lời chú căn giữa giữ xuống dòng.
- `ImportWizard`: bước chọn tệp → preview (hiển thị bảng lỗi/xung đột, chọn resolution từng dòng) → commit; disable nút khi còn lỗi chặn/xung đột chưa xử lý; gửi lại file trong commit.
- `CoverUpload`: upload multipart, preview 16:9, hiển thị lỗi 413/415.
- `AdminUsers`: bảng, modal xác nhận khoá/đổi vai trò, xử lý lỗi `LAST_ADMIN_PROTECTED`.
- `TagPicker`, `TreeEditor` (Nhóm kinh), `ChuDe` modal, `Bo` form, `Truyen` form.

## API & Security Contracts (tóm tắt)

- Hợp đồng đầy đủ: [contracts/openapi.yaml](./contracts/openapi.yaml), [contracts/error-catalog.md](./contracts/error-catalog.md), [contracts/import-format.md](./contracts/import-format.md), [contracts/interfaces.md](./contracts/interfaces.md).
- **Quy ước response**: JSON; lỗi theo envelope `Error`; `requestId`; không lộ chi tiết nội bộ.
- **Cookie**: `__Host-sutraapp-access` (JWT 15'), `__Host-sutraapp-refresh` (30 ngày, rotate), `__Host-sutraapp-oauth-state` (10 phút); tất cả `Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/`, không `Domain`.
- **Refresh-only-Go**: Next SSR không gọi refresh; `AuthGate` client gọi `/api/v1/auth/refresh` single-flight; Go set cookie mới trực tiếp trên response.
- **CSRF/Origin** + `X-Requested-With: sutraapp-web` + JSON/multipart; rate-limit theo bảng error-catalog.
- **Phân quyền**: 3 lớp — public, `/me` (chỉ dữ liệu của chính Người dùng), `/admin` (Admin). API `/me/*` luôn lọc theo `nguoiDungId` từ JWT `sub`/`sid`, không tin id gửi từ client.
- **Upload/Import**: giới hạn body; decode ảnh thật; preview/commit import; không ghi một phần khi preview/commit còn lỗi chặn.
- **Chuyển hướng slug cũ**: bảng `chuyen_huong_slug` (xem `data-model.md`). Public API `GET /api/v1/kinh/{slug}`, `/kinh/{slug}/{mucSlug}`, `/truyen/{slug}`, `/than-chu/{slug}` khi không tìm thấy slug hiện tại sẽ tra `chuyen_huong_slug`; nếu nội dung đích còn `XuatBan` và chưa xoá mềm → trả `301` kèm `Location` tới slug mới (với `/kinh/{slug}/{mucSlug}`, giữ `mucSlug` nếu còn tồn tại, nếu không chuyển về `/kinh/{slugMoi}`); Next page nhận `301` → `permanentRedirect`. Nội dung đích không công khai → `404`. Admin tạo slug mới trùng một `slugCu` → xoá bản ghi redirect tương ứng.

## Data Model & Indexing Summary

- Nguồn chi tiết: [data-model.md](./data-model.md). Tóm tắt:
  - Nội dung: `bo`, `nhom_kinh`, `kinh`, `muc_con`, `doan`, `truyen`, `chu_de`, `than_chu`, `tag`, `cau_kinh_moi_ngay`, `chuyen_huong_slug`.
  - Người dùng & vận hành: `nguoi_dung`, `phien`, `token_xac_thuc`, `outbox`.
  - Cá nhân: `ua_thich`, `tu_kinh`, `tu_kinh_muc`, `lich_tung`, `lich_tung_ngay`, `tien_do_doc`, `highlight`, `ghi_chu`.
- **Index quan trọng**: unique partial `slug` theo collection; `{kinhId, slug}` unique partial cho `muc_con`; `{lichTungId, ngay}` unique; `{nguoiDungId, doanId}` unique cho `highlight`/`ghi_chu`; `{nguoiDungId, kinhId}` unique cho `tien_do_doc`; `{nguoiDungId, loaiNoiDung, noiDungId}` unique cho `ua_thich`; `{tuKinhId, loaiNoiDung, noiDungId}` unique; unique slot `viTri` 1..20 partial active cho `tu_kinh`; `{trangThai:1, lanThuSauLuc:1}` cho `outbox`; `{slug:1}` unique partial `chu_de`/`tag`; TTL `hetHan` cho `phien`/`token_xac_thuc`; `{ngay:1}` unique `cau_kinh_moi_ngay`; `{loaiNoiDung:1, slugCu:1}` unique `chuyen_huong_slug`.
- **Khởi tạo index & schema**: server chạy `EnsureIndexes` idempotent khi khởi động (dùng `Indexes().CreateMany`); bật `$jsonSchema` validator cho collection chính (tùy chọn, khuyến nghị bật cho enum/required); test integration kiểm index tồn tại & ràng buộc.

## Testing, CI & Quality Gates

- **TDD**: mỗi slice bắt đầu bằng test fail trước (Go unit/integration hoặc Playwright cho UI); code tối thiểu; refactor.
- **Go**: `go test ./...` (unit), `go test -tags=integration ./test/integration/...` (biến môi trường trỏ Mongo rs0 + Meili thật); coverage không đặt ngưỡng cứng toàn repo nhưng các gói `content`, `personal`, `auth`, `importer`, `search` cần test cho mọi nhánh nghiệp vụ chính.
- **Web**: `eslint`, `tsc --noEmit`, `next build`; Playwright e2e (project `mobile-chrome`, `desktop-chromium`, biến thể `reduced-motion` bằng `page.emulateMedia({ reducedMotion: 'reduce' })` hoặc project config); test a11y cơ bản (focus/keyboard/tương phản token có thể bằng script).
- **CI GitHub Actions** (`.github/workflows/ci.yml`):
  1. `lint`: setup Go 1.25 + Node 24; `gofmt -l` (fail nếu có file), `go vet`, ESLint, `tsc --noEmit`.
  2. `unit`: `go test ./...` (không cần service) + `next build` (build web).
  3. `integration`: khởi động `docker compose -f docker-compose.test.yml up -d` (Mongo rs0 + Meili v1.60.1 + Mailpit; chờ healthy), chạy `go test -tags=integration ./test/integration/...`, teardown.
  4. `e2e`: build/up stack Docker Compose (env seed cố định, `SEED_SAMPLE_CONTENT=true`), cài Playwright browsers (`npx playwright install --with-deps chromium`), chạy e2e; upload artifact trace/screenshot khi fail.
  - Gộp `lint+unit` trước, `integration+build+e2e` sau; cache Go modules và npm.
- **Code review**: trước mỗi commit/merge lớn, review 2 trục Standards (AGENTS.md, constitution, ADR, GLOSSARY) và Spec (spec/plan/tasks); `diagnosing-bugs` cho lỗi khó; `retro` cuối phiên dài.

## Deployment & Operations

- **Docker Compose self-host**: các service và volume như trên; `restart: unless-stopped`; healthchecks; giới hạn log (json-file max-size 10m, max-file 3); chạy server với user không phải root nếu được; volume `uploads` mount vào `server` (rw) và `caddy` (ro).
- **Backup**: `make backup` (hoặc cron host) chạy `mongodump` vào thư mục backup ngoài container + nén; ghi chú khôi phục `mongorestore`; không backup Meilisearch (rebuild từ Mongo qua `server reindex`); backup volume `uploads` định kỳ (rsync/tar).
- **Cấu hình production**: `SITE_ADDRESS=tên-miền`, `COOKIE_SECURE=true`, `ALLOWED_ORIGINS=https://tên-miền`, SMTP nhà cung cấp, Google OAuth redirect URI, `SEED_ADMIN_*` chỉ dùng lần đầu (sau đó có thể bỏ/đổi), `SEED_SAMPLE_CONTENT=false` (trừ khi muốn nội dung mẫu), `TRUSTED_PROXIES` theo subnet Docker/Caddy.
- **Vận hành**: `server` log JSON có `requestId`; health `/api/v1/readyz`; cảnh báo khi outbox có nhiều bản ghi `Loi` hoặc `ChoXuLy` tồn đọng (có thể thêm endpoint admin/CLI `outbox stats`, log định kỳ); rate limiter reset khi restart (chấp nhận MVP).
- **Khôi phục sự cố**: Meili lỗi → tìm kiếm báo lỗi, phần đọc chạy; khi Meili trở lại, outbox tiếp tục; nếu index hỏng → `server reindex`; Mongo mất → khôi phục backup + chạy lại; outbox email lỗi → xem Mailpit/log, retry.

## Phase 2 Readiness — AIProvider & Embedding Pipeline (không triển khai trong MVP)

- `server/internal/ai`: khai báo interface `AIProvider` + `MockProvider` theo `contracts/interfaces.md` §3; chỉ compile, không gắn route; cờ env `AI_PROVIDER=mock` không bật bất kỳ tính năng nào.
- `/hoi-dap`: trang placeholder tĩnh (RSC) thông báo "Hỏi SutraApp sẽ có ở giai đoạn 2"; `robots`/metadata `noindex`; không nút nổi trên giao diện; không lưu hội thoại.
- Thiết kế pipeline embedding (ghi nhận trong `contracts/interfaces.md` + `research.md` R-09): `doan_embedding` (chưa tạo), outbox loại `Embedding` (chưa thêm enum/worker trong MVP), chỉ nội dung Xuất bản, trích dẫn tới Đoạn, hạn mức Hỏi SutraApp giai đoạn 2 (Khách 5–10 câu/ngày/IP, Người dùng 50–100 câu/ngày — chỉ ghi chú, không phải yêu cầu MVP). Khi làm giai đoạn 2 phải chạy `/speckit.specify` + `/speckit.plan` riêng và có thể cần ADR mới nếu đổi hạ tầng/model.

## ADR Decisions Needed

**Không cần ADR mới cho MVP.** Mọi quyết định trong kế hoạch này nằm trong khuôn khổ ADR 0001–0012 và các quyết định đã ghi trong `spec.md` Clarifications/Assumptions. Các lựa chọn triển khai thuần kỹ thuật (package nội bộ, worker trong tiến trình Go, rate limiter trong bộ nhớ, `AuthGate` phía client, `chuyen_huong_slug`, JPEG chuẩn hoá ảnh bìa, `server reindex` CLI) không thay đổi quyết định đã có. Nếu trong lúc triển khai muốn thay đổi các điểm sau thì **phải tạo ADR mới đánh số tiếp theo (`0013-...`)** trước khi thực hiện:

1. Thêm Tailwind, CSS-in-JS hoặc UI kit ngoài (trái constitution/ADR 0004/0012).
2. Đổi cơ chế cookie (`__Host-`, Path, SameSite) hoặc cho Next.js SSR/`proxy` tự refresh token (trái ADR 0009).
3. Bỏ MongoDB single-node replica set/transaction hoặc đổi MongoDB sang Atlas (trái ADR 0010).
4. Thay Meilisearch bằng engine khác hoặc tự bỏ dấu nội dung trước khi index (trái ADR 0002/0008).
5. Đưa Hỏi SutraApp/AI, tìm kiếm ngữ nghĩa hoặc bất kỳ tính năng giai đoạn 2 nào vào MVP; tự host model/fine-tune (trái ADR 0007 + Additional Constraints).
6. Đổi mặc định chế độ đọc, bỏ Cuộn/Sách, hoặc thay đổi quy tắc trang chứa trọn Đoạn/SSR đầy đủ (trái ADR 0004/0011).
7. Thay đổi cấu trúc ba mẫu trình bày, Hệ phái, Nhóm kinh, Tụng phẩm/Toàn văn (trái ADR 0006).

## Risks & Mitigations

| Rủi ro | Mức | Giảm thiểu |
|---|---|---|
| Phân trang/lật trang phía client phức tạp, lỗi trên Safari/iOS hoặc khi đổi font/cỡ chữ | Cao | Tách module `lib/reader/paginate.ts` thuần + unit test; mirror container; đo sau `document.fonts.ready`; `ResizeObserver` debounce; test Playwright mobile/desktop + Safari thật; fallback không 3D |
| Hiệu năng lật trang 3D khi có kính | Trung bình | Ngân sách kính ≤ 3–4 khối; khung kính ngoài khối lật; không animate backdrop-filter; `will-change` tạm; fallback tắt blur/tức thì; benchmark máy tầm trung trước khi chốt |
| Đồng bộ Meilisearch lệch/hỏng | Trung bình | Outbox + lease + retry/backoff; idempotent upsert/delete theo parent; rebuild/swap; integration test bật/tắt Meili; cảnh báo outbox tồn |
| Race refresh nhiều tab / reuse detection thu hồi oan | Trung bình | Single-flight + Web Locks/BroadcastChannel; grace window ngắn cho token vừa rotate; test 2 tab đồng thời; log an toàn |
| Rò rỉ dữ liệu cá nhân/nội dung Nháp qua SSR/cache | Cao | Public API chỉ trả Xuất bản; trang cá nhân/admin client-gated + noindex; cache control `no-store` cho nội dung/trang cá nhân; test rò rỉ (slug Nháp trả 404, sitemap không chứa) |
| Ghi đè dữ liệu khi Admin sửa đồng thời | Trung bình | `phienBan` optimistic concurrency; hiển thị thông báo conflict; test 2 phiên sửa cùng lúc |
| Import ghi một phần khi lỗi | Cao | Validate toàn bộ trước; preview/commit; còn lỗi chặn/xung đột → không ghi; transaction theo bản ghi; test tệp lỗi |
| XSS qua Markdown/`_formatted`/OG/JSON-LD | Cao | Escape mọi thứ; Markdown nhẹ whitelist; sentinel highlight; không `dangerouslySetInnerHTML` tuỳ tiện (chỉ sau khi escape/sanitize); CSP header ở Next (khuyến nghị) |
| Rate limit/CSRF/trusted proxy cấu hình sai | Trung bình | Middleware test âm/dương; `SetTrustedProxies`; Caddy truyền đúng header; test integration |
| Cookie `__Host-` không hoạt động do dev HTTP/localhost | Trung bình | Caddy HTTPS local (`tls internal`), hướng dẫn tin CA/Playwright ignoreHTTPSErrors; không nới thuộc tính cookie |
| Vượt giới hạn document MongoDB (16 MB) | Thấp | Đoạn/mục con tách collection; giới hạn FR-080; test import biên |
| Nội dung mẫu vi phạm bản quyền | Cao | Tự soạn ngắn, ghi rõ "Nội dung mẫu", không trích bản dịch còn bản quyền; review trước khi commit |

## Verification & Definition of Done

- [ ] `docker compose up -d --build` chạy sạch từ máy trống; healthchecks xanh; seed Admin + nội dung mẫu chạy idempotent.
- [ ] Tất cả User Story P1–P3 trong `spec.md` có acceptance test tự động (Go integration/Playwright e2e) và pass trên CI.
- [ ] Checklist chất lượng spec 18/18 vẫn đạt; không còn `[NEEDS CLARIFICATION]`; mọi mục trong `contracts/` được triển khai khớp (OpenAPI test/hand-check endpoints).
- [ ] Bảo mật: cookie `__Host-`, refresh rotation/reuse, CSRF/Origin, rate-limit, Google OAuth kiểm đủ trường, auto-link policy, token một lần dùng, không lộ dữ liệu Nháp/Lưu trữ — có test âm/dương.
- [ ] Tìm kiếm: không dấu khớp có dấu, highlight giữ dấu, chỉ Xuất bản, đồng bộ ≤10s, Meili tắt không làm hỏng phần đọc; rebuild/swap hoạt động.
- [ ] Trình đọc: 3 mẫu đầu đề, dải chạy, Cuộn/Sách, mobile 1 trang/desktop 2 trang, giữ Đoạn neo khi đổi cỡ chữ, deep link, nút đọc xong thủ công, SSR đầy đủ, reduced-motion fallback; e2e mobile/desktop/reduced-motion xanh.
- [ ] Cá nhân: Ưa thích, Tủ kinh (giới hạn/không trùng/xoá tủ giữ dữ liệu), Lịch tụng/Hôm nay/Bộ đếm (120/108, tự Hoàn thành, Đánh dấu, "Đặt lại" chỉ cho Thần chú, Kinh đánh dấu/bỏ đánh dấu thủ công, hai lịch trùng độc lập, sửa Mục tiêu từ hôm nay), Tiến độ đọc (kể cả fallback về mục con đầu tiên khi mục con/Đoạn bị xoá), Highlight/Ghi chú kể cả mồ côi, nội dung Lưu trữ hiển thị "không còn công khai" và không sinh mục Hôm nay — pass.
- [ ] Admin: CRUD đủ loại, preview đúng trang đọc, slug đổi có redirect, import preview/commit, Người dùng khoá/mở/đổi vai trò + chặn Admin cuối, Tổng quan khớp — pass.
- [ ] Chất lượng: lint/unit/integration/e2e xanh trên CI; Lighthouse/không cuộn ngang ở zoom 200%; tương phản token AA; không Tailwind/CSS-in-JS/UI kit; thuật ngữ đúng GLOSSARY; không có tính năng giai đoạn 2 nào lọt vào MVP.
- [ ] Tài liệu: README/Makefile/quickstart cập nhật; nếu có quyết định mới phát sinh → ADR mới đánh số tiếp + cập nhật `GLOSSARY.md` (nếu thuật ngữ mới).
