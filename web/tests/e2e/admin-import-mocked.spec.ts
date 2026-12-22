import { expect, test, type Page, type Route } from "@playwright/test";

interface MultipartCaptured {
  fields: Record<string, string>;
  file: { name: string; content: string } | null;
}

interface ImportState {
  previews: MultipartCaptured[];
  commits: MultipartCaptured[];
  previewResponses: Array<{ status: number; body: unknown }>;
  commitResponses: Array<{ status: number; body: unknown }>;
}

const ADMIN_USER = {
  id: "65f000000000000000000902",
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

function parseMultipart(raw: string, contentType: string): MultipartCaptured {
  const boundaryMatch = /boundary=(?:"([^"]+)"|([^;]+))/i.exec(contentType);
  const boundary = `--${(boundaryMatch?.[1] ?? boundaryMatch?.[2] ?? "").trim()}`;
  const fields: Record<string, string> = {};
  let file: { name: string; content: string } | null = null;
  for (const part of raw.split(boundary)) {
    if (!part.trim() || part.trim() === "--") continue;
    const sep = part.indexOf("\r\n\r\n");
    if (sep < 0) continue;
    const headers = part.slice(0, sep);
    let body = part.slice(sep + 4);
    body = body.replace(/\r\n$/, "");
    const nameMatch = /name="([^"]+)"/.exec(headers);
    if (!nameMatch) continue;
    const filenameMatch = /filename="([^"]+)"/.exec(headers);
    if (filenameMatch) {
      file = { name: filenameMatch[1], content: body };
    } else {
      fields[nameMatch[1]] = body;
    }
  }
  return { fields, file };
}

async function installImportRoute(page: Page, state: ImportState) {
  await page.route("**/api/v1/**", async (route: Route) => {
    const req = route.request();
    const path = new URL(req.url()).pathname;
    if (path === "/api/v1/auth/me") {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify(ADMIN_USER),
      });
      return;
    }
    if (path === "/api/v1/admin/import/preview" || path === "/api/v1/admin/import/commit") {
      const raw = req.postData() ?? req.postDataBuffer()?.toString("utf8") ?? "";
      const ct = req.headers()["content-type"] ?? "";
      const captured = parseMultipart(raw, ct);
      if (path.endsWith("/preview")) {
        state.previews.push(captured);
        const next = state.previewResponses.shift();
        if (!next) {
          await route.fulfill({ status: 500, contentType: "application/json", body: JSON.stringify({ error: { code: "INTERNAL_ERROR", message: "Hết mock preview." } }) });
          return;
        }
        await route.fulfill({ status: next.status, contentType: "application/json", body: JSON.stringify(next.body) });
        return;
      }
      state.commits.push(captured);
      const next = state.commitResponses.shift();
      if (!next) {
        await route.fulfill({ status: 500, contentType: "application/json", body: JSON.stringify({ error: { code: "INTERNAL_ERROR", message: "Hết mock commit." } }) });
        return;
      }
      await route.fulfill({ status: next.status, contentType: "application/json", body: JSON.stringify(next.body) });
      return;
    }
    await route.fulfill({
      status: 404,
      contentType: "application/json",
      body: JSON.stringify({ error: { code: "NOT_FOUND", message: "Không tìm thấy API mock." } }),
    });
  });
}

function newState(): ImportState {
  return { previews: [], commits: [], previewResponses: [], commitResponses: [] };
}

const CONFLICT_PREVIEW = {
  dinhDang: "json",
  loaiNoiDung: "kinh",
  tongBanGhi: 3,
  seTaoMoi: 1,
  seCapNhat: 2,
  seBoQua: 0,
  items: [
    {
      thuTu: 0,
      id: "65f000000000000000000801",
      khoa: "kinh-a",
      hanhDong: "cap_nhat",
      phienBan: 2,
      xungDotSlug: true,
      slugHienCo: "kinh-a",
    },
    {
      thuTu: 1,
      id: "65f000000000000000000802",
      khoa: "kinh-b",
      hanhDong: "cap_nhat",
      phienBan: 1,
      xungDotSlug: true,
      slugHienCo: "kinh-b",
    },
    {
      thuTu: 2,
      khoa: "kinh-moi",
      hanhDong: "tao_moi",
      phienBan: null,
      xungDotSlug: false,
    },
  ],
  loi: [],
  xungDot: [
    {
      thuTu: 0,
      slug: "kinh-a",
      loaiNoiDung: "kinh",
      idHienCo: "65f000000000000000000801",
      luaChon: ["cap_nhat", "bo_qua", "tao_moi"],
    },
    {
      thuTu: 1,
      slug: "kinh-b",
      loaiNoiDung: "kinh",
      idHienCo: "65f000000000000000000802",
      luaChon: ["cap_nhat", "bo_qua", "tao_moi"],
    },
  ],
  coTheGhi: false,
};

