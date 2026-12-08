#!/usr/bin/env bash
# Start the local production stack: PostGIS, the API, Prometheus and Grafana.
# It uses deploy/compose.prod.yaml and the local override. The first run creates
# deploy/.env.prod with random secrets.
set -euo pipefail
cd "$(dirname "$0")/.."

env_file=deploy/.env.prod
put() {
  if grep -q "^$1=" "$env_file"; then
    sed -i "s|^$1=.*|$1=$2|" "$env_file"
  else
    echo "$1=$2" >>"$env_file"
  fi
}
if [ ! -f "$env_file" ]; then
  cp deploy/.env.prod.example "$env_file"
  put DOMAIN localhost
  put ACME_EMAIL dev@localhost
  put POSTGRES_PASSWORD "$(openssl rand -hex 32)"
  put POSTGRES_PORT 55432
  put APP_DB_PASSWORD "$(openssl rand -hex 32)"
  put HASH_KEY "$(openssl rand -hex 32)"
  put GRAFANA_ADMIN_PASSWORD "$(openssl rand -hex 32)"
  echo "created $env_file with fresh local secrets"
fi
put POSTGRES_PORT 55432
put PROMETHEUS_TAG "${PROMETHEUS_TAG:-v3.16.0}"
put GRAFANA_TAG "${GRAFANA_TAG:-13.0.2}"
put VERSION "$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
put COMMIT "$(git rev-parse --short HEAD 2>/dev/null || true)"
put BUILT "$(date -u +%Y-%m-%dT%H:%M:%SZ)"

set -a
. "$env_file"
set +a

compose=(docker compose -f deploy/compose.prod.yaml -f deploy/compose.prod.local.yaml --env-file "$env_file")

"${compose[@]}" up -d db
"${compose[@]}" run --rm migrate
"${compose[@]}" exec -T \
  -e PGHOST=127.0.0.1 \
  -e PGUSER="$POSTGRES_USER" \
  -e PGPASSWORD="$POSTGRES_PASSWORD" \
  -e PGDATABASE="$POSTGRES_DB" \
  -e APP_DB_PASSWORD="$APP_DB_PASSWORD" \
  db bash /deploy/creat-app-role.sh
"${compose[@]}" up -d --build api prometheus grafana

for _ in $(seq 1 60); do
  curl -sf http://127.0.0.1:8080/healthz >/dev/null 2>&1 && break
  sleep 1
done
if ! curl -sf http://127.0.0.1:8080/healthz >/dev/null 2>&1; then
  echo "the API did not become healthy; recent logs:"
  "${compose[@]}" logs api --tail 30
  exit 1
fi

key="$("${compose[@]}" run --rm keys create \
  -tenant-name "Local demo" -name local \
  -scopes geocode,normalize,corrections:write 2>/dev/null \
  | grep -o 'gk_[0-9a-f]\{8\}_[0-9a-f]\{64\}' | head -1 || true)"

cat <<EOF

  API       http://127.0.0.1:8080
  metrics   http://127.0.0.1:9090/metrics
  Prometheus http://127.0.0.1:9091
  Grafana   http://127.0.0.1:3000   (admin / $GRAFANA_ADMIN_PASSWORD)
  key       ${key:-<create one with: docker compose ... run --rm keys create ...>}

  try       API_KEY=${key:-<key>} scripts/try.sh "opp. first bank, allen avenue, ikeja, lagos"
  stop      docker compose -f deploy/compose.prod.yaml -f deploy/compose.prod.local.yaml --env-file $env_file down

EOF
