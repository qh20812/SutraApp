#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

fail() {
  echo "SMOKE FAIL: $*" >&2
  exit 1
}

ok() {
  echo "SMOKE OK: $*"
}

# 1. Compose config hợp lệ và có đủ service/volume theo walking skeleton.
docker compose config --quiet || fail "docker-compose.yml không hợp lệ"
docker compose -f docker-compose.test.yml config --quiet || fail "docker-compose.test.yml không hợp lệ"

compose_cfg="$(docker compose --profile dev config)"
for needle in "caddy:" "server:" "web:" "mongodb:" "mongodb-init:" "meilisearch:" "mailpit:" "mongo-data:" "meili-data:" "uploads:" "caddy-data:" "caddy-config:"; do
  grep -q -- "$needle" <<<"$compose_cfg" || fail "thiếu ${needle} trong compose config"
done
grep -q "getmeili/meilisearch:v1.60.1" docker-compose.yml || fail "Meilisearch chưa pin v1.60.1"
grep -q "getmeili/meilisearch:v1.60.1" docker-compose.test.yml || fail "Meilisearch test chưa pin v1.60.1"

for key in SITE_ADDRESS ALLOWED_ORIGINS APP_BASE_URL API_INTERNAL_URL MONGO_URI MONGO_DATABASE \
  MEILI_URL MEILI_MASTER_KEY MEILI_INDEX JWT_SECRET ACCESS_TOKEN_TTL REFRESH_TOKEN_TTL \
  GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET GOOGLE_REDIRECT_URL SMTP_HOST SMTP_USERNAME SMTP_PASSWORD \
  SMTP_FROM UPLOAD_DIR SEED_ADMIN_EMAIL SEED_ADMIN_PASSWORD SEED_SAMPLE_CONTENT \
  TRUSTED_PROXIES COOKIE_SECURE AI_PROVIDER; do
  grep -q "^${key}=" .env.example || fail "thiếu ${key} trong .env.example"
done
ok "compose config và .env.example"

# 2. Các service chạy và healthy (stack phải đang chạy: make up).
for svc in caddy server web mongodb meilisearch; do
  cid="$(docker compose ps -q "$svc" 2>/dev/null || true)"
  [ -n "$cid" ] || fail "service ${svc} chưa chạy (hãy chạy make up)"
  state="$(docker inspect --format '{{.State.Status}}' "$cid")"
  health="$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}' "$cid")"
  if [ "$state" != "running" ] || { [ "$health" != "healthy" ] && [ "$health" != "none" ]; }; then
    fail "service ${svc} chưa healthy (state=${state}, health=${health})"
  fi
done
ok "service healthy"

# 3. API healthz/readyz qua Caddy cùng origin.
BASE_URL="${SMOKE_BASE_URL:-https://localhost}"

body="$(curl -kfsS --max-time 10 "${BASE_URL}/api/v1/healthz")" || fail "GET /api/v1/healthz thất bại"
grep -q '"status":"ok"' <<<"$body" || fail "healthz body không đúng: ${body}"

ready="$(curl -kfsS --max-time 10 "${BASE_URL}/api/v1/readyz")" || fail "GET /api/v1/readyz thất bại"
grep -q '"status":"ok"' <<<"$ready" || fail "readyz body không đúng: ${ready}"
ok "API healthz/readyz"

# 4. Trang chủ Next.js phục vụ qua Caddy.
html="$(curl -kfsS --max-time 10 "${BASE_URL}/")" || fail "GET / thất bại"
grep -q "SutraApp" <<<"$html" || fail "trang chủ không chứa SutraApp"
ok "web root"

echo "Walking skeleton smoke test đạt toàn bộ."
