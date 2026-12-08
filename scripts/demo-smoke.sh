#!/usr/bin/env bash
# Start the fixture demo on a spare port, call it once, and stop it.
set -euo pipefail
cd "$(dirname "$0")/.."
PORT="${DEMO_PORT:-18081}"
ADMIN="${DEMO_ADMIN_PORT:-19091}"
KEY=devkey
TENANT=11111111-1111-4111-8111-111111111111
TMP="$(mktemp -d)"
PID=""
cleanup() {
  if [ -n "$PID" ]; then
    kill "$PID" 2>/dev/null || true
    wait "$PID" 2>/dev/null || true
  fi
  rm -rf "$TMP"
}
trap cleanup EXIT

GEOCODE_ENV=dev AUTH_MODE=static SOURCES=fixture DATABASE_URL= \
ADDR="127.0.0.1:$PORT" ADMIN_ADDR="127.0.0.1:$ADMIN" \
AUTH_STATIC_KEYS="$KEY|$TENANT|Demo Tenant|geocode,normalize,corrections:write" \
go run ./cmd/geocoded >"$TMP/server.log" 2>&1 &
PID=$!

for _ in $(seq 1 80); do
  curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1 && break
  sleep 0.25
done
if ! curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1; then
  echo "demo did not start"
  tail -20 "$TMP/server.log"
  exit 1
fi

body="$(curl -sS -m 5 -X POST "http://127.0.0.1:$PORT/v1/geocode" \
  -H "X-API-Key: $KEY" -H 'Content-Type: application/json' \
  -d '{"address":"opp. first bank, allen avenue, ikeja, lagos"}')"

printf '%s' "$body" | grep -q '"precision"' || { echo "answer has no precision: $body"; exit 1; }
printf '%s' "$body" | grep -q '"data_version"' || { echo "answer has no data_version: $body"; exit 1; }

echo "demo: ok"
printf '%s\n' "$body" | head -c 300
echo
