#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

fail=0
warn=0
BUNDLE_DIR="${ROOT_DIR}/dist/chat-context"

echo "=== Secret and context-bundle checks ==="

check_mode() {
  local path="$1"
  local expected="$2"
  if [[ ! -e "$path" ]]; then
    return
  fi
  local mode
  mode=$(stat -c '%a' "$path" 2>/dev/null || echo "unknown")
  if [[ "$mode" == "$expected" ]]; then
    echo "[OK] permisos $path = $mode"
  else
    echo "[-] permisos $path = $mode (esperado $expected)"
    fail=1
  fi
}

check_mode ".env" "600"
# Datos personales (IP, usuario): solo el dueño. Ver scripts/fix-perms.sh
check_mode "data" "700"
check_mode "logs" "750"
for db_file in data/*.db data/*.db-wal data/*.db-shm; do
  check_mode "$db_file" "600"
done
check_mode "config/.admin_pass" "600"
# nginx worker (uid/gid 101) must read the bcrypt file. 640 when the host can
# chgrp to gid 101 (recommended); 644 fallback when running unprivileged.
# Ausente (checkout limpio o CI, antes de `make secrets`): nada que validar.
HTPASSWD_MODE=$(stat -c '%a' config/.htpasswd 2>/dev/null || echo missing)
if [[ "$HTPASSWD_MODE" == "missing" ]]; then
  :
elif [[ "$HTPASSWD_MODE" == "640" ]]; then
  echo "[OK] permisos config/.htpasswd = 640 (nginx gid 101)"
elif [[ "$HTPASSWD_MODE" == "644" ]]; then
  echo "[OK] permisos config/.htpasswd = 644 (bcrypt; nginx puede leer)"
else
  echo "[-] permisos config/.htpasswd = $HTPASSWD_MODE (esperado 640 o 644)"
  fail=1
fi
check_mode "config/certs/key.pem" "600"

scan_token() {
  local token="$1"
  if [[ -z "$token" ]]; then
    echo "[i] .env no contiene SENTINEL_API_TOKEN; se omite escaneo de token"
    return
  fi
  local hits
  hits=$(grep -RIlF \
    --exclude=.env \
    --exclude-dir=.git \
    --exclude-dir=vendor \
    --exclude-dir=node_modules \
    --exclude-dir=data \
    --exclude-dir=logs \
    --exclude-dir=certs \
    --exclude=.admin_pass \
    --exclude=.htpasswd \
    -- "$token" . 2>/dev/null || true)
  if [[ -n "$hits" ]]; then
    echo "[-] SENTINEL_API_TOKEN filtrado en:"
    echo "$hits" | sed 's/^/    /'
    fail=1
  else
    echo "[OK] SENTINEL_API_TOKEN no aparece fuera de .env"
  fi
}

scan_admin_pass() {
  local pass=""
  if [[ -f "config/.admin_pass" ]]; then
    pass=$(cat "config/.admin_pass")
  fi
  if [[ -z "$pass" ]]; then
    return
  fi
  local hits
  hits=$(grep -RIlF \
    --exclude=.env \
    --exclude-dir=.git \
    --exclude-dir=vendor \
    --exclude-dir=node_modules \
    --exclude-dir=data \
    --exclude-dir=logs \
    --exclude-dir=certs \
    --exclude=.admin_pass \
    --exclude=.htpasswd \
    -- "$pass" . 2>/dev/null || true)
  if [[ -n "$hits" ]]; then
    echo "[-] contraseña Basic Auth filtrada en:"
    echo "$hits" | sed 's/^/    /'
    fail=1
  else
    echo "[OK] contraseña Basic Auth no aparece fuera de config/.admin_pass"
  fi
}

if [[ -f ".env" ]]; then
  TOKEN=$(grep -E '^SENTINEL_API_TOKEN=' .env | cut -d '=' -f2- || true)
  scan_token "$TOKEN"
else
  echo "[!] .env no existe; ejecuta 'make secrets' antes de desplegar"
  warn=1
fi
scan_admin_pass

if [[ -d "$BUNDLE_DIR" ]]; then
  forbidden=$(find "$BUNDLE_DIR" -type f \( \
    -name '.env' -o \
    -name '.admin_pass' -o \
    -name '.htpasswd' -o \
    -name '*.pem' -o \
    -name '*.key' -o \
    -name '*.db' -o \
    -name '*.db-wal' -o \
    -name '*.db-shm' -o \
    -name '*.log' \
  \) -print)
  if [[ -n "$forbidden" ]]; then
    echo "[-] archivos prohibidos dentro de dist/chat-context:"
    echo "$forbidden" | sed 's/^/    /'
    fail=1
  else
    echo "[OK] dist/chat-context no contiene secretos, DB ni logs"
  fi
else
  echo "[i] dist/chat-context no existe todavía; ejecuta 'make context'"
fi

if [[ -f "frontend/dist/index.html" ]]; then
  if [[ -n "${TOKEN:-}" ]] && grep -RIlF -- "$TOKEN" frontend/dist >/dev/null 2>&1; then
    echo "[-] SENTINEL_API_TOKEN encontrado en frontend/dist"
    fail=1
  else
    echo "[OK] frontend/dist no contiene SENTINEL_API_TOKEN"
  fi
fi

if [[ "$fail" -ne 0 ]]; then
  echo "=== Secret checks FAILED ==="
  exit 1
fi

echo "=== Secret checks PASSED (warnings: $warn) ==="