test("ImportWizard: lỗi chặn, xung đột slug, resolutions và commit", async ({ page }) => {
  const state = newState();
  state.previewResponses.push(
    {
      status: 200,
      body: {
        preview: {
          dinhDang: "json",
          loaiNoiDung: "kinh",
          tongBanGhi: 1,
          seTaoMoi: 0,
          seCapNhat: 1,
          seBoQua: 0,
          items: [
            {
              thuTu: 0,
              id: "65f000000000000000000801",
              khoa: "kinh-a",
              hanhDong: "cap_nhat",
              phienBan: 2,
              xungDotSlug: true,
              slugHienCo: "kinh-a",
            },
          ],
          loi: [
            {
              thuTu: 0,
              line: 2,
              duongDan: "items[0].bo",
              ma: "UNKNOWN_BO",
              thongDiep: "Bộ không tồn tại: khong-co.",
            },
          ],
          xungDot: [],
          coTheGhi: false,
        },
      },
    },
    { status: 200, body: { preview: CONFLICT_PREVIEW } }
  );
  state.commitResponses.push({
    status: 200,
    body: {
      created: 2,
      updated: 1,
      skipped: 0,
      items: [
        { id: "65f000000000000000000801", slug: "kinh-a", hanhDong: "cap_nhat", trangThai: "Nhap", phienBan: 3 },
        { id: "65f000000000000000000812", slug: "kinh-b-moi", hanhDong: "tao_moi", trangThai: "Nhap", phienBan: 1 },
        { id: "65f000000000000000000803", slug: "kinh-moi", hanhDong: "tao_moi", trangThai: "Nhap", phienBan: 1 },
      ],
    },
  });
  await installImportRoute(page, state);

  await page.goto("/admin/import");
  await expect(page.getByRole("heading", { name: "Import", level: 1 })).toBeVisible();

  await page.getByLabel("Tệp import").setInputFiles({
    name: "kinh.json",
    mimeType: "application/json",
    buffer: Buffer.from('{"schemaVersion":1}'),
  });
  await expect(page.getByText("Đã chọn: kinh.json")).toBeVisible();
  await page.getByLabel("Loại nội dung").selectOption("kinh");
  await page.getByRole("button", { name: "Xem trước" }).click();

  await expect(page.getByRole("heading", { name: "Xem trước", level: 2 })).toBeVisible();
  const firstError = page.getByTestId("import-error").first();
  await expect(firstError).toContainText("Dòng 2");
  await expect(firstError).toContainText("items[0].bo");
  await expect(firstError).toContainText("UNKNOWN_BO");
  await expect(firstError).toContainText("Bộ không tồn tại: khong-co.");
  await expect(page.getByText("Tạo mới: 0")).toBeVisible();
  await expect(page.getByText("Cập nhật: 1")).toBeVisible();
  await expect(page.getByText("Còn lỗi chặn trong tệp. Hãy sửa tệp rồi xem trước lại.")).toBeVisible();
  const commitButton = page.getByRole("button", { name: "Ghi vào hệ thống" });
  await expect(commitButton).toBeDisabled();

  expect(state.previews).toHaveLength(1);
  expect(state.previews[0].fields.loaiNoiDung).toBe("kinh");
  expect(state.previews[0].file?.name).toBe("kinh.json");
  expect(state.previews[0].file?.content).toContain('"schemaVersion":1');

  // Xem trước lại nhận báo cáo xung đột slug.
  await page.getByRole("button", { name: "Xem trước lại" }).click();
  const groupA = page.getByRole("group", { name: "Xử lý xung đột cho kinh-a" });
  const groupB = page.getByRole("group", { name: "Xử lý xung đột cho kinh-b" });
  await expect(groupA).toBeVisible();
  await expect(groupB).toBeVisible();
  await expect(page.getByText("Còn xung đột slug chưa được xử lý.")).toBeVisible();
  await expect(commitButton).toBeDisabled();

  await groupA.getByRole("radio", { name: "Cập nhật bản cũ" }).check();
  await groupB.getByRole("radio", { name: "Tạo mới với slug khác" }).check();
  const slugMoiInput = page.getByLabel("Slug mới cho kinh-b");
  await expect(slugMoiInput).toBeVisible();
  await expect(commitButton).toBeDisabled();

  await slugMoiInput.fill("Kinh B Sai");
  await expect(page.getByText("Slug chỉ gồm chữ thường không dấu, số và dấu gạch ngang.")).toBeVisible();
  await expect(commitButton).toBeDisabled();

  await slugMoiInput.fill("kinh-b-moi");
  await expect(commitButton).toBeEnabled();
  await commitButton.click();

  await expect(page.getByRole("heading", { name: "Hoàn tất", level: 2 })).toBeVisible();
  await expect(page.getByText("Đã tạo 2 bản ghi, cập nhật 1, bỏ qua 0.")).toBeVisible();
  await expect(page.getByRole("link", { name: "Xem danh sách Kinh" })).toHaveAttribute("href", "/admin/kinh");

  expect(state.commits).toHaveLength(1);
  expect(state.commits[0].fields.loaiNoiDung).toBe("kinh");
  expect(state.commits[0].file?.name).toBe("kinh.json");
  expect(JSON.parse(state.commits[0].fields.resolutions)).toEqual([
    { slug: "kinh-a", hanhDong: "cap_nhat" },
    { slug: "kinh-b", hanhDong: "tao_moi", slugMoi: "kinh-b-moi" },
  ]);
  expect(JSON.parse(state.commits[0].fields.expectedVersions)).toEqual([
    { id: "65f000000000000000000801", slug: "kinh-a", phienBan: 2 },
    { id: "65f000000000000000000802", slug: "kinh-b", phienBan: 1 },
    { slug: "kinh-moi", phienBan: null },
  ]);
});

