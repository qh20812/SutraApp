import { expect, test } from "@playwright/test";

test("trang /hoi-dap là placeholder tĩnh, noindex, không gọi AI và không có form/nút nổi", async ({ page }) => {
  const apiRequests: string[] = [];
  page.on("request", (req) => {
    const url = req.url();
    if (!url.includes("/api/v1/")) return;
    // AuthProvider toàn cục kiểm tra phiên (auth/me, auth/refresh); trang placeholder không gọi API nghiệp vụ/AI nào khác.
    if (url.includes("/api/v1/auth/me") || url.includes("/api/v1/auth/refresh")) return;
    apiRequests.push(url);
  });

  const response = await page.goto("/hoi-dap");
  expect(response?.status()).toBe(200);

  await expect(
    page.getByText("Hỏi SutraApp sẽ có ở giai đoạn 2", { exact: true })
  ).toBeVisible();

  const robots = page.locator('meta[name="robots"]');
  await expect(robots).toHaveCount(1);
  expect((await robots.getAttribute("content")) ?? "").toContain("noindex");

  const main = page.locator("main#main");
  await expect(main).toBeVisible();
  await expect(main.locator("form, input, textarea, select, button")).toHaveCount(0);
  await expect(page.locator("[data-ai-floating], [data-testid='ai-floating']")).toHaveCount(0);
  await expect(page.locator('[contenteditable="true"]')).toHaveCount(0);

  expect(apiRequests).toEqual([]);
});
