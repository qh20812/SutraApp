---

description: "Task list for SutraApp MVP giai đoạn 1"
---

# Tasks: SutraApp MVP giai đoạn 1 — Nền tảng đọc Kinh điển & tu học cá nhân

**Input**: Design documents from `/specs/001-sutraapp-mvp/`
**Prerequisites**: plan.md, spec.md (user stories P1–P3), research.md, data-model.md, contracts/, quickstart.md, docs/design/DESIGN.md

**Tests**: **BẮT BUỘC theo TDD** — mọi task có nhãn `[TDD]` là **test-first**: viết test trước, chạy và xác nhận test đỏ, rồi mới làm task implementation tương ứng để test xanh.

**Organization**: Task nhóm theo user story để triển khai và kiểm thử độc lập từng vertical slice.

## Legend & Format

- **`[P]`**: có thể chạy song song (file khác nhau, không phụ thuộc task chưa hoàn thành).
- **`[TDD]`** (trong description): task **test-first**; phải viết test và thấy fail trước khi implement task implementation liên kết.
- **`[Seed]`** (trong description): task cần dữ liệu seed thật (`server seed` / `SEED_SAMPLE_CONTENT=true`) hoặc tài khoản Admin seed để chạy/kiểm thử end-to-end.
- **`[USx]`**: user story tương ứng trong `spec.md`.
- Path conventions theo `plan.md`: Go ở `server/`, Next.js ở `web/`, hợp đồng ở `specs/001-sutraapp-mvp/contracts/`.
- Mỗi task implementation có citation `data-model.md: Entity.field` cho các trường có ràng buộc liên quan.

---

## Phase 1: Setup (Walking Skeleton — Docker Compose, Caddy, Go, Next.js, MongoDB, Meilisearch, Mailpit, Makefile, CI)

**Goal**: Dựng walking skeleton chạy được bằng Docker Compose với healthcheck, cấu hình env, Makefile, CI skeleton và smoke test.

**Independent Test**: Từ repo sạch, `docker compose config` hợp lệ; `docker compose up -d --build` đưa tất cả service healthy; `https://localhost/api/v1/healthz` trả 200; `https://localhost/` trả 200.

- [X] T001 [P] Create `.env.example` with all env keys from plan/quickstart (`SITE_ADDRESS`, `ALLOWED_ORIGINS`, `APP_BASE_URL`, `API_INTERNAL_URL`, `MONGO_URI`, `MONGO_DATABASE`, `MEILI_*`, `JWT_SECRET`, `ACCESS_TOKEN_TTL`, `REFRESH_TOKEN_TTL`, `GOOGLE_*`, `SMTP_*`, `UPLOAD_DIR`, `SEED_*`, `TRUSTED_PROXIES`, `COOKIE_SECURE`) and update `.gitignore` for build/test artifacts in `.env.example`, `.gitignore`
- [X] T002 [P] Create `docker-compose.yml` with services `caddy`, `server`, `web`, `mongodb` (`--replSet rs0`), `mongodb-init` (`rs.initiate()` idempotent), `meilisearch` (`v1.60.1`), `mailpit` (dev profile), volumes (`mongo-data`, `meili-data`, `uploads`, `caddy-data`, `caddy-config`), healthchecks, restart policies, log limits and network in `docker-compose.yml`
- [X] T003 [P] Create `docker-compose.test.yml` with MongoDB single-node `rs0`, Meilisearch `v1.60.1`, Mailpit for integration/e2e test harness in `docker-compose.test.yml`
- [X] T004 [P] Create `Caddyfile` single-origin routing: `/api/*` → `server:8080`, `/media/*` → read-only uploads volume, fallback → `web:3000`; local TLS internal for `SITE_ADDRESS=localhost`; body limit 6 MB for upload/import; forwarded headers in `Caddyfile`
- [X] T005 [P] Create multi-stage Go Dockerfile building `/app/server` and non-root runtime in `server/Dockerfile`, `server/.dockerignore`
- [X] T006 [P] Create multi-stage Next.js standalone Dockerfile exposing port 3000 in `web/Dockerfile`, `web/.dockerignore`
- [X] T007 [P] Initialize Go 1.25+ module `sutraapp/server` with dependencies from plan (`gin`, `mongo-driver/v2`, `meilisearch-go`, `golang-jwt/jwt/v5`, `go-mail`, `ulid`, `x/text`, `x/crypto`, `imaging`, `yaml.v3`, `x/oauth2`, `go-oidc`) and package directories in `server/go.mod`, `server/go.sum`
- [X] T008 [P] Initialize Next.js 16 + React 19 + TypeScript project with CSS Modules only (no Tailwind/CSS-in-JS/UI kit), ESLint, Playwright config with explicit projects mobile 390×844 / desktop 1440×900 × reduced-motion on/off (4 projects) and minimal app files in `web/package.json`, `web/tsconfig.json`, `web/next.config.ts`, `web/eslint.config.mjs`, `web/playwright.config.ts`, `web/app/layout.tsx`, `web/app/page.tsx`
- [X] T009 [P] Create `Makefile` targets `up`, `down`, `logs`, `seed`, `test-unit`, `test-integration`, `test-e2e`, `lint`, `build`, `backup`, `reindex`, plus health wait helper in `Makefile`, `scripts/wait-healthy.sh`
- [X] T010 [P] Create CI workflow skeleton with lint, unit, integration, build and e2e jobs with Go/npm caches in `.github/workflows/ci.yml`
- [X] T011 [P] [TDD] Write failing walking-skeleton smoke test verifying compose config, API health, web root and dependency health, plus Go health handler unit test in `scripts/smoke-skeleton.sh`, `server/internal/httpapi/health_test.go`
- [X] T012 Implement minimal Go server with `/api/v1/healthz`, `/api/v1/readyz`, graceful shutdown and Gin engine bootstrap; make T011 pass in `server/cmd/server/main.go`, `server/internal/httpapi/health.go`

**Checkpoint**: Walking skeleton xanh; mọi service khởi động và healthcheck đạt.

---

## Phase 2: Foundational (Shared Backend/Web Infrastructure — Blocking All Stories)

**Goal**: Hạ tầng dùng chung: config, Mongo, outbox, mailer, storage/image, rate-limit, middleware/error envelope, auth guard placeholder, markdown, Meilisearch client/index/worker, design tokens, theme/fonts, API client, và phần chuẩn bị prep-only `AIProvider`/`MockProvider` + placeholder `/hoi-dap` (không triển khai tính năng AI).

**Independent Test**: `go test ./...` xanh; integration test Mongo/Meili xanh trên `docker-compose.test.yml`; Next build xanh; contrast script, Playwright theme test và `hoi-dap-placeholder` xanh; không có route/network/collection embedding nào được tạo.

**⚠️ CRITICAL**: Không bắt đầu user story nào trước khi Phase 2 hoàn tất.

- [X] T013 [P] [TDD] Write failing unit tests for env loading/validation, defaults and secret masking in `server/internal/config/config_test.go`
- [X] T014 Implement config loader/validator with fail-fast required env checks and redacted logging in `server/internal/config/config.go`
- [X] T015 [P] [TDD] Write failing tests for ULID generation and Vietnamese slugify/regex/100-char rule in `server/internal/ids/ids_test.go` (data-model.md: `doan._id`)
- [X] T016 Implement ULID + slugify helpers in `server/internal/ids/ids.go`
- [X] T017 [P] [TDD] Write failing database integration test and shared test harness (replica set ping, transactional drop/reset, collection cleaner) in `server/internal/database/mongo_test.go`, `server/test/testutil/db.go`
- [X] T018 Implement Mongo connect/disconnect, collection accessors and transaction helper in `server/internal/database/mongo.go`, `server/internal/database/tx.go`
- [X] T019 [P] [TDD] Write failing outbox integration tests for lease claim, retry/backoff, stale-lease recovery and completion states in `server/internal/outbox/outbox_test.go`
- [X] T020 Implement durable outbox queue/worker core in `server/internal/outbox/queue.go`, `server/internal/outbox/worker.go` (data-model.md: `outbox.loai`, `outbox.trangThai`, `outbox.duLieu`, `outbox.soLanThu`, `outbox.lanThuSauLuc`, `outbox.leaseHetLuc`, `outbox.loiCuoi`, `outbox.hoanThanhLuc`)
- [X] T021 [P] [TDD] Write failing tests for Mailer interface, SMTP driver configuration, text+HTML template rendering and header-injection rejection in `server/internal/mailer/mailer_test.go`
- [X] T022 Implement `Mailer` interface, `SMTPMailer` (go-mail), `LogMailer` and base Vietnamese templates in `server/internal/mailer/mailer.go`, `server/internal/mailer/smtp.go`, `server/internal/mailer/base_template.go`
- [X] T023 [P] [TDD] Write failing LocalStorage and image-cover tests with fixtures for EXIF orientation, 16:9 center crop, no upscaling, alpha flattened to white, JPEG Q85, corrupt/<64×64 rejection in `server/internal/storage/storage_test.go`, `server/internal/storage/image_test.go`, `server/internal/storage/testdata/`
- [X] T024 Implement `Storage` interface, `LocalStorage` with path-traversal protection and cover image pipeline in `server/internal/storage/storage.go`, `server/internal/storage/local.go`, `server/internal/storage/image.go`
- [X] T025 [P] [TDD] Write failing tests for in-memory rate limiter windows, keys, `Retry-After` and bounded cleanup in `server/internal/ratelimit/ratelimit_test.go`
- [X] T026 Implement rate limiter in `server/internal/ratelimit/ratelimit.go`
- [X] T027 [P] [TDD] Write failing middleware/error tests for Error envelope, request ID, recovery, security headers, trusted proxy and Origin/CSRF checks in `server/internal/httpapi/error_test.go`, `server/internal/httpapi/middleware_test.go`
- [X] T028 Implement error writer and Gin middleware (`RequestID`, `Recovery`, `Logger`, `SecurityHeaders`, `OriginCSRF`, rate-limit hook, `SetTrustedProxies`) in `server/internal/httpapi/errors.go`, `server/internal/httpapi/middleware.go`
- [X] T029 [P] [TDD] Write failing tests for default-deny auth guard, Admin-only enforcement and test principal injection helper in `server/internal/auth/principal_test.go`
- [X] T030 Implement `Principal` context helpers and default-deny `RequireAuth`/`RequireAdmin` placeholder (to be replaced with real sessions in US6) plus test injection helper in `server/internal/auth/principal.go`, `server/internal/auth/guard.go`, `server/test/testutil/auth.go`
- [X] T031 [P] [TDD] Write failing tests for light Markdown rendering (bold/italic/quote), HTML/Word-paste escaping, no raw HTML/WYSIWYG conversion, and `SplitDoan` blank-line splitting in `server/internal/content/markdown_test.go`
- [X] T032 Implement safe Markdown renderer and `SplitDoan` in `server/internal/content/markdown.go`
- [X] T033 [P] [TDD] Write failing unit/integration tests for Meilisearch client timeout/error mapping, index settings (`searchableAttributes`, `filterableAttributes`, `distinctAttribute=parentId`) and index initialization in `server/internal/search/client_test.go`, `server/test/integration/search/index_test.go`
- [X] T034 Implement Meilisearch client with `DisableRetries`, timeout, settings and error mapping to `ErrSearchUnavailable` in `server/internal/search/client.go`, `server/internal/search/index.go`, `server/internal/search/settings.go`, `server/internal/search/errors.go`
- [X] T035 [P] [TDD] Write failing integration tests for generic search outbox consumer (lease, upsert/delete, stale-indexed-document cleanup, retry on Meili failure) in `server/test/integration/search/worker_test.go`
- [X] T036 Implement generic search outbox worker and search document contract in `server/internal/search/worker.go`, `server/internal/search/documents.go`
- [X] T037 [P] [TDD] Write failing contrast token checker validating DESIGN.md WCAG 2.2 AA ratios for light/dark tokens in `web/scripts/check-contrast.mjs`
- [X] T038 [P] Implement design tokens, global styles and glass surfaces per DESIGN.md/ADR 0012 in `web/styles/tokens.css`, `web/styles/globals.css`, `web/styles/surfaces.css`, add `test:contrast` script in `web/package.json`
- [X] T039 [P] [TDD] Write failing Playwright test for theme (Sáng/Tối/Hệ thống) without FOUC, reduced transparency toggle and `prefers-reduced-transparency` fallback in `web/tests/e2e/theme.spec.ts`
- [X] T040 [P] Implement root layout, inline anti-FOUC theme script, self-hosted Vietnamese fonts and theme/transparency toggles in `web/app/layout.tsx`, `web/styles/fonts.css`, `web/public/fonts/`, `web/components/layout/ThemeToggle.tsx`, `web/components/layout/ReducedTransparencyToggle.tsx`
- [X] T041 [P] [TDD] Write failing tests for MVP phase-2 preparation boundary: `AIProvider` interface + deterministic no-network `MockProvider` compile/unit test, config accepts only `AI_PROVIDER=mock`, static `/hoi-dap` placeholder noindex with no AI call/form/floating button, and assert no embedding collection/worker/route exists in `server/internal/ai/ai_test.go`, `server/internal/config/config_test.go`, `web/tests/e2e/hoi-dap-placeholder.spec.ts`
- [X] T042 Implement `AIProvider` interface (Generate/Embed request/response per `contracts/interfaces.md` §3) and deterministic `MockProvider`, `AI_PROVIDER=mock` config validation; no route, network call, worker or embedding collection in `server/internal/ai/provider.go`, `server/internal/ai/mock.go`, `server/internal/config/config.go`
- [X] T043 Implement static `/hoi-dap` RSC placeholder with text "Hỏi SutraApp sẽ có ở giai đoạn 2", `noindex` metadata, no AI call/form/floating button in `web/app/hoi-dap/page.tsx`
- [X] T044 [P] [TDD] Write failing unit tests for browser/SSR API client (URL prefix, credentials, `X-Requested-With`, cookie forwarding, error envelope parsing) in `web/tests/unit/api-client.test.ts`
- [X] T045 Implement API client and formatting helpers, add `test:unit` script in `web/lib/api/client.ts`, `web/lib/format.ts`, `web/package.json`

