import { expect, test, type Page, type Route } from "@playwright/test";

interface ChuDeFixture {
  id: string;
  slug: string;
  ten: string;
  thuTu: number;
  daXoa?: boolean;
}

interface TagFixture {
  id: string;
  slug: string;
  ten: string;
  daXoa?: boolean;
}

interface DoanFixture {
  id?: string;
  noiDung: string;
}

interface TruyenFixture {
  id: string;
  slug: string;
  ten: string;
  nguonTrichDan?: string;
  chuDe: string[];
  anhBia?: string;
  trangThai: string;
  thuTu: number;
  phienBan: number;
  doan: DoanFixture[];
}

interface ThanChuFixture {
  id: string;
  slug: string;
  ten: string;
  loaiChu: string;
  loiChu: string;
  yNghiaCongDung: string;
  cachTung: string;
  soLanGoiY: number;
  nguon: string;
  kinhLienQuanId?: string | null;
  tagIds?: string[];
  anhBia?: string;
  trangThai: string;
  thuTu: number;
  phienBan: number;
}

const CHU_DE_NHAN_QUA: ChuDeFixture = {
  id: "65f000000000000000000401",
  slug: "nhan-qua",
  ten: "Nhân quả",
  thuTu: 1,
};
const CHU_DE_THIEN: ChuDeFixture = {
  id: "65f000000000000000000402",
  slug: "thien",
  ten: "Thiền",
  thuTu: 2,
};
const TAG_BAT_NHA: TagFixture = {
  id: "65f000000000000000000501",
  slug: "bat-nha",
  ten: "Bát Nhã",
};
const KINH_PHAP_HOA = {
  id: "65f000000000000000000301",
  slug: "kinh-phap-hoa",
  ten: "Kinh Pháp Hoa",
  boId: "65f000000000000000000101",
  boTen: "Kinh Đại Thừa",
  hePhai: "DaiThua",
  mauTrinhBay: "DaiThua",
  trangThai: "XuatBan",
  thuTu: 1,
  soMucCon: 2,
};
const TRUYEN_EXISTING: TruyenFixture = {
  id: "65f000000000000000000601",
  slug: "truyen-nguoi-ngheo",
  ten: "Truyện Người Nghèo",
  nguonTrichDan: "Kinh Tạp A Hàm",
  chuDe: ["nhan-qua"],
  anhBia: "/media/anh-bia/truyen.jpg",
  trangThai: "Nhap",
  thuTu: 1,
  phienBan: 3,
  doan: [
    { id: "01ARZ3NDEKTSV4RRFFQ69G5FAV", noiDung: "Đoạn mở đầu." },
    { id: "01ARZ3NDEKTSV4RRFFQ69G5FAW", noiDung: "Đoạn hai." },
  ],
};
const THAN_CHU_EXISTING: ThanChuFixture = {
  id: "65f000000000000000000701",
  slug: "than-chu-duoc-su",
  ten: "Thần Chú Dược Sư",
  loaiChu: "DaLaNi",
  loiChu: "Nam mô Dược Sư\nTụng 21 lần.",
  yNghiaCongDung: "Cầu an lành.",
  cachTung: "Tụng mỗi ngày.",
  soLanGoiY: 21,
  nguon: "Kinh Dược Sư",
  kinhLienQuanId: KINH_PHAP_HOA.id,
  tagIds: [TAG_BAT_NHA.id],
  anhBia: "/media/anh-bia/duoc-su.jpg",
  trangThai: "Nhap",
  thuTu: 1,
  phienBan: 2,
};

type SavedRequest = { method: string; path: string; body: unknown };

interface MockState {
  chuDes: ChuDeFixture[];
  tags: TagFixture[];
  truyens: TruyenFixture[];
  thanChus: ThanChuFixture[];
  kinhOptions: Array<Record<string, unknown>>;
  saved: SavedRequest[];
  savedTruyenBody?: Record<string, unknown>;
  savedThanChuBody?: Record<string, unknown>;
  uploadCalls: number;
  uploadError?: boolean;
  conflictOnPut?: boolean;
}

function slugify(input: string): string {
  return input
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "")
    .replace(/đ/g, "d")
    .replace(/Đ/g, "D")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
}

