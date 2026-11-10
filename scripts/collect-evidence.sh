#!/usr/bin/env bash
# Recoge evidencias de una corrida de pruebas en la VM Sentinel (Capítulo III).
#
# Uso:
#   bash scripts/collect-evidence.sh <etiqueta> [--since 2026-11-10T14:00:00-05:00] [--smoke]
#
#   <etiqueta>  nombre corto de la corrida, p. ej. P4-r1 (caso P4, repetición 1)
#   --since     inicio de la ventana (ISO 8601; por defecto, hace 30 minutos)
#   --smoke     también ejecuta make smoke (tarda ~1 min por la espera del rate limit)
#
# Salida: evidence/<fecha>-<etiqueta>/ (no versionado, modo 700). Los secretos
# (.env, Basic Auth) se reemplazan por [REDACTED] antes de guardar.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

LABEL="${1:-}"
if [[ -z "$LABEL" || "$LABEL" == -* ]]; then
  echo "Uso: $0 <etiqueta> [--since ISO8601] [--smoke]" >&2
  exit 2
fi
shift
if [[ ! "$LABEL" =~ ^[A-Za-z0-9._-]+$ ]]; then
  echo "[-] etiqueta inválida: usa letras, números, punto, guion o guion bajo" >&2
  exit 2
fi

SINCE="$(date -Is -d '-30 min')"
RUN_SMOKE=false
while [[ $# -gt 0 ]]; do
  case "$1" in
    --since) SINCE="$(date -Is -d "$2")"; shift 2 ;;
    --smoke) RUN_SMOKE=true; shift ;;
    *) echo "[-] opción desconocida: $1" >&2; exit 2 ;;
  esac
done

COMPOSE=(env COMPOSE_API_VERSION="${COMPOSE_API_VERSION:-1.51}" docker compose)
OUT="evidence/$(date +%Y%m%d-%H%M%S)-${LABEL}"
umask 077
mkdir -p "$OUT"
chmod 700 evidence "$OUT"

echo "[evidence] carpeta: $OUT (desde $SINCE)"

{
  echo "etiqueta: $LABEL"
  echo "generado: $(date -Is)"
  echo "ventana_desde: $SINCE"
  echo "host: $(hostname)"
  echo "kernel: $(uname -r)"
  echo "git: $(git rev-parse --short HEAD 2>/dev/null || echo 'sin git')$(git diff --quiet 2>/dev/null || echo ' (con cambios locales)')"
  echo "docker: $(docker version --format '{{.Server.Version}}' 2>/dev/null || echo '?')"
  echo "timedatectl:"
  timedatectl 2>/dev/null | sed 's/^/  /' || echo "  (no disponible)"
} > "$OUT/meta.txt"

"${COMPOSE[@]}" ps > "$OUT/compose-ps.txt" 2>&1 || true
"${COMPOSE[@]}" images > "$OUT/compose-images.txt" 2>&1 || true
docker stats --no-stream --format 'table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.MemPerc}}\t{{.NetIO}}\t{{.BlockIO}}' \
  > "$OUT/docker-stats.txt" 2>&1 || true
bash scripts/doctor.sh > "$OUT/doctor.txt" 2>&1 || true

# Alertas emitidas por el motor (solo quedan en los logs del backend).
docker logs --timestamps --since "$SINCE" sentinel-backend 2>&1 \
  | grep -F '[alert]' | grep -v 'subscriber' > "$OUT/alerts.log" || true
docker logs --timestamps --since "$SINCE" sentinel-backend > "$OUT/backend.log" 2>&1 || true
docker logs --timestamps --since "$SINCE" rsyslog > "$OUT/rsyslog.log" 2>&1 || true

# Eventos de la ventana y resúmenes, leídos en modo solo lectura.
python3 -I - "$ROOT_DIR/data/sentinel.db" "$SINCE" "$OUT" <<'PY'
import csv, datetime, sqlite3, sys
db_path, since, out = sys.argv[1], sys.argv[2], sys.argv[3]
since_utc = datetime.datetime.fromisoformat(since).astimezone(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
con = sqlite3.connect(f"file:{db_path}?mode=ro", uri=True)
cols = [r[1] for r in con.execute("PRAGMA table_info(security_events)")]
want = [c for c in ("timestamp", "ip_origin", "username", "result", "event_type", "severity",
                    "dst_port", "protocol", "raw_line") if c in cols]
rows = con.execute(f"SELECT {', '.join(want)} FROM security_events WHERE timestamp >= ? ORDER BY timestamp, id",
                   (since_utc,)).fetchall()
with open(f"{out}/events.csv", "w", newline="", encoding="utf-8") as f:
    w = csv.writer(f)
    w.writerow(want)
    w.writerows(rows)
with open(f"{out}/summary.txt", "w", encoding="utf-8") as f:
    f.write(f"eventos desde {since} ({since_utc}): {len(rows)}\n")
    f.write(f"eventos totales en la DB: {con.execute('SELECT COUNT(*) FROM security_events').fetchone()[0]}\n")
    for col in ("event_type", "result", "severity"):
        if col not in cols:
            continue
        f.write(f"\npor {col}:\n")
        for k, n in con.execute(f"SELECT {col}, COUNT(*) FROM security_events WHERE timestamp >= ? GROUP BY 1 ORDER BY 2 DESC", (since_utc,)):
            f.write(f"  {k}: {n}\n")
    f.write("\ningest_offsets:\n")
    for r in con.execute("SELECT source_file, inode, byte_offset, updated_at FROM ingest_offsets"):
        f.write(f"  {r}\n")
print(f"[evidence] {len(rows)} eventos en la ventana")
PY

if $RUN_SMOKE; then
  bash scripts/smoke.sh > "$OUT/smoke.txt" 2>&1 || echo "[evidence] smoke falló; ver $OUT/smoke.txt"
fi

# Redacción de secretos: token de API y contraseña Basic Auth.
redact() {
  local secret="$1"
  [[ -n "$secret" ]] || return 0
  local f
  while IFS= read -r -d '' f; do
    if grep -qF -- "$secret" "$f"; then
      python3 -I - "$f" "$secret" <<'PY'
import sys
path, secret = sys.argv[1], sys.argv[2]
data = open(path, encoding="utf-8", errors="replace").read()
open(path, "w", encoding="utf-8").write(data.replace(secret, "[REDACTED]"))
PY
    fi
  done < <(find "$OUT" -type f -print0)
}
if [[ -f .env ]]; then
  redact "$(grep -E '^SENTINEL_API_TOKEN=' .env | cut -d= -f2- || true)"
fi
if [[ -f config/.admin_pass ]]; then
  redact "$(cat config/.admin_pass)"
fi

echo "[evidence] listo:"
ls -1 "$OUT" | sed 's/^/  /'
echo "[evidence] alertas en la ventana: $(wc -l < "$OUT/alerts.log")"
