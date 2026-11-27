#!/usr/bin/env python3
"""Generador de episodios v2 (campaña sobre la versión 2.1.0).
Igual que driver.py de la campaña del 9-nov, más:
  - port_scan (malicioso): bloqueos UFW de 15 puertos distintos desde una IP.
  - legit_fw (legítimo): 1 a 5 bloqueos UFW de una IP (ruido normal de internet).
  - legit_nocturno (legítimo declarado): acceso válido de madrugada de un admin.
    La regla off_hours lo alerta por diseño; se informa APARTE, no se mezcla con la tasa de FP.
Muestra legítima principal: 40 normales + 20 con error de clave + 15 de cortafuegos = 75 (>= 72).
Uso: driver_v2.py <ground_truth.csv>   (variable AUTH_LOG para cambiar el archivo destino)"""
import csv, datetime, os, random, sys, time

ROOT = os.environ.get("SENTINEL_ROOT", os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))))
AUTH_LOG = os.environ.get("AUTH_LOG", os.path.join(ROOT, "logs", "auth.log"))
GAP = float(os.environ.get("GAP", "1.5"))
random.seed(int(os.environ.get("SEED", "20261125")))
USERS = ["admin", "root", "ubuntu", "deploy", "guest", "oracle", "testuser"]
PORTS = [21,22,23,25,53,80,110,135,139,143,443,445,993,995,1433,1521,3306,3389,5432,5900,6379,8080,8443,9200,27017]

def ts(dt):
    return f"{dt.strftime('%b')} {dt.strftime('%d').lstrip('0').rjust(2)} {dt.strftime('%H:%M:%S')}"

def write(line):
    with open(AUTH_LOG, "a", encoding="utf-8") as f:
        t = time.time(); f.write(line + "\n"); f.flush()
    return t

today = datetime.datetime.now()
business = lambda i: today.replace(hour=10, minute=0, second=0) + datetime.timedelta(seconds=i)
night = lambda i: today.replace(hour=3, minute=15, second=0) + datetime.timedelta(seconds=i)
now = lambda: datetime.datetime.now()

def ufw(ip, port):
    return (f"{ts(now())} ubuntu-server kernel: [UFW BLOCK] IN=ens33 OUT= MAC=00:0c:29:aa:bb:cc:00:0c:29:dd:ee:ff:08:00 "
            f"SRC={ip} DST=192.168.100.20 LEN=44 TOS=0x00 PREC=0x00 TTL=45 ID={random.randint(1000,65000)} "
            f"PROTO=TCP SPT={random.randint(40000,60000)} DPT={port} WINDOW=1024 RES=0x00 SYN URGP=0")

def brute_force(ip, k):
    times = []
    for i in range(20):
        u = random.choice(USERS); pfx = "invalid user " if random.random() < 0.5 else ""
        times.append(write(f"{ts(now())} ubuntu-server sshd-session[{2000+i}]: Failed password for {pfx}{u} from {ip} port {random.randint(40000,60000)} ssh2"))
        time.sleep(0.05)
    return times[4], times[0], times[-1]

def off_hours(ip, k):
    t = write(f"{ts(night(k))} ubuntu-server sshd-session[{3000+k}]: Accepted password for {random.choice(['admin','root','ztarboy'])} from {ip} port {random.randint(30000,60000)} ssh2")
    return t, t, t

def invalid_user(ip, k):
    t = write(f"{ts(now())} ubuntu-server sshd-session[{4000+k}]: Invalid user {random.choice(USERS)} from {ip} port {random.randint(30000,60000)}")
    return t, t, t

def port_scan(ip, k):
    times = []
    if now().second >= 58: time.sleep(3)   # que todo el escaneo caiga en el mismo minuto (la regla reinicia cada 60 s)
    for p in random.sample(PORTS, 15):
        times.append(write(ufw(ip, p))); time.sleep(0.05)
    return times[9], times[0], times[-1]   # 10.º puerto distinto = umbral

def legit_normal(ip, k):
    times = []
    for i in range(5):
        user = random.choice(["ztarboy", "deploy", "ubuntu"])
        if random.random() < 0.8:
            line = f"{ts(business(k*10+i))} ubuntu-server sshd-session[{5000+k}]: Accepted password for {user} from {ip} port {random.randint(30000,65000)} ssh2"
        else:
            cmd = random.choice(["/bin/systemctl status nginx", "/usr/bin/apt update"])
            line = f"{ts(business(k*10+i))} ubuntu-server sudo: {user} : TTY=pts/0 ; PWD=/home/{user} ; USER=root ; COMMAND={cmd}"
        times.append(write(line)); time.sleep(0.1)
    return None, times[0], times[-1]

def legit_typo(ip, k):
    user = random.choice(["ztarboy", "deploy"])
    t0 = write(f"{ts(business(900+k))} ubuntu-server sshd-session[{6000+k}]: Failed password for {user} from {ip} port {random.randint(30000,65000)} ssh2")
    time.sleep(0.5)
    t1 = write(f"{ts(business(901+k))} ubuntu-server sshd-session[{6000+k}]: Accepted password for {user} from {ip} port {random.randint(30000,65000)} ssh2")
    return None, t0, t1

def legit_fw(ip, k):
    times = [write(ufw(ip, p)) for p in random.sample(PORTS, random.randint(1, 5))]
    return None, times[0], times[-1]

def legit_nocturno(ip, k):
    t = write(f"{ts(night(500+k))} ubuntu-server sshd-session[{7000+k}]: Accepted publickey for deploy from {ip} port {random.randint(30000,65000)} ssh2")
    return None, t, t

FN = {"brute_force": brute_force, "off_hours": off_hours, "invalid_user": invalid_user, "port_scan": port_scan,
      "legit_normal": legit_normal, "legit_typo": legit_typo, "legit_fw": legit_fw, "legit_nocturno": legit_nocturno}
plan = ([("brute_force", "malicioso", "brute_force", f"203.0.113.{i}") for i in range(1, 21)] +
        [("off_hours", "malicioso", "off_hours_access", f"198.51.100.{i}") for i in range(1, 11)] +
        [("invalid_user", "malicioso", "invalid_user", f"198.51.100.{100+i}") for i in range(1, 11)] +
        [("port_scan", "malicioso", "port_scan", f"203.0.113.{100+i}") for i in range(1, 11)] +
        [("legit_normal", "legitimo", "", f"10.20.0.{i}") for i in range(1, 41)] +
        [("legit_typo", "legitimo", "", f"10.20.1.{i}") for i in range(1, 21)] +
        [("legit_fw", "legitimo", "", f"10.20.2.{i}") for i in range(1, 16)] +
        [("legit_nocturno", "legitimo_nocturno", "", f"10.20.3.{i}") for i in range(1, 6)])
random.shuffle(plan)

with open(sys.argv[1], "w", newline="", encoding="utf-8") as f:
    w = csv.writer(f)
    w.writerow(["episodio", "escenario", "clase", "regla_esperada", "ip", "t_trigger", "t_inicio", "t_fin"])
    for k, (scen, cls, rule, ip) in enumerate(plan, 1):
        trig, t0, t1 = FN[scen](ip, k)
        w.writerow([k, scen, cls, rule, ip, trig if trig else "", t0, t1]); f.flush()
        print(f"[{k:03d}/{len(plan)}] {scen:14s} {ip}", flush=True)
        time.sleep(GAP)
print("[driver_v2] episodios completados")