**Checkpoint**: Foundation ready — các story có thể bắt đầu triển khai theo thứ tự ưu tiên.

---

## Phase 3: User Story 4 — Admin quản trị Bộ, Nhóm kinh, Kinh và ba mẫu trình bày (Priority: P1) 🎯

**Goal**: Domain nội dung Kinh, Bộ, Nhóm kinh; ba mẫu trình bày; nhãn tự sinh/ghi đè; nhãn Tụng phẩm; Kinh editor có preview; optimistic concurrency; slug redirect; outbox tìm kiếm; Admin UI dùng placeholder guard (API thật bị chặn 403 cho tới US6).

**Independent Test**: Với principal Admin inject qua test helper, CRUD Bộ/Nhóm kinh/Kinh qua API; preview khớp ba mẫu; validate FR-080; phienBan conflict 409; xoá mềm Đoạn tạo tombstone; slug đổi tạo redirect; outbox `TimKiem` được ghi; Playwright mocked test Admin editor/preview xanh (chưa cần login thật).

### Tests for User Story 4 (TDD — viết trước, xác nhận fail)

- [X] T046 [P] [US4] [TDD] Write failing unit tests for labels/template engine: 3 templates, `Phẩm Thứ Nhất…` up to 500, Tụng phẩm `TỤNG PHẨM I…`, override preserved on reorder, Kinh số N counts all non-deleted Kinh incl. Nháp/Lưu trữ, Tụng phẩm override in `server/internal/content/labels_test.go`
- [X] T047 [US4] [TDD] Write failing integration tests for `bo` and `nhom_kinh` indexes, CRUD, tree ordering, cycles, cross-Bộ rejection, unique slug per Bộ in `server/test/integration/content/bo_nhom_test.go` (data-model.md: `bo.slug`, `bo.ten`, `bo.hePhai`, `bo.mauTrinhBay`, `bo.thuTu`, `bo.daXoa`, `bo.deletedAt`; `nhom_kinh.boId`, `nhom_kinh.chaId`, `nhom_kinh.ten`, `nhom_kinh.slug`, `nhom_kinh.toTienIds`, `nhom_kinh.thuTu`, `nhom_kinh.daXoa`, `nhom_kinh.deletedAt`)
- [X] T048 [US4] [TDD] Write failing integration tests for `kinh`/`muc_con`/`doan`/`chuyen_huong_slug` indexes, CRUD, shape validation, FR-080 limits, `phienBan` conflict, soft-delete/tombstone, slug redirect, outbox enqueue in `server/test/integration/content/kinh_test.go` (data-model.md: `kinh.slug`, `kinh.ten`, `kinh.boId`, `kinh.nhomKinhId`, `kinh.nhanSoKinh`, `kinh.anhBia`, `kinh.tagIds`, `kinh.trangThai`, `kinh.thuTu`, `kinh.xuatBanLuc`, `kinh.phienBan`, `kinh.daXoa`, `kinh.deletedAt`; `muc_con.kinhId`, `muc_con.loai`, `muc_con.ten`, `muc_con.nhanGhiDe`, `muc_con.slug`, `muc_con.thuTu`, `muc_con.daXoa`, `muc_con.deletedAt`; `doan._id`, `doan.loaiNoiDung`, `doan.kinhId`, `doan.mucConId`, `doan.truyenId`, `doan.thuTu`, `doan.noiDung`, `doan.daXoa`, `doan.deletedAt`; `chuyen_huong_slug.loaiNoiDung`, `chuyen_huong_slug.slugCu`, `chuyen_huong_slug.noiDungId`, `chuyen_huong_slug.slugMoi`)
- [X] T049 [US4] [TDD] Write failing unit/integration tests for publish/archive/republish/soft-delete transitions updating `xuatBanLuc`/`phienBan` and enqueueing `TimKiem` in same transaction in `server/internal/content/status_test.go`
- [X] T050 [US4] [TDD] Write failing HTTP handler tests for `/admin/bo`, `/admin/nhom-kinh`, `/admin/kinh` CRUD, slug/limit errors, 409 conflict, 403 with placeholder guard and error envelope in `server/internal/httpapi/admin_content_test.go`
- [X] T051 [P] [US4] [TDD] Write failing Playwright mocked tests for Admin Bộ/Nhóm kinh/Kinh pages, tree editor, Kinh editor 3 templates, live preview, reorder labels, validation errors, 409 conflict banner, structured form only (no `contenteditable`/WYSIWYG; HTML/Word paste treated as plain text/escaped) in `web/tests/e2e/admin-kinh-mocked.spec.ts`

### Implementation for User Story 4

- [X] T052 [US4] Implement content label/template engine and Vietnamese number-to-words helper in `server/internal/content/labels.go`
- [X] T053 [US4] Implement `bo` and `nhom_kinh` repositories/services, validators, indexes and tree-path/breadcrumb logic in `server/internal/content/bo.go`, `server/internal/content/nhom_kinh.go` (data-model.md: `bo.slug`, `bo.ten`, `bo.hePhai`, `bo.mauTrinhBay`, `bo.thuTu`, `bo.daXoa`, `bo.deletedAt`; `nhom_kinh.boId`, `nhom_kinh.chaId`, `nhom_kinh.ten`, `nhom_kinh.slug`, `nhom_kinh.toTienIds`, `nhom_kinh.thuTu`, `nhom_kinh.daXoa`, `nhom_kinh.deletedAt`)
- [X] T054 [US4] Implement `kinh`, `muc_con`, `doan`, `chuyen_huong_slug` repositories/services with FR-080 limits, stable ULID/tombstone, slug redirect map and indexes in `server/internal/content/kinh.go`, `server/internal/content/muc_con.go`, `server/internal/content/doan.go`, `server/internal/content/slug_redirect.go` (data-model.md: `kinh.slug`, `kinh.ten`, `kinh.boId`, `kinh.nhomKinhId`, `kinh.nhanSoKinh`, `kinh.anhBia`, `kinh.tagIds`, `kinh.trangThai`, `kinh.thuTu`, `kinh.xuatBanLuc`, `kinh.phienBan`, `kinh.daXoa`, `kinh.deletedAt`; `muc_con.kinhId`, `muc_con.loai`, `muc_con.ten`, `muc_con.nhanGhiDe`, `muc_con.slug`, `muc_con.thuTu`, `muc_con.daXoa`, `muc_con.deletedAt`; `doan._id`, `doan.loaiNoiDung`, `doan.kinhId`, `doan.mucConId`, `doan.truyenId`, `doan.thuTu`, `doan.noiDung`, `doan.daXoa`, `doan.deletedAt`; `chuyen_huong_slug.loaiNoiDung`, `chuyen_huong_slug.slugCu`, `chuyen_huong_slug.noiDungId`, `chuyen_huong_slug.slugMoi`)
- [X] T055 [US4] Implement shared content state-transition helper and outbox `TimKiem` enqueue helper in `server/internal/content/status.go`
- [X] T056 [US4] Implement Admin Bộ/Nhóm kinh/Kinh HTTP handlers and routes with Admin guard placeholder in `server/internal/httpapi/admin_content.go`, `server/internal/app/routes.go`
- [X] T057 [P] [US4] Implement shared UI primitives (Button, Input, Select, Modal, Sheet, Toast, Badge, Tabs, Pagination, Skeleton, EmptyState, ErrorState, ConfirmDialog), admin shell/sidebar and data table in `web/components/ui/`, `web/app/admin/layout.tsx`, `web/components/layout/AdminSidebar.tsx`, `web/components/admin/DataTable.tsx`
- [X] T058 [US4] Implement Admin Bộ/Nhóm kinh/Kinh pages, tree editor, Kinh editor form and live preview reusing reader heading/markdown presentation in `web/app/admin/bo/page.tsx`, `web/app/admin/kinh/page.tsx`, `web/app/admin/kinh/[id]/page.tsx`, `web/components/admin/KinhEditorForm.tsx`, `web/components/admin/KinhPreview.tsx`, `web/components/admin/TreeEditor.tsx`, `web/components/reader/MarkdownContent.tsx`, `web/components/reader/HeadingBlock.tsx`

**Checkpoint**: User Story 4 độc lập xanh ở tầng domain/API (guard test injected); Admin UI mocked xanh; chưa cần đăng nhập thật.

---

## Phase 4: User Story 5 — Admin quản trị Truyện, Chủ đề, Thần chú và upload ảnh bìa (Priority: P1)

