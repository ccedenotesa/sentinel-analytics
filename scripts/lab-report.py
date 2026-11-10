#!/usr/bin/env python3
"""Calcula resultados de las pruebas de laboratorio para el Capítulo III.

Cruza las ventanas de tiempo registradas en Kali (lab-cases.csv, generado por
lab/kali/run-case.sh) con las alertas del backend y los eventos de la DB.

Uso (en la VM Sentinel, desde la raíz del proyecto):
    python3 scripts/lab-report.py lab-cases.csv [--grace 60] [--alerts alerts.log]

Por cada caso y repetición reporta:
  detectado      si apareció la alerta esperada (regla + IP del atacante) en la ventana
  latencia_s     segundos desde el inicio del ataque hasta esa primera alerta
  eventos        eventos almacenados desde la IP del atacante en la ventana
  alertas        total de alertas en la ventana
  falsos_pos     alertas de reglas no relacionadas con el caso

Salida: tabla en pantalla y evidence/lab-report-<fecha>.csv. Requiere que los
relojes de Kali y Sentinel estén sincronizados (NTP).
"""

import argparse
import csv
import datetime as dt
import os
import re
import sqlite3
import statistics
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DB_PATH = os.path.join(ROOT, "data", "sentinel.db")

# Alertas que acompañan legítimamente a cada caso (no cuentan como falsos positivos).
RELATED = {
    "brute_force": {"brute_force", "invalid_user"},  # Hydra prueba usuarios inexistentes
    "invalid_user": {"invalid_user", "brute_force"},
    "off_hours_access": {"off_hours_access"},
    "port_scan": {"port_scan"},
    "": set(),
}
# Reglas cuya alerta lleva la IP de origen en el mensaje.
RULES_WITH_IP = {"brute_force", "invalid_user", "port_scan"}

ALERT_RE = re.compile(r"^(\S+)\s.*\[alert\] (\w+): (.*)$")
IPV4_RE = re.compile(r"\b(\d{1,3}(?:\.\d{1,3}){3})\b")


def parse_ts(value):
    """RFC3339 con nanosegundos de `docker logs --timestamps` o ISO de `date -Is`."""
    value = value.strip().replace("Z", "+00:00")
    m = re.match(r"^(.*T\d\d:\d\d:\d\d)(\.\d+)?(.*)$", value)
    if m:
        frac = (m.group(2) or "")[:7]  # microsegundos como máximo
        value = m.group(1) + frac + m.group(3)
    return dt.datetime.fromisoformat(value).astimezone(dt.timezone.utc)


def load_alerts(path, since):
    if path:
        with open(path, encoding="utf-8", errors="replace") as f:
            lines = f.read().splitlines()
    else:
        cmd = ["docker", "logs", "--timestamps", "--since", since.isoformat(), "sentinel-backend"]
        res = subprocess.run(cmd, capture_output=True, text=True, check=False)
        if res.returncode != 0:
            sys.exit(f"[-] no se pudieron leer los logs del backend: {res.stderr.strip()}")
        lines = (res.stdout + res.stderr).splitlines()

    alerts = []
    for line in lines:
        m = ALERT_RE.match(line)
        if not m or m.group(2) == "subscriber":
            continue
        ts, rule, msg = m.groups()
        ip = IPV4_RE.search(msg)
        alerts.append({"ts": parse_ts(ts), "rule": rule, "ip": ip.group(1) if ip else "", "msg": msg})
    return alerts


