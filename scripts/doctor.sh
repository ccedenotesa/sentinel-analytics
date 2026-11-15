#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

PASS=0
WARN=0
FAIL=0

ok() {
  printf '  [OK] %s\n' "$*"
  PASS=$((PASS + 1))
}

warn() {
  printf '  [WARN] %s\n' "$*"
  WARN=$((WARN + 1))
}

fail() {
  printf '  [FAIL] %s\n' "$*"
  FAIL=$((FAIL + 1))
}

get_env() {
  local key="$1"
  if [[ -f .env ]]; then
    grep -E "^${key}=" .env | tail -n 1 | cut -d '=' -f2- || true
  fi
}

echo "=== Sentinel Analytics EC — deployment doctor ==="
echo "Host: $(uname -srm)"
if grep -qi microsoft /proc/version 2>/dev/null; then
  echo "Environment: WSL2 (Windows host)"
fi
echo

echo "--- Prerequisites ---"
for cmd in docker openssl curl make; do
  if command -v "$cmd" >/dev/null 2>&1; then
    ok "$cmd disponible"
  else
    fail "$cmd no está instalado"
  fi
done

if docker compose version >/dev/null 2>&1; then
  ok "docker compose disponible ($(docker compose version --short 2>/dev/null || echo 'unknown'))"
else
  fail "docker compose no está disponible"
fi

if docker info >/dev/null 2>&1; then
  ok "Docker daemon responde"
else
  fail "Docker daemon no responde (inicia Docker o revisa permisos del usuario)"
fi

for cmd in python3 go node npm; do
  if command -v "$cmd" >/dev/null 2>&1; then
    ok "$cmd disponible (desarrollo)"
  else
    warn "$cmd no está instalado (solo necesario para desarrollo/verificación)"
  fi
done

echo
echo "--- Configuration ---"
if [[ -f .env ]]; then
  ok ".env existe"
  MODE=$(stat -c '%a' .env 2>/dev/null || echo "unknown")
  if [[ "$MODE" == "600" ]]; then
    ok ".env tiene permisos 600"
  else
    fail ".env tiene permisos $MODE; ejecuta: chmod 600 .env"
  fi
else
  fail ".env no existe; ejecuta: make secrets"
fi

