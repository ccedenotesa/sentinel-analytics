#!/usr/bin/env bash
# Réplica 2 de la fase 1 con t1 tomado antes de la escritura.
K="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"  # carpeta scripts/kpi del repo
O=~/kpi_campaign_20261109
cd ~/Cibersecurity_Degree_Program/sentinel-analytics
mv "$O/ground_truth.csv" "$O/ground_truth_r1.csv"; mv "$O/alerts_fase1.jsonl" "$O/alerts_fase1_r1.jsonl"
echo "[*] Fase 1 réplica 2 $(date)" >> "$O/campaign.log"
python3 "$K/ws_client.py" "$O/alerts_fase1.jsonl" 300 > "$O/ws_fase1_r2.log" 2>&1 &
WS=$!
sleep 3
python3 "$K/driver.py" "$O/ground_truth.csv" > "$O/driver_r2.log" 2>&1
sleep 10
kill $WS; wait $WS 2>/dev/null
wc -l "$O/alerts_fase1.jsonl"; tail -n 1 "$O/driver_r2.log"
