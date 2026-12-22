import { expect, test } from "@playwright/test";

import { makeDoanId, startReaderMockServer, type ReaderMockServer } from "./reader-fixture-server";

interface FixtureDoan {
  id: number;
  text: string;
}

interface FixtureMucInput {
  idNum: number;
  ten: string;
  slug: string | null;
  loai?: string;
  nhanHienThi: string;
  doans: FixtureDoan[];
}

interface KinhFixtureOptions {
  slug: string;
  ten: string;
  hePhai: string;
  mauTrinhBay: string;
  boTen: string;
  boSlug: string;
  nhanSoKinh?: string;
  nhomKinhToTien?: Array<{ ten: string; slug: string }>;
  mucs: FixtureMucInput[];
  currentIndex?: number;
  kinhKeTiep?: { slug: string; ten: string } | null;
}

function buildKinhRoutes(opts: KinhFixtureOptions): Record<string, unknown> {
  const mucCons = opts.mucs.map((m, i) => ({
    id: `65f00000000000000000${String(m.idNum).padStart(4, "0")}`,
    loai: m.loai ?? "Pham",
    ten: m.ten,
    slug: m.slug,
    nhanHienThi: m.nhanHienThi,
    thuTu: i + 1,
  }));
  const makeReader = (index: number) => {
    const current = opts.mucs[index];
    const currentMeta = mucCons[index];
    return {
      kinh: {
        id: "65f000000000000000009000",
        slug: opts.slug,
        ten: opts.ten,
        hePhai: opts.hePhai,
        mauTrinhBay: opts.mauTrinhBay,
        bo: { ten: opts.boTen, slug: opts.boSlug },
        nhomKinhToTien: opts.nhomKinhToTien ?? [],
        nhanSoKinh: opts.nhanSoKinh ?? "",
        tags: ["bat-nha"],
      },
      mucCons,
      mucConHienTai: {
        mucCon: currentMeta,
        doan: current.doans.map((d, idx) => ({
          id: makeDoanId(d.id),
          thuTu: idx + 1,
          noiDung: d.text,
        })),
      },
      mucConTruoc: index > 0 ? { slug: opts.mucs[index - 1].slug ?? "", ten: opts.mucs[index - 1].ten } : null,
      mucConKe: index + 1 < opts.mucs.length ? { slug: opts.mucs[index + 1].slug ?? "", ten: opts.mucs[index + 1].ten } : null,
      kinhKeTiep: opts.kinhKeTiep ?? null,
      khach: true,
    };
  };
  const routes: Record<string, unknown> = {};
  for (let i = 0; i < opts.mucs.length; i++) {
    const m = opts.mucs[i];
    const path = m.slug ? `/api/v1/kinh/${opts.slug}/${m.slug}` : `/api/v1/kinh/${opts.slug}`;
    routes[path] = makeReader(i);
  }
  if (!opts.mucs.some((m) => m.slug === null)) {
    routes[`/api/v1/kinh/${opts.slug}`] = makeReader(0);
  }
  return routes;
}

function doans(count: number, prefix = "Đoạn"): FixtureDoan[] {
  const arr: FixtureDoan[] = [];
  for (let i = 0; i < count; i++) {
    arr.push({
      id: 100 + i + 1,
      text: `${prefix} ${i + 1}: ${"Nội dung mẫu cho trình đọc Kinh, giữ trọn từng Đoạn trên trang. ".repeat(4)}`,
    });
  }
  return arr;
}

let server: ReaderMockServer;

test.beforeAll(async () => {
  server = await startReaderMockServer();
});

test.afterAll(async () => {
  await server.close();
});

