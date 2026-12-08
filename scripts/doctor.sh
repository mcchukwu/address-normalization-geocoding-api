#!/usr/bin/env bash
# Check the tools and ports needed to run and verify the project.
set -u
fail=0
ok() { printf '  ok    %s\n' "$1"; }
bad() { printf '  FAIL  %s\n' "$1"; fail=1; }
warn() { printf '  warn  %s\n' "$1"; }

echo "tools"
for t in go docker; do
  if command -v "$t" >/dev/null 2>&1; then ok "$t"; else bad "$t is not installed"; fi
done

if command -v go >/dev/null 2>&1; then
  v="$(go env GOVERSION 2>/dev/null || go version | awk '{print $3}')"
  case "$v" in
    go1.27*|go1.28*|go1.29*) ok "Go $v" ;;
    *) bad "Go $v; go.mod wants 1.27 or newer" ;;
  esac
fi

if command -v docker >/dev/null 2>&1; then
  if docker compose version >/dev/null 2>&1; then ok "docker compose"; else bad "docker compose is not available"; fi
fi

if command -v node >/dev/null 2>&1; then
  ok "node (for OpenAPI lint and docs)"
else
  warn "node not found; make lint and make docs need it"
fi

echo "ports"
busy() { (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null && { exec 3>&-; return 0; } || return 1; }
for p in 8080 9090; do
  if busy "$p"; then warn "port $p is already in use"; else ok "port $p is free"; fi
done

echo
if [ "$fail" -ne 0 ]; then
  echo "doctor found problems"
  exit 1
fi
echo "doctor: ready"