async function mockAdminApi(page: Page, state: MockState) {
  let seq = 900;
  await page.route("**/api/v1/auth/me", async (route: Route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        id: "65f000000000000000000902",
        email: "admin2@sutraapp.test",
        vaiTro: "admin",
        tenHienThi: "Admin 2",
        anhDaiDien: null,
        muiGio: "Asia/Ho_Chi_Minh",
        emailDaXacMinh: true,
        coMatKhau: true,
        coGoogle: false,
        biKhoa: false,
      }),
    });
  });
  await page.route("**/api/v1/admin/**", async (route: Route) => {
    const req = route.request();
    const url = new URL(req.url());
    const method = req.method();
    const path = url.pathname.replace(/^\/api\/v1/, "");
    const contentType = req.headers()["content-type"] ?? "";
    let body: unknown = undefined;
    if (method !== "GET" && method !== "DELETE") {
      if (contentType.includes("multipart/form-data")) {
        state.uploadCalls += 1;
      } else {
        try {
          body = req.postDataJSON();
        } catch {
          body = undefined;
        }
      }
    }
    state.saved.push({ method, path: `${path}${url.search}`, body });

    const json = (status: number, data: unknown) =>
      route.fulfill({ status, contentType: "application/json", body: JSON.stringify(data) });

    const err = (status: number, code: string, message: string) =>
      json(status, { error: { code, message, requestId: "req_test" } });

    if (path === "/admin/uploads/anh-bia" && method === "POST") {
      if (state.uploadError) {
        return err(415, "UNSUPPORTED_MEDIA_TYPE", "Chỉ nhận ảnh JPEG, PNG hoặc WebP.");
      }
      return json(201, { url: "/media/anh-bia/test.jpg", width: 1200, height: 675 });
    }

    if (path === "/admin/chu-de" && method === "GET") {
      return json(200, { items: state.chuDes });
    }
    if (path === "/admin/chu-de" && method === "POST") {
      const b = (body ?? {}) as Record<string, unknown>;
      const ten = String(b.ten ?? "").trim();
      const created: ChuDeFixture = {
        id: `65f00000000000000000${seq++}`,
        slug: String(b.slug || slugify(ten)),
        ten,
        thuTu: Number(b.thuTu ?? 0),
        daXoa: false,
      };
      state.chuDes.push(created);
      return json(201, created);
    }
    if (path.startsWith("/admin/chu-de/")) {
      const id = path.split("/").pop();
      if (method === "PUT") {
        const b = (body ?? {}) as Record<string, unknown>;
        const idx = state.chuDes.findIndex((x) => x.id === id);
        if (idx < 0) return err(404, "NOT_FOUND", "Không tìm thấy Chủ đề.");
        state.chuDes[idx] = {
          ...state.chuDes[idx],
          ten: String(b.ten ?? state.chuDes[idx].ten).trim(),
          slug: String(b.slug || state.chuDes[idx].slug),
          thuTu: Number(b.thuTu ?? state.chuDes[idx].thuTu),
        };
        return json(200, state.chuDes[idx]);
      }
      if (method === "DELETE") {
        state.chuDes = state.chuDes.filter((x) => x.id !== id);
        return json(200, { status: "ok" });
      }
    }

    if (path === "/admin/tag" && method === "GET") {
      return json(200, { items: state.tags });
    }

    if (path === "/admin/kinh" && method === "GET") {
      return json(200, {
        items: state.kinhOptions,
        total: state.kinhOptions.length,
        page: 1,
        pageSize: 100,
      });
    }

    if (path === "/admin/truyen" && method === "GET") {
      const q = (url.searchParams.get("q") ?? "").toLowerCase();
      const chuDe = url.searchParams.get("chuDe") ?? "";
      const trangThai = url.searchParams.get("trangThai") ?? "";
      const filtered = state.truyens.filter((t) => {
        if (q && !t.ten.toLowerCase().includes(q) && !t.slug.includes(q)) return false;
        if (chuDe && !t.chuDe.includes(chuDe)) return false;
        if (trangThai && t.trangThai !== trangThai) return false;
        return true;
      });
      const items = filtered.map((t) => ({ ...t, soDoan: t.doan.length }));
      return json(200, { items, total: items.length, page: 1, pageSize: 20 });
    }
    if (path === "/admin/truyen" && method === "POST") {
      const b = (body ?? {}) as Record<string, unknown>;
      state.savedTruyenBody = b;
      const doan = Array.isArray(b.doan) ? b.doan : [];
      const created: TruyenFixture = {
        id: `65f00000000000000000${seq++}`,
        slug: String(b.slug || slugify(String(b.ten ?? ""))),
        ten: String(b.ten ?? ""),
        nguonTrichDan: b.nguonTrichDan ? String(b.nguonTrichDan) : undefined,
        chuDe: Array.isArray(b.chuDe) ? (b.chuDe as string[]) : [],
        anhBia: b.anhBia ? String(b.anhBia) : undefined,
        trangThai: String(b.trangThai || "Nhap"),
        thuTu: Number(b.thuTu ?? 0),
        phienBan: 1,
        doan: doan.map((d) => {
          const item = d as Record<string, unknown>;
          return { id: item.id ? String(item.id) : `01ARZ3NDEKTSV4RRFFQ69G5FB${seq++}`.slice(0, 26), noiDung: String(item.noiDung ?? "") };
        }),
      };
      state.truyens.push(created);
      return json(201, created);
    }
    if (path.startsWith("/admin/truyen/")) {
      const id = path.split("/").pop();
      if (method === "GET") {
        const found = state.truyens.find((t) => t.id === id);
        if (!found) return err(404, "NOT_FOUND", "Không tìm thấy Truyện.");
        return json(200, found);
      }
      if (method === "PUT") {
        const b = (body ?? {}) as Record<string, unknown>;
        state.savedTruyenBody = b;
        if (state.conflictOnPut) {
          return err(409, "CONFLICT", "Dữ liệu đã bị thay đổi đồng thời. Vui lòng tải lại.");
        }
        const idx = state.truyens.findIndex((t) => t.id === id);
        if (idx < 0) return err(404, "NOT_FOUND", "Không tìm thấy Truyện.");
        const old = state.truyens[idx];
        const doan = Array.isArray(b.doan) ? b.doan : [];
        const updated: TruyenFixture = {
          ...old,
          ten: String(b.ten ?? old.ten),
          slug: String(b.slug || old.slug),
          nguonTrichDan: b.nguonTrichDan ? String(b.nguonTrichDan) : undefined,
          chuDe: Array.isArray(b.chuDe) ? (b.chuDe as string[]) : old.chuDe,
          anhBia: b.anhBia ? String(b.anhBia) : undefined,
          trangThai: String(b.trangThai || old.trangThai),
          thuTu: Number(b.thuTu ?? old.thuTu),
          phienBan: old.phienBan + 1,
          doan: doan.map((d) => {
            const item = d as Record<string, unknown>;
            return { id: item.id ? String(item.id) : `01ARZ3NDEKTSV4RRFFQ69G5FC${seq++}`.slice(0, 26), noiDung: String(item.noiDung ?? "") };
          }),
        };
        state.truyens[idx] = updated;
        return json(200, updated);
      }
      if (method === "DELETE") {
        state.truyens = state.truyens.filter((t) => t.id !== id);
        return json(200, { status: "ok" });
      }
    }

    if (path === "/admin/than-chu" && method === "GET") {
      const q = (url.searchParams.get("q") ?? "").toLowerCase();
      const loaiChu = url.searchParams.get("loaiChu") ?? "";
      const tag = url.searchParams.get("tag") ?? "";
      const trangThai = url.searchParams.get("trangThai") ?? "";
      const tagIdBySlug = new Map(state.tags.map((t) => [t.slug, t.id]));
      const filtered = state.thanChus.filter((t) => {
        if (q && !t.ten.toLowerCase().includes(q) && !t.slug.includes(q)) return false;
        if (loaiChu && t.loaiChu !== loaiChu) return false;
        if (trangThai && t.trangThai !== trangThai) return false;
        if (tag) {
          const wanted = tagIdBySlug.get(tag) ?? tag;
          if (!(t.tagIds ?? []).includes(wanted)) return false;
        }
        return true;
      });
      return json(200, { items: filtered, total: filtered.length, page: 1, pageSize: 20 });
    }
    if (path === "/admin/than-chu" && method === "POST") {
      const b = (body ?? {}) as Record<string, unknown>;
      state.savedThanChuBody = b;
      const created: ThanChuFixture = {
        id: `65f00000000000000000${seq++}`,
        slug: String(b.slug || slugify(String(b.ten ?? ""))),
        ten: String(b.ten ?? ""),
        loaiChu: String(b.loaiChu || "ThanChu"),
        loiChu: String(b.loiChu ?? ""),
        yNghiaCongDung: String(b.yNghiaCongDung ?? ""),
        cachTung: String(b.cachTung ?? ""),
        soLanGoiY: Number(b.soLanGoiY ?? 1),
        nguon: String(b.nguon ?? ""),
        kinhLienQuanId: b.kinhLienQuanId ? String(b.kinhLienQuanId) : null,
        tagIds: Array.isArray(b.tagIds) ? (b.tagIds as string[]) : [],
        anhBia: b.anhBia ? String(b.anhBia) : undefined,
        trangThai: String(b.trangThai || "Nhap"),
        thuTu: Number(b.thuTu ?? 0),
        phienBan: 1,
      };
      state.thanChus.push(created);
      return json(201, created);
    }
    if (path.startsWith("/admin/than-chu/")) {
      const id = path.split("/").pop();
      if (method === "GET") {
        const found = state.thanChus.find((t) => t.id === id);
        if (!found) return err(404, "NOT_FOUND", "Không tìm thấy Thần chú.");
        const kinh = state.kinhOptions.find((k) => k.id === found.kinhLienQuanId);
        return json(200, {
          ...found,
          kinhLienQuan: kinh && kinh.trangThai === "XuatBan" ? { id: kinh.id, slug: kinh.slug, ten: kinh.ten } : null,
        });
      }
      if (method === "PUT") {
        const b = (body ?? {}) as Record<string, unknown>;
        state.savedThanChuBody = b;
        if (state.conflictOnPut) {
          return err(409, "CONFLICT", "Dữ liệu đã bị thay đổi đồng thời. Vui lòng tải lại.");
        }
        const idx = state.thanChus.findIndex((t) => t.id === id);
        if (idx < 0) return err(404, "NOT_FOUND", "Không tìm thấy Thần chú.");
        const old = state.thanChus[idx];
        const updated: ThanChuFixture = {
          ...old,
          ten: String(b.ten ?? old.ten),
          slug: String(b.slug || old.slug),
          loaiChu: String(b.loaiChu || old.loaiChu),
          loiChu: String(b.loiChu ?? old.loiChu),
          yNghiaCongDung: String(b.yNghiaCongDung ?? old.yNghiaCongDung),
          cachTung: String(b.cachTung ?? old.cachTung),
          soLanGoiY: Number(b.soLanGoiY ?? old.soLanGoiY),
          nguon: String(b.nguon ?? old.nguon),
          kinhLienQuanId: b.kinhLienQuanId ? String(b.kinhLienQuanId) : null,
          tagIds: Array.isArray(b.tagIds) ? (b.tagIds as string[]) : old.tagIds,
          anhBia: b.anhBia ? String(b.anhBia) : undefined,
          trangThai: String(b.trangThai || old.trangThai),
          thuTu: Number(b.thuTu ?? old.thuTu),
          phienBan: old.phienBan + 1,
        };
        state.thanChus[idx] = updated;
        return json(200, { ...updated, kinhLienQuan: null });
      }
      if (method === "DELETE") {
        state.thanChus = state.thanChus.filter((t) => t.id !== id);
        return json(200, { status: "ok" });
      }
    }

    return err(404, "NOT_FOUND", "Không tìm thấy.");
  });
}

