#!/usr/bin/env python3
"""
Simulador de Tráfico y Ataques de Seguridad para Sentinel Analytics EC.
Genera líneas auténticas de auth.log en logs/auth.log sin necesidad de Hydra.
"""

import argparse
import datetime
import os
import random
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

def get_syslog_timestamp(dt=None):
    if dt is None:
        dt = datetime.datetime.now(datetime.timezone.utc)
    # Formato syslog: "Aug 31 14:22:01"
    day = dt.strftime("%d")
    if day.startswith("0"):
        day = " " + day[1:]
    return f"{dt.strftime('%b')} {day} {dt.strftime('%H:%M:%S')}"

def append_log(line):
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
    now = datetime.datetime.now(datetime.timezone.utc)
    # Simular hora 03:15 AM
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

def main():
    parser = argparse.ArgumentParser(description="Simulador de ataques y logs para Sentinel Analytics EC")
    parser.add_argument("--scenario", choices=["normal", "brute_force", "off_hours", "all"], default="brute_force",
                        help="Escenario a simular (default: brute_force)")
    parser.add_argument("--count", type=int, default=15, help="Cantidad de eventos a generar (default: 15)")
    parser.add_argument("--delay", type=float, default=0.1, help="Retardo en segundos entre eventos (default: 0.1)")

    args = parser.parse_args()

    print("=" * 60)
    print("  SENTINEL ANALYTICS EC — GENERADOR DE TRÁFICO SINTÉTICO")
    print(f"  Archivo destino: {AUTH_LOG}")
    print("=" * 60)

    if args.scenario == "normal":
        scenario_normal(args.count, args.delay)
    elif args.scenario == "brute_force":
        scenario_brute_force(args.count, args.delay)
    elif args.scenario == "off_hours":
        scenario_off_hours(args.count, args.delay)
    elif args.scenario == "all":
        scenario_normal(5, args.delay)
        time.sleep(0.5)
        scenario_brute_force(args.count, args.delay)
        time.sleep(0.5)
        scenario_off_hours(3, args.delay)

    print("\n[✔] Simulación finalizada exitosamente.")

if __name__ == "__main__":
    main()
