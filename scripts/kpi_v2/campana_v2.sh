#!/usr/bin/env bash
# Campaña v2 sobre la versión 2.1.0 (entorno A, WSL). Uso: bash campana_v2.sh
# Fase 1: dos réplicas de 130 episodios. Fase 2: reposo. Fase 3: carga (motor + 3 contenedores).
set -uo pipefail
K="$(cd "$(dirname "$0")" && pwd)"
REPO="$(cd "$K/../.." && pwd)"; KPI="$REPO/scripts/kpi"   # ws_client.py y load.py son los de la campaña del 9-nov
O=${OUT_DIR:-~/kpi_campaign_v210_$(date +%Y%m%d)}
mkdir -p "$O"
cd "$REPO"
export SENTINEL_ROOT="$REPO"
LOAD_RATE=${LOAD_RATE:-100}; PHASE_S=${PHASE_S:-600}
{ git describe --tags --always; git rev-parse HEAD; git status --short | head; } > "$O/version.txt"
PID=$(pgrep -x sentinel | head -n1); echo "[*] PID motor: $PID" | tee "$O/campaign.log"
nproc > "$O/nproc.txt"; docker compose ps > "$O/compose_ps.txt" 2>&1
dstats() { while :; do docker stats --no-stream --format '{{.Name}},{{.CPUPerc}},{{.MemUsage}}' | sed "s/^/$(date +%s),/" >> "$1"; sleep 5; done; }
for R in r1 r2; do
  echo "[*] Fase 1 $R $(date)" | tee -a "$O/campaign.log"
  docker compose restart sentinel-backend >/dev/null && sleep 15     # limpia enfriamientos
  python3 "$KPI/ws_client.py" "$O/alerts_fase1_$R.jsonl" 900 > "$O/ws_fase1_$R.log" 2>&1 & WS=$!
  sleep 3
  SEED=$([ $R = r1 ] && echo 1 || echo 2) python3 "$K/driver_v2.py" "$O/ground_truth_$R.csv" > "$O/driver_$R.log" 2>&1
  sleep 15; kill $WS 2>/dev/null; wait $WS 2>/dev/null
  tail -n1 "$O/driver_$R.log" | tee -a "$O/campaign.log"
  sleep 70   # deja vencer la ventana de 60 s entre réplicas
done
PID=$(pgrep -x sentinel | head -n1)
echo "[*] Fase 2 reposo $(date)" | tee -a "$O/campaign.log"
dstats "$O/docker_stats_reposo.csv" & DS=$!
pidstat -h -u -r -p "$PID" 1 "$PHASE_S" > "$O/pidstat_reposo.txt"; kill $DS 2>/dev/null
echo "[*] Fase 3 carga $(date)" | tee -a "$O/campaign.log"
python3 "$KPI/ws_client.py" "$O/alerts_fase3.jsonl" $((PHASE_S + 20)) > "$O/ws_fase3.log" 2>&1 & WS=$!
dstats "$O/docker_stats_carga.csv" & DS=$!
sleep 2; python3 "$KPI/load.py" "$LOAD_RATE" "$PHASE_S" > "$O/load.log" 2>&1 & LP=$!
pidstat -h -u -r -p "$PID" 1 "$PHASE_S" > "$O/pidstat_carga.txt"
wait $LP; kill $DS 2>/dev/null; sleep 10; kill $WS 2>/dev/null; wait $WS 2>/dev/null
python3 "$K/analyze_v2.py" "$O" | tee -a "$O/campaign.log"
echo "[✔] Campaña v2 terminada: $O" | tee -a "$O/campaign.log"
