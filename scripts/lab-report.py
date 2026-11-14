#!/usr/bin/env python3
"""Calcula resultados de las pruebas de laboratorio para el Capítulo III.

Cruza las ventanas de tiempo registradas en Kali (lab-cases.csv, generado por
lab/kali/run-case.sh) con las alertas del backend y los eventos de la DB.

Uso (en la VM Sentinel, desde la raíz del proyecto):
    python3 scripts/lab-report.py lab-cases.csv [--grace 60] [--alerts alerts.log]

Por cada caso y repetición reporta:
  detectado      si/no si apareció la alerta esperada en la ventana del caso;
                 sin_datos si la fuente de alertas no cubre esa ventana;
                 n/a si el caso no espera alerta (P3, P10)
  latencia_s     segundos desde el inicio del ataque hasta esa primera alerta
  eventos        eventos almacenados desde la IP del atacante en la ventana
  alertas        total de alertas en la ventana
  falsos_pos     alertas de reglas no relacionadas con el caso (vacío si sin_datos)

La ventana de cada caso va desde su inicio hasta su fin más --grace segundos, pero
nunca pasa del inicio del caso siguiente: así una alerta no se cuenta en dos filas.

Correspondencia de la alerta esperada:
  brute_force, invalid_user, port_scan  → misma IP que el atacante
  off_hours_access                      → misma IP (P6, login SSH), salvo en P7, que
                                          exige la alerta del sudo ("(sudo local)")

Las repeticiones >= 9 (las que usa P9 para resiliencia) se listan, pero no entran
en el resumen de detección del caso.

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
    "invalid_user": {"invalid_user", "brute_force"},  # cada intento genera dos fallos SSH
    "off_hours_access": {"off_hours_access"},
    "port_scan": {"port_scan"},
    "": set(),
}
# Repeticiones reservadas para resiliencia (P9 reutiliza run-case.sh con rep 9).
RESILIENCE_REP = 9

ALERT_RE = re.compile(r"^(\S+)\s.*\[alert\] (\w+): (.*)$")
TS_RE = re.compile(r"^(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\S*)\s")
IPV4_RE = re.compile(r"\b(\d{1,3}(?:\.\d{1,3}){3})\b")


def parse_ts(value):
    """RFC3339 con nanosegundos de `docker logs --timestamps` o ISO de `date -Is`."""
    value = value.strip().replace("Z", "+00:00")
    m = re.match(r"^(.*T\d\d:\d\d:\d\d)(\.\d+)?(.*)$", value)
    if m:
        frac = (m.group(2) or "")[:7]  # microsegundos como máximo
        value = m.group(1) + frac + m.group(3)
    return dt.datetime.fromisoformat(value).astimezone(dt.timezone.utc)


def parse_alert_lines(lines):
    """Devuelve (alertas, cobertura). La cobertura es (primera, última) marca de tiempo
    de cualquier línea del registro: fuera de ese intervalo no se sabe si hubo alertas."""
    alerts, stamps = [], []
    for line in lines:
        tm = TS_RE.match(line)
        if tm:
            try:
                stamps.append(parse_ts(tm.group(1)))
            except ValueError:
                pass
        m = ALERT_RE.match(line)
        if not m or m.group(2) == "subscriber":
            continue
        ts, rule, msg = m.groups()
        ip = IPV4_RE.search(msg)
        alerts.append({"ts": parse_ts(ts), "rule": rule, "ip": ip.group(1) if ip else "", "msg": msg})
    coverage = (min(stamps), max(stamps)) if stamps else None
    return alerts, coverage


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
    return parse_alert_lines(lines)


def matches_expected(alert, case):
    expected = case.get("expected_rule", "")
    if alert["rule"] != expected:
        return False
    if expected == "off_hours_access" and case["case"] == "P7":
        return "(sudo local)" in alert["msg"]
    return alert["ip"] == case["attacker_ip"]


def evaluate(cases, alerts, coverage, grace, event_counter=None):
    """Calcula una fila por caso. `cases` necesita case, rep, attacker_ip, expected_rule,
    start, end; `event_counter(ip, inicio, fin)` es opcional."""
    for c in cases:
        c["start_dt"] = parse_ts(c["start"])
        c["end_dt"] = parse_ts(c["end"])
    ordered = sorted(cases, key=lambda c: c["start_dt"])
    for k, c in enumerate(ordered):
        limit = c["end_dt"] + dt.timedelta(seconds=grace)
        if k + 1 < len(ordered):
            limit = min(limit, ordered[k + 1]["start_dt"])
        c["window_end"] = limit

    rows = []
    for c in cases:
        expected = c.get("expected_rule", "")
        covered = coverage is not None and coverage[0] <= c["start_dt"] and c["window_end"] <= coverage[1]
        window = [a for a in alerts if c["start_dt"] <= a["ts"] < c["window_end"]]
        hits = [a for a in window if matches_expected(a, c)]
        allowed = RELATED.get(expected, {expected})
        fps = [a for a in window if a["rule"] not in allowed]
        first = min(hits, key=lambda a: a["ts"]) if hits else None
        if first:
            detected = "si"  # una alerta presente prueba la detección aunque la cobertura sea parcial
        elif not covered:
            detected = "sin_datos"
        elif expected:
            detected = "no"
        else:
            detected = "n/a"
        rows.append({
            "caso": c["case"],
            "rep": c["rep"],
            "esperado": expected or "(ninguna)",
            "detectado": detected,
            "latencia_s": f"{(first['ts'] - c['start_dt']).total_seconds():.1f}" if first else "",
            "eventos": event_counter(c["attacker_ip"], c["start_dt"], c["window_end"]) if event_counter else "",
            "alertas": len(window) if covered else "",
            "falsos_pos": len(fps) if covered else "",
            "inicio": c["start"],
            "fin": c["end"],
            "tool_rc": c.get("tool_rc", ""),
        })
    return rows


def summarize(rows):
    """Resumen por caso; excluye las repeticiones de resiliencia y las filas sin datos."""
    out = {}
    for case in sorted({r["caso"] for r in rows}, key=lambda s: (len(s), s)):
        rs = [r for r in rows if r["caso"] == case and int(r["rep"]) < RESILIENCE_REP]
        lat = [float(r["latencia_s"]) for r in rs if r["latencia_s"]]
        det = sum(1 for r in rs if r["detectado"] == "si")
        needs = sum(1 for r in rs if r["detectado"] in ("si", "no"))
        nodata = sum(1 for r in rs if r["detectado"] == "sin_datos")
        fp = sum(r["falsos_pos"] for r in rs if r["falsos_pos"] != "")
        out[case] = {"detectados": det, "evaluados": needs, "sin_datos": nodata, "latencias": lat, "falsos_pos": fp}
    return out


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

    since = min(parse_ts(c["start"]) for c in cases) - dt.timedelta(minutes=1)
    alerts, coverage = load_alerts(args.alerts, since)

    counter = None
    if os.path.exists(args.db):
        con = sqlite3.connect(f"file:{args.db}?mode=ro", uri=True)
        fmt = "%Y-%m-%dT%H:%M:%SZ"

        def counter(ip, start, end):
            if not ip:
                return 0
            return con.execute(
                "SELECT COUNT(*) FROM security_events WHERE ip_origin = ? AND timestamp >= ? AND timestamp <= ?",
                (ip, start.strftime(fmt), end.strftime(fmt)),
            ).fetchone()[0]
    else:
        print(f"[!] no existe {args.db}: la columna 'eventos' quedará vacía")

    rows = evaluate(cases, alerts, coverage, args.grace, counter)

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

    if coverage:
        print(f"\nCobertura de la fuente de alertas: {coverage[0]:%Y-%m-%d %H:%M:%S} → {coverage[1]:%Y-%m-%d %H:%M:%S} UTC")
    print(f"Resumen por caso (sin repeticiones >= {RESILIENCE_REP}; media ± desviación de la latencia):")
    for case, s in summarize(rows).items():
        lat = s["latencias"]
        if len(lat) >= 2:
            lat_s = f"{statistics.mean(lat):.1f} ± {statistics.stdev(lat):.1f} s"
        elif lat:
            lat_s = f"{lat[0]:.1f} s"
        else:
            lat_s = "-"
        rate = f"{s['detectados']}/{s['evaluados']}" if s["evaluados"] else "n/a"
        extra = f"  ({s['sin_datos']} sin datos)" if s["sin_datos"] else ""
        print(f"  {case:<4} detección {rate:<5} latencia {lat_s:<16} falsos positivos {s['falsos_pos']}{extra}")

    if any(r["detectado"] == "sin_datos" for r in rows):
        print("\n[!] Hay casos sin datos: la fuente de alertas no cubre su ventana (¿se recreó el "
              "contenedor del backend?). Usa --alerts con el alerts.log de collect-evidence.sh.")
    if any(r["detectado"] == "no" for r in rows):
        print("\n[!] Casos sin alerta: revisa reloj (NTP), el cooldown de 5 min por IP (reinicia el "
              "backend entre repeticiones, después de que termine la herramienta anterior) y los logs de rsyslog.")
    print(f"\n[+] CSV: {out}")


if __name__ == "__main__":
    main()