TOKEN=$(get_env SENTINEL_API_TOKEN)
if [[ ${#TOKEN} -ge 32 ]]; then
  ok "SENTINEL_API_TOKEN tiene longitud segura (${#TOKEN} caracteres)"
elif [[ -n "$TOKEN" ]]; then
  fail "SENTINEL_API_TOKEN es demasiado corto (${#TOKEN}); usa al menos 32 caracteres"
else
  fail "SENTINEL_API_TOKEN está vacío"
fi

BIND_IP=$(get_env SENTINEL_BIND_IP)
BIND_IP=${BIND_IP:-127.0.0.1}
HTTPS_PORT=$(get_env SENTINEL_HTTPS_PORT)
HTTPS_PORT=${HTTPS_PORT:-8443}
SYSLOG_BIND_IP=$(get_env SENTINEL_SYSLOG_BIND_IP)
SYSLOG_BIND_IP=${SYSLOG_BIND_IP:-127.0.0.1}
SYSLOG_PORT=$(get_env SENTINEL_SYSLOG_PORT)
SYSLOG_PORT=${SYSLOG_PORT:-514}
ORIGINS=$(get_env SENTINEL_ALLOWED_ORIGINS)
ORIGINS=${ORIGINS:-https://localhost:${HTTPS_PORT}}

RUN_UID=$(get_env SENTINEL_UID); RUN_UID=${RUN_UID:-1000}
RUN_GID=$(get_env SENTINEL_GID); RUN_GID=${RUN_GID:-1000}
if [[ "$RUN_UID" == "0" ]]; then
  fail "SENTINEL_UID=0 ejecuta el backend como root; usa el uid de tu usuario (id -u)"
elif [[ "$RUN_UID" != "$(id -u)" ]]; then
  warn "SENTINEL_UID=${RUN_UID} no coincide con tu uid ($(id -u)); define SENTINEL_UID/SENTINEL_GID en .env"
else
  ok "backend sin root como ${RUN_UID}:${RUN_GID}"
fi
for d in data:700 logs:750; do
  path=${d%%:*}; want=${d##*:}
  if [[ -d "$path" ]]; then
    mode=$(stat -c '%a' "$path")
    if [[ "$mode" == "$want" ]]; then
      ok "${path}/ tiene permisos ${want}"
    else
      fail "${path}/ tiene permisos ${mode}; ejecuta: make fix-perms"
    fi
  fi
done

if [[ "$BIND_IP" == "0.0.0.0" ]]; then
  warn "SENTINEL_BIND_IP=0.0.0.0 expone el dashboard en todas las interfaces; restringe firewall/VPN"
elif [[ "$BIND_IP" == "127.0.0.1" ]]; then
  ok "SENTINEL_BIND_IP=127.0.0.1 (solo local)"
else
  ok "SENTINEL_BIND_IP=${BIND_IP}"
fi

if [[ "$SYSLOG_BIND_IP" == "0.0.0.0" ]]; then
  warn "SENTINEL_SYSLOG_BIND_IP=0.0.0.0 expone syslog; limita a la interfaz y red de logs"
fi

if [[ "$HTTPS_PORT" =~ ^[0-9]+$ ]] && (( HTTPS_PORT > 0 && HTTPS_PORT < 65536 )); then
  ok "SENTINEL_HTTPS_PORT=${HTTPS_PORT}"
else
  fail "SENTINEL_HTTPS_PORT inválido: ${HTTPS_PORT}"
fi

if [[ "$SYSLOG_PORT" =~ ^[0-9]+$ ]] && (( SYSLOG_PORT > 0 && SYSLOG_PORT < 65536 )); then
  ok "SENTINEL_SYSLOG_PORT=${SYSLOG_PORT}"
else
  fail "SENTINEL_SYSLOG_PORT inválido: ${SYSLOG_PORT}"
fi

if [[ "$ORIGINS" == *"*"* ]]; then
  fail "SENTINEL_ALLOWED_ORIGINS no debe contener comodines"
else
  ok "SENTINEL_ALLOWED_ORIGINS=${ORIGINS}"
fi
IFS=',' read -r -a ORIGIN_LIST <<< "$ORIGINS"
for origin in "${ORIGIN_LIST[@]}"; do
  if [[ "$origin" == */ ]]; then
    fail "origen con barra final: ${origin} (debe ser scheme://host:puerto sin '/')"
  fi
done
if [[ "$BIND_IP" != "127.0.0.1" && "$ORIGINS" == *"localhost"* && "$ORIGINS" != *"${BIND_IP}"* ]]; then
  warn "el bind es remoto pero los orígenes solo mencionan localhost; agrega https://<IP>:${HTTPS_PORT}"
fi

if [[ -f config/.htpasswd && -f config/.admin_pass ]]; then
  ok "credenciales Basic Auth presentes"
  MODE=$(stat -c '%a' config/.admin_pass 2>/dev/null || echo "unknown")
  if [[ "$MODE" == "600" ]]; then
    ok "config/.admin_pass tiene permisos 600"
  else
    fail "config/.admin_pass tiene permisos $MODE; ejecuta: chmod 600 config/.admin_pass"
  fi
else
  fail "faltan config/.htpasswd o config/.admin_pass; ejecuta: make secrets"
fi

CERT=config/certs/cert.pem
KEY=config/certs/key.pem
if [[ -f "$CERT" && -f "$KEY" ]]; then
  ok "certificado TLS presente"
  SAN=$(openssl x509 -in "$CERT" -noout -ext subjectAltName 2>/dev/null || true)
  if [[ -z "$SAN" ]]; then
    fail "no se pudo leer el SAN del certificado"
  else
    ok "SAN del certificado: $(echo "$SAN" | tail -n 1 | xargs)"
    if [[ "$BIND_IP" != "127.0.0.1" && "$BIND_IP" != "localhost" ]]; then
      if echo "$SAN" | grep -qF "IP Address:${BIND_IP}"; then
        ok "el SAN incluye ${BIND_IP}"
      else
        fail "el SAN no incluye ${BIND_IP}; regenera con SENTINEL_TLS_HOSTS"
      fi
    fi
  fi
  MODE=$(stat -c '%a' "$KEY" 2>/dev/null || echo "unknown")
  if [[ "$MODE" == "600" ]]; then
    ok "key.pem tiene permisos 600"
  else
    warn "key.pem tiene permisos $MODE"
  fi
else
  fail "faltan config/certs/cert.pem o key.pem; ejecuta: make secrets"
fi

if [[ -f config/GeoLite2-City.mmdb || -f data/GeoLite2-City.mmdb ]]; then
  ok "GeoLite2-City.mmdb presente"
else
  warn "GeoLite2-City.mmdb no encontrado; el dashboard funcionará sin país/ciudad"
fi

if [[ -f config/syslog-ng.conf ]]; then
  ok "config/syslog-ng.conf presente"
else
  fail "falta config/syslog-ng.conf"
fi

echo
echo "--- Compose ---"
if COMPOSE_API_VERSION="${COMPOSE_API_VERSION:-1.51}" docker compose config -q 2>/tmp/sentinel-compose-doctor.err; then
  ok "docker compose config válido"
else
  fail "docker compose config inválido: $(tr '\n' ' ' </tmp/sentinel-compose-doctor.err)"
fi

if [[ -d data && -w data ]]; then
  ok "data/ escribible"
else
  warn "data/ no es escribible por el usuario actual"
fi
if [[ -d logs && -w logs ]]; then
  ok "logs/ escribible"
else
  warn "logs/ no es escribible por el usuario actual"
fi

echo
echo "--- Capacity ---"
DISK_AVAIL_KB=$(df -Pk "$ROOT_DIR" | awk 'NR==2 {print $4}')
if [[ -n "$DISK_AVAIL_KB" ]] && (( DISK_AVAIL_KB >= 5 * 1024 * 1024 )); then
  ok "espacio libre: $((DISK_AVAIL_KB / 1024 / 1024)) GB"
else
  fail "espacio libre insuficiente (<5 GB): $(( ${DISK_AVAIL_KB:-0} / 1024 / 1024 )) GB"
fi

MEM_TOTAL_KB=$(awk '/MemTotal/ {print $2}' /proc/meminfo 2>/dev/null || echo 0)
if (( MEM_TOTAL_KB >= 3 * 1024 * 1024 )); then
  ok "RAM total: $((MEM_TOTAL_KB / 1024 / 1024)) GB"
else
  warn "RAM total baja ($((MEM_TOTAL_KB / 1024 / 1024)) GB); se recomiendan 4 GB o más"
fi

if command -v timedatectl >/dev/null 2>&1; then
  SYNC=$(timedatectl show -p NTPSynchronized --value 2>/dev/null || true)
  if [[ "$SYNC" == "yes" ]]; then
    ok "reloj sincronizado por NTP"
  else
    warn "reloj no confirmado como sincronizado; revisa NTP (especial para Windows/WSL)"
  fi
else
  warn "timedatectl no disponible; no se pudo comprobar NTP"
fi

if command -v ufw >/dev/null 2>&1; then
  # "ufw status" exige root: sin sudo falla y antes se informaba "no activo" aunque lo
  # estuviera. Sin root se lee ENABLED de /etc/ufw/ufw.conf, que es legible por todos.
  if ufw status 2>/dev/null | grep -q "Status: active"; then
    ok "ufw activo"
  elif grep -qs '^ENABLED=yes' /etc/ufw/ufw.conf; then
    ok "ufw activo (según /etc/ufw/ufw.conf; ejecuta 'sudo ufw status verbose' para ver las reglas)"
  else
    warn "ufw no está activo"
  fi
elif command -v firewall-cmd >/dev/null 2>&1; then
  if firewall-cmd --state 2>/dev/null | grep -q running; then
    ok "firewalld activo"
  else
    warn "firewalld no está activo"
  fi
else
  warn "no se detectó ufw/firewalld; verifica el firewall del proveedor"
fi

if grep -qi microsoft /proc/version 2>/dev/null; then
  echo
  echo "--- WSL2 note ---"
  warn "para acceso desde LAN en WSL2 configura netsh portproxy y Windows Firewall; el IP de WSL cambia al reiniciar"
fi

echo
echo "=== Result: $PASS OK, $WARN warnings, $FAIL failures ==="
if (( FAIL > 0 )); then
  exit 1
fi