test("ImportWizard: stale preview 409 và báo cáo partial failure", async ({ page }) => {
  const validPreview = {
    dinhDang: "json",
    loaiNoiDung: "truyen",
    tongBanGhi: 2,
    seTaoMoi: 2,
    seCapNhat: 0,
    seBoQua: 0,
    items: [
      { thuTu: 0, khoa: "truyen-1", hanhDong: "tao_moi", phienBan: null, xungDotSlug: false },
      { thuTu: 1, khoa: "truyen-2", hanhDong: "tao_moi", phienBan: null, xungDotSlug: false },
    ],
    loi: [],
    xungDot: [],
    coTheGhi: true,
  };
  const state = newState();
  state.previewResponses.push(
    { status: 200, body: { preview: validPreview } },
    { status: 200, body: { preview: validPreview } }
  );
  state.commitResponses.push(
    {
      status: 409,
      body: {
        error: {
          code: "IMPORT_STALE_PREVIEW",
          message: "Bản xem trước đã cũ, vui lòng xem trước lại.",
          details: [{ thuTu: 0, slug: "truyen-1", lyDo: "slug đã xuất hiện so với lần xem trước" }],
        },
      },
    },
    {
      status: 500,
      body: {
        error: {
          code: "IMPORT_PARTIAL_FAILURE",
          message: "Ghi dữ liệu thất bại giữa chừng.",
          details: [
            {
              daGhi: [{ id: "65f000000000000000000901", slug: "truyen-1", phienBan: 1 }],
              chuaGhi: [
                { thuTu: 1, khoa: "truyen-2", hanhDong: "tao_moi", lyDo: "lỗi DB giả lập" },
              ],
            },
          ],
        },
      },
    }
  );
  await installImportRoute(page, state);

  await page.goto("/admin/import");
  await page.getByLabel("Tệp import").setInputFiles({
    name: "truyen.json",
    mimeType: "application/json",
    buffer: Buffer.from('{"schemaVersion":1}'),
  });
  await page.getByLabel("Loại nội dung").selectOption("truyen");
  await page.getByRole("button", { name: "Xem trước" }).click();
  await expect(page.getByRole("heading", { name: "Xem trước", level: 2 })).toBeVisible();
  const commitButton = page.getByRole("button", { name: "Ghi vào hệ thống" });
  await expect(commitButton).toBeEnabled();

  // Commit lần đầu → 409 stale: không sang Hoàn tất, hiện thông báo và yêu cầu xem trước lại.
  await commitButton.click();
  const staleAlert = page.getByTestId("import-stale");
  await expect(staleAlert).toBeVisible();
  await expect(staleAlert).toContainText("Bản xem trước đã cũ. Vui lòng xem trước lại.");
  await expect(staleAlert).toContainText("truyen-1");
  await expect(page.getByRole("heading", { name: "Hoàn tất", level: 2 })).toHaveCount(0);
  await expect(commitButton).toBeDisabled();
  await expect(page.getByRole("button", { name: "Xem trước lại" })).toBeVisible();

  await page.getByRole("button", { name: "Xem trước lại" }).click();
  await expect(commitButton).toBeEnabled();
  await expect(page.getByTestId("import-stale")).toHaveCount(0);
  await commitButton.click();

  const partial = page.getByTestId("import-partial");
  await expect(partial).toBeVisible();
  await expect(partial.getByRole("heading", { name: "Ghi dữ liệu thất bại giữa chừng" })).toBeVisible();
  await expect(partial).toContainText("Đã ghi 1 bản ghi, còn 1 bản ghi chưa ghi.");
  await expect(partial).toContainText("truyen-1");
  await expect(partial).toContainText("phiên bản 1");
  await expect(partial).toContainText("truyen-2");
  await expect(partial).toContainText("lỗi DB giả lập");
  await expect(commitButton).toBeDisabled();
  await expect(page.getByRole("button", { name: "Xem trước lại" })).toBeVisible();

  expect(state.previews).toHaveLength(2);
  expect(state.commits).toHaveLength(2);
  expect(state.commits[1].fields.expectedVersions).toBe(
    '[{"slug":"truyen-1","phienBan":null},{"slug":"truyen-2","phienBan":null}]'
  );
});

