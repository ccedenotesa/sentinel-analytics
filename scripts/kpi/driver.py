#!/usr/bin/env python3
"""Generador de episodios con verdad de referencia para medir detección, falsos
positivos y latencia. Reproduce exactamente los formatos de línea de
scripts/simulate_attacks.py y añade el registro de la hora de escritura de cada
línea (epoch). Cada episodio usa una IP única para que el enfriamiento de las
reglas no oculte alertas. Uso: driver.py <ground_truth.csv>"""
import csv, datetime, os, random, sys, time

AUTH_LOG = os.path.expanduser("~/Cibersecurity_Degree_Program/sentinel-analytics/logs/auth.log")
GAP = 1.5  # segundos entre episodios
random.seed(20261109)
USERS = ["admin", "root", "ubuntu", "deploy", "guest", "oracle", "testuser"]

def ts(dt):
    day = dt.strftime("%d").lstrip("0").rjust(2)
    return f"{dt.strftime('%b')} {day} {dt.strftime('%H:%M:%S')}"

def write(line):
    # t1 se toma ANTES de escribir: la latencia medida incluye la propia escritura.
    with open(AUTH_LOG, "a", encoding="utf-8") as f:
        t = time.time()
        f.write(line + "\n")
        f.flush()
    return t

today = datetime.datetime.now()
business = lambda i: today.replace(hour=10, minute=0, second=0) + datetime.timedelta(seconds=i)
night = lambda i: today.replace(hour=3, minute=15, second=0) + datetime.timedelta(seconds=i)

def brute_force(ip):
    times = []
    for i in range(20):
        u = random.choice(USERS)
        pfx = "invalid user " if random.random() < 0.5 else ""
        times.append(write(f"{ts(datetime.datetime.now())} ubuntu-server sshd[{2000+i}]: "
                           f"Failed password for {pfx}{u} from {ip} port {random.randint(40000,60000)} ssh2"))
        time.sleep(0.05)
    return times[4], times[0], times[-1]  # 5.ª línea = umbral (estimación conservadora)

def off_hours(ip, k):
    t = write(f"{ts(night(k))} ubuntu-server sshd[{3000+k}]: Accepted password for "
              f"{random.choice(['admin','root','ztarboy'])} from {ip} port {random.randint(30000,60000)} ssh2")
    return t, t, t

def invalid_user(ip, k):
    t = write(f"{ts(datetime.datetime.now())} ubuntu-server sshd[{4000+k}]: Invalid user "
              f"{random.choice(USERS)} from {ip} port {random.randint(30000,60000)}")
    return t, t, t

def legit_normal(ip, k):
    times = []
    for i in range(5):
        user = random.choice(["ztarboy", "deploy", "ubuntu"])
        if random.random() < 0.8:
            line = (f"{ts(business(k*10+i))} ubuntu-server sshd[{5000+k}]: Accepted password for "
                    f"{user} from {ip} port {random.randint(30000,65000)} ssh2")
        else:
            cmd = random.choice(["/bin/systemctl status nginx", "/usr/bin/apt update"])
            line = (f"{ts(business(k*10+i))} ubuntu-server sudo: {user} : TTY=pts/0 ; "
                    f"PWD=/home/{user} ; USER=root ; COMMAND={cmd}")
        times.append(write(line))
        time.sleep(0.1)
    return None, times[0], times[-1]

def legit_typo(ip, k):
    user = random.choice(["ztarboy", "deploy"])
    t0 = write(f"{ts(business(500+k))} ubuntu-server sshd[{6000+k}]: Failed password for {user} "
               f"from {ip} port {random.randint(30000,65000)} ssh2")
    time.sleep(0.5)
    t1 = write(f"{ts(business(501+k))} ubuntu-server sshd[{6000+k}]: Accepted password for {user} "
               f"from {ip} port {random.randint(30000,65000)} ssh2")
    return None, t0, t1

plan = ([("brute_force", "malicioso", "brute_force", f"203.0.113.{i}") for i in range(1, 21)] +
        [("off_hours", "malicioso", "off_hours_access", f"198.51.100.{i}") for i in range(1, 11)] +
        [("invalid_user", "malicioso", "invalid_user", f"198.51.100.{100+i}") for i in range(1, 11)] +
        [("legit_normal", "legitimo", "", f"10.20.0.{i}") for i in range(1, 21)] +
        [("legit_typo", "legitimo", "", f"10.20.1.{i}") for i in range(1, 11)])
random.shuffle(plan)

with open(sys.argv[1], "w", newline="", encoding="utf-8") as f:
    w = csv.writer(f)
    w.writerow(["episodio", "escenario", "clase", "regla_esperada", "ip", "t_trigger", "t_inicio", "t_fin"])
    for k, (scen, cls, rule, ip) in enumerate(plan, 1):
        fn = {"brute_force": lambda: brute_force(ip), "off_hours": lambda: off_hours(ip, k),
              "invalid_user": lambda: invalid_user(ip, k), "legit_normal": lambda: legit_normal(ip, k),
              "legit_typo": lambda: legit_typo(ip, k)}[scen]
        trig, t0, t1 = fn()
        w.writerow([k, scen, cls, rule, ip, trig if trig else "", t0, t1])
        f.flush()
        print(f"[{k:02d}/{len(plan)}] {scen:13s} {ip}", flush=True)
        time.sleep(GAP)
print("[driver] episodios completados")