**Goal**: Domain Truyện/Chủ đề/Tag/Thần chú, upload ảnh bìa, admin CRUD UI và đồng bộ Meilisearch theo nội dung (chỉ Xuất bản).

**Independent Test**: CRUD Chủ đề/Tag/Truyện/Thần chú; xoá Chủ đề/Tag IN_USE 409; đổi slug Chủ đề cascade; upload ảnh chuẩn hoá; xuất bản/sửa/lưu trữ/xoá/slug change cập nhật Meili/document outbox trong test tích hợp.

### Tests for User Story 5 (TDD — viết trước, xác nhận fail)

- [X] T059 [US5] [TDD] Write failing integration tests for `chu_de`, `tag`, `truyen`, `than_chu` indexes/CRUD/IN_USE/cascade slug/tag references/limits/linked Kinh visibility in `server/test/integration/content/taxonomy_truyen_thanchu_test.go` (data-model.md: `chu_de.slug`, `chu_de.ten`, `chu_de.thuTu`, `chu_de.daXoa`, `chu_de.deletedAt`; `tag.slug`, `tag.ten`, `tag.daXoa`, `tag.deletedAt`; `truyen.slug`, `truyen.ten`, `truyen.nguonTrichDan`, `truyen.chuDe`, `truyen.anhBia`, `truyen.trangThai`, `truyen.thuTu`, `truyen.xuatBanLuc`, `truyen.phienBan`, `truyen.daXoa`, `truyen.deletedAt`; `than_chu.slug`, `than_chu.ten`, `than_chu.loaiChu`, `than_chu.loiChu`, `than_chu.yNghiaCongDung`, `than_chu.cachTung`, `than_chu.soLanGoiY`, `than_chu.nguon`, `than_chu.kinhLienQuanId`, `than_chu.tagIds`, `than_chu.anhBia`, `than_chu.trangThai`, `than_chu.thuTu`, `than_chu.xuatBanLuc`, `than_chu.phienBan`, `than_chu.daXoa`, `than_chu.deletedAt`)
- [X] T060 [P] [US5] [TDD] Write failing integration tests for Meilisearch content sync: publish/edit/archive/republish/soft-delete/slug change reflected within worker, only `XuatBan` docs indexed, stale docs removed, href/labels correct in `server/test/integration/search/content_sync_test.go`
- [X] T061 [P] [US5] [TDD] Write failing HTTP handler tests for `/admin/chu-de`, `/admin/tag`, `/admin/truyen`, `/admin/than-chu`, `/admin/uploads/anh-bia` (EXIF/alpha/small/corrupt, 413/415/400) in `server/internal/httpapi/admin_content2_test.go`
- [X] T062 [P] [US5] [TDD] Write failing Playwright mocked tests for Admin Truyện/Chủ đề/Thần chú pages, cover upload preview and structured text editors (no `contenteditable`/WYSIWYG; HTML/Word paste treated as plain text/escaped) in `web/tests/e2e/admin-content2-mocked.spec.ts`

### Implementation for User Story 5

- [X] T063 [US5] Implement `chu_de` and `tag` repositories/services with IN_USE checks, slug cascade on Chủ đề update and indexes in `server/internal/content/chu_de.go`, `server/internal/content/tag.go` (data-model.md: `chu_de.slug`, `chu_de.ten`, `chu_de.thuTu`, `chu_de.daXoa`, `chu_de.deletedAt`; `tag.slug`, `tag.ten`, `tag.daXoa`, `tag.deletedAt`)
- [X] T064 [US5] Implement `truyen` repository/service with Chủ đề validation, FR-080 limits and state transitions/outbox in `server/internal/content/truyen.go` (data-model.md: `truyen.slug`, `truyen.ten`, `truyen.nguonTrichDan`, `truyen.chuDe`, `truyen.anhBia`, `truyen.trangThai`, `truyen.thuTu`, `truyen.xuatBanLuc`, `truyen.phienBan`, `truyen.daXoa`, `truyen.deletedAt`)
- [X] T065 [US5] Implement `than_chu` repository/service with enum validation, text limits, linked Kinh, state transitions/outbox and rule that editing `soLanGoiY` never changes existing `lich_tung.mucTieu` in `server/internal/content/than_chu.go` (data-model.md: `than_chu.slug`, `than_chu.ten`, `than_chu.loaiChu`, `than_chu.loiChu`, `than_chu.yNghiaCongDung`, `than_chu.cachTung`, `than_chu.soLanGoiY`, `than_chu.nguon`, `than_chu.kinhLienQuanId`, `than_chu.tagIds`, `than_chu.anhBia`, `than_chu.trangThai`, `than_chu.thuTu`, `than_chu.xuatBanLuc`, `than_chu.phienBan`, `than_chu.daXoa`, `than_chu.deletedAt`)
- [X] T066 [US5] Implement content-specific Meilisearch document builders and outbox hooks for Kinh/Truyện/Thần chú in `server/internal/search/content_docs.go`, `server/internal/content/search_hooks.go`
- [X] T067 [US5] Implement Admin taxonomy/Truyện/Thần chú HTTP handlers and cover upload handler using `Storage` image pipeline in `server/internal/httpapi/admin_taxonomy.go`, `server/internal/httpapi/admin_truyen.go`, `server/internal/httpapi/admin_thanchu.go`, `server/internal/httpapi/admin_upload.go`
- [X] T068 [US5] Implement Admin Truyện/Chủ đề/Thần chú pages, Truyện editor, Thần chú editor, Chủ đề list, Tag picker and CoverUpload UI in `web/app/admin/truyen/page.tsx`, `web/app/admin/truyen/[id]/page.tsx`, `web/app/admin/chu-de/page.tsx`, `web/app/admin/than-chu/page.tsx`, `web/app/admin/than-chu/[id]/page.tsx`, `web/components/admin/TruyenEditorForm.tsx`, `web/components/admin/ThanChuEditorForm.tsx`, `web/components/admin/CoverUpload.tsx`, `web/components/admin/ChuDeList.tsx`, `web/components/admin/TagPicker.tsx`

**Checkpoint**: User Story 5 xanh độc lập; content sync Meili xanh; admin content UI mocked xanh.

---

## Phase 5: User Story 6 — Tài khoản, đăng nhập và xác thực (Priority: P2)

**Goal**: Đăng ký/đăng nhập email+mật khẩu, xác minh email, quên/đặt lại mật khẩu, Google OAuth (PKCE/state/nonce/ID token/auto-link), refresh rotation + thu hồi + grace window, hồ sơ/đổi mật khẩu, cookie `__Host-`, CSRF/rate-limit, thay guard placeholder bằng auth thật.

**Independent Test**: Auth integration test xanh với Mongo rs0 + Mailpit; cookie flags đúng; refresh reuse thu hồi family; Google mock kiểm đủ trường; hồ sơ và đổi mật khẩu; Admin requests thực sự dùng phiên Admin; Playwright mocked auth UI và guest guard/pending action xanh.

### Tests for User Story 6 (TDD — viết trước, xác nhận fail)

- [X] T069 [P] [US6] [TDD] Write failing unit tests for password policy/hash, one-time token generation/hash, JWT claims/algorithm and cookie attribute builders in `server/internal/auth/password_test.go`, `server/internal/auth/tokens_test.go`, `server/internal/auth/jwt_test.go`, `server/internal/auth/cookies_test.go`
- [ ] T070 [US6] [TDD] Write failing integration tests for auth repository/indexes and flows: register, verify, login, forgot/reset (uniform response/no auto-login/revoke sessions), refresh rotation/grace/two-tab/reuse family revoke, logout, change password, locked account and Google auto-link cases in `server/test/integration/auth/auth_flow_test.go` (data-model.md: `nguoi_dung.email`, `nguoi_dung.matKhauHash`, `nguoi_dung.googleId`, `nguoi_dung.vaiTro`, `nguoi_dung.biKhoa`, `nguoi_dung.emailDaXacMinh`, `nguoi_dung.tenHienThi`, `nguoi_dung.anhDaiDien`, `nguoi_dung.muiGio`; `phien.nguoiDungId`, `phien.tokenHash`, `phien.familyId`, `phien.hetHan`, `phien.daThuHoi`, `phien.thayTheBoiId`, `phien.thuHoiLuc`, `phien.taoLuc`, `phien.lanDungCuoi`; `token_xac_thuc.nguoiDungId`, `token_xac_thuc.loai`, `token_xac_thuc.tokenHash`, `token_xac_thuc.hetHan`, `token_xac_thuc.daDungLuc`)
- [ ] T071 [P] [US6] [TDD] Write failing tests for auth email templates and token-on-send outbox handler (hash stored only, old unused tokens invalidated, no raw token in logs/DB) in `server/internal/mailer/auth_templates_test.go`, `server/internal/auth/email_outbox_test.go`
- [ ] T072 [P] [US6] [TDD] Write failing unit tests for Google OAuth PKCE/state/nonce and ID-token verification (`iss`, `aud`, `exp`, `iat`, `nonce`, `email_verified`, `sub` key) using local JWKS in `server/internal/auth/google_test.go`
- [ ] T073 [P] [US6] [TDD] Write failing HTTP handler tests for `/auth/*`, `/me/profile`, `/me/change-password`: Set-Cookie `__Host-`, CSRF/Origin, rate-limit 429, refresh, Google callback, auth guard real integration and locked account in `server/internal/httpapi/auth_test.go`
- [ ] T074 [P] [US6] [TDD] Write failing Playwright mocked tests for auth UI forms/errors, email verification GET→POST, forgot/reset, Google callback error states and refresh single-flight coalescing in `web/tests/e2e/auth-mocked.spec.ts`
- [ ] T075 [P] [US6] [TDD] Write failing unit tests for `requireLogin` pure guard/pending-action store: anonymous guard result, pending action serialize/read/clear after login, safe internal return URL validation in `web/tests/unit/require-login.test.ts`

### Implementation for User Story 6

