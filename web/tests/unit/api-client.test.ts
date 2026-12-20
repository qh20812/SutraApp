import assert from "node:assert/strict";
import test from "node:test";

import { ApiError, ApiRedirectError, apiFetch, serverApi } from "../../lib/api/client.ts";

type Captured = { url: string; init: RequestInit };

function stubFetch(response: Response, captured: Captured[]): typeof fetch {
  return (async (input: string | URL | Request, init?: RequestInit) => {
    captured.push({ url: String(input), init: init ?? {} });
    return response;
  }) as typeof fetch;
}

test("apiFetch dùng prefix /api/v1, credentials include, X-Requested-With và JSON body", async () => {
  const captured: Captured[] = [];
  const fetchImpl = stubFetch(
    new Response(JSON.stringify({ ok: true }), { status: 200, headers: { "Content-Type": "application/json" } }),
    captured
  );

  const data = await apiFetch<{ ok: boolean }>("/kinh?page=1", {
    method: "POST",
    body: { ten: "Kinh Pháp Hoa" },
    fetchImpl,
  });

  assert.deepEqual(data, { ok: true });
  assert.equal(captured.length, 1);
  assert.equal(captured[0].url, "/api/v1/kinh?page=1");
  assert.equal(captured[0].init.credentials, "include");
  assert.equal(captured[0].init.method, "POST");
  const headers = new Headers(captured[0].init.headers);
  assert.equal(headers.get("X-Requested-With"), "sutraapp-web");
  assert.equal(headers.get("Content-Type"), "application/json");
  assert.equal(captured[0].init.body, JSON.stringify({ ten: "Kinh Pháp Hoa" }));
});

test("apiFetch chuẩn hoá baseUrl có/không dấu / và path không bắt đầu bằng /", async () => {
  const captured: Captured[] = [];
  const fetchImpl = stubFetch(new Response(JSON.stringify({ items: [] }), { status: 200 }), captured);
  await apiFetch("kinh", { baseUrl: "/api/v1/", fetchImpl });
  assert.equal(captured[0].url, "/api/v1/kinh");
  assert.equal(new Headers(captured[0].init.headers).get("Content-Type"), null);
});

test("apiFetch ném ApiError đã parse error envelope khi 4xx/5xx", async () => {
  const envelope = {
    error: {
      code: "VALIDATION_ERROR",
      message: "Dữ liệu không hợp lệ.",
      details: [{ field: "email", code: "INVALID_EMAIL", message: "Email không hợp lệ." }],
      requestId: "req_abc",
    },
  };
  const fetchImpl = stubFetch(
    new Response(JSON.stringify(envelope), { status: 400, headers: { "Content-Type": "application/json" } }),
    []
  );

  await assert.rejects(
    () => apiFetch("/auth/register", { method: "POST", body: {}, fetchImpl }),
    (err: unknown) => {
      assert.ok(err instanceof ApiError);
      assert.equal(err.name, "ApiError");
      assert.equal(err.status, 400);
      assert.equal(err.code, "VALIDATION_ERROR");
      assert.equal(err.message, "Dữ liệu không hợp lệ.");
      assert.equal(err.requestId, "req_abc");
      assert.deepEqual(err.details, envelope.error.details);
      return true;
    }
  );
});

test("apiFetch trả ApiError dự phòng khi body lỗi không có envelope/không phải JSON", async () => {
  const fetchImpl = stubFetch(new Response("<html>oops</html>", { status: 502 }), []);
  await assert.rejects(
    () => apiFetch("/kinh", { fetchImpl }),
    (err: unknown) => {
      assert.ok(err instanceof ApiError);
      assert.equal(err.status, 502);
      assert.equal(err.code, "UNKNOWN_ERROR");
      assert.equal(err.message, "Có lỗi xảy ra. Vui lòng thử lại.");
      return true;
    }
  );
});

test("apiFetch trả undefined cho 204 No Content", async () => {
  const fetchImpl = stubFetch(new Response(null, { status: 204 }), []);
  const data = await apiFetch<void>("/auth/logout", { method: "POST", fetchImpl });
  assert.equal(data, undefined);
});

test("serverApi gọi API_INTERNAL_URL, chuyển cookie, no-store, redirect manual và trả dữ liệu", async () => {
  const captured: Captured[] = [];
  const fetchImpl = stubFetch(
    new Response(JSON.stringify({ slug: "kinh-phap-hoa" }), { status: 200 }),
    captured
  );

  const data = await serverApi<{ slug: string }>("/kinh/kinh-phap-hoa", {
    baseUrl: "http://server:8080/api/v1/",
    cookie: "__Host-sutraapp-access=abc.def",
    fetchImpl,
  });

  assert.deepEqual(data, { slug: "kinh-phap-hoa" });
  assert.equal(captured[0].url, "http://server:8080/api/v1/kinh/kinh-phap-hoa");
  const headers = new Headers(captured[0].init.headers);
  assert.equal(headers.get("cookie"), "__Host-sutraapp-access=abc.def");
  assert.equal(captured[0].init.cache, "no-store");
  assert.equal(captured[0].init.redirect, "manual");
});

test("serverApi ném ApiRedirectError khi gặp 301/307 để page xử lý permanentRedirect", async () => {
  const fetchImpl = stubFetch(
    new Response(null, { status: 301, headers: { Location: "/kinh/phap-hoa" } }),
    []
  );
  await assert.rejects(
    () => serverApi("/kinh/slug-cu", { baseUrl: "http://server:8080/api/v1", fetchImpl }),
    (err: unknown) => {
      assert.ok(err instanceof ApiRedirectError);
      assert.equal(err.status, 301);
      assert.equal(err.location, "/kinh/phap-hoa");
      return true;
    }
  );
});

test("serverApi parse error envelope thành ApiError", async () => {
  const fetchImpl = stubFetch(
    new Response(
      JSON.stringify({
        error: { code: "NOT_FOUND", message: "Không tìm thấy nội dung.", requestId: "req_ssr" },
      }),
      { status: 404 }
    ),
    []
  );
  await assert.rejects(
    () => serverApi("/kinh/khong-co", { baseUrl: "http://server:8080/api/v1", fetchImpl }),
    (err: unknown) => {
      assert.ok(err instanceof ApiError);
      assert.equal(err.status, 404);
      assert.equal(err.code, "NOT_FOUND");
      assert.equal(err.requestId, "req_ssr");
      return true;
    }
  );
});
