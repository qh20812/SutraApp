import { expect, test, type Page, type Route } from "@playwright/test";

interface AuthUser {
  id: string;
  email: string;
  vaiTro: "user" | "admin";
  tenHienThi: string | null;
  anhDaiDien: string | null;
  muiGio: string;
  emailDaXacMinh: boolean;
  coMatKhau: boolean;
  coGoogle: boolean;
  biKhoa: boolean;
}

const USER: AuthUser = {
  id: "65f000000000000000000801",
  email: "nguoidung@example.com",
  vaiTro: "user",
  tenHienThi: "Nguyễn An",
  anhDaiDien: null,
  muiGio: "Asia/Ho_Chi_Minh",
  emailDaXacMinh: true,
  coMatKhau: true,
  coGoogle: false,
  biKhoa: false,
};

const ADMIN: AuthUser = {
  id: "65f000000000000000000802",
  email: "admin@example.com",
  vaiTro: "admin",
  tenHienThi: "Quản Trị",
  anhDaiDien: null,
  muiGio: "Asia/Ho_Chi_Minh",
  emailDaXacMinh: true,
  coMatKhau: true,
  coGoogle: false,
  biKhoa: false,
};

const GOOGLE_ONLY: AuthUser = {
  ...USER,
  email: "google@example.com",
  tenHienThi: "Google User",
  coMatKhau: false,
  coGoogle: true,
};

const UNVERIFIED: AuthUser = {
  ...USER,
  email: "chua-xac-minh@example.com",
  tenHienThi: "Chưa Xác Minh",
  emailDaXacMinh: false,
};

interface SavedCall {
  method: string;
  path: string;
  body: unknown;
}

interface AuthMockState {
  me: AuthUser | null;
  refreshUser?: AuthUser | null;
  refreshDelayMs?: number;
  refreshCalls: number;
  calls: SavedCall[];
  registerConflict?: boolean;
  registerUser?: AuthUser;
  loginUser?: AuthUser;
  changePasswordError?: boolean;
  profileErrorField?: string;
  adminBo?: Array<Record<string, unknown>>;
}

