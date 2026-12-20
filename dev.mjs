#!/usr/bin/env node
// Chạy đồng thời Go API (server/) và Next.js (web/) từ thư mục gốc repo.
// Dùng: node dev.mjs [--with-infra] [--server-only | --web-only]

import { spawn, spawnSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const rootDir = path.dirname(fileURLToPath(import.meta.url));
const serverDir = path.join(rootDir, "server");
const webDir = path.join(rootDir, "web");
const isWindows = process.platform === "win32";
const comspec = process.env.ComSpec || "cmd.exe";

// Trên Windows phải chạy npm qua cmd.exe (npm là npm.cmd); dùng shell:false để tránh cảnh báo DEP0190.
function npmCommand(npmArgs) {
  return isWindows
    ? { command: comspec, args: ["/d", "/s", "/c", `npm ${npmArgs.join(" ")}`] }
    : { command: "npm", args: npmArgs };
}

const HELP = `Cách dùng: node dev.mjs [tuỳ chọn]

Tuỳ chọn:
  --server-only   Chỉ chạy Go API (cổng 8080)
  --web-only      Chỉ chạy Next.js (cổng 3000)
  --with-infra    Bật MongoDB, mongodb-init, Meilisearch, Mailpit bằng Docker Compose trước khi chạy
  -h, --help      Hiện trợ giúp này

Biến môi trường:
  DEV_WAIT_TIMEOUT  Số giây chờ API /api/v1/healthz sẵn sàng (mặc định 60)`;

// ---------- Tham số ----------
const args = new Set(process.argv.slice(2));
for (const arg of args) {
  if (!["--server-only", "--web-only", "--with-infra", "-h", "--help"].includes(arg)) {
    console.error(`[dev] Tham số không hợp lệ: ${arg}\n\n${HELP}`);
    process.exit(2);
  }
}
if (args.has("-h") || args.has("--help")) {
  console.log(HELP);
  process.exit(0);
}
const serverOnly = args.has("--server-only");
const webOnly = args.has("--web-only");
const withInfra = args.has("--with-infra");
if (serverOnly && webOnly) {
  console.error("[dev] Không thể dùng đồng thời --server-only và --web-only.");
  process.exit(2);
}
const runServer = !webOnly;
const runWeb = !serverOnly;

// ---------- Log có màu khi chạy trong terminal ----------
const useColor = Boolean(process.stdout.isTTY) && !process.env.NO_COLOR;
const colors = { dev: "\x1b[33m", server: "\x1b[36m", web: "\x1b[35m", reset: "\x1b[0m" };

function prefix(label) {
  return useColor ? `${colors[label] || ""}[${label}]${colors.reset}` : `[${label}]`;
}

function log(message, label = "dev") {
  console.log(`${prefix(label)} ${message}`);
}

function logError(message, label = "dev") {
  console.error(`${prefix(label)} ${message}`);
}

function fail(message) {
  logError(message);
  process.exit(1);
}

// Gắn tiền tố cho từng dòng output của tiến trình con.
function pipeWithPrefix(stream, label, target) {
  if (!stream) return;
  let buffer = "";
  stream.setEncoding("utf8");
  stream.on("data", (chunk) => {
    buffer += chunk;
    let index;
    while ((index = buffer.indexOf("\n")) !== -1) {
      let line = buffer.slice(0, index);
      if (line.endsWith("\r")) line = line.slice(0, -1);
      target.write(`${prefix(label)} ${line}\n`);
      buffer = buffer.slice(index + 1);
    }
  });
  stream.on("end", () => {
    if (buffer) target.write(`${prefix(label)} ${buffer}\n`);
  });
}

// ---------- Nạp server/.env (không ghi đè biến môi trường đã có) ----------
function parseEnvFile(filePath) {
  const result = {};
  const content = readFileSync(filePath, "utf8");
  for (const rawLine of content.split(/\r?\n/)) {
    let line = rawLine.trim();
    if (!line || line.startsWith("#")) continue;
    if (line.startsWith("export ")) line = line.slice(7).trim();
    const eq = line.indexOf("=");
    if (eq <= 0) continue;
    const key = line.slice(0, eq).trim();
    if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(key)) continue;
    let value = line.slice(eq + 1).trim();
    if (
      value.length >= 2 &&
      ((value.startsWith('"') && value.endsWith('"')) ||
        (value.startsWith("'") && value.endsWith("'")))
    ) {
      value = value.slice(1, -1);
    }
    result[key] = value;
  }
  return result;
}

