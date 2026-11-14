#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

step() {
  printf '\n=== %s ===\n' "$1"
}

require() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "[-] falta el comando requerido: $1"
    exit 1
  fi
}

require go
require npm
require docker
require python3

export CGO_ENABLED=1

GO_PACKAGES="./cmd/... ./internal/..."

step "Go tests"
go test $GO_PACKAGES -count=1

step "Lab report tests"
python3 scripts/test_lab_report.py

step "Go vet"
go vet $GO_PACKAGES

step "Frontend dependencies"
cd frontend
if [[ ! -d node_modules ]]; then
  npm ci
fi

step "Frontend typecheck/build"
npm run build

step "Frontend lint"
npm run lint

step "Compose configuration"
cd "$ROOT_DIR"
COMPOSE_API_VERSION="${COMPOSE_API_VERSION:-1.51}" docker compose config -q

step "Documentation consistency"
bash scripts/check-docs.sh

step "Secret and bundle checks"
bash scripts/check-secrets.sh

echo
echo "=== verify PASSED ==="