function baseState(overrides: Partial<MockState> = {}): MockState {
  return {
    chuDes: [{ ...CHU_DE_NHAN_QUA }, { ...CHU_DE_THIEN }],
    tags: [{ ...TAG_BAT_NHA }],
    truyens: [],
    thanChus: [],
    kinhOptions: [{ ...KINH_PHAP_HOA }],
    saved: [],
    uploadCalls: 0,
    ...overrides,
  };
}

test("Admin Chủ đề: danh sách, thêm/sửa/xoá qua modal", async ({ page }) => {
  const state = baseState({ chuDes: [{ ...CHU_DE_NHAN_QUA }] });
  await mockAdminApi(page, state);

  await page.goto("/admin/chu-de");
  await expect(page.getByRole("heading", { name: "Chủ đề", level: 1 })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Nhân quả" })).toBeVisible();

  await page.getByRole("button", { name: "Thêm Chủ đề" }).click();
  await page.getByLabel("Tên Chủ đề").fill("Thiền");
  await page.getByLabel("Slug").fill("thien");
  await page.getByLabel("Thứ tự").fill("2");
  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect.poll(() => state.saved.some((r) => r.method === "POST" && r.path === "/admin/chu-de")).toBe(true);
  const post = state.saved.find((r) => r.method === "POST" && r.path === "/admin/chu-de");
  expect(post?.body).toMatchObject({ ten: "Thiền", slug: "thien", thuTu: 2 });
  await expect(page.getByRole("cell", { name: "Thiền" })).toBeVisible();

  const row = page.getByRole("row", { name: /Thiền/ }).filter({ hasText: "thien" });
  await row.getByRole("button", { name: "Sửa" }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.getByLabel("Tên Chủ đề").fill("Thiền Định");
  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect.poll(() => state.saved.some((r) => r.method === "PUT" && r.path.startsWith("/admin/chu-de/"))).toBe(true);
  await expect(page.getByRole("cell", { name: "Thiền Định" })).toBeVisible();

  const editedRow = page.getByRole("row", { name: /Thiền Định/ });
  await editedRow.getByRole("button", { name: "Xoá" }).click();
  await page.getByRole("button", { name: "Xoá Chủ đề" }).click();
  await expect.poll(() => state.saved.some((r) => r.method === "DELETE" && r.path.startsWith("/admin/chu-de/"))).toBe(true);
  await expect(page.getByRole("cell", { name: "Thiền Định" })).toHaveCount(0);
});

test("Admin Truyện: list, editor cấu trúc, upload ảnh bìa, preview escape và lưu", async ({ page }) => {
  const state = baseState({ truyens: [{ ...TRUYEN_EXISTING, doan: TRUYEN_EXISTING.doan.map((d) => ({ ...d })) }] });
  await mockAdminApi(page, state);

  await page.goto("/admin/truyen");
  await expect(page.getByRole("heading", { name: "Truyện", level: 1 })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Truyện Người Nghèo" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Thêm Truyện" })).toBeVisible();
  await expect(page.getByLabel("Tìm kiếm")).toBeVisible();
  await expect(page.getByLabel("Chủ đề")).toBeVisible();
  await expect(page.getByLabel("Trạng thái")).toBeVisible();

  await page.goto("/admin/truyen/new");
  await expect(page.getByRole("heading", { name: "Thêm Truyện", level: 1 })).toBeVisible();
  expect(await page.locator('[contenteditable="true"]').count()).toBe(0);

  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect(page.getByText("Tên Truyện không được để trống.")).toBeVisible();
  await expect(page.getByText("Truyện cần ít nhất một Đoạn.")).toBeVisible();

  await page.getByLabel("Tên Truyện").fill("Truyện Mới");
  await page.getByLabel("Slug").fill("truyen-moi");
  await page.getByLabel("Nguồn/trích dẫn").fill("Kinh Tạp A Hàm");
  const chuDeGroup = page.getByRole("group", { name: "Chủ đề" });
  await chuDeGroup.getByRole("button", { name: "Nhân quả" }).click();
  await expect(chuDeGroup.getByRole("button", { name: "Nhân quả" })).toHaveAttribute("aria-pressed", "true");

  await expect(page.getByRole("button", { name: "Đậm" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Nghiêng" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Trích dẫn" })).toBeVisible();
  const rawContent =
    "**đậm** và *nghiêng* <script>window.__xss=1</script> [link](https://evil.example)\n\nĐoạn hai & <b>thô</b>.";
  await page.getByLabel("Nội dung").fill(rawContent);

  const preview = page.getByTestId("truyen-preview");
  await expect(preview).toContainText("Truyện Mới");
  await expect(preview).toContainText("Nhân quả");
  await expect(preview).toContainText("Kinh Tạp A Hàm");
  await expect(preview.locator("strong", { hasText: "đậm" })).toBeVisible();
  await expect(preview.locator("em", { hasText: "nghiêng" })).toBeVisible();
  expect(await preview.locator("script").count()).toBe(0);
  expect(await preview.locator('a[href*="evil.example"]').count()).toBe(0);
  const previewText = ((await preview.textContent()) ?? "").replace(/\s+/g, " ");
  expect(previewText).toContain("<script>window.__xss=1</script>");
  expect(previewText).toContain("<b>thô</b>");

  await page.getByLabel("Ảnh bìa").setInputFiles({
    name: "cover.png",
    mimeType: "image/png",
    buffer: Buffer.from("anh-bia-test"),
  });
  await expect(page.locator('img[src="/media/anh-bia/test.jpg"]')).toBeVisible();
  expect(state.uploadCalls).toBe(1);

  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect.poll(() => state.savedTruyenBody !== undefined).toBe(true);
  expect(state.savedTruyenBody).toMatchObject({
    ten: "Truyện Mới",
    slug: "truyen-moi",
    nguonTrichDan: "Kinh Tạp A Hàm",
    chuDe: ["nhan-qua"],
    anhBia: "/media/anh-bia/test.jpg",
    trangThai: "Nhap",
    phienBan: 0,
  });
  const doan = state.savedTruyenBody?.doan as Array<Record<string, unknown>>;
  expect(doan).toHaveLength(2);
  expect(doan[0].noiDung).toContain("**đậm** và *nghiêng* <script>window.__xss=1</script>");
  expect(doan[1].noiDung).toBe("Đoạn hai & <b>thô</b>.");

  // Sửa Truyện hiện có: giữ ID Đoạn, gửi phienBan.
  await page.goto(`/admin/truyen/${TRUYEN_EXISTING.id}`);
  await expect(page.getByRole("heading", { name: "Sửa Truyện", level: 1 })).toBeVisible();
  await expect(page.getByLabel("Tên Truyện")).toHaveValue("Truyện Người Nghèo");
  expect(await page.locator('[contenteditable="true"]').count()).toBe(0);
  await page.getByLabel("Tên Truyện").fill("Truyện Người Nghèo Sửa");
  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect.poll(() => state.saved.some((r) => r.method === "PUT" && r.path === `/admin/truyen/${TRUYEN_EXISTING.id}`)).toBe(true);
  expect(state.savedTruyenBody).toMatchObject({ ten: "Truyện Người Nghèo Sửa", phienBan: 3 });
  const savedDoan = state.savedTruyenBody?.doan as Array<Record<string, unknown>>;
  expect(savedDoan[0].id).toBe("01ARZ3NDEKTSV4RRFFQ69G5FAV");
  expect(savedDoan[1].id).toBe("01ARZ3NDEKTSV4RRFFQ69G5FAW");
});

