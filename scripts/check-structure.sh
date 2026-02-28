#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"

required=(
  "$ROOT/manifest"
  "$ROOT/cmd/main"
  "$ROOT/config/privilege"
  "$ROOT/config/resource"
  "$ROOT/wizard/install.json"
  "$ROOT/wizard/config.json"
  "$ROOT/docker/docker-compose.yml"
  "$ROOT/app/Dockerfile"
  "$ROOT/app/go.mod"
  "$ROOT/app/cmd/server/main.go"
  "$ROOT/app/internal/config/config.go"
  "$ROOT/app/internal/httpapi/server.go"
)

missing=0
for f in "${required[@]}"; do
  if [[ ! -f "$f" ]]; then
    echo "missing: $f"
    missing=1
  fi
done

if [[ $missing -ne 0 ]]; then
  exit 1
fi

echo "structure check passed"
