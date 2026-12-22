import { expect, test } from "@playwright/test";

import { makeDoanId, startReaderMockServer, type ReaderMockServer } from "./reader-fixture-server";

interface DoanFixture {
  id: number;
  text: string;
}

function buildPaginationRoutes(doans: DoanFixture[]): Record<string, unknown> {
  const mucCon = {
    id: "65f000000000000000000777",
    loai: "Pham",
    ten: "Phẩm Phân Trang",
    slug: "pham-phan-trang",
    nhanHienThi: "Phẩm Thứ Nhất",
    thuTu: 1,
  };
  return {
    "/api/v1/kinh/kinh-phan-trang": {
      kinh: {
        id: "65f000000000000000000778",
        slug: "kinh-phan-trang",
        ten: "Kinh Phân Trang",
        hePhai: "DaiThua",
        mauTrinhBay: "DaiThua",
        bo: { ten: "Kinh Đại Thừa", slug: "kinh-dai-thua" },
        nhomKinhToTien: [],
        nhanSoKinh: "",
        tags: [],
      },
      mucCons: [mucCon],
      mucConHienTai: {
        mucCon,
        doan: doans.map((d, idx) => ({ id: makeDoanId(d.id), thuTu: idx + 1, noiDung: d.text })),
      },
      mucConTruoc: null,
      mucConKe: null,
      kinhKeTiep: null,
      khach: true,
    },
  };
}

function normalize(text: string): string {
  return text.replace(/\s+/g, " ").trim();
}

let server: ReaderMockServer;

test.beforeAll(async () => {
  server = await startReaderMockServer();
});

test.afterAll(async () => {
  await server.close();
});

test("Phân trang Sách: giữ trọn Đoạn, chỉ cắt Đoạn dài, không mất/nhân đôi nội dung, hiển thị Trang x/…", async ({
  page,
}) => {
  const shortDoans: DoanFixture[] = [1, 2, 4, 5, 6, 7].map((n) => {
    const id = 400 + n;
    return {
      id,
      text: `Đoạn ngắn ${n} có mã ${id} và nội dung đủ ngắn để nằm trọn trong một trang giấy của trình đọc.`,
    };
  });
  const longText = `Đoạn dài đặc biệt: ${"nhiều từ nối tiếp nhau để vượt quá chiều cao một trang giấy khi hiển thị trên màn hình nhỏ. ".repeat(60)}`;
  const longDoan: DoanFixture = { id: 450, text: longText };
  const ordered = [shortDoans[0], shortDoans[1], longDoan, ...shortDoans.slice(2)];
  await server.setRoutes(buildPaginationRoutes(ordered));

  await page.goto("/kinh/kinh-phan-trang");
  await page.getByRole("button", { name: "Sách" }).click();
  await expect(page.getByTestId("book-frame")).toBeVisible();

  const pages = page.locator('[data-testid="book-page"]');
  expect(await pages.count()).toBeGreaterThan(1);

  // Đoạn ngắn xuất hiện trọn vẹn trong đúng một trang.
  for (const d of shortDoans) {
    const nodes = page.locator(`[data-testid="book-page"] [data-doan-id="${makeDoanId(d.id)}"]`);
    await expect(nodes).toHaveCount(1);
    expect(normalize((await nodes.first().textContent()) ?? "")).toBe(normalize(d.text));
  }

  // Đoạn dài bị cắt thành nhiều phần nhưng ghép lại đúng nguyên văn, không mất/nhân đôi.
  const longNodes = page.locator(`[data-testid="book-page"] [data-doan-id="${makeDoanId(longDoan.id)}"]`);
  const longParts = await longNodes.count();
  expect(longParts).toBeGreaterThan(1);
  const allPartTexts = await longNodes.allTextContents();
  expect(normalize(allPartTexts.join(""))).toBe(normalize(longText));

  // Đi tới trang 2: dải chạy hiển thị "Trang x/…".
  await page.getByRole("button", { name: "Trang sau" }).click();
  const runningHeader = page.locator('[data-testid="running-header"]:visible').first();
  await expect(runningHeader).toBeVisible();
  await expect(runningHeader).toContainText(/Trang \d+\/…/);
});

test("Phân trang Sách: đổi cỡ chữ, kiểu chữ, kích thước vẫn neo Đoạn đầu tiên đang xem", async ({ page }) => {
  const shortDoans: DoanFixture[] = Array.from({ length: 12 }, (_, i) => {
    const n = i + 1;
    return {
      id: 500 + n,
      text: `Đoạn ${n}: ${"Nội dung vừa đủ ngắn để giữ trọn trên một trang đọc. ".repeat(1)}`,
    };
  });
  await server.setRoutes(buildPaginationRoutes(shortDoans));

  await page.goto("/kinh/kinh-phan-trang");
  await page.getByRole("button", { name: "Sách" }).click();
  await expect(page.getByTestId("book-frame")).toBeVisible();

  // Sang trang 2 để có Đoạn neo không phải đầu mục.
  await page.getByRole("button", { name: "Trang sau" }).click();
  const visiblePages = page.locator('[data-testid="book-page"]:visible');
  const anchorId = await visiblePages.first().locator("[data-doan-id]").first().getAttribute("data-doan-id");
  expect(anchorId).toBeTruthy();
  const anchorLocator = page.locator(`[data-testid="book-page"]:visible [data-doan-id="${anchorId}"]`);
  await expect(anchorLocator.first()).toBeVisible();

  // Đổi cỡ chữ A+.
  const root = page.getByTestId("reader-root");
  await expect(root).toHaveAttribute("data-font-size", "18");
  await page.getByRole("button", { name: "A+" }).click();
  await expect(root).toHaveAttribute("data-font-size", "20");
  await expect(anchorLocator.first()).toBeVisible();

  // Đổi kiểu chữ.
  await expect(root).toHaveAttribute("data-typeface", "serif");
  await page.getByRole("button", { name: /Đổi kiểu chữ/ }).click();
  await expect(root).toHaveAttribute("data-typeface", "sans");
  await expect(anchorLocator.first()).toBeVisible();

  // Đổi kích thước viewport (giảm chiều cao) → đo lại trang, vẫn neo Đoạn cũ.
  const vp = page.viewportSize();
  if (vp) {
    await page.setViewportSize({ width: vp.width, height: Math.max(620, vp.height - 180) });
  }
  await expect(anchorLocator.first()).toBeVisible();

  // Không mất/nhân đôi bất kỳ Đoạn nào sau các lần đo lại.
  for (const d of shortDoans) {
    const nodes = page.locator(`[data-testid="book-page"] [data-doan-id="${makeDoanId(d.id)}"]`);
    await expect(nodes).toHaveCount(1);
    expect(normalize((await nodes.first().textContent()) ?? "")).toBe(normalize(d.text));
  }
});