function buildServerEnv() {
  const env = { ...process.env };
  const envFile = path.join(serverDir, ".env");
  if (existsSync(envFile)) {
    for (const [key, value] of Object.entries(parseEnvFile(envFile))) {
      if (!(key in env)) env[key] = value;
    }
  }
  if (!env.PORT) env.PORT = "8080";
  return env;
}

// ---------- Tiện ích tiến trình ----------
const children = [];
let shuttingDown = false;

function isRunning(child) {
  return child.exitCode === null && child.signalCode === null;
}

function stopChild(child) {
  return new Promise((resolve) => {
    if (!isRunning(child)) return resolve();
    let settled = false;
    const finish = () => {
      if (settled) return;
      settled = true;
      resolve();
    };
    child.once("exit", finish);

    if (isWindows) {
      // npm.cmd -> node -> next cần tắt cả cây tiến trình trên Windows.
      spawnSync("taskkill", ["/pid", String(child.pid), "/T", "/F"], { stdio: "ignore" });
    } else {
      try {
        process.kill(-child.pid, "SIGTERM");
      } catch {
        try {
          child.kill("SIGTERM");
        } catch {
          /* tiến trình đã dừng */
        }
      }
      setTimeout(() => {
        if (!isRunning(child)) return;
        try {
          process.kill(-child.pid, "SIGKILL");
        } catch {
          /* bỏ qua */
        }
      }, 3000).unref();
    }
    setTimeout(finish, 5000).unref();
  });
}

async function shutdown(code) {
  if (shuttingDown) return;
  shuttingDown = true;
  if (children.length > 0) log("Đang tắt server và web...");
  await Promise.all(children.map((child) => stopChild(child)));
  process.exit(code);
}

function registerChild(child, label) {
  children.push(child);
  pipeWithPrefix(child.stdout, label, process.stdout);
  pipeWithPrefix(child.stderr, label, process.stderr);
  child.on("error", (err) => {
    logError(`Không chạy được ${label}: ${err.message}`, label);
    void shutdown(1);
  });
  child.on("exit", (code, signal) => {
    if (shuttingDown) return;
    logError(`Đã dừng (code=${code ?? "null"}, signal=${signal ?? "none"})`, label);
    void shutdown(code === 0 ? 0 : (code ?? 1));
  });
}

for (const signal of ["SIGINT", "SIGTERM", "SIGHUP"]) {
  try {
    process.on(signal, () => {
      void shutdown(0);
    });
  } catch {
    /* nền tảng không hỗ trợ tín hiệu này */
  }
}

process.on("exit", () => {
  // Dự phòng nếu script thoát đột ngột: tắt mọi tiến trình con còn sống.
  for (const child of children) {
    if (!isRunning(child)) continue;
    if (isWindows) {
      spawnSync("taskkill", ["/pid", String(child.pid), "/T", "/F"], { stdio: "ignore" });
    } else {
      try {
        process.kill(-child.pid, "SIGKILL");
      } catch {
        /* bỏ qua */
      }
    }
  }
});

// ---------- Kiểm tra công cụ ----------
function commandExists(command, versionArgs, extraOptions = {}) {
  const result = spawnSync(command, versionArgs, { stdio: "ignore", ...extraOptions });
  return !result.error && result.status === 0;
}

function preflight() {
  if (runServer && !commandExists("go", ["version"])) {
    fail("Không tìm thấy lệnh 'go'. Hãy cài Go 1.26+ và mở lại terminal.");
  }
  if (runWeb) {
    const npmVersion = npmCommand(["--version"]);
    if (!commandExists(npmVersion.command, npmVersion.args)) {
      fail("Không tìm thấy lệnh 'npm'. Hãy cài Node.js 24+ và mở lại terminal.");
    }
    if (!existsSync(path.join(webDir, "node_modules"))) {
      fail("Chưa có web/node_modules. Hãy chạy một lần: cd web && npm ci");
    }
  }
}

// ---------- Hạ tầng Docker (tuỳ chọn) ----------
function startInfra() {
  log("Đang bật hạ tầng Docker: mongodb, mongodb-init, meilisearch, mailpit...");
  const result = spawnSync(
    "docker",
    ["compose", "up", "-d", "mongodb", "mongodb-init", "meilisearch", "mailpit"],
    { cwd: rootDir, stdio: "inherit" },
  );
  if (result.error) fail(`Không chạy được docker: ${result.error.message}`);
  if (result.status !== 0) fail("docker compose up thất bại. Kiểm tra Docker Desktop đã chạy chưa.");
  log("Hạ tầng Docker đã bật.");
}

