import { expect, test } from "@playwright/test";

import { makeDoanId, startReaderMockServer, type ReaderMockServer } from "./reader-fixture-server";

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

test("Truyện reader: hai chế độ, không Phẩm, Đoạn dài phân trang và dừng ở cuối Truyện", async ({ page }) => {
  const longText = `Đoạn dài của truyện: ${"nhiều từ nối tiếp nhau để vượt quá chiều cao một trang giấy khi hiển thị trên màn hình nhỏ. ".repeat(45)}`;
  const doans = [
    { id: makeDoanId(701), thuTu: 1, noiDung: "Đoạn mở đầu ngắn của truyện." },
    { id: makeDoanId(702), thuTu: 2, noiDung: "Đoạn thứ hai ngắn của truyện." },
    { id: makeDoanId(703), thuTu: 3, noiDung: longText },
    { id: makeDoanId(704), thuTu: 4, noiDung: "Đoạn kết ngắn của truyện." },
  ];
  await server.setRoutes({
    "/api/v1/truyen/chuyen-nguoi-an-thit-cho": {
      id: "65f000000000000000002001",
      slug: "chuyen-nguoi-an-thit-cho",
      ten: "Chuyện người ăn thịt chó",
      chuDe: ["nhan-qua"],
      nguonTrichDan: "Nguồn: Kinh Tạp A Hàm",
      doan: doans,
    },
  });

  await page.goto("/truyen/chuyen-nguoi-an-thit-cho");
  await expect(page.getByRole("heading", { name: "Chuyện người ăn thịt chó" })).toBeVisible();
  await expect(page.getByText("Nguồn: Kinh Tạp A Hàm")).toBeVisible();
  await expect(page.getByText("nhan-qua", { exact: true })).toBeVisible();
  await expect(page.getByText("Đoạn mở đầu ngắn của truyện.")).toBeVisible();
  await expect(page.getByText("Đoạn kết ngắn của truyện.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Cuộn" })).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByRole("button", { name: "Sách" })).toHaveAttribute("aria-pressed", "false");
  // Truyện không có Phẩm / TOC mục con / nhãn đọc xong Phẩm.
  await expect(page.getByRole("button", { name: "Mục con" })).toHaveCount(0);
  await expect(page.getByText(/Phẩm Thứ/)).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Đã đọc xong Phẩm" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Đã đọc xong" })).toBeVisible();

  await page.getByRole("button", { name: "Sách" }).click();
  const frame = page.getByTestId("book-frame");
  await expect(frame).toBeVisible();
  await expect(page.getByRole("button", { name: "Mục con" })).toHaveCount(0);
  const firstPage = page.locator('[data-testid="book-page"]:visible').first();
  await expect(firstPage).toContainText("Chuyện người ăn thịt chó");
  await expect(firstPage).toContainText("Nguồn: Kinh Tạp A Hàm");
  await expect(firstPage).toContainText("nhan-qua");
  await expect(page.locator('[data-testid="running-header"]:visible')).toHaveCount(0);

  // Lật tới trang kế: dải chạy là Tên truyện + Trang x/…
  await page.getByRole("button", { name: "Trang sau" }).click();
  const running = page.locator('[data-testid="running-header"]:visible').first();
  await expect(running).toBeVisible();
  await expect(running).toContainText("Chuyện người ăn thịt chó");
  await expect(running).toContainText(/Trang \d+\/…/);

  // Đoạn ngắn nằm trọn một trang; Đoạn dài bị cắt nhưng ghép lại đúng nguyên văn.
  for (const d of [doans[0], doans[1], doans[3]]) {
    const nodes = page.locator(`[data-testid="book-page"] [data-doan-id="${d.id}"]`);
    await expect(nodes).toHaveCount(1);
    expect(normalize((await nodes.first().textContent()) ?? "")).toBe(normalize(d.noiDung));
  }
  const longNodes = page.locator(`[data-testid="book-page"] [data-doan-id="${doans[2].id}"]`);
  expect(await longNodes.count()).toBeGreaterThan(1);
  expect(normalize((await longNodes.allTextContents()).join(""))).toBe(normalize(longText));

  // Dừng ở cuối truyện: không tự nối sang gì khác, nút Trang sau bị khoá.
  const nextButton = page.getByRole("button", { name: "Trang sau" });
  for (let i = 0; i < 40; i++) {
    if (await nextButton.isDisabled()) break;
    await nextButton.click();
    await page.waitForTimeout(15);
  }
  await expect(nextButton).toBeDisabled();
  await expect(page).toHaveURL(/\/truyen\/chuyen-nguoi-an-thit-cho$/);
  await expect(
    page.locator('[data-testid="book-page"]:visible').getByRole("button", { name: "Đã đọc xong" })
  ).toBeVisible();
});

