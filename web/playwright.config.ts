import { defineConfig } from "@playwright/test";

const baseURL = process.env.E2E_BASE_URL ?? "https://localhost";

export default defineConfig({
  testDir: "./tests/e2e",
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  reporter: process.env.CI
    ? [["html", { open: "never" }], ["list"]]
    : "list",
  use: {
    baseURL,
    ignoreHTTPSErrors: true,
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  projects: [
    {
      name: "mobile-390x844",
      use: {
        browserName: "chromium",
        viewport: { width: 390, height: 844 },
        isMobile: true,
        hasTouch: true,
        reducedMotion: "no-preference",
      },
    },
    {
      name: "mobile-390x844-reduced-motion",
      use: {
        browserName: "chromium",
        viewport: { width: 390, height: 844 },
        isMobile: true,
        hasTouch: true,
        reducedMotion: "reduce",
      },
    },
    {
      name: "desktop-1440x900",
      use: {
        browserName: "chromium",
        viewport: { width: 1440, height: 900 },
        reducedMotion: "no-preference",
      },
    },
    {
      name: "desktop-1440x900-reduced-motion",
      use: {
        browserName: "chromium",
        viewport: { width: 1440, height: 900 },
        reducedMotion: "reduce",
      },
    },
  ],
});
