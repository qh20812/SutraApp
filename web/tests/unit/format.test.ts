import assert from "node:assert/strict";
import test from "node:test";

import {
  dateKeyInTimeZone,
  formatDateVi,
  formatDateTimeVi,
  formatNumberVi,
} from "../../lib/format.ts";

test("formatDateVi định dạng ngày theo dd/MM/yyyy và múi giờ Việt Nam", () => {
  assert.equal(formatDateVi("2026-12-20"), "20/12/2026");
  assert.equal(formatDateVi(new Date("2026-12-20T18:30:00Z")), "21/12/2026");
  assert.equal(formatDateVi(new Date("2026-12-20T18:30:00Z"), "UTC"), "20/12/2026");
  assert.equal(formatDateVi("không-phải-ngày"), "");
});

test("formatDateTimeVi định dạng dd/MM/yyyy HH:mm", () => {
  assert.equal(formatDateTimeVi(new Date("2026-12-20T03:05:00Z")), "20/12/2026 10:05");
  assert.equal(formatDateTimeVi(new Date("2026-12-20T03:05:00Z"), "UTC"), "20/12/2026 03:05");
  assert.equal(formatDateTimeVi("bad"), "");
});

test("dateKeyInTimeZone trả YYYY-MM-DD theo múi giờ hồ sơ", () => {
  const instant = new Date("2026-12-20T18:30:00Z");
  assert.equal(dateKeyInTimeZone(instant, "Asia/Ho_Chi_Minh"), "2026-12-21");
  assert.equal(dateKeyInTimeZone(instant, "UTC"), "2026-12-20");
  assert.equal(dateKeyInTimeZone(instant, "America/New_York"), "2026-12-20");
});

test("formatNumberVi định dạng số theo vi-VN", () => {
  assert.equal(formatNumberVi(1234567), "1.234.567");
  assert.equal(formatNumberVi(0), "0");
});