test("Kinh reader: SSR không JS, mặc định Cuộn, Sách nhớ lựa chọn, 1 trang mobile / 2 trang desktop", async ({
  page,
  browser,
  baseURL,
}) => {
  const longRoutes = buildKinhRoutes({
    slug: "kinh-dai-thua-mau",
    ten: "Kinh Pháp Hoa",
    hePhai: "DaiThua",
    mauTrinhBay: "DaiThua",
    boTen: "Kinh Đại Thừa",
    boSlug: "kinh-dai-thua",
    mucs: [
      { idNum: 11, ten: "Phẩm Tựa", slug: "pham-tua", nhanHienThi: "Phẩm Thứ Nhất", doans: doans(10) },
      { idNum: 12, ten: "Phẩm Phổ Môn", slug: "pham-pho-mon", nhanHienThi: "Phẩm Thứ Hai", doans: doans(4, "Phẩm hai") },
    ],
  });
  await server.setRoutes(longRoutes);

  // 1) SSR đầy đủ khi tắt JavaScript: không cần hydrate vẫn thấy toàn bộ Đoạn của mục con.
  const noJsContext = await browser.newContext({ javaScriptEnabled: false, baseURL });
  const noJsPage = await noJsContext.newPage();
  const noJsResponse = await noJsPage.goto("/kinh/kinh-dai-thua-mau");
  expect(noJsResponse?.status()).toBe(200);
  await expect(noJsPage.getByRole("heading", { name: "Kinh Pháp Hoa" })).toBeVisible();
  await expect(noJsPage.getByRole("heading", { name: "Phẩm Tựa" })).toBeVisible();
  await expect(noJsPage.getByText("Phẩm Thứ Nhất")).toBeVisible();
  await expect(noJsPage.getByText("Đoạn 1:")).toBeVisible();
  await expect(noJsPage.getByText("Đoạn 10:")).toBeVisible();
  await expect(noJsPage.locator('[data-testid="book-frame"]')).toHaveCount(0);
  await noJsContext.close();

  // 2) Mặc định Cuộn; toàn bộ Đoạn hiển thị.
  await page.goto("/kinh/kinh-dai-thua-mau");
  await expect(page.getByRole("heading", { name: "Kinh Pháp Hoa" })).toBeVisible();
  const scrollButton = page.getByRole("button", { name: "Cuộn" });
  const bookButton = page.getByRole("button", { name: "Sách" });
  await expect(scrollButton).toHaveAttribute("aria-pressed", "true");
  await expect(bookButton).toHaveAttribute("aria-pressed", "false");
  await expect(page.getByText("Đoạn 1:")).toBeVisible();
  await expect(page.getByText("Đoạn 10:")).toBeVisible();
  await expect(page.locator('[data-testid="book-frame"]')).toHaveCount(0);

  // 3) Chuyển Sách: nhớ theo trình duyệt, đúng bố cục mobile/desktop.
  await bookButton.click();
  await expect(bookButton).toHaveAttribute("aria-pressed", "true");
  const frame = page.getByTestId("book-frame");
  await expect(frame).toBeVisible();
  const reduced = test.info().project.name.includes("reduced-motion");
  await expect(frame).toHaveAttribute("data-flip-motion", reduced ? "reduced" : "3d");
  const isMobile = (page.viewportSize()?.width ?? 1280) < 768;
  await expect(page.locator('[data-testid="book-page"]:visible')).toHaveCount(1);
  if (isMobile) {
    await expect(page.locator('[data-testid="blank-leaf"]:visible')).toHaveCount(0);
  } else {
    await expect(page.locator('[data-testid="blank-leaf"]:visible')).toHaveCount(1);
  }
  const firstVisiblePage = page.locator('[data-testid="book-page"]:visible').first();
  await expect(firstVisiblePage).toContainText("Kinh Pháp Hoa");
  await expect(firstVisiblePage).toContainText("Phẩm Tựa");
  await expect(firstVisiblePage).toContainText("Phẩm Thứ Nhất");
  await expect(page.locator('[data-testid="running-header"]:visible')).toHaveCount(0);
  await expect(page.locator('[data-testid="book-page"]').first()).toHaveAttribute("data-page-index", "0");

  // Trang ẩn vẫn có trong DOM nhưng display:none + inert.
  const allPageCount = await page.locator('[data-testid="book-page"]').count();
  expect(allPageCount).toBeGreaterThan(1);
  const hiddenPages = page.locator('[data-testid="book-page"][inert]');
  expect(await hiddenPages.count()).toBeGreaterThan(0);
  const hiddenDisplay = await hiddenPages.first().evaluate((el) => window.getComputedStyle(el).display);
  expect(hiddenDisplay).toBe("none");

  // Lật sang trang kế: desktop 2 trang mở, mobile 1 trang; dải chạy xuất hiện từ trang 2.
  await page.getByRole("button", { name: "Trang sau" }).click();
  await expect(page.locator('[data-testid="book-page"]:visible')).toHaveCount(isMobile ? 1 : 2);
  const visibleRunningHeaders = page.locator('[data-testid="running-header"]:visible');
  await expect(visibleRunningHeaders.first()).toBeVisible();
  await expect(visibleRunningHeaders.first()).toContainText(/Trang \d+\/…/);
  if (!isMobile) {
    await expect(page.locator('[data-testid="blank-leaf"]:visible')).toHaveCount(0);
  }

  // 4) Reload vẫn nhớ chế độ Sách.
  expect(await page.evaluate(() => window.localStorage.getItem("sutraapp-reader-mode"))).toBe("sach");
  await page.reload();
  await expect(page.getByRole("button", { name: "Sách" })).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByTestId("book-frame")).toBeVisible();
});

