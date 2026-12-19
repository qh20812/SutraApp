#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

COMPOSE="${COMPOSE:-docker compose}"
mkdir -p backups
stamp="$(date +%Y%m%d-%H%M%S)"
out="backups/sutraapp-${stamp}.archive.gz"

$COMPOSE exec -T mongodb sh -c \
  'mongodump --username "$MONGO_INITDB_ROOT_USERNAME" --password "$MONGO_INITDB_ROOT_PASSWORD" --authenticationDatabase admin --archive --gzip' \
  > "$out"

echo "Đã sao lưu MongoDB vào ${out}"
