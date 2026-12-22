import { expect, test, type Page, type Route } from "@playwright/test";

interface UserFixture {
  id: string;
  email: string;
  vaiTro: string;
  biKhoa: boolean;
  emailDaXacMinh: boolean;
  tenHienThi: string;
  anhDaiDien: string | null;
  muiGio: string;
  createdAt: string;
  updatedAt: string;
}

interface RecordedRequest {
  method: string;
  path: string;
  query: Record<string, string>;
  body: unknown;
}

interface AdminUsersState {
  admin: UserFixture;
  users: UserFixture[];
  requests: RecordedRequest[];
  rejectLastAdmin: boolean;
  overviewResponses: Array<{ status: number; body: unknown }>;
  overviewCalls: number;
}

const ADMIN_AUTH = {
  id: "65f000000000000000001001",
  email: "admin@sutraapp.test",
  vaiTro: "admin",
  tenHienThi: "Quản Trị",
  anhDaiDien: null,
  muiGio: "Asia/Ho_Chi_Minh",
  emailDaXacMinh: true,
  coMatKhau: true,
  coGoogle: false,
  biKhoa: false,
};

function userFixture(partial: Partial<UserFixture> & Pick<UserFixture, "id" | "email" | "tenHienThi">): UserFixture {
  return {
    vaiTro: "user",
    biKhoa: false,
    emailDaXacMinh: true,
    anhDaiDien: null,
    muiGio: "Asia/Ho_Chi_Minh",
    createdAt: "2026-01-15T03:00:00Z",
    updatedAt: "2026-01-15T03:00:00Z",
    ...partial,
  };
}

function makeState(users: UserFixture[]): AdminUsersState {
  return {
    admin: users.find((u) => u.vaiTro === "admin") ?? users[0],
    users,
    requests: [],
    rejectLastAdmin: false,
    overviewResponses: [],
    overviewCalls: 0,
  };
}

async function installAdminUsersMock(page: Page, state: AdminUsersState) {
  await page.route("**/api/v1/**", async (route: Route) => {
    const req = route.request();
    const url = new URL(req.url());
    const path = url.pathname;
    const method = req.method();
    const json = (status: number, body: unknown) =>
      route.fulfill({ status, contentType: "application/json", body: JSON.stringify(body) });

    if (path === "/api/v1/auth/me") {
      await json(200, ADMIN_AUTH);
      return;
    }
    const query: Record<string, string> = {};
    url.searchParams.forEach((value, key) => {
      query[key] = value;
    });
    let body: unknown = undefined;
    if (method !== "GET") {
      try {
        body = req.postDataJSON();
      } catch {
        body = undefined;
      }
    }

    if (path === "/api/v1/admin/nguoi-dung" && method === "GET") {
      state.requests.push({ method, path, query, body });
      let filtered = [...state.users];
      if (query.q) {
        const q = query.q.toLowerCase();
        filtered = filtered.filter(
          (u) => u.email.toLowerCase().includes(q) || u.tenHienThi.toLowerCase().includes(q)
        );
      }
      if (query.vaiTro) filtered = filtered.filter((u) => u.vaiTro === query.vaiTro);
      if (query.biKhoa === "true") filtered = filtered.filter((u) => u.biKhoa);
      if (query.biKhoa === "false") filtered = filtered.filter((u) => !u.biKhoa);
      const pageNum = Math.max(1, Number(query.page ?? "1") || 1);
      const pageSize = Math.min(100, Math.max(1, Number(query.pageSize ?? "20") || 20));
      const start = (pageNum - 1) * pageSize;
      await json(200, {
        items: filtered.slice(start, start + pageSize),
        total: filtered.length,
        page: pageNum,
        pageSize,
      });
      return;
    }

    const lockMatch = /^\/api\/v1\/admin\/nguoi-dung\/([^/]+)\/khoa$/.exec(path);
    if (lockMatch && method === "PATCH") {
      state.requests.push({ method, path, query, body });
      if (state.rejectLastAdmin) {
        await json(409, {
          error: {
            code: "LAST_ADMIN_PROTECTED",
            message: "Không thể khoá hoặc hạ quyền Admin hoạt động cuối cùng.",
          },
        });
        return;
      }
      const id = lockMatch[1];
      const target = state.users.find((u) => u.id === id);
      if (!target) {
        await json(404, { error: { code: "NOT_FOUND", message: "Không tìm thấy Người dùng." } });
        return;
      }
      const nextLocked = Boolean((body as { biKhoa?: boolean } | undefined)?.biKhoa);
      target.biKhoa = nextLocked;
      await json(200, target);
      return;
    }

    const roleMatch = /^\/api\/v1\/admin\/nguoi-dung\/([^/]+)\/vai-tro$/.exec(path);
    if (roleMatch && method === "PATCH") {
      state.requests.push({ method, path, query, body });
      if (state.rejectLastAdmin) {
        await json(409, {
          error: {
            code: "LAST_ADMIN_PROTECTED",
            message: "Không thể khoá hoặc hạ quyền Admin hoạt động cuối cùng.",
          },
        });
        return;
      }
      const id = roleMatch[1];
      const target = state.users.find((u) => u.id === id);
      if (!target) {
        await json(404, { error: { code: "NOT_FOUND", message: "Không tìm thấy Người dùng." } });
        return;
      }
      const nextRole = String((body as { vaiTro?: string } | undefined)?.vaiTro ?? "");
      target.vaiTro = nextRole;
      await json(200, target);
      return;
    }

    if (path === "/api/v1/admin/tong-quan" && method === "GET") {
      state.requests.push({ method, path, query, body });
      state.overviewCalls += 1;
      const next = state.overviewResponses.shift();
      if (!next) {
        await json(500, { error: { code: "INTERNAL_ERROR", message: "Hết mock tổng quan." } });
        return;
      }
      await json(next.status, next.body);
      return;
    }

    await json(404, { error: { code: "NOT_FOUND", message: "Không tìm thấy API mock." } });
  });
}

