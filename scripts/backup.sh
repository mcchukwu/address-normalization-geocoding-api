#!/usr/bin/env bash
# Dump the local production database to a file.
#   scripts/backup.sh [file]
set -euo pipefail
cd "$(dirname "$0")/.."

env_file=deploy/.env.prod
[ -f "$env_file" ] || { echo "run make prod-demo first"; exit 2; }

set -a
. "$env_file"
set +a

out="${1:-/tmp/geocode-$(date -u +%Y%m%dT%H%M%SZ).dump}"
mkdir -p "$(dirname "$out")"
docker compose -f deploy/compose.prod.yaml -f deploy/compose.prod.local.yaml --env-file "$env_file" \
  exec -T db pg_dump -U "$POSTGRES_USER" -Fc "$POSTGRES_DB" >"$out"
echo "backup: $out"
