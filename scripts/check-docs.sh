#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

fail=0
GREP_ARGS=(
  -RInF
  --exclude-dir=.git
  --exclude-dir=vendor
  --exclude-dir=node_modules
  --exclude-dir=dist
  --exclude-dir=data
  --exclude-dir=logs
  --exclude=CHANGELOG.md
  --exclude=check-docs.sh
)

scan() {
  local label="$1"
  local pattern="$2"
  local hits=""
  hits=$(grep "${GREP_ARGS[@]}" -- "$pattern" . || true)
  if [[ -n "$hits" ]]; then
    echo "[-] $label"
    echo "$hits" | sed 's/^/    /'
    fail=1
  else
    echo "[OK] $label"
  fi
}

require_file() {
  local path="$1"
  if [[ -f "$path" ]]; then
    echo "[OK] existe $path"
  else
    echo "[-] falta $path"
    fail=1
  fi
}

require_text() {
  local path="$1"
  local text="$2"
  if grep -qF -- "$text" "$path" 2>/dev/null; then
    echo "[OK] $path contiene '$text'"
  else
    echo "[-] $path no contiene '$text'"
    fail=1
  fi
}

echo "=== Doc consistency checks ==="

for f in \
  AGENTS.md \
  docs/HARNESS.md \
  docs/ESTADO_PROYECTO.md \
  docs/CHANGELOG.md \
  docs/TECHNICAL.md \
  docs/DECISIONES.md \
  docs/MANUAL_DESPLIEGUE_VM.md \
  docs/MANUAL_PRUEBAS_VMWARE.md \
  docs/chat/CONTEXT_PACK.md \
  docs/chat/PROMPTS.md; do
  require_file "$f"
done

scan "variable obsoleta SENTINEL_WS_ALLOWED_ORIGINS" "SENTINEL_WS_ALLOWED_ORIGINS"
scan "variable obsoleta VITE_API_TOKEN" "VITE_API_TOKEN"
scan "frontend antiguo localhost:3000" "localhost:3000"
scan "mapeo antiguo 3000:80" "3000:80"
scan "mapeo antiguo 8080:8080" "8080:8080"
scan "server_name localhost sin catch-all" "server_name localhost"

require_text ".env.example" "SENTINEL_ALLOWED_ORIGINS"
require_text ".env.example" "SENTINEL_BIND_IP"
require_text ".env.example" "SENTINEL_HTTPS_PORT"
require_text ".env.example" "SENTINEL_SYSLOG_BIND_IP"
if grep -qF -- "SENTINEL_WS_ALLOWED_ORIGINS" .env.example; then
  echo "[-] .env.example conserva SENTINEL_WS_ALLOWED_ORIGINS"
  fail=1
else
  echo "[OK] .env.example no conserva variables WS obsoletas"
fi

require_text "docker-compose.yml" "SENTINEL_ALLOWED_ORIGINS"
require_text "docker-compose.yml" "SENTINEL_HTTPS_PORT"
require_text "docker-compose.yml" "SENTINEL_SYSLOG_BIND_IP"
require_text "docker-compose.yml" "SENTINEL_API_TOKEN"

require_text "AGENTS.md" "docs/HARNESS.md"
require_text "AGENTS.md" "GET /api/stats/summary"
require_text "AGENTS.md" "GET /api/events/export"
require_text "docs/TECHNICAL.md" "SENTINEL_ALLOWED_ORIGINS"
require_text "docs/TECHNICAL.md" "GET /api/stats/summary"
require_text "docs/TECHNICAL.md" "GET /api/events/export"
require_text "docs/Manual_Visual_Sentinel_Analytics_EC.md" "4 vistas"
require_text "docs/Manual_Visual_Sentinel_Analytics_EC.md" "RAT"
require_text "docs/MANUAL_DESPLIEGUE_VM.md" "Ubuntu"
require_text "docs/MANUAL_DESPLIEGUE_VM.md" "Windows Server"
require_text "docs/MANUAL_DESPLIEGUE_VM.md" "WSL2"
require_text "docs/MANUAL_DESPLIEGUE_VM.md" "Hyper-V"

if [[ "$fail" -ne 0 ]]; then
  echo "=== Doc checks FAILED ==="
  exit 1
fi

echo "=== Doc checks PASSED ==="
