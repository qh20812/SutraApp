import { expect, test, type Page, type Route } from "@playwright/test";

interface BoFixture {
  id: string;
  slug: string;
  ten: string;
  hePhai: string;
  mauTrinhBay: string;
  thuTu: number;
  daXoa: boolean;
}

interface NhomFixture {
  id: string;
  boId: string;
  chaId?: string;
  ten: string;
  slug: string;
  toTienIds: string[];
  thuTu: number;
  daXoa: boolean;
  children: NhomFixture[];
}

const BO_DAI_THUA: BoFixture = {
  id: "65f000000000000000000101",
  slug: "kinh-dai-thua",
  ten: "Kinh Đại Thừa",
  hePhai: "DaiThua",
  mauTrinhBay: "DaiThua",
  thuTu: 1,
  daXoa: false,
};
const BO_TRUNG_BO: BoFixture = {
  id: "65f000000000000000000102",
  slug: "trung-bo-kinh",
  ten: "Trung Bộ Kinh",
  hePhai: "NamTong",
  mauTrinhBay: "NamTongKinhRoi",
  thuTu: 2,
  daXoa: false,
};
const BO_TIEU_BO: BoFixture = {
  id: "65f000000000000000000103",
  slug: "tieu-bo-kinh",
  ten: "Tiểu Bộ Kinh",
  hePhai: "NamTong",
  mauTrinhBay: "NamTongTieuBo",
  thuTu: 3,
  daXoa: false,
};

const NHOM_ROOT: NhomFixture = {
  id: "65f000000000000000000201",
  boId: BO_TRUNG_BO.id,
  ten: "Phần Căn Bản",
  slug: "phan-can-ban",
  toTienIds: [],
  thuTu: 1,
  daXoa: false,
  children: [
    {
      id: "65f000000000000000000202",
      boId: BO_TRUNG_BO.id,
      chaId: "65f000000000000000000201",
      ten: "Phẩm Pháp Môn Căn Bản",
      slug: "pham-phap-mon-can-ban",
      toTienIds: ["65f000000000000000000201"],
      thuTu: 1,
      daXoa: false,
      children: [],
    },
  ],
};

type MockState = {
  bos: BoFixture[];
  nhomByBo: Record<string, NhomFixture[]>;
  kinhList?: Array<Record<string, unknown>>;
  kinhDetail?: Record<string, unknown>;
  conflictOnPut?: boolean;
  savedBodies: Array<{ method: string; path: string; body: unknown }>;
  putPayload?: unknown;
};

