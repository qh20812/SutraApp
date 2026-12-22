import http from "node:http";

export interface ReaderMockServer {
  url: string;
  setRoutes: (routes: Record<string, unknown>) => Promise<void>;
  close: () => Promise<void>;
}

const HOST = "127.0.0.1";
const PORT = 4100;

export function makeDoanId(index: number): string {
  const base = "01ARZ3NDEKTSV4RRFFQ69G5F";
  const suffix = index.toString(36).toUpperCase().padStart(4, "0");
  return `${base.slice(0, 26 - suffix.length)}${suffix}`;
}

/**
 * Mock Go public API dùng cho SSR của Next.js trong Playwright.
 * Next.js phải được chạy với API_INTERNAL_URL=http://127.0.0.1:4100/api/v1.
 */
export async function startReaderMockServer(): Promise<ReaderMockServer> {
  let routes: Record<string, unknown> = {};

  const server = http.createServer((req, res) => {
    const url = new URL(req.url ?? "/", `http://${HOST}:${PORT}`);
    if (req.method === "POST" && url.pathname === "/__fixture") {
      let body = "";
      req.setEncoding("utf8");
      req.on("data", (chunk) => {
        body += chunk;
      });
      req.on("end", () => {
        try {
          const parsed = JSON.parse(body) as { routes?: Record<string, unknown> };
          routes = parsed.routes ?? {};
          res.writeHead(200, { "content-type": "application/json" });
          res.end(JSON.stringify({ ok: true }));
        } catch {
          res.writeHead(400, { "content-type": "application/json" });
          res.end(JSON.stringify({ error: { code: "VALIDATION_ERROR", message: "Fixture lỗi." } }));
        }
      });
      return;
    }
    if (req.method === "GET") {
      const key = url.pathname;
      if (Object.prototype.hasOwnProperty.call(routes, key)) {
        res.writeHead(200, { "content-type": "application/json; charset=utf-8" });
        res.end(JSON.stringify(routes[key]));
        return;
      }
      res.writeHead(404, { "content-type": "application/json; charset=utf-8" });
      res.end(JSON.stringify({ error: { code: "NOT_FOUND", message: "Không tìm thấy nội dung." } }));
      return;
    }
    res.writeHead(405, { "content-type": "application/json" });
    res.end(JSON.stringify({ error: { code: "METHOD_NOT_ALLOWED", message: "Không hỗ trợ." } }));
  });

  await new Promise<void>((resolve, reject) => {
    server.once("error", reject);
    server.listen(PORT, HOST, () => resolve());
  });

  return {
    url: `http://${HOST}:${PORT}/api/v1`,
    async setRoutes(next) {
      const resp = await fetch(`http://${HOST}:${PORT}/__fixture`, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ routes: next }),
      });
      if (!resp.ok) throw new Error(`Không đặt được fixture: ${resp.status}`);
    },
    async close() {
      await new Promise<void>((resolve) => server.close(() => resolve()));
    },
  };
}