test("ImportWizard: kiểm tra tệp cục bộ, tự nhận định dạng và lỗi Markdown theo dòng", async ({ page }) => {
  const state = newState();
  state.previewResponses.push({
    status: 200,
    body: {
      preview: {
        dinhDang: "markdown",
        loaiNoiDung: "kinh",
        tongBanGhi: 1,
        seTaoMoi: 1,
        seCapNhat: 0,
        seBoQua: 0,
        items: [{ thuTu: 0, khoa: "kinh-md", hanhDong: "tao_moi", phienBan: null, xungDotSlug: false }],
        loi: [
          {
            thuTu: 0,
            line: 7,
            duongDan: "mucCons[0].doan[0].noiDung",
            ma: "HTML_NOT_ALLOWED",
            thongDiep: "Không chấp nhận thẻ HTML trong nội dung.",
          },
        ],
        xungDot: [],
        coTheGhi: false,
      },
    },
  });
  await installImportRoute(page, state);

  await page.goto("/admin/import");
  await expect(page.getByLabel("Loại nội dung")).toHaveValue("");
  await page.getByRole("button", { name: "Xem trước" }).click();
  await expect(page.getByText("Vui lòng chọn tệp import.")).toBeVisible();
  expect(state.previews).toHaveLength(0);

  await page.getByLabel("Tệp import").setInputFiles({
    name: "baocao.txt",
    mimeType: "text/plain",
    buffer: Buffer.from("không hỗ trợ"),
  });
  await expect(page.getByText("Chỉ nhận tệp JSON (.json) hoặc Markdown (.md, .markdown).")).toBeVisible();
  await page.getByRole("button", { name: "Xem trước" }).click();
  expect(state.previews).toHaveLength(0);

  await page.getByLabel("Tệp import").setInputFiles({
    name: "kinh.md",
    mimeType: "text/markdown",
    buffer: Buffer.from("---\nloaiNoiDung: kinh\n---\n\n## Phẩm\n\nChữ <b>sai</b>"),
  });
  await expect(page.getByText("Đã chọn: kinh.md")).toBeVisible();
  await page.getByRole("button", { name: "Xem trước" }).click();

  const err = page.getByTestId("import-error").first();
  await expect(err).toContainText("Dòng 7");
  await expect(err).toContainText("HTML_NOT_ALLOWED");
  await expect(err).toContainText("Không chấp nhận thẻ HTML trong nội dung.");
  await expect(page.getByRole("button", { name: "Ghi vào hệ thống" })).toBeDisabled();

  expect(state.previews).toHaveLength(1);
  expect(state.previews[0].fields.loaiNoiDung).toBeUndefined();
  expect(state.previews[0].file?.name).toBe("kinh.md");
});
