#!/usr/bin/env bash
# Prove a backup restores into a scratch database. It never touches the live one.
set -euo pipefail
cd "$(dirname "$0")/.."

env_file=deploy/.env.prod
[ -f "$env_file" ] || { echo "run make prod-demo first"; exit 2; }

set -a
. "$env_file"
set +a

compose=(docker compose -f deploy/compose.prod.yaml -f deploy/compose.prod.local.yaml --env-file "$env_file")
backup="$(mktemp)"
scratch="geocode_restore_$$"

cleanup() {
  "${compose[@]}" exec -T db dropdb -U "$POSTGRES_USER" --if-exists "$scratch" >/dev/null 2>&1 || true
  rm -f "$backup"
}
trap cleanup EXIT

scripts/backup.sh "$backup" >/dev/null
"${compose[@]}" exec -T db createdb -U "$POSTGRES_USER" "$scratch"
"${compose[@]}" exec -T db pg_restore -U "$POSTGRES_USER" -d "$scratch" --no-owner --no-privileges <"$backup"

counts="$("${compose[@]}" exec -T db psql -U "$POSTGRES_USER" -d "$scratch" -At -F ' ' -c "
  SELECT 'tenants', count(*) FROM app.tenants
  UNION ALL SELECT 'keys', count(*) FROM app.api_keys
  UNION ALL SELECT 'features', count(*) FROM gaz.features
  UNION ALL SELECT 'requests', count(*) FROM app.requests
  ORDER BY 1")"

echo "restored into $scratch:"
printf '%s\n' "$counts" | sed 's/^/  /'
echo "restore drill: ok"