async function mockAuthApi(page: Page, state: AuthMockState) {
  await page.route("**/api/v1/**", async (route: Route) => {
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
    state.calls.push({ method, path: `${path}${url.search}`, body });

    const json = (status: number, data: unknown) =>
      route.fulfill({ status, contentType: "application/json", body: JSON.stringify(data) });
    const err = (status: number, code: string, message: string, details?: unknown) =>
      json(status, { error: { code, message, details, requestId: "req_test" } });

    if (path === "/auth/me" && method === "GET") {
      if (!state.me) return err(401, "UNAUTHENTICATED", "Bạn cần đăng nhập để tiếp tục.");
      return json(200, state.me);
    }
    if (path === "/auth/refresh" && method === "POST") {
      state.refreshCalls += 1;
      if (state.refreshDelayMs) {
        await new Promise((resolve) => setTimeout(resolve, state.refreshDelayMs));
      }
      if (!state.refreshUser) return err(401, "UNAUTHENTICATED", "Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại.");
      return json(200, { user: state.refreshUser });
    }
    if (path === "/auth/login" && method === "POST") {
      const b = (body ?? {}) as Record<string, string>;
      if (b.password !== "MatKhau2026") {
        return err(401, "INVALID_CREDENTIALS", "Email hoặc mật khẩu không đúng.");
      }
      return json(200, { user: state.loginUser ?? USER });
    }
    if (path === "/auth/register" && method === "POST") {
      if (state.registerConflict) {
        return err(409, "CONFLICT", "Email này đã được đăng ký.");
      }
      const b = (body ?? {}) as Record<string, string>;
      return json(201, {
        user: state.registerUser ?? {
          ...USER,
          id: "65f000000000000000000803",
          email: b.email ?? "moi@example.com",
          tenHienThi: b.tenHienThi || null,
          emailDaXacMinh: false,
        },
        message: "Đăng ký thành công. Vui lòng kiểm tra email để xác minh.",
      });
    }
    if (path === "/auth/logout" && method === "POST") {
      state.me = null;
      return json(200, { status: "ok" });
    }
    if (path === "/auth/forgot-password" && method === "POST") {
      return json(202, {
        message: "Nếu email này có tài khoản, chúng tôi đã gửi liên kết đặt lại mật khẩu.",
      });
    }
    if (path === "/auth/reset-password" && method === "POST") {
      const b = (body ?? {}) as Record<string, string>;
      if (b.token === "bad") {
        return err(400, "INVALID_TOKEN", "Liên kết không hợp lệ hoặc đã hết hạn.");
      }
      return json(200, { status: "ok" });
    }
    if (path === "/auth/verify-email" && method === "POST") {
      const b = (body ?? {}) as Record<string, string>;
      if (b.token === "bad") {
        return err(400, "INVALID_TOKEN", "Liên kết không hợp lệ hoặc đã hết hạn.");
      }
      return json(200, { status: "ok" });
    }
    if (path === "/auth/verify-email/resend" && method === "POST") {
      return json(202, { status: "ok" });
    }
    if (path === "/me/profile" && method === "PATCH") {
      const b = (body ?? {}) as Record<string, unknown>;
      if (state.profileErrorField) {
        return err(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ.", [
          { field: state.profileErrorField, code: "INVALID", message: "Múi giờ không hợp lệ." },
        ]);
      }
      const updated: AuthUser = {
        ...(state.me ?? USER),
        tenHienThi: typeof b.tenHienThi === "string" ? b.tenHienThi : state.me?.tenHienThi ?? null,
        muiGio: typeof b.muiGio === "string" ? b.muiGio : state.me?.muiGio ?? "Asia/Ho_Chi_Minh",
      };
      state.me = updated;
      return json(200, updated);
    }
    if (path === "/me/change-password" && method === "POST") {
      if (state.changePasswordError) {
        return err(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ.", [
          { field: "currentPassword", code: "INVALID", message: "Mật khẩu hiện tại không đúng." },
        ]);
      }
      return json(200, { status: "ok" });
    }
    if (path === "/admin/bo" && method === "GET") {
      return json(200, { items: state.adminBo ?? [] });
    }
    if (path.startsWith("/admin/")) {
      return json(200, { items: [] });
    }
    return err(404, "NOT_FOUND", "Không tìm thấy.");
  });
}

function baseState(overrides: Partial<AuthMockState> = {}): AuthMockState {
  return {
    me: null,
    refreshUser: null,
    refreshCalls: 0,
    calls: [],
    ...overrides,
  };
}

test("Auth đăng nhập: lỗi, thành công, returnTo và Google error states", async ({ page }) => {
  const state = baseState({ me: null, loginUser: USER });
  await mockAuthApi(page, state);

  await page.goto("/dang-nhap?returnTo=%2Fho-so");
  await expect(page.getByRole("heading", { name: "Đăng nhập", level: 1 })).toBeVisible();
  await expect(page.getByLabel("Email")).toBeVisible();
  await expect(page.getByLabel("Mật khẩu")).toBeVisible();
  const googleLink = page.getByRole("link", { name: "Tiếp tục với Google" });
  await expect(googleLink).toBeVisible();
  await expect(googleLink).toHaveAttribute("href", /\/api\/v1\/auth\/google\?returnTo=%2Fho-so/);
  await expect(page.getByRole("link", { name: "Quên mật khẩu?" })).toBeVisible();
  await expect(page.locator("#main").getByRole("link", { name: "Tạo tài khoản" })).toBeVisible();

  await page.getByLabel("Email").fill("nguoidung@example.com");
  await page.getByLabel("Mật khẩu").fill("SaiMatKhau1");
  await page.getByRole("button", { name: "Đăng nhập", exact: true }).click();
  await expect(page.getByRole("alert").filter({ hasText: "Email hoặc mật khẩu không đúng." })).toBeVisible();
  expect(new URL(page.url()).pathname).toBe("/dang-nhap");

  await page.getByLabel("Mật khẩu").fill("MatKhau2026");
  await page.getByRole("button", { name: "Đăng nhập", exact: true }).click();
  await expect(page).toHaveURL(/\/ho-so$/);
  await expect(page.getByRole("heading", { name: "Hồ sơ", level: 1 })).toBeVisible();
  await expect(page.getByRole("button", { name: /Nguyễn An/ })).toBeVisible();
  const loginCalls = state.calls.filter((c) => c.method === "POST" && c.path === "/auth/login");
  expect(loginCalls.at(-1)?.body).toMatchObject({ email: "nguoidung@example.com", password: "MatKhau2026" });

  const googleErrors: Array<[string, string]> = [
    ["google_cancelled", "Bạn đã huỷ đăng nhập bằng Google."],
    ["google_unverified", "Email Google của bạn chưa được xác minh. Vui lòng xác minh email hoặc đăng ký bằng email và mật khẩu."],
    ["account_locked", "Tài khoản của bạn đã bị tạm khoá. Vui lòng liên hệ Admin."],
    ["google_unavailable", "Không thể đăng nhập bằng Google lúc này, vui lòng thử lại hoặc dùng email và mật khẩu."],
  ];
  for (const [code, text] of googleErrors) {
    await page.goto(`/dang-nhap?error=${code}`);
    await expect(page.getByRole("alert").filter({ hasText: text })).toBeVisible();
  }
});

