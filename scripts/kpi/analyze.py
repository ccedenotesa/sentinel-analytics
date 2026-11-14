#!/usr/bin/env python3
"""Calcula los KPIs a partir de los datos crudos de la campaña."""
import csv, json, os, sqlite3, statistics as st, sys
from collections import defaultdict

O = os.path.expanduser("~/kpi_campaign_20261109")
NPROC = int(open(f"{O}/nproc.txt").read().strip())
R = {}

# ── Detección, FP y latencia ──
gt = list(csv.DictReader(open(f"{O}/ground_truth.csv", encoding="utf-8")))
alerts = [json.loads(l) for l in open(f"{O}/alerts_fase1.jsonl", encoding="utf-8")]
by_ip = defaultdict(list)
for a in alerts:
    by_ip[a["alert"].get("source_ip", "")].append(a)
gt_ips = {g["ip"] for g in gt}
VP = FN = FP = VN = 0
lat, per_scen, detail, extra = [], defaultdict(lambda: [0, 0]), [], []
for g in gt:
    al = by_ip.get(g["ip"], [])
    if g["clase"] == "malicioso":
        hit = [a for a in al if a["alert"]["rule_name"] == g["regla_esperada"]]
        per_scen[g["escenario"]][0] += 1
        if hit:
            VP += 1; per_scen[g["escenario"]][1] += 1
            l = hit[0]["t_recv"] - float(g["t_trigger"])
            lat.append(l)
            detail.append((g["episodio"], g["escenario"], g["ip"], "VP", round(l, 4)))
        else:
            FN += 1; detail.append((g["episodio"], g["escenario"], g["ip"], "FN", None))
        extra += [(g["ip"], a["alert"]["rule_name"]) for a in al if a["alert"]["rule_name"] != g["regla_esperada"]]
    else:
        if al:
            FP += 1; detail.append((g["episodio"], g["escenario"], g["ip"], "FP", [a["alert"]["rule_name"] for a in al]))
        else:
            VN += 1; detail.append((g["episodio"], g["escenario"], g["ip"], "VN", None))
orphan = [a["alert"]["rule_name"] + "@" + a["alert"].get("source_ip", "") for a in alerts if a["alert"].get("source_ip", "") not in gt_ips]

def pct(v, q):
    v = sorted(v); k = (len(v) - 1) * q; f = int(k); c = min(f + 1, len(v) - 1)
    return v[f] + (v[c] - v[f]) * (k - f)

R["deteccion"] = {"VP": VP, "FN": FN, "FP": FP, "VN": VN,
                  "tasa_deteccion_pct": round(100 * VP / (VP + FN), 2),
                  "tasa_fp_pct": round(100 * FP / (FP + VN), 2),
                  "por_escenario": {k: {"episodios": v[0], "detectados": v[1],
                                        "tasa_pct": round(100 * v[1] / v[0], 2)} for k, v in per_scen.items()},
                  "alertas_totales_fase1": len(alerts), "alertas_adicionales_en_maliciosos": extra,
                  "alertas_sin_episodio": orphan}
if lat:
    R["latencia_s"] = {"n": len(lat), "min": round(min(lat), 4), "media": round(st.mean(lat), 4),
                       "mediana": round(st.median(lat), 4), "p95": round(pct(lat, 0.95), 4),
                       "max": round(max(lat), 4)}
    lat_by = defaultdict(list)
    for d in detail:
        if d[3] == "VP": lat_by[d[1]].append(d[4])
    R["latencia_por_escenario_s"] = {k: {"n": len(v), "media": round(st.mean(v), 4), "max": round(max(v), 4)} for k, v in lat_by.items()}

# ── Recursos (pidstat -h) ──
def pid(path):
    rows, hdr = [], None
    for line in open(path):
        p = line.split()
        if not p: continue
        if p[0] == "#":
            hdr = p[1:]; continue
        if hdr and len(p) == len(hdr) and p[0][:1].isdigit():
            rows.append(dict(zip(hdr, p)))
    cpu = [float(r["%CPU"]) / NPROC for r in rows]
    rss = [float(r["RSS"]) / 1024 for r in rows]
    return {"muestras": len(rows), "cpu_media_pct": round(st.mean(cpu), 3), "cpu_p95_pct": round(pct(cpu, .95), 3),
            "cpu_max_pct": round(max(cpu), 3), "cpu_max_un_nucleo_pct": round(max(cpu) * NPROC, 2),
            "ram_media_mb": round(st.mean(rss), 2), "ram_max_mb": round(max(rss), 2)}

def dstats(path):
    agg = defaultdict(lambda: {"cpu": [], "mem": []})
    tot = defaultdict(lambda: [0.0, 0.0])
    for row in csv.reader(open(path)):
        if len(row) < 4: continue
        t, name, cpu, mem = row[0], row[1], float(row[2].rstrip("%")), row[3].split("/")[0].strip()
        val = float(mem[:-3]) * {"KiB": 1 / 1024, "MiB": 1, "GiB": 1024}[mem[-3:]] if mem[-3:] in ("KiB", "MiB", "GiB") else float(mem.rstrip("B")) / 1048576
        if not name.startswith("sentinel") and name != "rsyslog": continue
        agg[name]["cpu"].append(cpu / NPROC); agg[name]["mem"].append(val)
        tot[t][0] += cpu / NPROC; tot[t][1] += val
    out = {k: {"cpu_media_pct": round(st.mean(v["cpu"]), 3), "cpu_max_pct": round(max(v["cpu"]), 3),
               "ram_media_mib": round(st.mean(v["mem"]), 2), "ram_max_mib": round(max(v["mem"]), 2)} for k, v in agg.items()}
    if tot:
        c = [v[0] for v in tot.values()]; m = [v[1] for v in tot.values()]
        out["TOTAL_3_contenedores"] = {"cpu_media_pct": round(st.mean(c), 3), "cpu_max_pct": round(max(c), 3),
                                       "ram_media_mib": round(st.mean(m), 2), "ram_max_mib": round(max(m), 2)}
    return out

for fase in ("reposo", "carga"):
    R[f"pidstat_{fase}"] = pid(f"{O}/pidstat_{fase}.txt")
    if os.path.exists(f"{O}/docker_stats_{fase}.csv"):
        R[f"docker_{fase}"] = dstats(f"{O}/docker_stats_{fase}.csv")

# ── Completitud de la ingesta ──
lines = sum(1 for _ in open(os.path.expanduser("~/Cibersecurity_Degree_Program/sentinel-analytics/logs/auth.log")))
import shutil
src = os.path.expanduser("~/Cibersecurity_Degree_Program/sentinel-analytics/data/sentinel.db")
for suf in ("", "-wal", "-shm"):
    if os.path.exists(src + suf):
        shutil.copy(src + suf, f"/tmp/kpi_copy.db{suf}")
db = sqlite3.connect("/tmp/kpi_copy.db")
R["ingesta"] = {"lineas_escritas": lines, "eventos_en_sqlite": db.execute("select count(*) from security_events").fetchone()[0]}
R["ingesta"]["completitud_pct"] = round(100 * R["ingesta"]["eventos_en_sqlite"] / lines, 3)
R["ingesta"]["por_severidad"] = dict(db.execute("select severity,count(*) from security_events group by 1").fetchall())

json.dump(R, open(f"{O}/resultados.json", "w"), indent=2, ensure_ascii=False)
with open(f"{O}/detalle_episodios.csv", "w", newline="") as f:
    csv.writer(f).writerows([("episodio", "escenario", "ip", "resultado", "latencia_s_o_reglas")] + detail)
print(json.dumps(R, indent=2, ensure_ascii=False))
