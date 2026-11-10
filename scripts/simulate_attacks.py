#!/usr/bin/env python3
"""
Simulador de Tráfico y Ataques de Seguridad para Sentinel Analytics EC.
Genera líneas auténticas de auth.log en logs/auth.log sin necesidad de Hydra.
Con --syslog HOST[:PUERTO] las envía por syslog TCP (como rsyslog) en lugar de
escribir el archivo, para probar la ruta de red completa desde otra VM.
Los timestamps usan la hora local del equipo (debe coincidir con SENTINEL_TZ).
"""

import argparse
import datetime
import os
import random
import socket
import sys
import time

LOG_DIR = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "logs")
AUTH_LOG = os.path.join(LOG_DIR, "auth.log")

PUBLIC_IPS = [
    "198.51.100.25", "203.0.113.88", "185.220.101.5",
    "45.33.32.156", "104.244.72.115", "194.26.29.112"
]
PRIVATE_IPS = ["192.168.1.105", "192.168.1.50", "10.0.0.15", "172.16.0.4"]
USERS = ["admin", "root", "ubuntu", "ztarboy", "deploy", "guest", "oracle", "testuser"]

# Destino opcional por red: (host, puerto). None = escribir logs/auth.log.
SYSLOG_TARGET = None
_syslog_sock = None

# PRI syslog: authpriv.info = 10*8+6 = 86; kern.warning = 0*8+4 = 4.
PRI_AUTHPRIV_INFO = 86
PRI_KERN_WARNING = 4


def get_syslog_timestamp(dt=None):
    if dt is None:
        # Hora local: syslog no lleva zona; el backend la interpreta con SENTINEL_TZ.
        dt = datetime.datetime.now()
    # Formato syslog: "Aug 31 14:22:01"
    day = dt.strftime("%d")
    if day.startswith("0"):
        day = " " + day[1:]
    return f"{dt.strftime('%b')} {day} {dt.strftime('%H:%M:%S')}"

def append_log(line, pri=PRI_AUTHPRIV_INFO):
    global _syslog_sock
    if SYSLOG_TARGET is not None:
        if _syslog_sock is None:
            _syslog_sock = socket.create_connection(SYSLOG_TARGET, timeout=5)
        # Framing por salto de línea (RFC 6587 non-transparent), como rsyslog.
        _syslog_sock.sendall(f"<{pri}>{line}\n".encode("utf-8"))
        print(f"  [>] {line.strip()}")
        return
    os.makedirs(LOG_DIR, exist_ok=True)
    with open(AUTH_LOG, "a", encoding="utf-8") as f:
        f.write(line + "\n")
        f.flush()
    print(f"  [+] {line.strip()}")

def scenario_normal(count, delay):
    print(f"[*] Ejecutando escenario NORMAL: {count} eventos de acceso legítimo...")
    for i in range(count):
        ip = random.choice(PRIVATE_IPS)
        user = random.choice(["ztarboy", "deploy", "ubuntu"])
        port = random.randint(30000, 65000)
        pid = random.randint(1000, 9999)
        ts = get_syslog_timestamp()
        
        # 80% SSH accepted, 20% Sudo command
        if random.random() < 0.8:
            line = f"{ts} ubuntu-server sshd[{pid}]: Accepted password for {user} from {ip} port {port} ssh2"
        else:
            cmd = random.choice(["/bin/systemctl status nginx", "/usr/bin/apt update", "/bin/cat /var/log/syslog"])
            line = f"{ts} ubuntu-server sudo: {user} : TTY=pts/0 ; PWD=/home/{user} ; USER=root ; COMMAND={cmd}"
        
        append_log(line)
        if delay > 0:
            time.sleep(delay)

def scenario_brute_force(count, delay):
    target_ip = random.choice(PUBLIC_IPS)
    print(f"[*] Ejecutando escenario FUERZA BRUTA: {count} intentos rápidos desde {target_ip}...")
    for i in range(count):
        user = random.choice(USERS)
        port = random.randint(40000, 60000)
        pid = 2000 + (i % 500)
        ts = get_syslog_timestamp()
        
        if random.random() < 0.5:
            line = f"{ts} ubuntu-server sshd[{pid}]: Failed password for invalid user {user} from {target_ip} port {port} ssh2"
        else:
            line = f"{ts} ubuntu-server sshd[{pid}]: Failed password for {user} from {target_ip} port {port} ssh2"
        
        append_log(line)
        if delay > 0:
            time.sleep(delay)