test("Auth đăng ký, quên/đặt lại mật khẩu và xác minh email GET→POST", async ({ page }) => {
  const state = baseState({ me: null });
  await mockAuthApi(page, state);

  // Đăng ký: lỗi trùng email rồi thành công.
  await page.goto("/dang-ky");
  await expect(page.getByRole("heading", { name: "Đăng ký", level: 1 })).toBeVisible();
  await expect(page.getByText("Tối thiểu 8 ký tự, gồm ít nhất một chữ cái và một chữ số.")).toBeVisible();
  state.registerConflict = true;
  await page.getByLabel("Tên hiển thị").fill("Người Mới");
  await page.getByLabel("Email").fill("moi@example.com");
  await page.getByLabel("Mật khẩu").fill("MatKhau2026");
  await page.getByRole("button", { name: "Tạo tài khoản", exact: true }).click();
  await expect(page.getByRole("alert").filter({ hasText: "Email này đã được đăng ký." })).toBeVisible();
  state.registerConflict = false;
  await page.getByRole("button", { name: "Tạo tài khoản", exact: true }).click();
  await expect(page).toHaveURL(/\/$/);
  await expect(page.getByRole("button", { name: /Người Mới/ })).toBeVisible();
  expect(state.calls.find((c) => c.method === "POST" && c.path === "/auth/register")?.body).toMatchObject({
    tenHienThi: "Người Mới",
    email: "moi@example.com",
    password: "MatKhau2026",
  });

  // Quên mật khẩu luôn hiện thông điệp chung.
  await page.goto("/quen-mat-khau");
  await expect(page.getByRole("heading", { name: "Quên mật khẩu", level: 1 })).toBeVisible();
  await page.getByLabel("Email").fill("batky@example.com");
  await page.getByRole("button", { name: "Gửi liên kết đặt lại" }).click();
  await expect(
    page.getByText("Nếu email này có tài khoản, chúng tôi đã gửi liên kết đặt lại mật khẩu.")
  ).toBeVisible();

  // Đặt lại mật khẩu: confirm khớp, POST kèm token, không tự đăng nhập.
  await page.goto("/dat-lai-mat-khau?token=reset-token");
  await expect(page.getByRole("heading", { name: "Đặt lại mật khẩu", level: 1 })).toBeVisible();
  const resetCallsBefore = state.calls.filter((c) => c.path === "/auth/reset-password").length;
  expect(resetCallsBefore).toBe(0);
  await page.getByLabel("Mật khẩu mới").fill("MatKhauMoi2026");
  await page.getByLabel("Nhập lại mật khẩu").fill("MatKhauKhac2026");
  await page.getByRole("button", { name: "Đặt lại mật khẩu", exact: true }).click();
  await expect(page.getByText("Mật khẩu nhập lại không khớp.")).toBeVisible();
  await page.getByLabel("Nhập lại mật khẩu").fill("MatKhauMoi2026");
  await page.getByRole("button", { name: "Đặt lại mật khẩu", exact: true }).click();
  await expect(page.getByText("Đã đặt lại mật khẩu. Vui lòng đăng nhập.")).toBeVisible();
  await expect(page.locator("#main").getByRole("link", { name: "Đăng nhập" })).toBeVisible();
  expect(state.calls.find((c) => c.method === "POST" && c.path === "/auth/reset-password")?.body).toMatchObject({
    token: "reset-token",
    newPassword: "MatKhauMoi2026",
  });
  await page.goto("/dat-lai-mat-khau?token=bad");
  await page.getByLabel("Mật khẩu mới").fill("MatKhauMoi2026");
  await page.getByLabel("Nhập lại mật khẩu").fill("MatKhauMoi2026");
  await page.getByRole("button", { name: "Đặt lại mật khẩu", exact: true }).click();
  await expect(page.getByText("Liên kết không hợp lệ hoặc đã hết hạn.")).toBeVisible();
  await expect(page.locator("#main").getByRole("link", { name: "Yêu cầu liên kết mới" })).toBeVisible();

  // Xác minh email: GET chỉ hiện nút, POST mới tiêu thụ token.
  await page.goto("/xac-minh-email?token=verify-token");
  await expect(page.getByRole("heading", { name: "Xác minh email", level: 1 })).toBeVisible();
  expect(state.calls.filter((c) => c.path === "/auth/verify-email").length).toBe(0);
  await page.getByRole("button", { name: "Xác minh email", exact: true }).click();
  await expect(page.getByText("Email đã được xác minh.")).toBeVisible();
  await expect(page.getByRole("link", { name: "Tiếp tục" })).toBeVisible();
  expect(state.calls.find((c) => c.method === "POST" && c.path === "/auth/verify-email")?.body).toMatchObject({
    token: "verify-token",
  });

  // Token lỗi khi đã đăng nhập: có nút gửi lại email xác minh.
  state.me = UNVERIFIED;
  await page.goto("/xac-minh-email?token=bad");
  await expect(page.getByRole("heading", { name: "Xác minh email", level: 1 })).toBeVisible();
  await page.getByRole("button", { name: "Xác minh email", exact: true }).click();
  await expect(page.getByText("Liên kết không hợp lệ hoặc đã hết hạn.")).toBeVisible();
  await page.getByRole("button", { name: "Gửi lại email xác minh" }).click();
  await expect(page.getByText("Đã gửi lại email xác minh.")).toBeVisible();
  expect(state.calls.some((c) => c.method === "POST" && c.path === "/auth/verify-email/resend")).toBe(true);
});

