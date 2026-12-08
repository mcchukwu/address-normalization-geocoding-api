#!/usr/bin/env bash
# Check the OpenAPI contract and the generated documentation and examples.
set -euo pipefail
cd "$(dirname "$0")/.."

npx -y @redocly/cli@latest lint openapi/openapi.yaml

tmp="$(mktemp)"
trap 'rm -f "$tmp" "$tmp.examples"' EXIT
npx -y @redocly/cli@latest build-docs openapi/openapi.yaml -o "$tmp"

if ! diff -q docs/index.html "$tmp" >/dev/null 2>&1; then
  echo "docs/index.html is stale; run make docs and commit the result"
  diff -u docs/index.html "$tmp" | head -40 || true
  exit 1
fi

scripts/examples.sh "$tmp.examples" >/dev/null
if ! diff -q docs/EXAMPLES.md "$tmp.examples" >/dev/null 2>&1; then
  echo "docs/EXAMPLES.md is stale; run scripts/examples.sh and commit the result"
  diff -u docs/EXAMPLES.md "$tmp.examples" | head -40 || true
  exit 1
fi

echo "docs: ok"