test("Thần chú: trang tĩnh, Lời chú giữ xuống dòng, không có công tắc Sách, Bộ đếm nhanh reset khi tải lại", async ({
  page,
}) => {
  await server.setRoutes({
    "/api/v1/than-chu/than-chu-duoc-su": {
      id: "65f000000000000000002101",
      slug: "than-chu-duoc-su",
      ten: "Thần Chú Dược Sư",
      loaiChu: "DaLaNi",
      loiChu: "Nam mô Dược Sư\nTạm thời cầu an\nLòng từ bi rộng lớn",
      yNghiaCongDung: "Cầu an lành cho người bệnh.",
      cachTung: "Tụng mỗi ngày, tâm an tịnh.",
      soLanGoiY: 21,
      nguon: "Kinh Dược Sư",
      tags: ["bat-nha"],
      kinhLienQuan: {
        id: "65f000000000000000002102",
        slug: "kinh-duoc-su",
        ten: "Kinh Dược Sư",
      },
    },
  });

  await page.goto("/than-chu/than-chu-duoc-su");
  await expect(page.getByRole("heading", { name: "Thần Chú Dược Sư" })).toBeVisible();
  await expect(page.getByText("Đà-la-ni", { exact: true })).toBeVisible();
  await expect(page.getByText("bat-nha", { exact: true })).toBeVisible();

  // Lời chú giữ nguyên xuống dòng (textContent + white-space: pre-wrap).
  const loiChu = page.getByTestId("loi-chu");
  await expect(loiChu).toBeVisible();
  expect(await loiChu.textContent()).toBe("Nam mô Dược Sư\nTạm thời cầu an\nLòng từ bi rộng lớn");
  expect(await loiChu.evaluate((el) => window.getComputedStyle(el).whiteSpace)).toBe("pre-wrap");

  // Không còn công tắc Cuộn/Sách hay khung lật trang ở Thần chú.
  await expect(page.getByRole("button", { name: "Sách" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Cuộn" })).toHaveCount(0);
  await expect(page.getByTestId("book-frame")).toHaveCount(0);

  // Bộ đếm nhanh tăng, đặt lại, và về 0 khi tải lại (không lưu).
  const counter = page.getByTestId("thanchu-counter");
  await expect(counter).toHaveText("0");
  await expect(page.getByText("Bộ đếm nhanh không được lưu; tải lại trang sẽ đặt về 0.")).toBeVisible();
  const plusOne = page.getByRole("button", { name: "+1" });
  await plusOne.click();
  await plusOne.click();
  await plusOne.click();
  await expect(counter).toHaveText("3");
  await page.getByRole("button", { name: "Đặt lại" }).click();
  await expect(counter).toHaveText("0");
  await plusOne.click();
  await expect(counter).toHaveText("1");
  await page.reload();
  await expect(page.getByTestId("thanchu-counter")).toHaveText("0");

  // Các khối nội dung theo thứ tự trang Thần chú.
  await expect(page.getByRole("heading", { name: "Ý nghĩa/công dụng" })).toBeVisible();
  await expect(page.getByText("Cầu an lành cho người bệnh.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Cách tụng" })).toBeVisible();
  await expect(page.getByText("Số lần gợi ý: 21")).toBeVisible();
  await expect(page.getByText("Nguồn: Kinh Dược Sư")).toBeVisible();
  const relatedHeading = page.getByRole("heading", { name: "Kinh liên quan" });
  await expect(relatedHeading).toBeVisible();
  const relatedLink = page.getByRole("link", { name: /Kinh Dược Sư/ });
  await expect(relatedLink).toHaveAttribute("href", "/kinh/kinh-duoc-su");
});

test("Thần chú: ẩn hoàn toàn mục Kinh liên quan khi API trả null (Kinh không Xuất bản)", async ({
  page,
}) => {
  await server.setRoutes({
    "/api/v1/than-chu/than-chu-an-kinh": {
      id: "65f000000000000000002111",
      slug: "than-chu-an-kinh",
      ten: "Thần Chú Ẩn Kinh",
      loaiChu: "ThanChu",
      loiChu: "Chú ngắn.",
      yNghiaCongDung: "Ý nghĩa.",
      cachTung: "Tụng 3 lần.",
      soLanGoiY: 3,
      nguon: "Tự soạn",
      tags: [],
      kinhLienQuan: null,
    },
  });
  await page.goto("/than-chu/than-chu-an-kinh");
  await expect(page.getByRole("heading", { name: "Thần Chú Ẩn Kinh" })).toBeVisible();
  await expect(page.getByText("Thần chú", { exact: true })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Kinh liên quan" })).toHaveCount(0);
  await expect(page.getByRole("link", { name: /Kinh/ })).toHaveCount(0);
});