def count_events(con, ip, start, end):
    if not ip:
        return 0
    fmt = "%Y-%m-%dT%H:%M:%SZ"
    return con.execute(
        "SELECT COUNT(*) FROM security_events WHERE ip_origin = ? AND timestamp >= ? AND timestamp <= ?",
        (ip, start.strftime(fmt), end.strftime(fmt)),
    ).fetchone()[0]


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("cases", help="lab-cases.csv copiado desde Kali")
    ap.add_argument("--grace", type=int, default=60,
                    help="segundos tras el fin del ataque en los que aún se acepta la alerta (def. 60)")
    ap.add_argument("--alerts", help="leer alertas de un archivo (p. ej. evidence/.../alerts.log) en vez de docker logs")
    ap.add_argument("--db", default=DB_PATH, help="ruta de la base SQLite (def. data/sentinel.db)")
    args = ap.parse_args()

    with open(args.cases, newline="", encoding="utf-8") as f:
        cases = list(csv.DictReader(f))
    if not cases:
        sys.exit("[-] lab-cases.csv está vacío")

    for c in cases:
        c["start_dt"] = parse_ts(c["start"])
        c["end_dt"] = parse_ts(c["end"]) + dt.timedelta(seconds=args.grace)
    since = min(c["start_dt"] for c in cases) - dt.timedelta(minutes=1)

    alerts = load_alerts(args.alerts, since)
    con = sqlite3.connect(f"file:{args.db}?mode=ro", uri=True)

    rows = []
    for c in cases:
        expected = c.get("expected_rule", "")
        window = [a for a in alerts if c["start_dt"] <= a["ts"] <= c["end_dt"]]
        hits = [a for a in window if a["rule"] == expected
                and (expected not in RULES_WITH_IP or a["ip"] == c["attacker_ip"])]
        allowed = RELATED.get(expected, {expected})
        fps = [a for a in window if a["rule"] not in allowed]
        first = min(hits, key=lambda a: a["ts"]) if hits else None
        if expected:
            detected = "si" if first else "no"
        else:
            detected = "n/a"
        rows.append({
            "caso": c["case"],
            "rep": c["rep"],
            "esperado": expected or "(ninguna)",
            "detectado": detected,
            "latencia_s": f"{(first['ts'] - c['start_dt']).total_seconds():.1f}" if first else "",
            "eventos": count_events(con, c["attacker_ip"], c["start_dt"], c["end_dt"]),
            "alertas": len(window),
            "falsos_pos": len(fps),
            "inicio": c["start"],
            "fin": c["end"],
            "tool_rc": c.get("tool_rc", ""),
        })

    os.makedirs(os.path.join(ROOT, "evidence"), mode=0o700, exist_ok=True)
    out = os.path.join(ROOT, "evidence", f"lab-report-{dt.datetime.now():%Y%m%d-%H%M%S}.csv")
    with open(out, "w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=list(rows[0].keys()))
        w.writeheader()
        w.writerows(rows)
    os.chmod(out, 0o600)

    cols = ["caso", "rep", "esperado", "detectado", "latencia_s", "eventos", "alertas", "falsos_pos"]
    widths = {k: max(len(k), *(len(str(r[k])) for r in rows)) for k in cols}
    print("  ".join(k.ljust(widths[k]) for k in cols))
    for r in rows:
        print("  ".join(str(r[k]).ljust(widths[k]) for k in cols))

    print("\nResumen por caso (media ± desviación de la latencia):")
    for case in sorted({r["caso"] for r in rows}, key=lambda s: (len(s), s)):
        rs = [r for r in rows if r["caso"] == case]
        lat = [float(r["latencia_s"]) for r in rs if r["latencia_s"]]
        det = sum(1 for r in rs if r["detectado"] == "si")
        needs = sum(1 for r in rs if r["detectado"] != "n/a")
        rate = f"{det}/{needs}" if needs else "n/a"
        if len(lat) >= 2:
            lat_s = f"{statistics.mean(lat):.1f} ± {statistics.stdev(lat):.1f} s"
        elif lat:
            lat_s = f"{lat[0]:.1f} s"
        else:
            lat_s = "-"
        fp = sum(r["falsos_pos"] for r in rs)
        print(f"  {case:<4} detección {rate:<5} latencia {lat_s:<16} falsos positivos {fp}")

    misses = [r for r in rows if r["detectado"] == "no"]
    if misses:
        print("\n[!] Casos sin alerta: revisa reloj (NTP), el cooldown de 5 min por IP "
              "(reinicia el backend entre repeticiones) y los logs de rsyslog.")
    print(f"\n[+] CSV: {out}")


if __name__ == "__main__":
    main()