test("Kinh reader Sách: TOC, nút, phím, vuốt và tự nối mục con kế đổi URL", async ({ page }) => {
  await server.setRoutes(
    buildKinhRoutes({
      slug: "kinh-ngan",
      ten: "Kinh Ngắn",
      hePhai: "DaiThua",
      mauTrinhBay: "DaiThua",
      boTen: "Kinh Đại Thừa",
      boSlug: "kinh-dai-thua",
      mucs: [
        {
          idNum: 21,
          ten: "Phẩm Tựa",
          slug: "pham-tua",
          nhanHienThi: "Phẩm Thứ Nhất",
          doans: [{ id: 201, text: "Nội dung ngắn của Phẩm Tựa." }],
        },
        {
          idNum: 22,
          ten: "Phẩm Phổ Môn",
          slug: "pham-pho-mon",
          nhanHienThi: "Phẩm Thứ Hai",
          doans: [{ id: 202, text: "Nội dung ngắn của Phẩm Phổ Môn." }],
        },
      ],
    })
  );
  await page.goto("/kinh/kinh-ngan");
  await page.getByRole("button", { name: "Sách" }).click();
  await expect(page.getByTestId("book-frame")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Kinh Ngắn" })).toBeVisible();

  // TOC mở danh sách mục con và điều hướng.
  await page.getByRole("button", { name: "Mục con" }).click();
  const toc = page.getByRole("dialog", { name: "Mục lục mục con" });
  await expect(toc).toBeVisible();
  await expect(toc.getByRole("link", { name: "Phẩm Tựa" })).toBeVisible();
  await toc.getByRole("link", { name: "Phẩm Phổ Môn" }).click();
  await expect(page).toHaveURL(/\/kinh\/kinh-ngan\/pham-pho-mon$/);
  await expect(page.getByRole("heading", { name: "Phẩm Phổ Môn" })).toBeVisible();
  await expect(page.getByText("Nội dung ngắn của Phẩm Phổ Môn.")).toBeVisible();

  // Nút Trang trước ở đầu mục con quay về mục con trước.
  await page.getByRole("button", { name: "Trang trước" }).click();
  await expect(page).toHaveURL(/\/kinh\/kinh-ngan$/);
  await expect(page.getByText("Nội dung ngắn của Phẩm Tựa.")).toBeVisible();

  // Nút Trang sau ở cuối mục con tự nối mục con kế.
  await page.getByRole("button", { name: "Trang sau" }).click();
  await expect(page).toHaveURL(/\/kinh\/kinh-ngan\/pham-pho-mon$/);
  await expect(page.getByText("Nội dung ngắn của Phẩm Phổ Môn.")).toBeVisible();

  // Phím ← quay lại mục con trước; → đi tiếp.
  await page.keyboard.press("ArrowLeft");
  await expect(page).toHaveURL(/\/kinh\/kinh-ngan$/);
  await expect(page.getByText("Nội dung ngắn của Phẩm Tựa.")).toBeVisible();
  await page.keyboard.press("ArrowRight");
  await expect(page).toHaveURL(/\/kinh\/kinh-ngan\/pham-pho-mon$/);
  await expect(page.getByText("Nội dung ngắn của Phẩm Phổ Môn.")).toBeVisible();
  await page.keyboard.press("ArrowLeft");
  await expect(page).toHaveURL(/\/kinh\/kinh-ngan$/);
  await expect(page.getByText("Nội dung ngắn của Phẩm Tựa.")).toBeVisible();

  // Space đi tiếp (khi focus không nằm trong input/button/dialog).
  await page.locator("body").click({ position: { x: 5, y: 5 } });
  await page.keyboard.press("Space");
  await expect(page).toHaveURL(/\/kinh\/kinh-ngan\/pham-pho-mon$/);
  await expect(page.getByText("Nội dung ngắn của Phẩm Phổ Môn.")).toBeVisible();
  await page.keyboard.press("ArrowLeft");
  await expect(page).toHaveURL(/\/kinh\/kinh-ngan$/);
  await expect(page.getByText("Nội dung ngắn của Phẩm Tựa.")).toBeVisible();

  // Vuốt ngang trên khung Sách: vuốt trái → mục kế, vuốt phải → mục trước.
  const frame = page.getByTestId("book-frame");
  const box = await frame.boundingBox();
  if (!box) throw new Error("Không lấy được khung Sách");
  await page.mouse.move(box.x + box.width * 0.82, box.y + box.height * 0.5);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width * 0.2, box.y + box.height * 0.5, { steps: 6 });
  await page.mouse.up();
  await expect(page).toHaveURL(/\/kinh\/kinh-ngan\/pham-pho-mon$/);
  await expect(page.getByText("Nội dung ngắn của Phẩm Phổ Môn.")).toBeVisible();
  await page.mouse.move(box.x + box.width * 0.18, box.y + box.height * 0.5);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width * 0.82, box.y + box.height * 0.5, { steps: 6 });
  await page.mouse.up();
  await expect(page).toHaveURL(/\/kinh\/kinh-ngan$/);
  await expect(page.getByText("Nội dung ngắn của Phẩm Tựa.")).toBeVisible();
});

