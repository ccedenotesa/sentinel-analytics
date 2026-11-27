#!/usr/bin/env python3
"""Carga sostenida para medir recursos: escribe tráfico mixto (70% fallos SSH
desde 50 IP de ataque, 20% accesos aceptados, 10% sudo) a una tasa constante.
Uso: load.py <eventos_por_segundo> <segundos>"""
import datetime, os, random, sys, time

ROOT = os.environ.get("SENTINEL_ROOT", os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
AUTH_LOG = os.path.join(ROOT, "logs", "auth.log")
rate, dur = float(sys.argv[1]), float(sys.argv[2])
random.seed(7)
ATTACK = [f"203.0.113.{i}" for i in range(100, 150)]
LEGIT = [f"10.30.0.{i}" for i in range(1, 20)]

def ts():
    d = datetime.datetime.now()
    return f"{d.strftime('%b')} {d.strftime('%d').lstrip('0').rjust(2)} {d.strftime('%H:%M:%S')}"

def line():
    r = random.random()
    if r < 0.7:
        return (f"{ts()} ubuntu-server sshd[{random.randint(1000,9999)}]: Failed password for "
                f"{random.choice(['root','admin','oracle'])} from {random.choice(ATTACK)} "
                f"port {random.randint(40000,60000)} ssh2")
    if r < 0.9:
        return (f"{ts()} ubuntu-server sshd[{random.randint(1000,9999)}]: Accepted password for deploy "
                f"from {random.choice(LEGIT)} port {random.randint(30000,65000)} ssh2")
    return (f"{ts()} ubuntu-server sudo: deploy : TTY=pts/0 ; PWD=/home/deploy ; USER=root ; "
            f"COMMAND=/usr/bin/apt update")

start, n = time.time(), 0
with open(AUTH_LOG, "a", encoding="utf-8") as f:
    while time.time() - start < dur:
        target = int((time.time() - start) * rate)
        while n < target:
            f.write(line() + "\n")
            n += 1
        f.flush()
        time.sleep(0.05)
print(f"[load] {n} eventos en {time.time()-start:.0f} s ({n/(time.time()-start):.1f} ev/s)")