test("Admin Người dùng: danh sách, tìm/lọc, khoá/mở và đổi vai trò", async ({ page }) => {
  const admin = userFixture({
    id: "65f000000000000000001001",
    email: "admin@sutraapp.test",
    tenHienThi: "Quản Trị",
    vaiTro: "admin",
    createdAt: "2026-01-15T03:00:00Z",
  });
  const user1 = userFixture({
    id: "65f000000000000000001002",
    email: "an.nguyen@example.com",
    tenHienThi: "An Nguyễn",
    createdAt: "2026-02-20T03:00:00Z",
  });
  const user2 = userFixture({
    id: "65f000000000000000001003",
    email: "binh.tran@example.com",
    tenHienThi: "Bình Trần",
    biKhoa: true,
    createdAt: "2026-03-05T03:00:00Z",
  });
  const state = makeState([admin, user1, user2]);
  await installAdminUsersMock(page, state);

  await page.goto("/admin/nguoi-dung");
  await expect(page.getByRole("heading", { name: "Người dùng", level: 1 })).toBeVisible();

  const rowAdmin = page.getByRole("row", { name: /admin@sutraapp\.test/ });
  const rowUser1 = page.getByRole("row", { name: /an\.nguyen@example\.com/ });
  const rowUser2 = page.getByRole("row", { name: /binh\.tran@example\.com/ });
  await expect(rowAdmin).toContainText("Quản Trị");
  await expect(rowAdmin).toContainText("Admin");
  await expect(rowAdmin).toContainText("Đang hoạt động");
  await expect(rowUser1).toContainText("An Nguyễn");
  await expect(rowUser1).toContainText("Người dùng");
  await expect(rowUser1).toContainText("20/02/2026");
  await expect(rowUser1.getByRole("button", { name: "Khoá" })).toBeVisible();
  await expect(rowUser1.getByRole("button", { name: "Đổi vai trò" })).toBeVisible();
  await expect(rowUser2).toContainText("Bị khoá");
  await expect(rowUser2.getByRole("button", { name: "Mở khoá" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Xoá" })).toHaveCount(0);

  // Tìm kiếm theo email/tên.
  const searchInput = page.getByLabel("Tìm kiếm");
  await searchInput.fill("an.nguyen");
  await expect(rowUser1).toBeVisible();
  await expect(rowAdmin).toHaveCount(0);
  await expect(rowUser2).toHaveCount(0);
  expect(state.requests.some((r) => r.path === "/api/v1/admin/nguoi-dung" && r.query.q === "an.nguyen")).toBe(true);
  await searchInput.fill("");
  await expect(rowAdmin).toBeVisible();

  // Lọc vai trò.
  const roleFilter = page.getByLabel("Vai trò");
  await roleFilter.selectOption("admin");
  await expect(rowAdmin).toBeVisible();
  await expect(rowUser1).toHaveCount(0);
  await expect(rowUser2).toHaveCount(0);
  expect(state.requests.some((r) => r.path === "/api/v1/admin/nguoi-dung" && r.query.vaiTro === "admin")).toBe(true);
  await roleFilter.selectOption("");
  await expect(rowUser1).toBeVisible();

  // Lọc trạng thái bị khoá.
  const statusFilter = page.getByLabel("Trạng thái");
  await statusFilter.selectOption("true");
  await expect(rowUser2).toBeVisible();
  await expect(rowUser1).toHaveCount(0);
  await expect(rowAdmin).toHaveCount(0);
  expect(state.requests.some((r) => r.path === "/api/v1/admin/nguoi-dung" && r.query.biKhoa === "true")).toBe(true);
  await statusFilter.selectOption("");
  await expect(rowUser1).toBeVisible();

  // Khoá Người dùng qua modal xác nhận.
  await rowUser1.getByRole("button", { name: "Khoá" }).click();
  const lockDialog = page.getByRole("dialog");
  await expect(lockDialog).toBeVisible();
  await expect(lockDialog.getByRole("heading", { name: "Khoá Người dùng" })).toBeVisible();
  await expect(lockDialog).toContainText("bị đăng xuất khỏi mọi phiên");
  await expect(lockDialog).toContainText("không đăng nhập được cho đến khi mở khoá");
  await lockDialog.getByRole("button", { name: "Khoá Người dùng" }).click();
  await expect(lockDialog).toHaveCount(0);
  const lockedRow = page.getByRole("row", { name: /an\.nguyen@example\.com/ });
  await expect(lockedRow).toContainText("Bị khoá");
  await expect(lockedRow.getByRole("button", { name: "Mở khoá" })).toBeVisible();
  expect(
    state.requests.some(
      (r) =>
        r.method === "PATCH" &&
        r.path === `/api/v1/admin/nguoi-dung/${user1.id}/khoa` &&
        JSON.stringify(r.body) === JSON.stringify({ biKhoa: true })
    )
  ).toBe(true);

  // Mở khoá lại.
  await lockedRow.getByRole("button", { name: "Mở khoá" }).click();
  const unlockDialog = page.getByRole("dialog");
  await expect(unlockDialog.getByRole("heading", { name: "Mở khoá Người dùng" })).toBeVisible();
  await unlockDialog.getByRole("button", { name: "Mở khoá Người dùng" }).click();
  await expect(unlockDialog).toHaveCount(0);
  const unlockedRow = page.getByRole("row", { name: /an\.nguyen@example\.com/ });
  await expect(unlockedRow).toContainText("Đang hoạt động");
  expect(
    state.requests.some(
      (r) =>
        r.method === "PATCH" &&
        r.path === `/api/v1/admin/nguoi-dung/${user1.id}/khoa` &&
        JSON.stringify(r.body) === JSON.stringify({ biKhoa: false })
    )
  ).toBe(true);

  // Đổi vai trò user → admin qua modal.
  await unlockedRow.getByRole("button", { name: "Đổi vai trò" }).click();
  const roleDialog = page.getByRole("dialog");
  await expect(roleDialog.getByRole("heading", { name: "Đổi vai trò" })).toBeVisible();
  await expect(roleDialog).toContainText("Admin cuối cùng không thể bị hạ quyền hoặc khoá.");
  await roleDialog.getByLabel("Vai trò").selectOption("admin");
  await roleDialog.getByRole("button", { name: "Lưu vai trò" }).click();
  await expect(roleDialog).toHaveCount(0);
  const promotedRow = page.getByRole("row", { name: /an\.nguyen@example\.com/ });
  await expect(promotedRow).toContainText("Admin");
  expect(
    state.requests.some(
      (r) =>
        r.method === "PATCH" &&
        r.path === `/api/v1/admin/nguoi-dung/${user1.id}/vai-tro` &&
        JSON.stringify(r.body) === JSON.stringify({ vaiTro: "admin" })
    )
  ).toBe(true);
});

test("Admin Người dùng: lỗi bảo vệ Admin cuối cùng hiển thị trong modal", async ({ page }) => {
  const admin = userFixture({
    id: "65f000000000000000001010",
    email: "last.admin@example.com",
    tenHienThi: "Admin Cuối",
    vaiTro: "admin",
  });
  const state = makeState([admin]);
  state.rejectLastAdmin = true;
  await installAdminUsersMock(page, state);

  await page.goto("/admin/nguoi-dung");
  const row = page.getByRole("row", { name: /last\.admin@example\.com/ });
  await expect(row).toContainText("Đang hoạt động");

  await row.getByRole("button", { name: "Khoá" }).click();
  const lockDialog = page.getByRole("dialog");
  await lockDialog.getByRole("button", { name: "Khoá Người dùng" }).click();
  await expect(lockDialog).toBeVisible();
  await expect(lockDialog.getByTestId("user-modal-error")).toBeVisible();
  await expect(lockDialog.getByTestId("user-modal-error")).toContainText(
    "Không thể khoá hoặc hạ quyền Admin hoạt động cuối cùng."
  );
  await expect(row).toContainText("Đang hoạt động");
  await lockDialog.getByRole("button", { name: "Huỷ" }).click();
  await expect(lockDialog).toHaveCount(0);

  await row.getByRole("button", { name: "Đổi vai trò" }).click();
  const roleDialog = page.getByRole("dialog");
  await expect(roleDialog.getByRole("heading", { name: "Đổi vai trò" })).toBeVisible();
  await roleDialog.getByLabel("Vai trò").selectOption("user");
  await roleDialog.getByRole("button", { name: "Lưu vai trò" }).click();
  await expect(roleDialog).toBeVisible();
  await expect(roleDialog.getByTestId("user-modal-error")).toContainText(
    "Không thể khoá hoặc hạ quyền Admin hoạt động cuối cùng."
  );
  await expect(row).toContainText("Admin");
  expect(
    state.requests.some(
      (r) =>
        r.method === "PATCH" &&
        r.path === `/api/v1/admin/nguoi-dung/${admin.id}/vai-tro` &&
        JSON.stringify(r.body) === JSON.stringify({ vaiTro: "user" })
    )
  ).toBe(true);
});

test("Admin Tổng quan: lỗi tải, thử lại và thẻ chỉ số liên kết", async ({ page }) => {
  const admin = userFixture({
    id: "65f000000000000000001020",
    email: "admin@sutraapp.test",
    tenHienThi: "Quản Trị",
    vaiTro: "admin",
  });
  const state = makeState([admin]);
  state.overviewResponses.push(
    {
      status: 500,
      body: { error: { code: "INTERNAL_ERROR", message: "Không tải được số liệu tổng quan." } },
    },
    {
      status: 200,
      body: {
        kinh: { tong: 12, nhap: 4, xuatBan: 5, luuTru: 3 },
        truyen: { tong: 7, nhap: 2, xuatBan: 3, luuTru: 2 },
        thanChu: { tong: 9, nhap: 1, xuatBan: 6, luuTru: 2 },
        nguoiDung: { tong: 20, dangHoatDong: 18, biKhoa: 2 },
      },
    }
  );
  await installAdminUsersMock(page, state);

  await page.goto("/admin");
  await expect(page.getByRole("heading", { name: "Tổng quan", level: 1 })).toBeVisible();
  const errorState = page.locator('[role="alert"]').filter({ hasText: "Không tải được Tổng quan" });
  await expect(errorState).toBeVisible();
  await expect(errorState).toContainText("Không tải được số liệu tổng quan.");
  await errorState.getByRole("button", { name: "Thử lại" }).click();

  const kinh = page.getByTestId("overview-kinh");
  await expect(kinh).toBeVisible();
  await expect(kinh.getByRole("heading", { name: "Kinh", level: 2 })).toBeVisible();
  await expect(kinh.getByRole("link", { name: "Tổng: 12" })).toHaveAttribute("href", "/admin/kinh");
  await expect(kinh.getByRole("link", { name: "Nháp: 4" })).toHaveAttribute("href", "/admin/kinh?trangThai=Nhap");
  await expect(kinh.getByRole("link", { name: "Xuất bản: 5" })).toHaveAttribute(
    "href",
    "/admin/kinh?trangThai=XuatBan"
  );
  await expect(kinh.getByRole("link", { name: "Lưu trữ: 3" })).toHaveAttribute(
    "href",
    "/admin/kinh?trangThai=LuuTru"
  );

  const truyen = page.getByTestId("overview-truyen");
  await expect(truyen.getByRole("link", { name: "Tổng: 7" })).toHaveAttribute("href", "/admin/truyen");
  await expect(truyen.getByRole("link", { name: "Nháp: 2" })).toHaveAttribute("href", "/admin/truyen?trangThai=Nhap");
  await expect(truyen.getByRole("link", { name: "Xuất bản: 3" })).toHaveAttribute(
    "href",
    "/admin/truyen?trangThai=XuatBan"
  );
  await expect(truyen.getByRole("link", { name: "Lưu trữ: 2" })).toHaveAttribute(
    "href",
    "/admin/truyen?trangThai=LuuTru"
  );

  const thanChu = page.getByTestId("overview-than-chu");
  await expect(thanChu.getByRole("heading", { name: "Thần chú", level: 2 })).toBeVisible();
  await expect(thanChu.getByRole("link", { name: "Tổng: 9" })).toHaveAttribute("href", "/admin/than-chu");
  await expect(thanChu.getByRole("link", { name: "Nháp: 1" })).toHaveAttribute("href", "/admin/than-chu?trangThai=Nhap");
  await expect(thanChu.getByRole("link", { name: "Xuất bản: 6" })).toHaveAttribute(
    "href",
    "/admin/than-chu?trangThai=XuatBan"
  );
  await expect(thanChu.getByRole("link", { name: "Lưu trữ: 2" })).toHaveAttribute(
    "href",
    "/admin/than-chu?trangThai=LuuTru"
  );

  const nguoiDung = page.getByTestId("overview-nguoi-dung");
  await expect(nguoiDung.getByRole("heading", { name: "Người dùng", level: 2 })).toBeVisible();
  await expect(nguoiDung.getByRole("link", { name: "Tổng: 20" })).toHaveAttribute("href", "/admin/nguoi-dung");
  await expect(nguoiDung.getByRole("link", { name: "Đang hoạt động: 18" })).toHaveAttribute(
    "href",
    "/admin/nguoi-dung?biKhoa=false"
  );
  await expect(nguoiDung.getByRole("link", { name: "Bị khoá: 2" })).toHaveAttribute(
    "href",
    "/admin/nguoi-dung?biKhoa=true"
  );

  const quick = page.getByRole("region", { name: "Việc nhanh" });
  await expect(quick.getByRole("link", { name: "Thêm Kinh" })).toHaveAttribute("href", "/admin/kinh/new");
  await expect(quick.getByRole("link", { name: "Thêm Truyện" })).toHaveAttribute("href", "/admin/truyen/new");
  await expect(quick.getByRole("link", { name: "Thêm Thần chú" })).toHaveAttribute("href", "/admin/than-chu/new");
  await expect(quick.getByRole("link", { name: "Import" })).toHaveAttribute("href", "/admin/import");
  expect(state.overviewCalls).toBe(2);
});