test("Kinh reader Toàn văn: dừng ở cuối Kinh, hiện liên kết Kinh kế tiếp, nút đọc xong thủ công", async ({
  page,
}) => {
  await server.setRoutes(
    buildKinhRoutes({
      slug: "kinh-toan-van",
      ten: "Kinh Toàn Văn",
      hePhai: "NamTong",
      mauTrinhBay: "NamTongKinhRoi",
      boTen: "Trung Bộ Kinh",
      boSlug: "trung-bo-kinh",
      nhanSoKinh: "Kinh số 1",
      nhomKinhToTien: [{ ten: "Phần Căn Bản", slug: "phan-can-ban" }],
      mucs: [
        {
          idNum: 31,
          ten: "Toàn văn",
          slug: null,
          loai: "ToanVan",
          nhanHienThi: "",
          doans: [{ id: 301, text: "Nội dung Kinh chỉ có Toàn văn." }],
        },
      ],
      kinhKeTiep: { slug: "kinh-toan-van-ke", ten: "Kinh Toàn Văn Kế" },
    })
  );
  await page.goto("/kinh/kinh-toan-van");
  await expect(page.getByRole("heading", { name: "Kinh Toàn Văn" })).toBeVisible();
  const frame = page.getByTestId("book-frame");

  await page.getByRole("button", { name: "Sách" }).click();
  await expect(frame).toBeVisible();
  await expect(frame.getByText(/TRUNG BỘ KINH/)).toBeVisible();
  await expect(frame.getByText("KINH SỐ 1")).toBeVisible();
  const nextKinhLink = page.getByRole("link", { name: "Kinh kế tiếp: Kinh Toàn Văn Kế" });
  await expect(nextKinhLink).toBeVisible();
  await expect(nextKinhLink).toHaveAttribute("href", "/kinh/kinh-toan-van-ke");

  const nextPageButton = page.getByRole("button", { name: "Trang sau" });
  await expect(nextPageButton).toBeDisabled();
  await nextPageButton.click({ force: true });
  await expect(page).toHaveURL(/\/kinh\/kinh-toan-van$/);

  // Nút đọc xong thủ công: lật tới cuối không tự đánh dấu.
  const finishButton = page.getByRole("button", { name: "Đã đọc xong Kinh" });
  await expect(finishButton).toBeVisible();
  await expect(finishButton).toHaveAttribute("aria-pressed", "false");
  await finishButton.click();
  await expect(finishButton).toHaveAttribute("aria-pressed", "true");
  await expect(finishButton).toContainText("Đã đọc xong");
});