def scenario_off_hours(count, delay):
    print(f"[*] Ejecutando escenario FUERA DE HORARIO: {count} eventos con timestamps nocturnos...")
    target_ip = random.choice(PUBLIC_IPS)
    now = datetime.datetime.now()
    # Simular hora 03:15 AM (hora local)
    night_time = now.replace(hour=3, minute=15, second=0)
    
    for i in range(count):
        user = random.choice(["admin", "root", "ztarboy"])
        port = random.randint(30000, 60000)
        pid = 3000 + i
        event_dt = night_time + datetime.timedelta(seconds=i*10)
        ts = get_syslog_timestamp(event_dt)
        
        line = f"{ts} ubuntu-server sshd[{pid}]: Accepted password for {user} from {target_ip} port {port} ssh2"
        append_log(line)
        if delay > 0:
            time.sleep(delay)

def scenario_port_scan(count, delay):
    """Bloqueos de UFW a puertos distintos desde una IP (como `nmap -sS`)."""
    target_ip = random.choice(PUBLIC_IPS)
    ports = [21, 22, 23, 25, 53, 80, 110, 135, 139, 143, 443, 445, 993, 995,
             1433, 1723, 3306, 3389, 5432, 5900, 6379, 8080, 8443, 9200]
    count = min(count, len(ports))
    print(f"[*] Ejecutando escenario ESCANEO DE PUERTOS: {count} puertos desde {target_ip}...")
    for i, dport in enumerate(random.sample(ports, count)):
        ts = get_syslog_timestamp()
        sport = random.randint(40000, 60000)
        line = (f"{ts} ubuntu-server kernel: [{12345 + i}.{random.randint(100000, 999999)}] "
                f"[UFW BLOCK] IN=ens33 OUT= MAC=00:0c:29:00:00:01:00:0c:29:00:00:02:08:00 "
                f"SRC={target_ip} DST=192.168.100.20 LEN=44 TOS=0x00 PREC=0x00 TTL=45 "
                f"ID={random.randint(1000, 65000)} PROTO=TCP SPT={sport} DPT={dport} "
                f"WINDOW=1024 RES=0x00 SYN URGP=0")
        append_log(line, PRI_KERN_WARNING)
        if delay > 0:
            time.sleep(delay)


def parse_target(value):
    host, _, port = value.partition(":")
    return host, int(port or 514)


def main():
    parser = argparse.ArgumentParser(description="Simulador de ataques y logs para Sentinel Analytics EC")
    parser.add_argument("--scenario", choices=["normal", "brute_force", "off_hours", "port_scan", "all"], default="brute_force",
                        help="Escenario a simular (default: brute_force)")
    parser.add_argument("--count", type=int, default=15, help="Cantidad de eventos a generar (default: 15)")
    parser.add_argument("--delay", type=float, default=0.1, help="Retardo en segundos entre eventos (default: 0.1)")
    parser.add_argument("--syslog", metavar="HOST[:PUERTO]", type=parse_target,
                        help="Enviar por syslog TCP a HOST (puerto 514 por defecto) en vez de escribir logs/auth.log")

    args = parser.parse_args()
    global SYSLOG_TARGET
    SYSLOG_TARGET = args.syslog

    print("=" * 60)
    print("  SENTINEL ANALYTICS EC — GENERADOR DE TRÁFICO SINTÉTICO")
    if SYSLOG_TARGET:
        print(f"  Destino syslog TCP: {SYSLOG_TARGET[0]}:{SYSLOG_TARGET[1]}")
    else:
        print(f"  Archivo destino: {AUTH_LOG}")
    print("=" * 60)

    if args.scenario == "normal":
        scenario_normal(args.count, args.delay)
    elif args.scenario == "brute_force":
        scenario_brute_force(args.count, args.delay)
    elif args.scenario == "off_hours":
        scenario_off_hours(args.count, args.delay)
    elif args.scenario == "port_scan":
        scenario_port_scan(args.count, args.delay)
    elif args.scenario == "all":
        scenario_normal(5, args.delay)
        time.sleep(0.5)
        scenario_brute_force(args.count, args.delay)
        time.sleep(0.5)
        scenario_off_hours(3, args.delay)
        time.sleep(0.5)
        scenario_port_scan(12, args.delay)

    if _syslog_sock is not None:
        _syslog_sock.close()
    print("\n[✔] Simulación finalizada exitosamente.")

if __name__ == "__main__":
    main()