// ---------- Chờ API sẵn sàng ----------
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function waitForHealth(url, timeoutMs, isAlive) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (!isAlive()) return { ok: false, reason: "exited" };
    try {
      const response = await fetch(url, { signal: AbortSignal.timeout(1500) });
      if (response.ok) return { ok: true };
    } catch {
      /* API chưa lắng nghe, thử lại */
    }
    await sleep(300);
  }
  return { ok: false, reason: "timeout" };
}

// ---------- Chạy server ----------
function startServer(serverEnv) {
  const binDir = path.join(serverDir, "bin");
  const binPath = path.join(binDir, isWindows ? "dev-server.exe" : "dev-server");
  mkdirSync(binDir, { recursive: true });

  log("Đang build Go API...");
  const build = spawnSync("go", ["build", "-o", binPath, "./cmd/server"], {
    cwd: serverDir,
    env: serverEnv,
    stdio: "inherit",
  });
  if (build.error) fail(`Không build được server: ${build.error.message}`);
  if (build.status !== 0) fail("Build server thất bại. Xem lỗi phía trên.");

  const child = spawn(binPath, [], {
    cwd: serverDir,
    env: serverEnv,
    stdio: ["ignore", "pipe", "pipe"],
    detached: !isWindows,
    windowsHide: true,
  });
  registerChild(child, "server");
  return child;
}

// ---------- Chạy web ----------
function startWeb(serverPort) {
  const webEnv = { ...process.env };
  delete webEnv.PORT; // tránh kế thừa PORT của server làm Next chiếm nhầm cổng
  if (!webEnv.API_INTERNAL_URL) {
    webEnv.API_INTERNAL_URL = `http://127.0.0.1:${serverPort}/api/v1`;
  }
  const npm = npmCommand(["run", "dev"]);
  const child = spawn(npm.command, npm.args, {
    cwd: webDir,
    env: webEnv,
    stdio: ["ignore", "pipe", "pipe"],
    detached: !isWindows,
    windowsHide: true,
  });
  registerChild(child, "web");
  return child;
}

// ---------- Luồng chính ----------
async function main() {
  preflight();
  if (withInfra) startInfra();

  if (serverOnly) {
    const serverEnv = buildServerEnv();
    const port = serverEnv.PORT;
    const server = startServer(serverEnv);
    const healthUrl = `http://127.0.0.1:${port}/api/v1/healthz`;
    const timeoutMs = Number(process.env.DEV_WAIT_TIMEOUT || 60) * 1000;

    log(`Đang chờ API sẵn sàng: ${healthUrl}`);
    const health = await waitForHealth(healthUrl, timeoutMs, () => isRunning(server));
    if (!health.ok) {
      if (!shuttingDown) {
        logError(
          health.reason === "exited"
            ? "Server đã dừng trước khi sẵn sàng."
            : `API chưa sẵn sàng sau ${timeoutMs / 1000} giây.`,
        );
        await shutdown(1);
      }
      return;
    }
    log(`API sẵn sàng: http://127.0.0.1:${port}/api/v1`);
    return;
  }

  if (webOnly) {
    startWeb("8080");
    log("Web: http://localhost:3000 (Next.js tự chọn cổng khác nếu 3000 đang bận)");
    return;
  }

  const serverEnv = buildServerEnv();
  const port = serverEnv.PORT;
  const server = startServer(serverEnv);

  const healthUrl = `http://127.0.0.1:${port}/api/v1/healthz`;
  const timeoutMs = Number(process.env.DEV_WAIT_TIMEOUT || 60) * 1000;
  log(`Đang chờ API sẵn sàng: ${healthUrl}`);
  const health = await waitForHealth(healthUrl, timeoutMs, () => isRunning(server));
  if (!health.ok) {
    if (!shuttingDown) {
      logError(
        health.reason === "exited"
          ? "Server đã dừng trước khi sẵn sàng."
          : `API chưa sẵn sàng sau ${timeoutMs / 1000} giây.`,
      );
      await shutdown(1);
    }
    return;
  }
  log(`API sẵn sàng: http://127.0.0.1:${port}/api/v1`);

  startWeb(port);
  log("Web: http://localhost:3000 (Next.js tự chọn cổng khác nếu 3000 đang bận)");
}

await main();