- [X] T076 [US6] Implement password hashing/policy, token generators/hash, JWT issuer/parser and `__Host-` cookie helpers in `server/internal/auth/password.go`, `server/internal/auth/tokens.go`, `server/internal/auth/jwt.go`, `server/internal/auth/cookies.go`
- [ ] T077 [US6] Implement `nguoi_dung`, `phien`, `token_xac_thuc` repositories, indexes, TTL indexes and atomic consume helpers in `server/internal/auth/repository.go` (data-model.md: `nguoi_dung.email`, `nguoi_dung.matKhauHash`, `nguoi_dung.googleId`, `nguoi_dung.vaiTro`, `nguoi_dung.biKhoa`, `nguoi_dung.emailDaXacMinh`, `nguoi_dung.tenHienThi`, `nguoi_dung.anhDaiDien`, `nguoi_dung.muiGio`; `phien.nguoiDungId`, `phien.tokenHash`, `phien.familyId`, `phien.hetHan`, `phien.daThuHoi`, `phien.thayTheBoiId`, `phien.thuHoiLuc`, `phien.taoLuc`, `phien.lanDungCuoi`; `token_xac_thuc.nguoiDungId`, `token_xac_thuc.loai`, `token_xac_thuc.tokenHash`, `token_xac_thuc.hetHan`, `token_xac_thuc.daDungLuc`)
- [ ] T078 [US6] Implement auth service: register/login/logout/verify-email/reset-password/refresh rotation+grace+reuse/change-password/session revocation/lock checks in `server/internal/auth/service.go`
- [ ] T079 [US6] Implement auth email templates and outbox email handler (token generated at send, hash stored, old tokens invalidated) in `server/internal/mailer/auth_templates.go`, `server/internal/auth/email_outbox.go`
- [ ] T080 [US6] Implement Google OAuth client/callback flow with PKCE, state/nonce cookie and full ID-token validation + ADR 0009 auto-link policy in `server/internal/auth/google.go`
- [ ] T081 [US6] Implement auth/profile HTTP handlers and wire real `RequireAuth`/`RequireAdmin` session checks replacing default-deny placeholder in `server/internal/httpapi/auth.go`, `server/internal/httpapi/me_profile.go`, `server/internal/auth/guard.go`, `server/internal/app/routes.go`
- [ ] T082 [US6] Implement auth pages/forms (login, register, forgot, reset, verify email) in `web/app/dang-nhap/page.tsx`, `web/app/dang-ky/page.tsx`, `web/app/quen-mat-khau/page.tsx`, `web/app/dat-lai-mat-khau/page.tsx`, `web/app/xac-minh-email/page.tsx`, `web/components/auth/`
- [ ] T083 [US6] Implement `AuthProvider`/`AuthGate` with single-flight refresh (Web Locks/BroadcastChannel), profile page and wrap admin layout with real admin guard in `web/lib/auth/AuthProvider.tsx`, `web/lib/auth/AuthGate.tsx`, `web/lib/auth/refresh.ts`, `web/app/ho-so/page.tsx`, `web/app/admin/layout.tsx`
- [ ] T084 [US6] Implement `requireLogin` helper, pending-action store and `LoginPrompt` modal; wire into `AuthProvider`/`AuthGate` and `UserMenu`; personal components must call it instead of sending `/me` writes as Khách in `web/lib/auth/requireLogin.ts`, `web/components/auth/LoginPrompt.tsx`, `web/lib/auth/AuthProvider.tsx`, `web/components/layout/UserMenu.tsx`

**Checkpoint**: Auth thật thay guard placeholder; Admin CRUD giờ truy cập được bằng Admin thật; guest personal action prompt/pending-action helper hoạt động; US6 xanh độc lập.

---

## Phase 6: User Story 11 — Admin import nội dung, quản trị Người dùng và Tổng quan (Priority: P3)

**Goal**: Import JSON/Markdown preview/commit có xung đột slug, expectedVersions stale 409, partial failure report; quản trị Người dùng (khoá/mở, vai trò, chặn Admin cuối, không xoá cứng); Tổng quan; UI mocked.

**Independent Test**: Import preview/commit xanh cho 3 loại nội dung; lỗi chặn 0 bản ghi; stale 409; partial failure report; Admin users chặn hạ Admin cuối; overview khớp.

> **Ghi chú thứ tự**: Các task import (T085–T092) chỉ phụ thuộc Phase 3–4 nên có thể kéo lên chạy song song sau US5 nếu muốn; các task Người dùng/Tổng quan (T093–T096) phụ thuộc US6.

### Tests for User Story 11 (TDD — viết trước, xác nhận fail)

- [ ] T085 [P] [US11] [TDD] Write failing importer unit tests for JSON (`schemaVersion`, one content type/file, limits) and Markdown (front matter, `##`, blank-line Đoạn, Nam tông/Tụng phẩm/Toàn văn, simple YAML errors), error codes by row (incl. `HTML_NOT_ALLOWED` for HTML tags, no WYSIWYG/Word conversion) and Chủ đề/Tag rules in `server/internal/importer/parser_test.go`
- [ ] T086 [US11] [TDD] Write failing import integration tests: preview/commit, 3 slug resolutions, no writes on blocking errors/conflicts, default Nháp, `expectedVersions` mismatch → `409 IMPORT_STALE_PREVIEW`, DB failure midway → `500 IMPORT_PARTIAL_FAILURE` with `daGhi`/`chuaGhi`, HTML content rejection (no free HTML), outbox `TimKiem` for Xuất bản in `server/test/integration/importer/import_test.go`
- [ ] T087 [P] [US11] [TDD] Write failing HTTP handler tests for multipart `/admin/import/preview`, `/admin/import/commit` (size limit, resolutions/expectedVersions JSON parse, 422/409/500 responses) in `server/internal/httpapi/admin_import_test.go`
- [ ] T088 [P] [US11] [TDD] Write failing Playwright mocked tests for ImportWizard file→preview errors/conflicts→resolutions→commit, stale preview 409 and partial failure report in `web/tests/e2e/admin-import-mocked.spec.ts`
- [ ] T089 [US11] [TDD] Write failing integration tests for Admin users endpoints and overview: lock/unlock, role change, last-admin protection, no hard delete, role/status counts in `server/test/integration/users/admin_users_test.go`
- [ ] T090 [US11] [TDD] Write failing Playwright mocked tests for Admin users list/lock/role modal + last-admin error and overview cards in `web/tests/e2e/admin-users-mocked.spec.ts`

### Implementation for User Story 11

- [ ] T091 [US11] Implement importer types/JSON parser/Markdown parser and row-level validation in `server/internal/importer/types.go`, `server/internal/importer/parser.go`, `server/internal/importer/markdown.go`
- [ ] T092 [US11] Implement import service: re-validate, resolutions, `expectedVersions` check, per-record transaction with `phienBan` condition, partial-failure report and outbox enqueue in `server/internal/importer/service.go` (data-model.md: `kinh.phienBan`, `truyen.phienBan`, `than_chu.phienBan`; `kinh.slug`, `truyen.slug`, `than_chu.slug`)
- [ ] T093 [US11] Implement import HTTP handlers/routes with multipart limits in `server/internal/httpapi/admin_import.go`, `server/internal/app/routes.go`
- [ ] T094 [US11] Implement ImportWizard page with preview table/errors/conflicts/resolutions and expectedVersions payload in `web/app/admin/import/page.tsx`, `web/components/admin/ImportWizard.tsx`
- [ ] T095 [US11] Implement Admin user management service and handlers + overview counts in `server/internal/users/admin.go`, `server/internal/httpapi/admin_users.go`, `server/internal/httpapi/admin_overview.go`
- [ ] T096 [US11] Implement Admin users/overview pages and components in `web/app/admin/nguoi-dung/page.tsx`, `web/app/admin/page.tsx`, `web/components/admin/AdminUsers.tsx`, `web/components/admin/AdminOverviewCards.tsx`

**Checkpoint**: Import & Admin users & Tổng quan xanh độc lập; Admin CRUD/auth dùng dữ liệu thật.

---

## Phase 7: User Story 1 — Khách đọc Kinh với hai chế độ Cuộn và Sách (Priority: P1) 🎯

**Goal**: Public Kinh APIs + SSR reader pages; 3 templates; Cuộn (default) và Sách; pagination client giữ toàn bộ Đoạn SSR; lật trang 3D/reduced-motion; bàn phím/vuốt; deep link; auto nối mục con; end-of-Kinh Kinh kế tiếp; Tiến độ fallback.

**Independent Test**: Public API chỉ trả Kinh Xuất bản; slug cũ 301; 3 template đúng; Playwright mocked reader tests xanh cho desktop/mobile, SSR no-JS, Cuộn/Sách, lật trang, giữ Đoạn neo, deep link, reduced-motion; backend tier test độc lập.

### Tests for User Story 1 (TDD — viết trước, xác nhận fail)

- [ ] T097 [P] [US1] [TDD] Write failing integration tests for public Kinh APIs: `/bo`, `/bo/{slug}`, `/kinh`, `/kinh/{slug}`, `/kinh/{slug}/{mucSlug}`, only Xuất bản, 3 template metadata, prev/next, next Kinh, `/kinh/{slug}` resume progress or fallback first active mục con, slug redirect 301/404 in `server/test/integration/content/public_kinh_test.go`
- [ ] T098 [P] [US1] [TDD] Write failing HTTP handler tests for public Kinh routes, 301 Location header and 404 for Nháp/Lưu trữ in `server/internal/httpapi/public_kinh_test.go`
- [ ] T099 [P] [US1] [TDD] Write failing Playwright mocked tests for Kinh reader core: SSR content without JS, Cuộn default, Sách toggle remembered, 1 page mobile/2 pages desktop, first page left blank + header block, running header from page 2, page flip buttons/keys/swipe, auto-continue next mục con + URL, Toàn văn end + "Kinh kế tiếp", deep link, reduced motion no 3D in `web/tests/e2e/reader-kinh-core.spec.ts`
- [ ] T100 [P] [US1] [TDD] Write failing Playwright mocked tests for pagination: whole Đoạn per page, long Đoạn split only when necessary, font-size/typeface/resize reflow preserves first visible Đoạn anchor, no lost/duplicated content, "Trang x/…" display in `web/tests/e2e/reader-kinh-pagination.spec.ts`

### Implementation for User Story 1

- [ ] T101 [US1] Implement public Kinh query service: only `XuatBan`, 3 template metadata via labels, prev/next, next Kinh in same Bộ/Nhóm kinh, progress resume + fallback first active mục con, slug redirect resolution in `server/internal/content/public_kinh.go`
- [ ] T102 [US1] Implement public Kinh HTTP handlers (`/bo`, `/kinh`, `/kinh/{slug}`, `/kinh/{slug}/{mucSlug}`) with 301/404 and cookie-aware resume in `server/internal/httpapi/public_kinh.go`, `server/internal/app/routes.go`
- [ ] T103 [US1] Implement reader pagination/refs/anchor/preference modules (mirror measure, Range.getClientRects, `document.fonts.ready` reflow, localStorage keys) in `web/lib/reader/pagination.ts`, `web/lib/reader/anchors.ts`, `web/lib/reader/prefs.ts`
- [ ] T104 [P] [US1] Implement `ReaderShell`, `ScrollView`, `ReaderToolbar`, `TocPopover`, `FinishButton` client components using SSR data in `web/components/reader/ReaderShell.tsx`, `web/components/reader/ScrollView.tsx`, `web/components/reader/ReaderToolbar.tsx`, `web/components/reader/TocPopover.tsx`, `web/components/reader/FinishButton.tsx` (data-model.md: `kinh.nhanSoKinh`, `muc_con.nhanGhiDe`, `muc_con.slug`, `doan._id`)
- [ ] T105 [P] [US1] Implement `BookView` and `PageFlip` 3D with `display:none`+`inert` hidden pages, pointer/touch/keyboard navigation, reduced-motion/weak-device fallback in `web/components/reader/BookView.tsx`, `web/components/reader/PageFlip.tsx`
- [ ] T106 [P] [US1] Implement `DoanBubble` shell for Highlight/Ghi chú/Sao chép with manual callbacks (personal APIs wired in US9) in `web/components/reader/DoanBubble.tsx`
- [ ] T107 [US1] Implement SSR Kinh reader pages with `cache: 'no-store'`, cookie forward for resume, 301 redirect handling and ReaderShell/BookView mounting in `web/app/kinh/[slug]/page.tsx`, `web/app/kinh/[slug]/[mucSlug]/page.tsx`, `web/app/bo/[slug]/page.tsx`

**Checkpoint**: Public Kinh API + reader UI mocked xanh; SSR full content, Cuộn/Sách, pagination, deep link, reduced-motion đạt.

