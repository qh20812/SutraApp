import { readFileSync } from "node:fs";
import path from "node:path";

import { expect, test, type Page } from "@playwright/test";

const surfacesCss = readFileSync(path.join(__dirname, "..", "..", "styles", "surfaces.css"), "utf8");

async function expectBodyBackground(page: Page, value: string) {
  await expect
    .poll(() => page.evaluate(() => getComputedStyle(document.body).backgroundColor))
    .toBe(value);
}

async function glassBackdropFilter(page: Page, testId: string) {
  return page.getByTestId(testId).evaluate((el) => {
    const cs = getComputedStyle(el);
    return cs.getPropertyValue("backdrop-filter") || cs.getPropertyValue("-webkit-backdrop-filter");
  });
}

test.describe("Theme và Giảm trong suốt", () => {
  test("theme Tối được áp trước khi hydrate, không nháy nhờ script inline trong head", async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem("sutraapp-theme", "dark");
    });
    await page.goto("/", { waitUntil: "domcontentloaded" });

    await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
    const headScripts = await page.locator("head script").allTextContents();
    expect(headScripts.join("\n")).toContain("sutraapp-theme");
    expect(await page.evaluate(() => getComputedStyle(document.body).backgroundColor)).toBe("rgb(18, 16, 13)");
  });

  test("chuyển Sáng/Tối/Hệ thống cập nhật ngay, nhớ localStorage và không để lại data-theme khi theo hệ thống", async ({ page }) => {
    await page.goto("/");
    const html = page.locator("html");

    await page.emulateMedia({ colorScheme: "dark" });
    expect(await page.evaluate(() => document.documentElement.getAttribute("data-theme"))).toBeNull();
    await expectBodyBackground(page, "rgb(18, 16, 13)");

    await page.getByRole("button", { name: "Tối" }).click();
    await expect(html).toHaveAttribute("data-theme", "dark");
    expect(await page.evaluate(() => localStorage.getItem("sutraapp-theme"))).toBe("dark");
    await expectBodyBackground(page, "rgb(18, 16, 13)");

    await page.reload();
    await expect(html).toHaveAttribute("data-theme", "dark");

    await page.getByRole("button", { name: "Sáng" }).click();
    await expect(html).toHaveAttribute("data-theme", "light");
    expect(await page.evaluate(() => localStorage.getItem("sutraapp-theme"))).toBe("light");
    await expectBodyBackground(page, "rgb(241, 232, 216)");

    await page.getByRole("button", { name: "Hệ thống" }).click();
    expect(await page.evaluate(() => document.documentElement.getAttribute("data-theme"))).toBeNull();
    expect(await page.evaluate(() => localStorage.getItem("sutraapp-theme"))).toBeNull();

    await page.emulateMedia({ colorScheme: "light" });
    await expectBodyBackground(page, "rgb(241, 232, 216)");
  });

  test("Giảm trong suốt tắt blur, dùng nền đục, ghi nhớ và có fallback prefers-reduced-transparency", async ({ page }) => {
    await page.goto("/");
    const html = page.locator("html");
    const glass = page.getByTestId("app-header");

    await expect.poll(() => glassBackdropFilter(page, "app-header")).toContain("blur(");

    const toggle = page.getByRole("switch", { name: "Giảm trong suốt" });
    await expect(toggle).toHaveAttribute("aria-checked", "false");
    await toggle.click();
    await expect(toggle).toHaveAttribute("aria-checked", "true");
    await expect(html).toHaveAttribute("data-reduced-transparency", "true");
    expect(await page.evaluate(() => localStorage.getItem("sutraapp-reduced-transparency"))).toBe("true");

    await expect.poll(() => glassBackdropFilter(page, "app-header")).toBe("none");
    await expect
      .poll(() => glass.evaluate((el) => getComputedStyle(el).backgroundColor))
      .toBe("rgb(239, 228, 208)");

    await page.reload();
    await expect(html).toHaveAttribute("data-reduced-transparency", "true");
    await expect(page.getByRole("switch", { name: "Giảm trong suốt" })).toHaveAttribute("aria-checked", "true");

    await page.getByRole("switch", { name: "Giảm trong suốt" }).click();
    expect(await page.evaluate(() => document.documentElement.getAttribute("data-reduced-transparency"))).toBeNull();
    expect(await page.evaluate(() => localStorage.getItem("sutraapp-reduced-transparency"))).toBe("false");

    // Fallback theo media query: kiểm tra rule CSS và mô phỏng CDP nếu trình duyệt hỗ trợ.
    expect(surfacesCss).toContain("@media (prefers-reduced-transparency: reduce)");
    const client = await page.context().newCDPSession(page);
    await client.send("Emulation.setEmulatedMedia", {
      features: [{ name: "prefers-reduced-transparency", value: "reduce" }],
    });
    const supported = await page.evaluate(() => window.matchMedia("(prefers-reduced-transparency: reduce)").matches);
    if (supported) {
      await expect.poll(() => glassBackdropFilter(page, "app-header")).toBe("none");
    }
  });
});