test("Admin Thần chú: list, editor, xuống dòng Lời chú, gợi ý, liên kết, Tag và preview an toàn", async ({ page }) => {
  const state = baseState({ thanChus: [{ ...THAN_CHU_EXISTING }] });
  await mockAdminApi(page, state);

  await page.goto("/admin/than-chu");
  await expect(page.getByRole("heading", { name: "Thần chú", level: 1 })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Thần Chú Dược Sư" })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Đà-la-ni" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Thêm Thần chú" })).toBeVisible();
  await expect(page.getByLabel("Loại chú")).toBeVisible();
  await expect(page.getByLabel("Tag")).toBeVisible();

  await page.goto("/admin/than-chu/new");
  await expect(page.getByRole("heading", { name: "Thêm Thần chú", level: 1 })).toBeVisible();
  expect(await page.locator('[contenteditable="true"]').count()).toBe(0);

  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect(page.getByText("Tên Thần chú không được để trống.")).toBeVisible();
  await expect(page.getByText("Lời chú không được để trống.")).toBeVisible();
  await expect(page.getByText("Số lần gợi ý phải từ 1 đến 100000.")).toBeVisible();

  await page.getByLabel("Tên Thần chú").fill("Thần Chú Mới");
  await page.getByLabel("Slug").fill("than-chu-moi");
  await page.getByLabel("Loại chú").selectOption("DaLaNi");
  await page.getByLabel("Lời chú").fill("Dòng một\nDòng <script>alert(1)</script> hai");
  await page.getByLabel("Ý nghĩa/công dụng").fill("Bình an.");
  await page.getByLabel("Cách tụng").fill("Tụng hằng ngày.");
  await page.getByRole("button", { name: "108", exact: true }).click();
  await expect(page.getByLabel("Số lần gợi ý")).toHaveValue("108");
  await page.getByLabel("Kinh liên quan").selectOption(KINH_PHAP_HOA.id);
  const tagGroup = page.getByRole("group", { name: "Tag" });
  await tagGroup.getByRole("button", { name: "Bát Nhã" }).click();
  await page.getByLabel("Ảnh bìa").setInputFiles({
    name: "cover.png",
    mimeType: "image/png",
    buffer: Buffer.from("anh-bia-test"),
  });
  await expect(page.locator('img[src="/media/anh-bia/test.jpg"]')).toBeVisible();

  const preview = page.getByTestId("thanchu-preview");
  await expect(preview).toContainText("Thần Chú Mới");
  await expect(preview).toContainText("Đà-la-ni");
  await expect(preview).toContainText("Số lần gợi ý: 108");
  await expect(preview).toContainText("Bình an.");
  await expect(preview).toContainText("Tụng hằng ngày.");
  await expect(preview).toContainText("Kinh Pháp Hoa");
  expect(await preview.locator("script").count()).toBe(0);
  const loiChuText = await page.getByTestId("loi-chu-preview").textContent();
  expect(loiChuText).toContain("Dòng một\nDòng <script>alert(1)</script> hai");
  await expect(preview).toContainText("<script>alert(1)</script>");

  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect.poll(() => state.savedThanChuBody !== undefined).toBe(true);
  expect(state.savedThanChuBody).toMatchObject({
    ten: "Thần Chú Mới",
    slug: "than-chu-moi",
    loaiChu: "DaLaNi",
    loiChu: "Dòng một\nDòng <script>alert(1)</script> hai",
    yNghiaCongDung: "Bình an.",
    cachTung: "Tụng hằng ngày.",
    soLanGoiY: 108,
    kinhLienQuanId: KINH_PHAP_HOA.id,
    tagIds: [TAG_BAT_NHA.id],
    anhBia: "/media/anh-bia/test.jpg",
    trangThai: "Nhap",
    phienBan: 0,
  });

  await page.goto(`/admin/than-chu/${THAN_CHU_EXISTING.id}`);
  await expect(page.getByRole("heading", { name: "Sửa Thần chú", level: 1 })).toBeVisible();
  await expect(page.getByLabel("Tên Thần chú")).toHaveValue("Thần Chú Dược Sư");
  await expect(page.getByLabel("Lời chú")).toHaveValue("Nam mô Dược Sư\nTụng 21 lần.");
  await expect(page.getByLabel("Số lần gợi ý")).toHaveValue("21");
  await page.getByLabel("Tên Thần chú").fill("Thần Chú Dược Sư Sửa");
  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect.poll(() => state.saved.some((r) => r.method === "PUT" && r.path === `/admin/than-chu/${THAN_CHU_EXISTING.id}`)).toBe(true);
  expect(state.savedThanChuBody).toMatchObject({ ten: "Thần Chú Dược Sư Sửa", phienBan: 2 });
});

test("Admin Truyện/Thần chú: banner 409 và lỗi upload ảnh hiển thị inline", async ({ page }) => {
  const state = baseState({
    truyens: [{ ...TRUYEN_EXISTING, doan: TRUYEN_EXISTING.doan.map((d) => ({ ...d })) }],
    thanChus: [{ ...THAN_CHU_EXISTING }],
    conflictOnPut: true,
    uploadError: true,
  });
  await mockAdminApi(page, state);

  await page.goto(`/admin/truyen/${TRUYEN_EXISTING.id}`);
  await page.getByLabel("Ảnh bìa").setInputFiles({
    name: "bad.gif",
    mimeType: "image/gif",
    buffer: Buffer.from("GIF89a"),
  });
  await expect(page.getByRole("alert").filter({ hasText: "Chỉ nhận ảnh JPEG, PNG hoặc WebP." })).toBeVisible();
  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect(page.getByText("Dữ liệu đã bị thay đổi đồng thời. Vui lòng tải lại.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Tải lại" })).toBeVisible();

  await page.goto(`/admin/than-chu/${THAN_CHU_EXISTING.id}`);
  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect(page.getByText("Dữ liệu đã bị thay đổi đồng thời. Vui lòng tải lại.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Tải lại" })).toBeVisible();
});