---

## Phase 8: User Story 2 — Khách đọc Truyện và Thần chú (Priority: P1)

**Goal**: Public Truyện/Thần chú detail APIs/SSR pages; Truyện dùng reader hai chế độ không Phẩm; Thần chú trang tĩnh một trang, Bộ đếm nhanh không lưu, liên kết Kinh liên quan ẩn nếu không Xuất bản, không công tắc Sách.

**Independent Test**: Public detail chỉ Xuất bản; 301 redirect; Truyện reader xanh; Thần chú layout/linked Kinh visibility/Bộ đếm nhanh reset xanh.

### Tests for User Story 2 (TDD — viết trước, xác nhận fail)

- [ ] T108 [P] [US2] [TDD] Write failing integration tests for `/truyen/{slug}`, `/than-chu/{slug}`: only Xuất bản, 301, Truyện no Phẩm/Running header text, Thần chú fields/linked Kinh hidden when Kinh not Xuất bản in `server/test/integration/content/public_truyen_thanchu_test.go`
- [ ] T109 [P] [US2] [TDD] Write failing handler tests for public Truyện/Thần chú detail endpoints in `server/internal/httpapi/public_truyen_thanchu_test.go`
- [ ] T110 [P] [US2] [TDD] Write failing Playwright mocked tests for Truyện reader two modes/long Đoạn/pagination + Thần chú page layout, `Lời chú` line breaks, no book toggle, Bộ đếm nhanh increments/reset on reload, linked Kinh hidden when unpublished in `web/tests/e2e/reader-truyen-thanchu.spec.ts`

### Implementation for User Story 2

- [ ] T111 [US2] Implement public Truyện and Thần chú query services (only Xuất bản, 301 redirect, linked Kinh visibility, canonical fields) in `server/internal/content/public_truyen.go`, `server/internal/content/public_thanchu.go` (data-model.md: `truyen.slug`, `truyen.ten`, `truyen.nguonTrichDan`, `truyen.chuDe`, `truyen.trangThai`, `than_chu.slug`, `than_chu.ten`, `than_chu.loaiChu`, `than_chu.loiChu`, `than_chu.soLanGoiY`, `than_chu.kinhLienQuanId`, `than_chu.tagIds`)
- [ ] T112 [US2] Implement public Truyện/Thần chú detail HTTP handlers and routes in `server/internal/httpapi/public_truyen_thanchu.go`, `server/internal/app/routes.go`
- [ ] T113 [US2] Implement Truyện/Thần chú SSR pages: Truyện reader reusing `ReaderShell`/`BookView` with no Phẩm metadata; Thần chú static page with local Bộ đếm nhanh (reset on reload, no persistence) in `web/app/truyen/[slug]/page.tsx`, `web/app/than-chu/[slug]/page.tsx`, `web/components/reader/TruyenReader.tsx`, `web/components/personal/ThanChuBoDemNhanh.tsx`

**Checkpoint**: Truck Truyện/Thần chú xanh độc lập; không ảnh hưởng US1.

---

## Phase 9: User Story 3 — Khách khám phá nội dung, thư viện và tìm kiếm công khai (Priority: P1)

**Goal**: Trang chủ (including Câu kinh mỗi ngày), thư viện Kinh/Truyện/Thần chú có lọc + cây Nhóm kinh, tìm kiếm toàn văn gom 3 nhóm/lọc/Meili failure friendly, rebuild CLI.

**Independent Test**: Home daily quote deterministic by `Asia/Ho_Chi_Minh`, cached, only Kinh Xuất bản, reselect/hide; libraries filter & tree only published; search tests no-diacritics/typo/groups/filters and Meili-down 503 while public reading remains; rebuild index tests.

### Tests for User Story 3 (TDD — viết trước, xác nhận fail)

- [ ] T114 [P] [US3] [TDD] Write failing integration tests for home/daily quote/libraries: quote per `Asia/Ho_Chi_Minh` day same for all, cache, re-select/hide when selected Đoạn archived/deleted, only Kinh, Bộ/Chủ đề only public, Kinh tree/lists filters in `server/test/integration/content/public_home_library_test.go` (data-model.md: `cau_kinh_moi_ngay.ngay`, `cau_kinh_moi_ngay.doanId`, `cau_kinh_moi_ngay.kinhId`, `cau_kinh_moi_ngay.mucConId`, `cau_kinh_moi_ngay.chonLuc`)
- [ ] T115 [P] [US3] [TDD] Write failing integration tests for search API with real Meili and stopped Meili: no-diacritics, case-insensitive, light typo, 3 groups, filters/per-group apply, empty/punctuation state, draft/archived never, timeout/503 friendly in `server/test/integration/search/search_api_test.go`
- [ ] T116 [P] [US3] [TDD] Write failing integration tests for rebuild CLI: temp index, settings, batch load published content, `SwapIndexes`, delete old index, file lock blocks concurrent run, failure cleans temp and preserves old index in `server/test/integration/search/rebuild_test.go`
- [ ] T117 [P] [US3] [TDD] Write failing HTTP handler tests for `/home`, `/bo`, `/kinh`, `/truyen`, `/than-chu`, `/tim-kiem` response shapes, filters, pagination and 503 error in `server/internal/httpapi/public_home_search_test.go`
- [ ] T118 [P] [US3] [TDD] Write failing Playwright mocked tests for home blocks & daily quote, Kinh library/tree, Truyện/Thần chú filters, search groups/cards -> deep link, empty query, Meili-down friendly error while reading link available in `web/tests/e2e/public-discovery.spec.ts`

### Implementation for User Story 3

- [ ] T119 [US3] Implement Câu kinh mỗi ngày selection/cache/reselect service and home/library query service in `server/internal/content/cau_kinh_moi_ngay.go`, `server/internal/content/home.go`, `server/internal/content/public_library.go` (data-model.md: `cau_kinh_moi_ngay.ngay`, `cau_kinh_moi_ngay.doanId`, `cau_kinh_moi_ngay.kinhId`, `cau_kinh_moi_ngay.mucConId`, `cau_kinh_moi_ngay.chonLuc`)
- [ ] T120 [US3] Implement search query service (parallel group queries, filters, timeout, `ErrSearchUnavailable`, safe `<mark>` snippet rendering) in `server/internal/search/search.go`
- [ ] T121 [US3] Implement rebuild CLI `server reindex` with temp index/settings/batch/swap/file-lock/cleanup and log output in `server/cmd/server/reindex.go`, `server/internal/search/rebuild.go`
- [ ] T122 [US3] Implement public home/library/search HTTP handlers and routes (503 `SEARCH_UNAVAILABLE` friendly envelope) in `server/internal/httpapi/public_home.go`, `server/internal/httpapi/public_library.go`, `server/internal/httpapi/public_search.go`, `server/internal/content/cau_kinh_moi_ngay.go`, `server/internal/content/home.go`
- [ ] T123 [US3] Implement public pages/components: home, Kinh/Truyện/Thần chú libraries, filters, Kinh tree, search page/results in `web/app/page.tsx`, `web/app/kinh/page.tsx`, `web/app/bo/[slug]/page.tsx`, `web/app/truyen/page.tsx`, `web/app/than-chu/page.tsx`, `web/app/tim-kiem/page.tsx`, `web/components/library/KinhTree.tsx`, `web/components/library/KinhList.tsx`, `web/components/library/TruyenGrid.tsx`, `web/components/library/ThanChuGrid.tsx`, `web/components/library/Filters.tsx`, `web/components/library/SearchResults.tsx`
- [ ] T124 [US3] Implement public navigation shell components and wire into root layout: `TopNav`, `MobileBottomTabs`, `UserMenu` (guest/logged-in states) in `web/components/layout/TopNav.tsx`, `web/components/layout/MobileBottomTabs.tsx`, `web/components/layout/UserMenu.tsx`, `web/app/layout.tsx`

**Checkpoint**: Public discovery (home, libraries, search) xanh; reading unaffected when Meili fails.

---

## Phase 10: User Story 7 — Ưa thích và Tủ kinh (Priority: P2)

**Goal**: Ưa thích Kinh/Truyện/Thần chú; Tủ kinh ≤20 (kể cả concurrent), tên ≤50, không nhân đôi item, mục nằm nhiều tủ, xoá tủ chỉ gỡ liên kết; lưu trữ hiển thị "không còn công khai"; UI.

**Independent Test**: Integration tests Favorites/Tủ kinh xanh gồm concurrent limit; API tests auth scoping; Playwright mocked UI xanh.

### Tests for User Story 7 (TDD — viết trước, xác nhận fail)

- [ ] T125 [P] [US7] [TDD] Write failing integration tests for `ua_thich`, `tu_kinh`, `tu_kinh_muc`: unique indexes, favorite only published on add, archived kept with label, shelf name trim/≤50/duplicate allowed, 20-shelf concurrent limit, no duplicate item, multi-shelf, delete soft releases slot/unlinks only in `server/test/integration/personal/favorites_tukinh_test.go` (data-model.md: `ua_thich.nguoiDungId`, `ua_thich.loaiNoiDung`, `ua_thich.noiDungId`; `tu_kinh.nguoiDungId`, `tu_kinh.ten`, `tu_kinh.viTri`, `tu_kinh.daXoa`, `tu_kinh.deletedAt`; `tu_kinh_muc.tuKinhId`, `tu_kinh_muc.nguoiDungId`, `tu_kinh_muc.loaiNoiDung`, `tu_kinh_muc.noiDungId`, `tu_kinh_muc.themLuc`)
- [ ] T126 [P] [US7] [TDD] Write failing HTTP handler tests for `/me/ua-thich*` and `/me/tu-kinh*` with auth scoping, pagination, validation and archived null href/label in `server/internal/httpapi/me_favorites_test.go`
- [ ] T127 [P] [US7] [TDD] Write failing Playwright mocked tests for FavoriteButton, Tủ kinh picker/create/edit/delete, max-20 error, duplicate no-op, archived label/no click; Khách bấm Ưa thích/Tủ kinh thấy prompt đăng nhập, không gửi `/me`, sau đăng nhập quay lại trang và tiếp tục hành động đang chờ in `web/tests/e2e/personal-favorites.spec.ts`

### Implementation for User Story 7

- [ ] T128 [US7] Implement favorites and Tủ kinh services/repositories/indexes with slot-based concurrent limit and archived status projection in `server/internal/personal/favorites.go`, `server/internal/personal/tukinh.go` (data-model.md: `ua_thich.nguoiDungId`, `ua_thich.loaiNoiDung`, `ua_thich.noiDungId`; `tu_kinh.nguoiDungId`, `tu_kinh.ten`, `tu_kinh.viTri`, `tu_kinh.daXoa`, `tu_kinh.deletedAt`; `tu_kinh_muc.tuKinhId`, `tu_kinh_muc.nguoiDungId`, `tu_kinh_muc.loaiNoiDung`, `tu_kinh_muc.noiDungId`, `tu_kinh_muc.themLuc`)
- [ ] T129 [US7] Implement `/me/ua-thich*` and `/me/tu-kinh*` HTTP handlers/routes in `server/internal/httpapi/me_favorites.go`, `server/internal/app/routes.go`
- [ ] T130 [US7] Implement favorite/tủ kinh UI components/pages and wire into reader/Thần chú toolbar; Khách dùng `requireLogin` (prompt + pending action, không gọi `/me`) in `web/components/personal/FavoriteButton.tsx`, `web/components/personal/TuKinhPicker.tsx`, `web/app/ua-thich/page.tsx`, `web/app/tu-kinh/page.tsx`, `web/components/reader/ReaderToolbar.tsx`, `web/app/than-chu/[slug]/page.tsx`

