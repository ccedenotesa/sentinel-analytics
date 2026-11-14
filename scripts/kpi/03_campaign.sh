#!/usr/bin/env bash
# Campaña de medición de KPIs de Sentinel Analytics EC.
# Fase 1: detección/FP/latencia (70 episodios). Fase 2: reposo 10 min. Fase 3: carga 10 min.
set -uo pipefail
K="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"  # carpeta scripts/kpi del repo
O=~/kpi_campaign_20261109
mkdir -p "$O"
cd ~/Cibersecurity_Degree_Program/sentinel-analytics
export COMPOSE_API_VERSION=1.51
LOAD_RATE=${LOAD_RATE:-100}
PHASE_S=${PHASE_S:-600}

PID=$(pgrep -x sentinel | head -n1)
echo "[*] PID sentinel: $PID" | tee "$O/campaign.log"
nproc > "$O/nproc.txt"
docker compose ps > "$O/compose_ps.txt" 2>&1
docker inspect sentinel-backend --format '{{.Config.Image}} {{.State.StartedAt}}' >> "$O/compose_ps.txt"

dstats() { # muestreo de docker stats cada 5 s
  while :; do
    docker stats --no-stream --format '{{.Name}},{{.CPUPerc}},{{.MemUsage}}' | sed "s/^/$(date +%s),/" >> "$1"
    sleep 5
  done
}

# ── Fase 1: detección, falsos positivos y latencia ──
echo "[*] Fase 1: episodios $(date)" | tee -a "$O/campaign.log"
python3 "$K/ws_client.py" "$O/alerts_fase1.jsonl" 420 > "$O/ws_fase1.log" 2>&1 &
WS=$!
sleep 3
python3 "$K/driver.py" "$O/ground_truth.csv" > "$O/driver.log" 2>&1
sleep 15
kill $WS 2>/dev/null; wait $WS 2>/dev/null
cat "$O/ws_fase1.log" | tee -a "$O/campaign.log"

# ── Fase 2: reposo ──
echo "[*] Fase 2: reposo ${PHASE_S}s $(date)" | tee -a "$O/campaign.log"
dstats "$O/docker_stats_reposo.csv" & DS=$!
pidstat -h -u -r -p "$PID" 1 "$PHASE_S" > "$O/pidstat_reposo.txt"
kill $DS 2>/dev/null

# ── Fase 3: carga ──
echo "[*] Fase 3: carga ${LOAD_RATE} ev/s durante ${PHASE_S}s $(date)" | tee -a "$O/campaign.log"
python3 "$K/ws_client.py" "$O/alerts_fase3.jsonl" $((PHASE_S + 20)) > "$O/ws_fase3.log" 2>&1 &
WS=$!
dstats "$O/docker_stats_carga.csv" & DS=$!
sleep 2
python3 "$K/load.py" "$LOAD_RATE" "$PHASE_S" > "$O/load.log" 2>&1 &
LP=$!
pidstat -h -u -r -p "$PID" 1 "$PHASE_S" > "$O/pidstat_carga.txt"
wait $LP
kill $DS 2>/dev/null
sleep 10
kill $WS 2>/dev/null; wait $WS 2>/dev/null
cat "$O/load.log" "$O/ws_fase3.log" | tee -a "$O/campaign.log"
wc -l logs/auth.log | tee -a "$O/campaign.log"
echo "[✔] Campaña finalizada $(date)" | tee -a "$O/campaign.log"