async function mockAdminApi(page: Page, state: MockState) {
  await page.route("**/api/v1/auth/me", async (route: Route) => {
    await route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({
        id: "65f000000000000000000901",
        email: "admin@sutraapp.test",
        vaiTro: "admin",
        tenHienThi: "Admin",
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
    let body: unknown = undefined;
    if (method !== "GET" && method !== "DELETE") {
      try {
        body = req.postDataJSON();
      } catch {
        body = undefined;
      }
    }
    state.savedBodies.push({ method, path: `${path}${url.search}`, body });

    const json = (status: number, data: unknown) =>
      route.fulfill({ status, contentType: "application/json", body: JSON.stringify(data) });

    if (method === "GET" && path === "/admin/bo") {
      return json(200, { items: state.bos });
    }
    if (method === "POST" && path === "/admin/bo") {
      const b = body as Record<string, string | number>;
      const created: BoFixture = {
        id: "65f000000000000000000102",
        slug: String(b.slug || "trung-bo-kinh"),
        ten: String(b.ten),
        hePhai: String(b.hePhai),
        mauTrinhBay: String(b.mauTrinhBay || "NamTongKinhRoi"),
        thuTu: Number(b.thuTu ?? 0),
        daXoa: false,
      };
      state.bos.push(created);
      return json(201, created);
    }
    if (method === "PUT" && path.startsWith("/admin/bo/")) {
      const b = body as Partial<BoFixture>;
      const id = path.split("/").pop();
      const idx = state.bos.findIndex((x) => x.id === id);
      if (idx >= 0) {
        state.bos[idx] = { ...state.bos[idx], ...b, id: state.bos[idx].id };
        return json(200, state.bos[idx]);
      }
      return json(404, { error: { code: "NOT_FOUND", message: "Không tìm thấy.", requestId: "t" } });
    }
    if (method === "DELETE" && path.startsWith("/admin/bo/")) {
      const id = path.split("/").pop();
      state.bos = state.bos.filter((x) => x.id !== id);
      return json(200, { status: "ok" });
    }
    if (method === "GET" && path === "/admin/nhom-kinh") {
      const boId = url.searchParams.get("boId") ?? "";
      return json(200, { items: state.nhomByBo[boId] ?? [] });
    }
    if (method === "POST" && path === "/admin/nhom-kinh") {
      const b = body as Record<string, string | number>;
      const boId = String(b.boId);
      const created: NhomFixture = {
        id: "65f000000000000000000203",
        boId,
        chaId: b.chaId ? String(b.chaId) : undefined,
        ten: String(b.ten),
        slug: String(b.slug || "thien-co-ke"),
        toTienIds: b.chaId ? [String(b.chaId)] : [],
        thuTu: Number(b.thuTu ?? 0),
        daXoa: false,
        children: [],
      };
      const list = state.nhomByBo[boId] ?? [];
      if (created.chaId) {
        const attach = (nodes: NhomFixture[]): boolean => {
          for (const n of nodes) {
            if (n.id === created.chaId) {
              n.children.push(created);
              return true;
            }
            if (attach(n.children)) return true;
          }
          return false;
        };
        attach(list);
      } else {
        list.push(created);
      }
      state.nhomByBo[boId] = list;
      return json(201, created);
    }
    if (method === "PUT" && path.startsWith("/admin/nhom-kinh/")) {
      return json(200, { id: path.split("/").pop(), ...(body as object) });
    }
    if (method === "DELETE" && path.startsWith("/admin/nhom-kinh/")) {
      return json(200, { status: "ok" });
    }
    if (method === "GET" && path === "/admin/kinh") {
      const items = state.kinhList ?? [];
      return json(200, { items, total: items.length, page: 1, pageSize: 20 });
    }
    if (method === "GET" && path.startsWith("/admin/kinh/")) {
      if (state.kinhDetail) return json(200, state.kinhDetail);
      return json(404, { error: { code: "NOT_FOUND", message: "Không tìm thấy.", requestId: "t" } });
    }
    if (method === "PUT" && path.startsWith("/admin/kinh/")) {
      state.putPayload = body;
      if (state.conflictOnPut) {
        return json(409, {
          error: {
            code: "CONFLICT",
            message: "Dữ liệu đã bị thay đổi đồng thời. Vui lòng tải lại.",
            requestId: "req_conflict",
          },
        });
      }
      return json(200, state.kinhDetail);
    }
    if (method === "POST" && path === "/admin/kinh") {
      return json(201, {
        ...(body as object),
        id: "65f000000000000000000399",
        phienBan: 1,
        mucCons: [],
        nhomKinhToTien: [],
      });
    }
    return json(404, { error: { code: "NOT_FOUND", message: "Không tìm thấy.", requestId: "t" } });
  });
}

test("Admin Bộ và Nhóm kinh: CRUD form, mẫu trình bày theo Hệ phái và cây Nhóm kinh", async ({ page }) => {
  const state: MockState = {
    bos: [{ ...BO_DAI_THUA }],
    nhomByBo: { [BO_TRUNG_BO.id]: [structuredClone(NHOM_ROOT)] },
    savedBodies: [],
  };
  await mockAdminApi(page, state);

  await page.goto("/admin/bo");
  await expect(page.getByRole("heading", { name: "Bộ", level: 1 })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Kinh Đại Thừa" })).toBeVisible();

  await page.getByRole("button", { name: "Thêm Bộ" }).click();
  await page.getByLabel("Tên Bộ").fill("Trung Bộ Kinh");
  await page.getByLabel("Hệ phái").selectOption("NamTong");
  await expect(page.getByLabel("Mẫu trình bày")).toHaveValue("NamTongKinhRoi");
  await page.getByRole("button", { name: "Lưu", exact: true }).click();

  await expect(page.getByRole("cell", { name: "Trung Bộ Kinh" })).toBeVisible();
  const boPost = state.savedBodies.find((x) => x.method === "POST" && x.path === "/admin/bo");
  expect(boPost?.body).toMatchObject({ ten: "Trung Bộ Kinh", hePhai: "NamTong", mauTrinhBay: "NamTongKinhRoi" });

  await page.goto("/admin/nhom-kinh");
  await expect(page.getByRole("heading", { name: "Nhóm kinh", level: 1 })).toBeVisible();
  await expect(page.getByLabel("Bộ")).toHaveValue(BO_TRUNG_BO.id);
  await expect(page.getByText("Phần Căn Bản")).toBeVisible();
  await expect(page.getByText("Phẩm Pháp Môn Căn Bản")).toBeVisible();

  await page.getByRole("button", { name: "Thêm Nhóm kinh" }).click();
  await page.getByLabel("Tên Nhóm kinh").fill("Thiên Có Kệ");
  await page.getByLabel("Bộ").last().selectOption(BO_TRUNG_BO.id);
  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect(page.getByText("Thiên Có Kệ")).toBeVisible();
});

test("Kinh editor: 3 mẫu trình bày, preview trực tiếp, đổi thứ tự giữ nhãn ghi đè và Markdown escape", async ({ page }) => {
  const state: MockState = {
    bos: [{ ...BO_DAI_THUA }, { ...BO_TRUNG_BO }, { ...BO_TIEU_BO }],
    nhomByBo: {},
    savedBodies: [],
  };
  await mockAdminApi(page, state);

  await page.goto("/admin/kinh/new");
  await expect(page.getByRole("heading", { name: "Thêm Kinh", level: 1 })).toBeVisible();
  await expect(page.locator('[contenteditable="true"]')).toHaveCount(0);

  await page.getByLabel("Tên Kinh").fill("Kinh Pháp Hoa");
  await page.getByLabel("Bộ").selectOption(BO_DAI_THUA.id);

  await page.getByRole("button", { name: "Thêm Phẩm" }).click();
  await page.getByRole("button", { name: "Thêm Phẩm" }).click();
  const tenPham = page.getByLabel("Tên Phẩm");
  await tenPham.nth(0).fill("Phẩm Tựa");
  await tenPham.nth(1).fill("Phẩm Phổ Môn");

  const preview = page.getByTestId("kinh-preview");
  await expect(preview).toContainText("Phẩm Thứ Nhất");
  await expect(preview).toContainText("Phẩm Thứ Hai");

  // Ghi đè nhãn mục 2 rồi đưa lên đầu: nhãn ghi đè giữ nguyên, mục còn lại tự thành Phẩm Thứ Hai.
  await page.getByLabel("Nhãn số phẩm ghi đè").nth(1).fill("Phẩm Đặc Biệt");
  await page.getByRole("button", { name: "Đưa mục 2 lên" }).click();
  await expect(preview).toContainText("Phẩm Đặc Biệt");
  await expect(preview).not.toContainText("Phẩm Thứ Nhất");
  const previewText = ((await preview.textContent()) ?? "").replace(/\s+/g, " ");
  expect(previewText.indexOf("Phẩm Đặc Biệt")).toBeLessThan(previewText.indexOf("Phẩm Thứ Hai"));

  // Markdown nhẹ được render, HTML bị escape thành chữ (không tạo thẻ script).
  const noiDung = page.getByLabel("Nội dung").nth(0);
  await noiDung.fill("**đậm** và *nghiêng* <script>window.__xss=1</script> [link](https://evil.example)");
  await expect(preview.locator("strong")).toHaveText("đậm");
  await expect(preview.locator("em")).toHaveText("nghiêng");
  await expect(preview.locator("script")).toHaveCount(0);
  await expect(preview).toContainText("<script>window.__xss=1</script>");
  await expect(preview).not.toContainText("href=");
  expect(await page.evaluate(() => (window as unknown as { __xss?: number }).__xss)).toBeUndefined();

  // Chuyển sang Nam tông — Kinh rời.
  await page.getByLabel("Bộ").selectOption(BO_TRUNG_BO.id);
  await expect(page.getByLabel("Chia Tụng phẩm")).toBeChecked();
  await page.getByRole("button", { name: "Thêm Tụng phẩm" }).click();
  await page.getByRole("button", { name: "Thêm Tụng phẩm" }).click();
  const tenTung = page.getByLabel("Tên Tụng phẩm");
  await tenTung.nth(0).fill("Tụng phẩm một");
  await tenTung.nth(1).fill("Tụng phẩm hai");
  await expect(preview).toContainText("TỤNG PHẨM I");
  await expect(preview).toContainText("TỤNG PHẨM II");
  await page.getByLabel("Nhãn Tụng phẩm ghi đè").nth(1).fill("TỤNG PHẨM ĐẶC BIỆT");
  await page.getByRole("button", { name: "Đưa mục 2 lên" }).click();
  await expect(preview).toContainText("TỤNG PHẨM ĐẶC BIỆT");
  await expect(preview).toContainText("TỤNG PHẨM II");

  // Tắt chia Tụng phẩm → Toàn văn ẩn nhãn Tụng phẩm.
  await page.getByLabel("Chia Tụng phẩm").uncheck();
  await expect(preview).not.toContainText("TỤNG PHẨM");
  await page.getByLabel("Nội dung Toàn văn").fill("Toàn bộ nội dung Kinh.");
  await expect(preview).toContainText("Toàn bộ nội dung Kinh.");

  // Tiểu Bộ: dòng nhỏ TIỂU BỘ KINH.
  await page.getByLabel("Bộ").selectOption(BO_TIEU_BO.id);
  await expect(preview).toContainText("TIỂU BỘ KINH");
  await expect(page.locator('[contenteditable="true"]')).toHaveCount(0);
});

test("Kinh editor: validation inline và banner 409 CONFLICT khi lưu", async ({ page }) => {
  const kinhDetail = {
    id: "65f000000000000000000301",
    slug: "kinh-phap-hoa",
    ten: "Kinh Pháp Hoa",
    boId: BO_DAI_THUA.id,
    tagIds: [],
    trangThai: "Nhap",
    thuTu: 1,
    phienBan: 3,
    daXoa: false,
    createdAt: "2026-12-20T00:00:00Z",
    updatedAt: "2026-12-20T00:00:00Z",
    mucCons: [
      {
        id: "65f000000000000000000401",
        kinhId: "65f000000000000000000301",
        loai: "Pham",
        ten: "Phẩm Tựa",
        slug: "pham-tua",
        thuTu: 1,
        daXoa: false,
        doan: [
          {
            id: "01ARZ3NDEKTSV4RRFFQ69G5FAV",
            loaiNoiDung: "Kinh",
            noiDung: "Đoạn mở đầu.",
            thuTu: 1,
          },
        ],
      },
    ],
    nhomKinhToTien: [],
  };
  const state: MockState = {
    bos: [{ ...BO_DAI_THUA }],
    nhomByBo: {},
    savedBodies: [],
    conflictOnPut: true,
  };
  await mockAdminApi(page, state);

  // Validation phía client: không gửi request khi thiếu Tên Kinh / Tên Phẩm.
  await page.goto("/admin/kinh/new");
  await page.getByLabel("Bộ").selectOption(BO_DAI_THUA.id);
  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect(page.getByText("Tên Kinh không được để trống.")).toBeVisible();
  expect(state.savedBodies.filter((x) => x.method === "POST")).toHaveLength(0);

  await page.getByLabel("Tên Kinh").fill("Kinh Pháp Hoa");
  await page.getByRole("button", { name: "Thêm Phẩm" }).click();
  await page.getByRole("button", { name: "Lưu", exact: true }).click();
  await expect(page.getByText("Tên Phẩm không được để trống.")).toBeVisible();
  expect(state.savedBodies.filter((x) => x.method === "POST")).toHaveLength(0);

  // Trang sửa: PUT trả 409 → banner xung đột và gửi đúng phienBan.
  state.kinhDetail = kinhDetail;
  await page.goto("/admin/kinh/" + kinhDetail.id);
  await expect(page.getByLabel("Tên Kinh")).toHaveValue("Kinh Pháp Hoa");
  await expect(page.locator('[contenteditable="true"]')).toHaveCount(0);
  await page.getByLabel("Tên Kinh").fill("Kinh Pháp Hoa Sửa");
  await page.getByRole("button", { name: "Lưu", exact: true }).click();

  const alert = page.getByRole("alert").filter({ hasText: "Dữ liệu đã bị thay đổi đồng thời" });
  await expect(alert).toBeVisible();
  await expect(page.getByRole("button", { name: "Tải lại" })).toBeVisible();
  expect(state.putPayload).toMatchObject({ ten: "Kinh Pháp Hoa Sửa", phienBan: 3 });
});

test("Admin Kinh list: bảng, bộ lọc và nút Thêm Kinh", async ({ page }) => {
  const state: MockState = {
    bos: [{ ...BO_DAI_THUA }],
    nhomByBo: {},
    savedBodies: [],
    kinhList: [
      {
        id: "65f000000000000000000301",
        slug: "kinh-phap-hoa",
        ten: "Kinh Pháp Hoa",
        boId: BO_DAI_THUA.id,
        boTen: "Kinh Đại Thừa",
        hePhai: "DaiThua",
        mauTrinhBay: "DaiThua",
        trangThai: "Nhap",
        thuTu: 1,
        soMucCon: 2,
      },
    ],
  };
  await mockAdminApi(page, state);

  await page.goto("/admin/kinh");
  await expect(page.getByRole("heading", { name: "Kinh", level: 1 })).toBeVisible();
  await expect(page.getByRole("link", { name: "Thêm Kinh" })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Kinh Pháp Hoa" })).toBeVisible();
  await expect(page.getByRole("cell", { name: "Nháp" })).toBeVisible();
  await expect(page.getByLabel("Tìm kiếm")).toBeVisible();
  await expect(page.getByLabel("Hệ phái")).toBeVisible();
  await expect(page.getByLabel("Bộ")).toBeVisible();
  await expect(page.getByLabel("Trạng thái")).toBeVisible();
  await expect(page.getByRole("link", { name: "Sửa" })).toHaveAttribute(
    "href",
    "/admin/kinh/65f000000000000000000301"
  );
});