**Checkpoint**: Favorites/Tủ kinh xanh độc lập; xoá tủ không ảnh hưởng dữ liệu khác.

---

## Phase 11: User Story 8 — Lịch tụng, Hôm nay và Bộ đếm Thần chú (Priority: P2)

**Goal**: Lịch tụng Kinh/Thần chú; Hôm nay theo `muiGio`; Bộ đếm Thần chú atomic vượt Mục tiêu (120/108), Hoàn thành tự động, Đánh dấu đã tụng xong, Đặt lại chỉ Thần chú; Kinh toggle; sửa Mục tiêu/chu kỳ chỉ từ hôm nay; archive hides from Hôm nay.

**Independent Test**: Integration tests Lịch tụng/Bộ đếm atomic (≥200 concurrent +1 no lost) xanh; handler tests validation/ownership; Playwright mocked tests UI xanh.

### Tests for User Story 8 (TDD — viết trước, xác nhận fail)

- [ ] T131 [P] [US8] [TDD] Write failing unit/integration tests for schedule date/cycle/muiGio helpers and `lich_tung`/`lich_tung_ngay`: create constraints (Mục tiêu mặc định = `than_chu.soLanGoiY` lúc tạo; Admin sửa `soLanGoiY` không thay đổi Mục tiêu lịch đã tạo), immutable content, pause/soft-delete history, today list, 200 concurrent +1 atomic, 120/108 auto-complete, DanhDauXong, DatLai only Thần chú, Tang/DatLai on Kinh/DanhDauXong/BoDanhDau rules, edit only from today, archived content excluded, duplicate schedules independent, stale mục con ignored in `server/test/integration/personal/lich_tung_test.go`, `server/internal/personal/schedule_test.go` (data-model.md: `lich_tung.nguoiDungId`, `lich_tung.loaiNoiDung`, `lich_tung.noiDungId`, `lich_tung.mucTieu`, `lich_tung.chuKy`, `lich_tung.ngayBatDau`, `lich_tung.trangThai`, `lich_tung.daXoa`, `lich_tung.deletedAt`; `lich_tung_ngay.lichTungId`, `lich_tung_ngay.nguoiDungId`, `lich_tung_ngay.ngay`, `lich_tung_ngay.boDem`, `lich_tung_ngay.hoanThanh`, `lich_tung_ngay.hoanThanhLuc`, `lich_tung_ngay.danhDauThuCong`, `lich_tung_ngay.mucTieuApDung`)
- [ ] T132 [P] [US8] [TDD] Write failing HTTP handler tests for `/me/lich-tung*`, `/me/hom-nay`, `/me/hom-nay/{lichTungId}/bo-dem` including 400 invalid action per type, 404 foreign/archived and auth isolation in `server/internal/httpapi/me_schedule_test.go`
- [ ] T133 [P] [US8] [TDD] Write failing Playwright mocked tests for `/hom-nay`: empty state, schedule form, Kinh manual mark/unmark (no Đặt lại), Thần chú +1 120/108/auto Hoàn thành/DanhDauXong/DatLai only Thần chú, two duplicate schedules independent, edit Mục tiêu/chu kỳ only from today; Khách thao tác Lịch tụng/Hôm nay được nhắc đăng nhập, không gửi `/me` và tiếp tục sau đăng nhập in `web/tests/e2e/personal-today.spec.ts`

### Implementation for User Story 8

- [ ] T134 [US8] Implement schedule, Hôm nay and Bộ đếm services with atomic pipeline updates, date/muiGio helpers, Mục tiêu default từ `than_chu.soLanGoiY` chỉ lúc tạo (Admin sửa `soLanGoiY` không hồi tố) and indexes in `server/internal/personal/schedule.go`, `server/internal/personal/hom_nay.go`, `server/internal/personal/bo_dem.go` (data-model.md: `lich_tung.nguoiDungId`, `lich_tung.loaiNoiDung`, `lich_tung.noiDungId`, `lich_tung.mucTieu`, `lich_tung.chuKy`, `lich_tung.ngayBatDau`, `lich_tung.trangThai`, `lich_tung.daXoa`, `lich_tung.deletedAt`; `lich_tung_ngay.lichTungId`, `lich_tung_ngay.nguoiDungId`, `lich_tung_ngay.ngay`, `lich_tung_ngay.boDem`, `lich_tung_ngay.hoanThanh`, `lich_tung_ngay.hoanThanhLuc`, `lich_tung_ngay.danhDauThuCong`, `lich_tung_ngay.mucTieuApDung`)
- [ ] T135 [US8] Implement `/me/lich-tung*` and `/me/hom-nay*` HTTP handlers/routes in `server/internal/httpapi/me_schedule.go`, `server/internal/app/routes.go`
- [ ] T136 [US8] Implement `/hom-nay` page plus ScheduleForm/HomNayList components and wire into Thần chú/Kinh pages; Khách dùng `requireLogin` cho mọi thao tác Lịch tụng/Hôm nay (không gọi `/me`) in `web/components/personal/ScheduleForm.tsx`, `web/components/personal/HomNayList.tsx`, `web/app/hom-nay/page.tsx`, `web/app/than-chu/[slug]/page.tsx`

**Checkpoint**: Lịch tụng/Hôm nay/Bộ đếm xanh độc lập; semantics "Đặt lại" chỉ Thần chú, Kinh toggle.

---

## Phase 12: User Story 9 — Tiến độ đọc, Highlight và Ghi chú (kể cả neo mồ côi) (Priority: P2)

**Goal**: Tiến độ đọc Kinh (mục con + Đoạn cuối, mốc đọc xong thủ công, fallback khi deleted), Highlight toàn Đoạn Kinh/Truyện, Ghi chú 1/Đoạn/Người dùng, orphan conTonTai/thongBao, hydrate reader; không áp dụng Thần chú.

**Independent Test**: Integration tests progress/highlight/note/unique/orphan/fallback xanh; handler tests auth scoping xanh; Playwright mocked reader personal-state xanh.

### Tests for User Story 9 (TDD — viết trước, xác nhận fail)

- [ ] T137 [P] [US9] [TDD] Write failing integration tests for `tien_do_doc`, `highlight`, `ghi_chu`: unique upsert, progress only Kinh/no page, doc-xong, fallback first active mục con when current deleted/tombstoned, ignore orphan done marks in display, highlight/note on Kinh/Truyện only, note max 5000, orphan `conTonTai=false`+message, no deletion of personal data in `server/test/integration/personal/reading_progress_test.go` (data-model.md: `tien_do_doc.nguoiDungId`, `tien_do_doc.kinhId`, `tien_do_doc.mucConId`, `tien_do_doc.doanId`, `tien_do_doc.mucConDaXong`; `highlight.nguoiDungId`, `highlight.doanId`; `ghi_chu.nguoiDungId`, `ghi_chu.doanId`, `ghi_chu.noiDung`)
- [ ] T138 [P] [US9] [TDD] Write failing HTTP handler tests for `/me/kinh/{kinhId}/trang-thai`, `/tien-do`, `/muc-con/{mucConId}/doc-xong`, `/me/truyen/{truyenId}/trang-thai`, `/me/highlight/{doanId}`, `/me/ghi-chu/{doanId}` with auth isolation and tombstone 404 on create in `server/internal/httpapi/me_reading_test.go`
- [ ] T139 [P] [US9] [TDD] Write failing Playwright mocked tests for progress debounce/persist, Highlight toggle, 1 note/Đoạn save/update/delete, orphan label "đoạn không còn trong nội dung" + delete, Truyện highlight/note hydration, progress fallback when deleted Đoạn, Thần chú has no progress/highlight/note; Khách thao tác Highlight/Ghi chú/progress được nhắc đăng nhập, không gửi `/me` và tiếp tục sau đăng nhập in `web/tests/e2e/personal-reading.spec.ts`

### Implementation for User Story 9

- [ ] T140 [US9] Implement reading progress/highlight/note services, indexes, orphan projection (`conTonTai`, `thongBao`) and fallback resume helpers in `server/internal/personal/progress.go`, `server/internal/personal/highlight.go`, `server/internal/personal/note.go` (data-model.md: `tien_do_doc.nguoiDungId`, `tien_do_doc.kinhId`, `tien_do_doc.mucConId`, `tien_do_doc.doanId`, `tien_do_doc.mucConDaXong`; `highlight.nguoiDungId`, `highlight.doanId`; `ghi_chu.nguoiDungId`, `ghi_chu.doanId`, `ghi_chu.noiDung`)
- [ ] T141 [US9] Implement `/me/kinh/*`, `/me/truyen/*/trang-thai`, `/me/highlight/*`, `/me/ghi-chu/*` HTTP handlers/routes in `server/internal/httpapi/me_reading.go`, `server/internal/app/routes.go`
- [ ] T142 [US9] Implement NoteEditor UI and wire DoanBubble/ReaderShell/TruyenReader hydration & optimistic persistence + orphan UI; Khách dùng `requireLogin` cho Highlight/Ghi chú/progress (không gửi `/me` ẩn danh) in `web/components/reader/NoteEditor.tsx`, `web/components/reader/DoanBubble.tsx`, `web/components/reader/ReaderShell.tsx`, `web/components/reader/TruyenReader.tsx`

**Checkpoint**: Personal reading data xanh độc lập; orphan anchors preserved; fallback mục con hoạt động.

---

## Phase 13: User Story 10 — SEO, chia sẻ và lập chỉ mục công khai (Priority: P2)

**Goal**: Metadata/canonical/OpenGraph/Twitter; OG 1200×630 route only published; JSON-LD `Book`/`CreativeWork` required fields + safe escape; sitemap only published refreshed ≤10s; robots noindex private/admin; 301 redirect handling.

**Independent Test**: Playwright mocked SEO tests xanh cho 3 content types; OG route 404 for draft/archive; sitemap/robots only published/exclude private; JSON-LD valid escaped; redirects permanent to new slug; full e2e later with seed.

### Tests for User Story 10 (TDD — viết trước, xác nhận fail)

- [ ] T143 [P] [US10] [TDD] Write failing mocked SEO tests for metadata/canonical/OpenGraph/Twitter, JSON-LD `Book`/`CreativeWork` with `name`/`url`/`image`/`description`/`inLanguage=vi`, safe escaping, OG route 404 for Nháp/Lưu trữ, sitemap only Xuất bản ≤10s config, robots excludes private/admin, slug redirect target new canonical in `web/tests/e2e/seo.spec.ts`

### Implementation for User Story 10