test("AuthGate bảo vệ /admin, hồ sơ cập nhật/đổi mật khẩu/đăng xuất và tài khoản Google", async ({ page }) => {
  const state = baseState({ me: null, adminBo: [] });
  await mockAuthApi(page, state);

  // Khách vào /admin bị chuyển tới đăng nhập kèm returnTo an toàn.
  await page.goto("/admin/bo");
  await expect.poll(() => new URL(page.url()).pathname).toBe("/dang-nhap");
  expect(new URL(page.url()).searchParams.get("returnTo")).toBe("/admin/bo");
  await expect(page.getByRole("heading", { name: "Đăng nhập", level: 1 })).toBeVisible();

  // Người dùng thường thấy trang 403 thân thiện.
  state.me = USER;
  await page.goto("/admin/bo");
  await expect(page.getByText("Bạn không có quyền truy cập chức năng này.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Bộ", level: 1 })).toHaveCount(0);

  // Admin thật truy cập được khu quản trị.
  state.me = ADMIN;
  await page.goto("/admin/bo");
  await expect(page.getByRole("heading", { name: "Bộ", level: 1 })).toBeVisible();

  // Hồ sơ: cập nhật tên + múi giờ, đổi mật khẩu (lỗi rồi thành công), đăng xuất.
  state.me = USER;
  state.changePasswordError = false;
  await page.goto("/ho-so");
  await expect(page.getByRole("heading", { name: "Hồ sơ", level: 1 })).toBeVisible();
  await expect(page.getByLabel("Email")).toHaveValue("nguoidung@example.com");
  await expect(page.getByLabel("Tên hiển thị")).toHaveValue("Nguyễn An");
  await expect(page.getByLabel("Múi giờ")).toHaveValue("Asia/Ho_Chi_Minh");
  await page.getByLabel("Tên hiển thị").fill("Nguyễn An Sửa");
  await page.getByLabel("Múi giờ").selectOption("Asia/Tokyo");
  await page.getByRole("button", { name: "Lưu thay đổi" }).click();
  await expect(page.getByText("Đã lưu hồ sơ.")).toBeVisible();
  await expect(page.getByRole("button", { name: /Nguyễn An Sửa/ })).toBeVisible();
  expect(state.calls.find((c) => c.method === "PATCH" && c.path === "/me/profile")?.body).toMatchObject({
    tenHienThi: "Nguyễn An Sửa",
    muiGio: "Asia/Tokyo",
  });

  await page.getByRole("button", { name: "Đổi mật khẩu", exact: true }).click();
  state.changePasswordError = true;
  await page.getByLabel("Mật khẩu hiện tại").fill("SaiHienTai1");
  await page.getByLabel("Mật khẩu mới", { exact: true }).fill("MatKhauMoi2027");
  await page.getByLabel("Nhập lại mật khẩu mới").fill("MatKhauMoi2027");
  await page.getByRole("button", { name: "Lưu mật khẩu" }).click();
  await expect(page.getByRole("alert").filter({ hasText: "Mật khẩu hiện tại không đúng." })).toBeVisible();
  state.changePasswordError = false;
  await page.getByLabel("Mật khẩu hiện tại").fill("MatKhau2026");
  await page.getByRole("button", { name: "Lưu mật khẩu" }).click();
  await expect(page.getByText("Đã đổi mật khẩu. Các phiên khác đã được đăng xuất.")).toBeVisible();
  const changeCalls = state.calls.filter((c) => c.method === "POST" && c.path === "/me/change-password");
  expect(changeCalls.at(-1)?.body).toMatchObject({
    currentPassword: "MatKhau2026",
    newPassword: "MatKhauMoi2027",
  });

  await page.getByRole("button", { name: "Đăng xuất", exact: true }).click();
  await expect(page).toHaveURL(/\/$/);
  await expect(page.getByRole("link", { name: "Đăng nhập" })).toBeVisible();
  expect(state.calls.some((c) => c.method === "POST" && c.path === "/auth/logout")).toBe(true);
  // Đăng xuất gọi API thay vì cookie trong môi trường mock; đặt lại state cho các bước sau.
  // (Mock /auth/logout đã đặt state.me = null nên lần tải lại /auth/me trả 401.)

  // Tài khoản chỉ đăng nhập Google: không có nút đổi mật khẩu, có ghi chú rõ.
  state.me = GOOGLE_ONLY;
  await page.goto("/ho-so");
  await expect(page.getByRole("heading", { name: "Hồ sơ", level: 1 })).toBeVisible();
  await expect(page.getByText("Tài khoản đăng nhập bằng Google không có mật khẩu để đổi.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Đổi mật khẩu", exact: true })).toHaveCount(0);
});

test("Refresh single-flight coalescing giữa hai tab", async ({ context, page }) => {
  const state = baseState({ me: null, refreshUser: USER, refreshDelayMs: 500 });
  const page2 = await context.newPage();
  await mockAuthApi(page, state);
  await mockAuthApi(page2, state);

  await Promise.all([page.goto("/ho-so"), page2.goto("/ho-so")]);
  await expect(page.getByRole("heading", { name: "Hồ sơ", level: 1 })).toBeVisible();
  await expect(page2.getByRole("heading", { name: "Hồ sơ", level: 1 })).toBeVisible();
  await expect.poll(() => state.refreshCalls).toBe(1);
  await expect(page.getByRole("button", { name: /Nguyễn An/ })).toBeVisible();
  await expect(page2.getByRole("button", { name: /Nguyễn An/ })).toBeVisible();
});