test("Kinh reader deep link #doan-<id> ở Cuộn/Sách, hash lạ không lỗi và bong bóng Đoạn", async ({ page }) => {
  const routes = buildKinhRoutes({
    slug: "kinh-phan-trang",
    ten: "Kinh Phân Trang",
    hePhai: "DaiThua",
    mauTrinhBay: "DaiThua",
    boTen: "Kinh Đại Thừa",
    boSlug: "kinh-dai-thua",
    mucs: [
      {
        idNum: 41,
        ten: "Phẩm Dài",
        slug: "pham-dai",
        nhanHienThi: "Phẩm Thứ Nhất",
        doans: doans(14),
      },
    ],
  });
  await server.setRoutes(routes);
  const targetId = makeDoanId(100 + 10);
  await page.goto(`/kinh/kinh-phan-trang#doan-${targetId}`);
  await expect(page.locator(`#doan-${targetId}`)).toBeVisible();
  await expect
    .poll(async () => {
      const box = await page.locator(`#doan-${targetId}`).boundingBox();
      return box ? box.y >= 0 && box.y < (page.viewportSize()?.height ?? 900) : false;
    })
    .toBe(true);

  // Chuyển sang Sách: mở đúng trang chứa Đoạn đích.
  await page.getByRole("button", { name: "Sách" }).click();
  await expect(page.getByTestId("book-frame")).toBeVisible();
  await expect(page.locator(`[data-testid="book-page"]:visible [data-doan-id="${targetId}"]`)).toBeVisible();
  const visiblePageIndex = await page
    .locator('[data-testid="book-page"]:visible')
    .first()
    .getAttribute("data-page-index");
  expect(Number(visiblePageIndex)).toBeGreaterThan(0);

  // Hash không tồn tại: vẫn hiển thị nội dung và thông báo thân thiện, không lỗi trang.
  await page.goto("/kinh/kinh-phan-trang");
  await page.goto("/kinh/kinh-phan-trang#doan-01ARZ3NDEKTSV4RRFFQ69G5FZZZZ");
  await page.reload();
  await expect(page.getByRole("heading", { name: "Kinh Phân Trang" })).toBeVisible();
  await expect(page.getByTestId("anchor-warning")).toBeVisible();
  await expect(page.getByTestId("anchor-warning")).toContainText("Không tìm thấy Đoạn");

  // Bong bóng thao tác Đoạn mở khi nhấn Đoạn, đóng bằng Esc.
  await page.goto("/kinh/kinh-phan-trang");
  await page.locator("[data-doan-id]").first().click();
  const bubble = page.getByTestId("doan-bubble");
  await expect(bubble).toBeVisible();
  await expect(bubble.getByRole("button", { name: "Highlight" })).toBeVisible();
  await expect(bubble.getByRole("button", { name: "Ghi chú" })).toBeVisible();
  await expect(bubble.getByRole("button", { name: "Sao chép" })).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(bubble).toHaveCount(0);
});