- [ ] T144 [US10] Implement metadata/JSON-LD builders and apply `generateMetadata` to Kinh/Truyện/Thần chú pages with canonical, OG/Twitter and safe JSON-LD in `web/lib/seo.ts`, `web/app/kinh/[slug]/page.tsx`, `web/app/kinh/[slug]/[mucSlug]/page.tsx`, `web/app/truyen/[slug]/page.tsx`, `web/app/than-chu/[slug]/page.tsx`
- [ ] T145 [P] [US10] Implement dynamic OG image route 1200×630 using `next/og` with self-host fonts and only published content (draft/archive → 404) in `web/app/og/[...slug]/route.tsx`
- [ ] T146 [P] [US10] Implement sitemap and robots route handlers fetching only published slugs from internal API with cache/revalidate ≤10s; robots disallows private/admin/`/hoi-dap` in `web/app/sitemap.ts`, `web/app/robots.ts`
- [ ] T147 [US10] Add permanent redirect handling for old slugs (manual API redirect detection → `permanentRedirect` to new route) in Kinh/Truyện/Thần chú pages in `web/app/kinh/[slug]/page.tsx`, `web/app/kinh/[slug]/[mucSlug]/page.tsx`, `web/app/truyen/[slug]/page.tsx`, `web/app/than-chu/[slug]/page.tsx`

**Checkpoint**: SEO metadata/OG/sitemap/robots/JSON-LD mocked tests xanh.

---

## Phase 14: User Story 12 — Khởi tạo nền tảng, seed Admin và nội dung mẫu (Priority: P3)

**Goal**: Seed Admin idempotent + sample content exact FR-078 with "Nội dung mẫu" marker; seed CLI; error/not-found/empty states.

**Independent Test**: Seed integration tests xanh (idempotent, lists, marker, no duplicates on rerun, search sync outbox); Playwright empty/error states xanh.

### Tests for User Story 12 (TDD — viết trước, xác nhận fail)

- [ ] T148 [P] [US12] [TDD] Write failing integration tests for seed Admin (by env, idempotent, no password overwrite) and sample content lists (3 Bộ incl. Trung Bộ 2-level Nhóm kinh, 4 Chủ đề, 4 Tag, 3 Kinh mẫu, 2 Truyện, 3 Thần chú, "Nội dung mẫu", linked Kinh, outbox search sync) in `server/test/integration/seed/seed_test.go`
- [ ] T149 [P] [US12] [TDD] Write failing Playwright mocked tests for 404 page, error boundary, empty states (home no content, empty library/search, empty Tủ kinh/Hôm nay) in `web/tests/e2e/empty-error-states.spec.ts`

### Implementation for User Story 12

- [ ] T150 [US12] Implement seed Admin and sample content services + `seed` CLI command wiring in `server/internal/seed/admin.go`, `server/internal/seed/content.go`, `server/cmd/seed/main.go`, `server/cmd/server/main.go` (data-model.md: `nguoi_dung.email`, `nguoi_dung.vaiTro`, `nguoi_dung.emailDaXacMinh`; sample content follows `bo.*`, `nhom_kinh.*`, `kinh.*`, `truyen.*`, `than_chu.*`)
- [ ] T151 [US12] Implement not-found/error pages and audit/complete empty states on pages in `web/app/not-found.tsx`, `web/app/error.tsx`, `web/app/global-error.tsx`, `web/app/kinh/page.tsx`, `web/app/truyen/page.tsx`, `web/app/than-chu/page.tsx`, `web/app/tim-kiem/page.tsx`, `web/app/tu-kinh/page.tsx`, `web/app/hom-nay/page.tsx`

**Checkpoint**: Seed chạy idempotent; trang lỗi/rỗng đầy đủ.

---

## Phase 15: Polish & Cross-Cutting Concerns (DESIGN completion, full-stack e2e, quality gates, backup/CI, quickstart)

**Goal**: Hoàn thiện giao diện theo `docs/design/DESIGN.md`, e2e Playwright full-stack mobile/desktop/reduced-motion, a11y/contrast/zoom, quality gates (no Tailwind/CSS-in-JS/UI kit, GLOSSARY terms, no ADR violation, no out-of-scope phase-2 features), backup/restore, CI final, quickstart validation.

**Independent Test**: Toàn bộ unit/integration/e2e xanh trên CI; quickstart chạy sạch từ máy trống với seed; quality gates xanh; không còn task ngoài phạm vi MVP nào.

### Tests for Polish (TDD — viết trước, xác nhận fail so với phần polish)

- [ ] T152 [TDD] [Seed] Write full-stack Playwright auth e2e (register → Mailpit verify → login, forgot/reset, Google mock, refresh rotation/two-tab, change password revoke, admin lock kicks out, admin user management) chạy trên ma trận project mobile 390×844/desktop 1440×900 × reduced-motion on/off theo T008 in `web/tests/e2e/full-auth.spec.ts` — **requires seed Admin**
- [ ] T153 [TDD] [Seed] Write full-stack Playwright admin content e2e: login Admin, create Bộ/Nhóm kinh/Kinh 3 mẫu, preview, upload cover, publish → public + search ≤10s, archive hides + labels, import preview/conflicts/resolutions, stale 409, admin users/overview chạy trên ma trận project mobile/desktop × reduced-motion on/off in `web/tests/e2e/full-admin-content.spec.ts` — **requires seed Admin & sample content**
- [ ] T154 [TDD] [Seed] Write full-stack Playwright personal e2e: favorites/Tủ kinh limits/delete unlink, Lịch tụng/Hôm nay/Thần chú 120/108/DanhDauXong/DatLai/Kinh toggle, progress/highlight/note/orphan label/fallback mục con, archived content labels/no Hôm nay item chạy trên ma trận project mobile/desktop × reduced-motion on/off in `web/tests/e2e/full-personal.spec.ts` — **requires seed Admin & sample content**
- [ ] T155 [TDD] [Seed] Write full-stack Playwright public/SEO e2e: home daily quote same day, Kinh/Truyện/Thần chú libraries & readers, Cuộn/Sách/reduced-motion mobile+desktop, search + Meili-down fallback (reading still works), metadata/OG/JSON-LD/sitemap ≤10s/robots/301 redirect chạy trên ma trận project mobile/desktop × reduced-motion on/off in `web/tests/e2e/full-public.spec.ts` — **requires seed content**
- [ ] T156 [P] [TDD] Write Playwright a11y/responsive/quality test for mobile 390×844/desktop 1440×900, keyboard/focus-visible/modal focus trap/skip link/Esc, contrast DOM checks, 200% zoom/no horizontal scroll, no motion under reduced-motion across pages in `web/tests/e2e/a11y-responsive.spec.ts`
- [ ] T157 [P] [TDD] Write failing quality-gate script test asserting banned frontend deps/config (Tailwind/CSS-in-JS/UI kit; no WYSIWYG/`contenteditable`/Word-paste component), `_Avoid_` GLOSSARY terms in UI/content/docs/code identifiers, no Bản dịch/language field/Pali-Hán headings/content, accepted ADR files unchanged (process check), absence of out-of-scope phase-2 features/routes, and only allowed prep-only `AIProvider`/`MockProvider`/`/hoi-dap` placeholder without live AI/embedding code in `scripts/test-quality-gates.sh`
- [ ] T158 [P] [TDD] Write failing tests for backup/restore script and CI workflow config (Mongo dump/restore non-destructive check; CI contains lint/unit/integration/e2e jobs, caches, compose test up/teardown) in `scripts/test-backup-restore.sh`, `scripts/test-ci-config.sh`
- [ ] T159 [P] [TDD] Write failing Mongo `explain()`/query performance tests for key public/personal queries (Kinh reader, library tree, Hôm nay, TienDo) in `server/test/integration/database/explain_test.go`
- [ ] T160 [TDD] [Seed] Write failing performance-budget tests: Playwright measure TTFB/LCP/CLS/INP on home + reader mobile/desktop and Book flip frame budget; Go integration check search p95 <2s and public API p95 in `web/tests/e2e/performance.spec.ts`, `server/test/integration/performance/latency_test.go` — **requires seed content**

### Implementation for Polish

- [ ] T161 [P] Apply DESIGN.md visual polish across shared components/tokens/surfaces (glass budget, focus rings, 44px targets, hover/active/disabled/loading states, typography scale, Vietnamese copy) in `web/styles/tokens.css`, `web/styles/globals.css`, `web/styles/surfaces.css`, `web/components/ui/`
- [ ] T162 [P] Apply DESIGN.md screen-level polish and responsive states across public/reader/admin/auth/personal pages and components in `web/app/`, `web/components/reader/`, `web/components/library/`, `web/components/admin/`, `web/components/auth/`, `web/components/personal/`
- [ ] T163 Implement query/index, SSR caching/timeout and frontend performance optimizations identified by explain/performance tests (meet plan TTFB/LCP/INP/CLS targets, 50–60fps flip where supported, no-store for reader/personal, revalidate ≤10s for home/sitemap, Meili timeout/DisableRetries, index hints) in `server/internal/content/`, `server/internal/search/`, `web/app/`, `web/components/reader/`
- [ ] T164 [P] Implement quality-gate script enforcing banned frontend deps/styles (incl. no WYSIWYG/contenteditable/Word-paste path), GLOSSARY `_Avoid_` terms in UI/content/docs/code identifiers, no Bản dịch/language field/Pali-Hán headings/content, no ADR old edits, no out-of-scope phase-2 features; allow only prep-only `AIProvider`/`MockProvider`/`/hoi-dap` placeholder with no live AI/embedding collection/worker/route in `scripts/quality-gates.sh` (Makefile target wired in T165)
- [ ] T165 [P] Implement backup/restore scripts, finalize `Makefile` targets (`backup`, `reindex`, `quality-gates`) and finalize `.github/workflows/ci.yml` jobs lint/unit/integration/build/e2e with caches/artifacts in `scripts/backup.sh`, `scripts/restore-check.sh`, `Makefile`, `.github/workflows/ci.yml`
- [ ] T166 [Seed] Run quickstart validation end-to-end from clean environment via `scripts/validate-quickstart.sh` (compose up/build, health, seed, unit/integration/e2e, backup/reindex smoke) and fix any findings in `scripts/validate-quickstart.sh`, `README.md` — **requires seed Admin & sample content**
- [ ] T167 [P] Update `README.md` with setup, env table, run/test/seed/backup/restore/reindex/troubleshooting and runbook instructions in `README.md`
- [ ] T168 Refactor shared reader composition to remove duplication across Kinh/Truyện/BookView while preserving SSR/pagination contracts, verified by existing reader and full-public e2e in `web/components/reader/ReaderShell.tsx`, `web/components/reader/BookView.tsx`, `web/components/reader/TruyenReader.tsx`

