#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cp -n "$ROOT/docker/.env.example" "$ROOT/docker/.env" || true
"$ROOT/cmd/main" start
