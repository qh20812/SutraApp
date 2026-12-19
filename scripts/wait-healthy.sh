#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

COMPOSE="${COMPOSE:-docker compose}"
TIMEOUT="${WAIT_TIMEOUT:-180}"
INTERVAL="${WAIT_INTERVAL:-3}"
deadline=$(( $(date +%s) + TIMEOUT ))

while true; do
  ids="$($COMPOSE ps -q)"
  if [ -z "$ids" ]; then
    echo "Chưa có container nào đang chạy. Hãy chạy 'docker compose up -d' trước." >&2
    exit 1
  fi

  all_ok=1
  for id in $ids; do
    info="$(docker inspect --format '{{.Name}} {{.State.Status}} {{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}} {{.State.ExitCode}}' "$id" 2>/dev/null || true)"
    set -- $info
    name="${1#/}"
    status="${2:-unknown}"
    health="${3:-none}"
    code="${4:-1}"

    if [ "$status" = "running" ] && { [ "$health" = "healthy" ] || [ "$health" = "none" ]; }; then
      continue
    fi
    if [ "$status" = "exited" ] && [ "$code" = "0" ]; then
      continue
    fi

    all_ok=0
    echo "Đang chờ ${name}: status=${status} health=${health} exit=${code}" >&2
  done

  if [ "$all_ok" -eq 1 ]; then
    echo "Tất cả service đã sẵn sàng."
    exit 0
  fi

  if [ "$(date +%s)" -ge "$deadline" ]; then
    echo "Hết thời gian chờ healthcheck (${TIMEOUT} giây)." >&2
    $COMPOSE ps >&2 || true
    exit 1
  fi
  sleep "$INTERVAL"
done