**Checkpoint**: Tất cả user story + polish xanh; quality gates & quickstart validation xanh.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 (Setup)**: bắt đầu ngay; tạo walking skeleton.
- **Phase 2 (Foundational)**: phụ thuộc Phase 1; **chặn toàn bộ user story**; gồm prep-only `AIProvider`/`MockProvider` + `/hoi-dap` placeholder (T041–T043), không triển khai tính năng AI.
- **Phase 3 (US4)**: sau Phase 2; backend domain + mocked UI; Admin API thực tế bị placeholder guard 403 cho đến Phase 5.
- **Phase 4 (US5)**: sau Phase 2; phụ thuộc US4 labels/status/markdown/database (T049, T052, T054, T055) cho Kinh; US5 dùng chung `status`/`labels`; có thể bắt đầu song song phần Chủ đề/Tag/Truyện sau Phase 2 nếu stub status? An toàn hơn: sau US4.
- **Phase 5 (US6)**: sau Phase 2; thay placeholder guard; mở Admin thật. Phụ thuộc mailer/outbox/storage/DB; không phụ thuộc US4/US5 về domain.
- **Phase 6 (US11)**: sau Phase 5 (admin users/overview); import tasks T085-T092 chỉ cần Phase 2 + US4/US5, có thể pull forward song song sau Phase 4.
- **Phase 7 (US1)**: sau Phase 2 + US4 (content models/public API dùng dữ liệu); phụ thuộc US6 cho cookie resume thật (có thể fallback guest trước).
- **Phase 8 (US2)**: sau Phase 2 + US5 (Truyện/Thần chú) + US1 shared reader components (T103-T107).
- **Phase 9 (US3)**: sau Phase 2 + US4/US5 (content) + US1/US2 reader hrefs; search needs Phase 2 worker + US5 content docs + T064; home quote needs US4/US5.
- **Phase 10 (US7)**: sau Phase 2 + US6 auth + public content (US3/US1/US2) for archived labels.
- **Phase 11 (US8)**: sau Phase 2 + US6 auth + US3/US1/US2 content for Hôm nay links/archived filter.
- **Phase 12 (US9)**: sau Phase 2 + US6 auth + US1 reader shell. Không phụ thuộc US7/US8.
- **Phase 13 (US10)**: sau Phase 7/8 (pages) + US3 sitemap data + US6 auth (noindex not needed); có thể song song sau US1/US2/US3.
- **Phase 14 (US12)**: seed CLI phụ thuộc US4/US5/US6? Admin seed cần `nguoi_dung` from US6; sample content dùng US4/US5; error/empty states dùng pages US3/US7/US8. Do đó sau US10 (hoặc tối thiểu sau US6/US5 cho seed; error/empty sau US3/US7/US8).
- **Phase 15 (Polish)**: sau tất cả desired stories; e2e cần T152-T155 chạy sau US12 (seed); performance test `T160` chạy trên stack seed sau T152-T155. T156-T160 tests trước T161-T165; T161-T163 polish pass T152-T156/T160; T164-T165 pass T157-T158; T166 pass T159-T165; T167-T168 cuối.

### User Story Dependencies

- **US4 / US5 (P1)**: độc lập dữ liệu với nhau; US5 dùng chung `labels`/`status` từ US4.
- **US6 (P2)**: độc lập domain; cung cấp auth cho US7/US8/US9/US11 users; cần `nguoi_dung` cho seed.
- **US11 (P3)**: import độc lập auth (sau US4/US5); users/overview phụ thuộc US6.
- **US1 (P1)**: độc lập; dùng content US4; renderer base từ Phase 2.
- **US2 (P1)**: dùng `ReaderShell` from US1; content US5.
- **US3 (P1)**: độc lập với US1/US2 về logic; cần content US4/US5 + search Phase 2/U5.
- **US7 (P2)**: phụ thuộc US6 (personal auth) + content public labels.
- **US8 (P2)**: phụ thuộc US6 + content public (archived filter).
- **US9 (P2)**: phụ thuộc US6 + US1 reader; độc lập US7/US8.
- **US10 (P2)**: phụ thuộc US1/US2/US3 pages + API.
- **US12 (P3)**: seed phụ thuộc US4/US5/US6; errors/empty phụ thuộc US3/US7/US8.

### Within Each User Story

- Viết test `[TDD]` trước và xác nhận **FAIL**.
- Models/repositories/validators/indexes → services → HTTP handlers/routes → UI/pages.
- Frontend tests mocked trước UI implementation; full-stack e2e polish trước polish implementation.
- Test task `[P]` khác file có thể chạy song song; implementations cùng file/dependency KHÔNG đánh `[P]`.

---

## Parallel Execution Examples

### Setup / Foundational

```bash
# Song song sau khi skeleton tồn tại:
Task T013 config tests
Task T015 ids tests
Task T017 MongoDB tests
Task T019 outbox tests
Task T021 mailer tests
Task T023 storage tests
Task T025 ratelimit tests
Task T027 middleware tests
Task T029 auth guard tests
Task T031 markdown tests
Task T033 search tests
Task T037 contrast tests
Task T039 theme tests
Task T044 api client tests
```

### US4 — Admin Kinh

```bash
Task T046 labels tests
Task T047 bo/nhom tests
Task T048 kinh/muc/doan tests
Task T049 status tests
Task T050 admin Kinh handler tests
Task T051 admin Kinh Playwright mocked tests
```

### US5 — Admin Truyện/Chủ đề/Thần chú + sync

```bash
# Sau T059/T060/T061/T062:
Task T063 chu_de/tag impl
Task T064 truyen impl
Task T065 than_chu impl (review shared tag dependency)
Task T066 search content docs
Task T067 admin handlers
Task T068 admin UI
```

### US6 — Auth

```bash
# Tests song song: T069, T070, T071, T072, T073, T074
# Implementation độc lập phần lớn:
Task T076 helpers
Task T077 repositories
Task T078 service
Task T079 email templates/outbox
Task T080 Google OAuth
Task T081 handlers/guard
Task T082 auth pages
Task T083 AuthProvider/AuthGate
```

### US11 — Import/Admin users

```bash
# Import tests T085/T086/T087/T088; users tests T089/T090
# Implementation:
Task T091 importer parser/types
Task T092 importer service
Task T093 import handlers
Task T094 ImportWizard UI
Task T095 admin users service/handlers + overview
Task T096 admin pages
```

### US1 — Public reading Kinh

```bash
Task T097 public Kinh integration tests
Task T098 public Kinh handler tests
Task T099 reader core Playwright tests
Task T100 reader pagination Playwright tests

Task T103 reader lib impl
Task T104 reader shell/scroll impl [P]
Task T105 BookView/PageFlip impl [P]
Task T106 DoanBubble impl [P]
Task T107 Kinh pages impl
```

### US2 — Truyện & Thần chú

```bash
Task T108/T109/T110 tests song song
# Then T111 public services, T112 handlers, T113 pages/components
```

### US3 — Home/Libraries/Search

```bash
Task T114 home/library tests [P]
Task T115 search tests [P]
Task T116 rebuild tests [P]
Task T117 handlers tests [P]
Task T118 discovery Playwright tests [P]
# Impl: T119 → T120/T121 [P] → T122 → T123 → T124
```

### US7 — Favorites/Tủ kinh

```bash
Task T125 integration tests [P]
Task T126 handler tests [P]
Task T127 Playwright tests [P]
# Impl: T128 → T129 → T130
```

### US8 — Lịch tụng/Hôm nay

```bash
Task T131 Lịch tụng/Bộ đếm integration tests [P]
Task T132 handler tests [P]
Task T133 Playwright tests [P]
# Impl: T134 → T135 → T136
```

### US9 — Reading progress/Highlight/Note

```bash
Task T137 progress integration tests [P]
Task T138 handler tests [P]
Task T139 Playwright tests [P]
# Impl: T140 → T141 → T142
```

### US10 — SEO/OG/JSON-LD

```bash
Task T143 SEO Playwright tests [P]
# Impl: T144, T145 [P], T146 [P] → T147
```

### US12 — Seed/Error states

```bash
Task T148 seed integration tests [P]
Task T149 error/empty Playwright tests [P]
# Impl: T150 → T151
```

### Polish

```bash
# Full-stack e2e chạy TUẦN TỰ trên cùng stack seed (tránh tranh chấp dữ liệu):
Task T152 [Seed] full auth e2e
Task T153 [Seed] full admin content e2e
Task T154 [Seed] full personal e2e
Task T155 [Seed] full public/SEO e2e

# Các test độc lập có thể chạy song song sau T152-T155:
Task T156 a11y/responsive e2e
Task T157 quality-gates script test
Task T158 backup/CI script tests
Task T159 explain performance tests

# Impl:
Task T161 [P] shared UI design polish
Task T162 [P] screen design polish
Task T163 perf/SSR optimization
Task T164 [P] quality-gates script
Task T165 [P] backup/restore/CI final
Task T166 [Seed] validate quickstart
Task T167 [P] README
Task T168 [P] reader refactor
```

---

## Implementation Strategy

### MVP First (P1 vertical slices)

1. Complete Phase 1 Setup → walking skeleton xanh.
2. Complete Phase 2 Foundational → shared infra xanh.
3. Complete US4 + US5 → content admin + Meili sync (backend/API + mocked UI).
4. Complete US6 → auth thật thay guard, Admin dùng được.
5. Complete US1 + US2 + US3 → Khách đọc Kinh/Truyện/Thần chú, thư viện, trang chủ, tìm kiếm (MVP đọc công khai).
6. STOP and VALIDATE MVP reading + admin content + auth + search.
7. Add US11 import/users/overview + US7/US8/US9 personal + US10 SEO + US12 seed/error states.
8. Polish full-stack e2e/design/quality gates.

### Incremental Delivery

- **M1 — Walking Skeleton**: Phase 1 + Phase 2; deploy/demo health stack.
- **M2 — Nội dung + Admin + Sync**: US4, US5, (US11 import optionally), Unit/Integration tests xanh.
- **M3 — Auth + Admin thật**: US6, US11 (users/overview), Admin full-stack accessible.
- **M4 — Public Reading MVP**: US1, US2, US3, US12 seed; public site usable.
- **M5 — Personal Study**: US7, US8, US9; auth personal features.
- **M6 — SEO + Polish + Quality**: US10, US12 error/empty, Polish e2e/quality gates/quickstart.

### Parallel Team Strategy

- Team completes Phase 1 + Phase 2 together.
- After foundational:
  - Dev A: US4 → US5 (+ import tasks T085–T092 after US5).
  - Dev B: US6 (auth) → US11 users/overview.
  - Dev C: US1/US2/US3 frontend fixture/mocked tests and UI after content APIs exist.
  - Later: US7, US8, US9, US10, US12 parallel by vertical slice.
- All tests `[TDD]` fail before implementation; commits per task/logical group.

---

## Notes

- **Không có task nào cho tính năng giai đoạn 2** (RAG/chatbot/trợ lý AI, tìm kiếm ngữ nghĩa, audio, thống kê, PDF/EPUB, bình luận, đa ngữ, cộng tác viên, nhắc nhở, streak, tự xoá/xuất dữ liệu). Chỉ có các task prep-only theo constitution/plan/ADR 0007: `T041`–`T043` (interface `AIProvider` + `MockProvider`, config `AI_PROVIDER=mock`, thiết kế embedding đã ghi trong `contracts/interfaces.md`/`research.md`, placeholder tĩnh `/hoi-dap` noindex); không gọi mạng, không route AI, không tạo collection/worker embedding. Quality gate T164 kiểm tra ranh giới này.
- `[P]` chỉ dùng cho file khác nhau; task implementation phụ thuộc shared file (`internal/app/routes.go`, `web/app/layout.tsx`, `web/package.json`, `.github/workflows/ci.yml`) chạy tuần tự.
- `[Seed]` tasks cần seed thật: T152, T153, T154, T155, T166, `T160`.
- `[TDD]` tasks phải viết trước và fail; task implementation tương ứng làm xanh.
- Trước khi commit/merge chạy quality gate (T164) và quickstart validation (T166); tuân thủ `GLOSSARY.md`, ADR 0001–0012, không sửa ADR cũ (quyết định mới → ADR `0013+`).
- Cập nhật `tasks.md` chỉ khi có thay đổi kế hoạch; không đánh dấu hoàn thành thay người thực hiện.
