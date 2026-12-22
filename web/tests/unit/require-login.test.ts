import assert from "node:assert/strict";
import test from "node:test";

import {
  PENDING_ACTION_STORAGE_KEY,
  anonymousGuardResult,
  createPendingActionStore,
  parsePendingAction,
  safeReturnUrl,
  serializePendingAction,
  type PendingAction,
} from "../../lib/auth/requireLogin.ts";

test("guard cho phép khi đã đăng nhập, nhắc đăng nhập và giữ pending action khi Khách", () => {
  const action: PendingAction = {
    type: "favorite",
    label: "Lưu vào Ưa thích",
    returnTo: "/kinh/phap-hoa?tab=doc#doan-1",
    payload: { kinhId: "abc" },
    createdAt: 1234,
  };
  assert.deepEqual(anonymousGuardResult({ id: "user-1" }, action), { allowed: true });

  const guest = anonymousGuardResult(null, { ...action, returnTo: "https://evil.example/x" });
  assert.equal(guest.allowed, false);
  assert.equal(guest.pending?.type, "favorite");
  assert.equal(guest.pending?.returnTo, "/");
  assert.equal(guest.pending?.label, "Lưu vào Ưa thích");
  assert.deepEqual(guest.pending?.payload, { kinhId: "abc" });
});

test("safeReturnUrl chỉ chấp nhận đường dẫn nội bộ an toàn", () => {
  const accepted = [
    ["/", "/"],
    ["/ho-so", "/ho-so"],
    ["/kinh/phap-hoa?x=1#doan-abc", "/kinh/phap-hoa?x=1#doan-abc"],
    ["  /tu-kinh?page=2  ", "/tu-kinh?page=2"],
  ] as const;
  for (const [input, expected] of accepted) {
    assert.equal(safeReturnUrl(input), expected, `input=${input}`);
  }
  const rejected = [
    "",
    "   ",
    "https://evil.example/x",
    "http://evil.example",
    "//evil.example/path",
    "/\\evil.example",
    "javascript:alert(1)",
    "data:text/html,hi",
    "/ok\r\nSet-Cookie: x=1",
    "kinh/phap-hoa",
    null,
    undefined,
    123,
  ];
  for (const input of rejected) {
    assert.equal(safeReturnUrl(input), "/", `input=${String(input)}`);
  }
});

test("pending action serialize/parse/read/clear sau đăng nhập", () => {
  const action: PendingAction = {
    type: "schedule",
    label: "Tạo Lịch tụng",
    returnTo: "/than-chu/than-chu-duoc-su",
    payload: { noiDungId: "65f000000000000000000701", chuKy: { loai: "CacThu", cacThu: [1, 3] } },
    createdAt: 1700000000000,
  };
  const serialized = serializePendingAction(action);
  assert.equal(typeof serialized, "string");
  assert.deepEqual(parsePendingAction(serialized), action);

  const data = new Map<string, string>();
  const storage = {
    getItem: (key: string) => data.get(key) ?? null,
    setItem: (key: string, value: string) => void data.set(key, value),
    removeItem: (key: string) => void data.delete(key),
  };
  const store = createPendingActionStore(storage);
  assert.equal(store.read(), null);
  store.save(action);
  assert.equal(data.has(PENDING_ACTION_STORAGE_KEY), true);
  assert.deepEqual(store.read(), action);
  store.clear();
  assert.equal(data.has(PENDING_ACTION_STORAGE_KEY), false);
  assert.equal(store.read(), null);

  // Không có storage (SSR/pure) vẫn hoạt động như store rỗng, không ném lỗi.
  const memoryless = createPendingActionStore(null);
  memoryless.save(action);
  assert.equal(memoryless.read(), null);
  memoryless.clear();
});

test("parsePendingAction chống dữ liệu hỏng/không hợp lệ và returnTo không an toàn", () => {
  assert.equal(parsePendingAction(null), null);
  assert.equal(parsePendingAction(""), null);
  assert.equal(parsePendingAction("{hỏng"), null);
  assert.equal(parsePendingAction(JSON.stringify({ type: "unknown", returnTo: "/", createdAt: 1 })), null);
  assert.equal(parsePendingAction(JSON.stringify({ type: "favorite", returnTo: "/" })), null);
  assert.equal(parsePendingAction(JSON.stringify({ type: "favorite", returnTo: "/", createdAt: 1, payload: [1, 2] })), null);
  assert.equal(parsePendingAction(JSON.stringify({ type: "favorite", returnTo: "/", createdAt: 1, label: "x".repeat(121) })), null);
  assert.equal(parsePendingAction("{" + '"a":"' + "x".repeat(9000) + '"}'), null);

  const parsed = parsePendingAction(
    JSON.stringify({ type: "progress", returnTo: "https://evil.example", createdAt: 10, payload: { doanId: "d1" } })
  );
  assert.equal(parsed?.returnTo, "/");
  assert.deepEqual(parsed?.payload, { doanId: "d1" });
});
