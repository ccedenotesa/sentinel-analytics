#!/usr/bin/env bash
# Deja data/ y logs/ con permisos restrictivos (contienen IPs y usuarios: LOPDP).
#   data/            700  dueño = SENTINEL_UID:SENTINEL_GID (usuario del backend)
#   data/*.db*       600
#   data/backups/    700, archivos 600
#   logs/            750  (rsyslog escribe como root; el backend lee como dueño)
# Si los archivos quedaron de root (versiones previas corrían el backend como
# 0:0), usa un contenedor efímero para hacer chown; no requiere sudo.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

get_env() {
  local key="$1"
  [[ -f .env ]] || return 0
  grep -E "^${key}=" .env | tail -n1 | cut -d= -f2- || true
}

UID_WANT="${SENTINEL_UID:-$(get_env SENTINEL_UID)}"
GID_WANT="${SENTINEL_GID:-$(get_env SENTINEL_GID)}"
UID_WANT="${UID_WANT:-1000}"
GID_WANT="${GID_WANT:-1000}"

mkdir -p data logs

needs_chown() {
  [[ -n "$(find data logs \( ! -uid "$UID_WANT" -o ! -gid "$GID_WANT" \) -print -quit 2>/dev/null)" ]]
}

if needs_chown; then
  if [[ "$(id -u)" == "0" ]]; then
    chown -R "${UID_WANT}:${GID_WANT}" data logs
  elif command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
    IMAGE="${SENTINEL_FIX_IMAGE:-debian:bookworm-slim}"
    if ! docker image inspect "$IMAGE" >/dev/null 2>&1; then
      IMAGE="sentinel-analytics-sentinel-backend:latest"
    fi
    echo "[fix-perms] archivos de otro dueño en data/ o logs/; chown con contenedor efímero ($IMAGE)"
    docker run --rm --network none --user 0:0 \
      -v "$ROOT_DIR/data:/fix/data" -v "$ROOT_DIR/logs:/fix/logs" \
      --entrypoint chown "$IMAGE" -R "${UID_WANT}:${GID_WANT}" /fix/data /fix/logs
  else
    echo "[fix-perms] [-] data/ o logs/ tienen archivos de otro dueño y no hay Docker disponible."
    echo "            Ejecuta: sudo chown -R ${UID_WANT}:${GID_WANT} data logs"
    exit 1
  fi
fi

chmod 700 data
chmod 750 logs
find data -type d -exec chmod 700 {} +
find data -type f -exec chmod 600 {} +
find logs -type f -exec chmod 640 {} +

echo "[fix-perms] data/=700 (archivos 600), logs/=750 (archivos 640), dueño ${UID_WANT}:${GID_WANT}"
