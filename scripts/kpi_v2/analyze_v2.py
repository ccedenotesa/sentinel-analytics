#!/usr/bin/env python3
"""Cálculo de la campaña v2. Uso: analyze_v2.py <carpeta_de_la_campaña>
Lee ground_truth_r*.csv y alerts_fase1_r*.jsonl (mismo sufijo), y pidstat/docker stats si existen.
Escribe resultados_v2.json. La tasa de FP usa solo la clase 'legitimo'; 'legitimo_nocturno' se informa aparte."""
import csv, glob, json, os, statistics as st, sys
from collections import defaultdict
O = sys.argv[1]
def cp(x, n, a=0.05):
    try:
        from scipy.stats import beta
        lo = 0.0 if x == 0 else beta.ppf(a/2, x, n-x+1); hi = 1.0 if x == n else beta.ppf(1-a/2, x+1, n-x)
        return round(100*lo, 2), round(100*hi, 2)
    except ImportError:
        if x == n: return round(100*(a/2)**(1/n), 2), 100.0
        if x == 0: return 0.0, round(100*(1-(a/2)**(1/n)), 2)
        return None
R = {"replicas": {}}; tot = defaultdict(int); lat_all = []; esc = defaultdict(lambda: [0, 0]); noct = [0, 0]
for gtf in sorted(glob.glob(f"{O}/ground_truth_r*.csv")):
    suf = gtf.rsplit("_", 1)[1].replace(".csv", "")
    gt = list(csv.DictReader(open(gtf, encoding="utf-8")))
    alerts = [json.loads(l) for l in open(f"{O}/alerts_fase1_{suf}.jsonl", encoding="utf-8") if l.strip()]
    by_ip = defaultdict(list)
    for a in alerts: by_ip[a["alert"].get("source_ip", "")].append(a)
    c = defaultdict(int); fps = []; lat = []
    for g in gt:
        al = by_ip.get(g["ip"], [])
        if g["clase"] == "malicioso":
            esc[g["escenario"]][0] += 1
            hit = [a for a in al if a["alert"]["rule_name"] == g["regla_esperada"]]
            if hit:
                c["VP"] += 1; esc[g["escenario"]][1] += 1
                lat.append(hit[0]["t_recv"] - float(g["t_trigger"]))
            else: c["FN"] += 1
        elif g["clase"] == "legitimo":
            if al: c["FP"] += 1; fps.append((g["escenario"], g["ip"], [a["alert"]["rule_name"] for a in al]))
            else: c["VN"] += 1
        else:
            noct[0] += 1; noct[1] += 1 if al else 0
    huerfanas = [a["alert"]["rule_name"] + "@" + a["alert"].get("source_ip", "") for a in alerts if a["alert"].get("source_ip", "") not in {g["ip"] for g in gt}]
    R["replicas"][suf] = {**c, "falsos_positivos": fps, "alertas_sin_episodio": huerfanas,
                          "latencia_negativa": sum(1 for x in lat if x < 0)}
    for k, v in c.items(): tot[k] += v
    lat_all += [x for x in lat if x >= 0]
VP, FN, FP, VN = tot["VP"], tot["FN"], tot["FP"], tot["VN"]
R["total"] = {"VP": VP, "FN": FN, "FP": FP, "VN": VN,
              "deteccion_pct": round(100*VP/(VP+FN), 2), "ic95_deteccion": cp(VP, VP+FN),
              "fp_pct": round(100*FP/(FP+VN), 2), "ic95_fp": cp(FP, FP+VN),
              "por_escenario": {k: {"episodios": v[0], "detectados": v[1]} for k, v in esc.items()},
              "nocturnos_legitimos": {"episodios": noct[0], "con_alerta": noct[1],
                                      "nota": "off_hours_access alerta por diseño; se informa aparte"}}
if lat_all:
    s = sorted(lat_all); p95 = s[int(round(0.95*(len(s)-1)))]
    R["latencia_ms"] = {"n": len(s), "min": round(1000*s[0], 2), "media": round(1000*st.mean(s), 2),
                        "mediana": round(1000*st.median(s), 2), "p95": round(1000*p95, 2), "max": round(1000*s[-1], 2),
                        "menor_a_2s": sum(1 for x in s if x < 2.0)}
json.dump(R, open(f"{O}/resultados_v2.json", "w"), indent=2, ensure_ascii=False)
print(json.dumps(R["total"], indent=2, ensure_ascii=False)); print(json.dumps(R.get("latencia_ms"), ensure_ascii=False))
