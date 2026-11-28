# Manual de implementación y pruebas en VMware (3 VMs) — Sentinel Analytics EC

Runbook paso a paso para montar el laboratorio en **VMware Workstation Pro** y ejecutar
las pruebas del **Capítulo III**. Cada bloque de comandos indica **dónde se ejecuta**:

| Etiqueta | Dónde |
|---|---|
| 🖥️ **ANFITRIÓN** | Tu PC Windows (VMware, PowerShell) |
| 🛡️ **SENTINEL** | VM `sentinel` (192.168.100.10): el servicio Sentinel Analytics |
| 🏪 **PYME-SRV** | VM `pyme-srv` (192.168.100.20): el servidor de la PYME que se monitorea |
| 💀 **KALI** | VM `kali` (192.168.100.30): el atacante controlado |

Sigue las fases en orden. Al final de cada fase hay un **✅ Control** con lo que debe
verse antes de continuar.

> **Uso ético.** Los ataques (Hydra, nmap) se lanzan solo contra estas VMs, en una red
> host-only aislada. `run-case.sh` se niega a atacar IPs fuera de `192.168.100.0/24`.
> Las configuraciones de `pyme-srv` (SSH con contraseña) son solo para laboratorio.

---

## Datos del laboratorio

| VM | SO | IP (VMnet2) | Usuario del SO | vCPU | RAM | Disco |
|---|---|---|---|---|---|---|
| `sentinel` | Ubuntu Server 24.04 LTS | 192.168.100.10 | `soc` | 2 | 4 GB | 30 GB |
| `pyme-srv` | Ubuntu Server 24.04 LTS o posterior | 192.168.100.20 | `pyme` (+ `analista` para pruebas) | 1 | 2 GB | 20 GB |
| `kali` | Kali Linux (imagen VMware) | 192.168.100.30 | `kali` | 2 | 4 GB | 40 GB |

La tabla es el dimensionamiento previsto. En la campaña del 13 y 14 de noviembre
de 2026 se midió (`lsb_release -a`, `nproc`, `free -h`, `df -h /`): `sentinel`
con Ubuntu 24.04.5 LTS, 2 CPU, 3,8 GiB y 18 GB; `pyme-srv` con **Ubuntu 26.04.1
LTS** (OpenSSH 10.2), 2 CPU, 3,3 GiB y 20 GB; `kali` con 4 CPU, 3,8 GiB y 79 GB.
Para aplicar el benchmark CIS a `pyme-srv`, usa el de su versión de Ubuntu.

```text
             VMnet2  host-only  192.168.100.0/24  (sin DHCP)
   ┌──────────────────────┬────────────────────────┬─────────────────────┐
┌──┴─────────────┐  ┌─────┴────────────────┐  ┌────┴──────────────┐   ANFITRIÓN
│ KALI  .30      │─▶│ PYME-SRV  .20        │─▶│ SENTINEL  .10     │   Windows .1
│ hydra, nmap    │  │ sshd + UFW + rsyslog │  │ Docker: syslog-ng,│   navegador →
│ run-case.sh    │  │ reenvía logs :514/tcp│  │ backend, nginx    │   :8443
└────────────────┘  └──────────────────────┘  └───────────────────┘
  ataques SSH / escaneo    logs auth + [UFW BLOCK]     dashboard HTTPS
```

Cada VM tiene además un adaptador **NAT** (VMnet8) solo para Internet (apt, Docker, NTP).

Contraseñas que vas a definir (anótalas en un lugar seguro, no en el repo):

| Contraseña | Dónde se usa |
|---|---|
| Usuario `soc`, `pyme`, `kali` | Login del SO de cada VM |
| `analista` (LAB_PASS) | Usuario de prueba en pyme-srv (login legítimo, sudo) |
| Basic Auth `soc-local` | Dashboard; la genera Sentinel en `config/.admin_pass` |

---

## Fase 0 — Preparar VMware y crear las 3 VMs

### 0.1 Requisitos 🖥️ ANFITRIÓN

- VMware Workstation Pro 17 o superior (gratuito para uso personal).
- 16 GB de RAM recomendados (las VMs usan 10 GB), 100 GB libres y virtualización
  habilitada en BIOS/UEFI.
- Descargas:
  - ISO **Ubuntu Server 24.04 LTS** (amd64).
  - **Kali Linux, imagen para VMware** (kali.org → Virtual Machines → VMware).

### 0.2 Red VMnet2 🖥️ ANFITRIÓN

1. VMware → **Edit → Virtual Network Editor → Change Settings** (pide administrador).
2. **Add Network… → VMnet2** → tipo **Host-only**.
3. **Subnet IP** `192.168.100.0`, **Subnet mask** `255.255.255.0`.
4. **Desmarca** "Use local DHCP service to distribute IP address to VMs".
5. Deja marcado **"Connect a host virtual adapter to this network"**: Windows tendrá la
   IP `192.168.100.1` y podrá abrir el dashboard y copiar archivos por `scp`.
6. Comprueba que **VMnet8 (NAT)** existe con DHCP activo.
7. **Apply → OK**.

### 0.3 Crear las VMs Ubuntu (`sentinel` y `pyme-srv`) 🖥️ ANFITRIÓN

Repite para cada una:

1. **File → New Virtual Machine → Custom** → ISO de Ubuntu Server 24.04.
2. Nombre `sentinel` (o `pyme-srv`), vCPU, RAM y disco según la tabla.
3. **Network: Custom → VMnet2**.
4. Antes de encender: **Edit virtual machine settings → Add → Network Adapter → NAT**.
5. **Options → VMware Tools** → **desmarca "Synchronize guest time with host"**. La hora
   la dará NTP; dos fuentes de hora falsean las latencias.
6. Enciende e instala Ubuntu:
   - Idioma y teclado a tu gusto.
   - **Red**: deja el instalador como esté; la IP se fija en la Fase 1.
   - **Perfil**: nombre de servidor `sentinel` / `pyme-srv`; usuario `soc` / `pyme`.
   - Marca **"Install OpenSSH server"**.
   - No marques snaps adicionales (Docker se instala después desde el repo oficial).
7. Al terminar: **Reboot Now**, entra con tu usuario.

### 0.4 Importar Kali 🖥️ ANFITRIÓN

1. Descomprime la imagen de Kali y abre el `.vmx` (**File → Open**).
2. **Settings**: 2 vCPU, 4 GB RAM.
3. **Network Adapter** → **Custom: VMnet2**. **Add → Network Adapter → NAT**.
4. **Options → VMware Tools** → desmarca "Synchronize guest time with host".
5. Enciende. Usuario y contraseña por defecto: `kali` / `kali`. Cámbiala con `passwd`.

✅ **Control:** las 3 VMs encienden y tienen 2 adaptadores (VMnet2 + NAT).

---

## Fase 1 — Red y hora en cada VM

### 1.1 IP estática en Ubuntu 🛡️ SENTINEL y 🏪 PYME-SRV

Identifica los adaptadores:

```bash
ip -br link
# Normalmente: ens33 = VMnet2 (primer adaptador), ens34 o ens37 = NAT
```

Crea la configuración de red. Usa `192.168.100.10` en **sentinel** y `192.168.100.20` en
**pyme-srv**, y cambia `ens34` por el nombre real del adaptador NAT:

```bash
sudo tee /etc/netplan/50-lab.yaml >/dev/null <<'EOF'
network:
  version: 2
  ethernets:
    ens33:
      dhcp4: false
      addresses: [192.168.100.10/24]
    ens34:
      dhcp4: true
EOF
sudo chmod 600 /etc/netplan/50-lab.yaml
# Desactiva la config del instalador si existe para las mismas interfaces
sudo mv /etc/netplan/50-cloud-init.yaml /etc/netplan/50-cloud-init.yaml.bak 2>/dev/null || true
sudo netplan apply
ip -br addr
```

### 1.2 IP estática en Kali 💀 KALI

```bash
nmcli -t -f NAME,DEVICE connection show
# Usa el nombre de la conexión del adaptador VMnet2 (normalmente eth0):
sudo nmcli connection modify "Wired connection 1" ipv4.method manual \
  ipv4.addresses 192.168.100.30/24 ipv4.gateway "" ipv4.never-default yes
sudo nmcli connection up "Wired connection 1"
ip -br addr
```

### 1.3 Nombres y hora 🛡️ SENTINEL, 🏪 PYME-SRV y 💀 KALI (en las tres)

```bash
sudo tee -a /etc/hosts >/dev/null <<'EOF'
192.168.100.10 sentinel.lab.local sentinel
192.168.100.20 pyme-srv.lab.local pyme-srv
192.168.100.30 kali.lab.local kali
EOF

sudo timedatectl set-timezone America/Guayaquil
sudo timedatectl set-ntp true
timedatectl
```

Si `System clock synchronized` no dice `yes` tras un minuto:

```bash
sudo systemctl restart systemd-timesyncd     # Ubuntu
sudo apt install -y systemd-timesyncd && sudo timedatectl set-ntp true   # Kali, si falta
```

### 1.4 Hosts del anfitrión 🖥️ ANFITRIÓN

PowerShell **como administrador**:

```powershell
Add-Content C:\Windows\System32\drivers\etc\hosts "192.168.100.10 sentinel.lab.local"
ping 192.168.100.10
```

✅ **Control:**

- Desde cada VM responden las otras dos: `ping -c2 192.168.100.10`, `ping -c2 192.168.100.20` y `ping -c2 192.168.100.30`.
- Hay Internet: `ping -c2 1.1.1.1`.
- En las tres VMs, `timedatectl` muestra `America/Guayaquil` y `synchronized: yes`.

---

## Fase 2 — VM Sentinel (el servicio)

Todo en 🛡️ **SENTINEL**, como usuario `soc`.

### 2.1 Paquetes base y Docker

```bash
sudo apt update && sudo apt full-upgrade -y
sudo apt install -y ca-certificates curl gnupg git make python3 sqlite3 ufw open-vm-tools

sudo install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg \
  | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
sudo chmod a+r /etc/apt/keyrings/docker.gpg
echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] \
https://download.docker.com/linux/ubuntu $(. /etc/os-release && echo "$VERSION_CODENAME") stable" \
  | sudo tee /etc/apt/sources.list.d/docker.list >/dev/null
sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
sudo systemctl enable --now docker
sudo usermod -aG docker "$USER"
```

**Cierra la sesión y vuelve a entrar** (`exit` y login) para usar Docker sin `sudo`:

```bash
docker run --rm hello-world
docker compose version
```

### 2.2 Descargar el proyecto desde Git

El proyecto se descarga del repositorio público `ccedenotesa/sentinel-analytics`
(rama `main`; la versión medida en la tesis es la etiqueta `v2.1.0`). El repositorio solo contiene lo necesario para construir y ejecutar los
contenedores. Lo que no está en Git **se genera en la VM**:

| En Git (se descarga) | Se genera en la VM (nunca se sube) |
|---|---|
| `Dockerfile`, `docker-compose.yml`, `Makefile` | `.env` (token y bindings) → `make secrets` |
| `cmd/`, `internal/`, `vendor/` (backend Go) | `config/.admin_pass`, `config/.htpasswd` → `make secrets` |
| `frontend/` (React + nginx) | `config/certs/` (certificado TLS) → `make secrets` |
| `config/syslog-ng.conf` | `data/` (SQLite) y `logs/` (auth.log) → `make up` |
| `scripts/` (secretos, doctor, smoke, evidencias) | `evidence/`, `lab-cases.csv` → pruebas |
| `lab/` (pyme-srv y Kali), `docs/` | `config/GeoLite2-City.mmdb` (opcional, MaxMind) |

**a) Clonar por HTTPS** en 🛡️ **SENTINEL** (repositorio público, sin llave):

```bash
sudo mkdir -p /opt/sentinel-analytics && sudo chown "$USER":"$USER" /opt/sentinel-analytics
git clone https://github.com/ccedenotesa/sentinel-analytics.git /opt/sentinel-analytics
cd /opt/sentinel-analytics
git log --oneline -3
```

Si vas a usar la versión exacta de la tesis, ejecuta además `git checkout v2.1.0`.
Los pasos b) y c) solo hacen falta si el repositorio vuelve a ser privado.

**b) Llave de solo lectura (solo si el repositorio es privado).** Genera una llave en
`sentinel`:

```bash
ssh-keygen -t ed25519 -C "sentinel-vm-lab" -f ~/.ssh/id_ed25519 -N ""
cat ~/.ssh/id_ed25519.pub
```

Registra la llave en GitHub, desde el navegador del 🖥️ **ANFITRIÓN**, con la cuenta
`ccedenotesa`:

1. Abre el repositorio → **Settings → Deploy keys → Add deploy key**.
2. Title: `sentinel-vm-lab`.
3. Key: pega la línea `ssh-ed25519 …`.
4. **No** marques "Allow write access": la VM solo necesita leer.
5. Pulsa **Add key**.

**c) Clonar por SSH con la llave** en 🛡️ **SENTINEL**:

```bash
ssh -T git@github.com            # responde "Hi ccedenotesa/sentinel-analytics! ..." (acepta la huella con yes)
sudo mkdir -p /opt/sentinel-analytics && sudo chown "$USER":"$USER" /opt/sentinel-analytics
git clone git@github.com:ccedenotesa/sentinel-analytics.git /opt/sentinel-analytics
cd /opt/sentinel-analytics
git log --oneline -3
ls docs/MANUAL_PRUEBAS_VMWARE.md lab/pyme-srv/setup.sh lab/kali/run-case.sh
```

**Actualizar más adelante** (si hay cambios nuevos en el repositorio):

```bash
cd /opt/sentinel-analytics
git pull
make up            # reconstruye las imágenes y recrea los contenedores
make smoke
```

`git pull` no toca `.env`, `config/certs/`, `data/` ni `logs/`: están en `.gitignore`.
No hagas `make up` en medio de una campaña de pruebas (§5.2).

### 2.3 Secretos y configuración

```bash
cd /opt/sentinel-analytics
SENTINEL_BIND_IP=192.168.100.10 \
SENTINEL_HTTPS_PORT=8443 \
SENTINEL_SYSLOG_BIND_IP=192.168.100.10 \
SENTINEL_SYSLOG_PORT=514 \
SENTINEL_ALLOWED_ORIGINS=https://sentinel.lab.local:8443,https://192.168.100.10:8443 \
SENTINEL_TLS_HOSTS=localhost,127.0.0.1,sentinel.lab.local,192.168.100.10 \
make secrets
```

**Anota la contraseña** que imprime para el usuario `soc-local`. Queda guardada en
`config/.admin_pass`.

Agrega a `.env` las variables del laboratorio (`make secrets` no las escribe):

```bash
cat >> .env <<EOF
SENTINEL_UID=$(id -u)
SENTINEL_GID=$(id -g)
SENTINEL_TZ=America/Guayaquil
SENTINEL_BRUTE_THRESHOLD=5
SENTINEL_PORTSCAN_THRESHOLD=10
SENTINEL_OFFHOURS_START=8
SENTINEL_OFFHOURS_END=18
EOF
chmod 600 .env
grep -vE '^SENTINEL_API_TOKEN=' .env     # revisa sin mostrar el token
```

### 2.4 Firewall del host

```bash
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow from 192.168.100.0/24 to any port 22 proto tcp
sudo ufw allow from 192.168.100.0/24 to any port 8443 proto tcp
sudo ufw allow from 192.168.100.0/24 to any port 514 proto tcp
sudo ufw allow from 192.168.100.0/24 to any port 514 proto udp
sudo ufw --force enable
sudo ufw status verbose
```

> Los puertos que publica Docker no pasan por UFW. Lo que restringe 8443 y 514 a la
> red del laboratorio es el **bind** a `192.168.100.10` del `.env`. La prueba P10 lo
> comprueba; documéntalo en el capítulo.

### 2.5 Arrancar y validar

```bash
cd /opt/sentinel-analytics
make doctor        # debe terminar con 0 failures (warnings de GeoLite2/go/node son aceptables)
make up            # primera vez: construye imágenes (5–10 min, usa el adaptador NAT)
docker compose ps  # sentinel-backend (healthy), sentinel-frontend, rsyslog (healthy)
make smoke         # === All 10 Smoke Tests PASSED ===
```

### 2.6 Abrir el dashboard 🖥️ ANFITRIÓN

Navegador → `https://sentinel.lab.local:8443`. Acepta el certificado autofirmado (solo
laboratorio) y entra con `soc-local` y la contraseña de 2.3. El indicador de WebSocket
debe decir **online**.

✅ **Control:** `make smoke` 10/10, dashboard visible desde Windows.
📸 **Snapshot** de la VM: `sentinel-base` (VM → Snapshot → Take Snapshot).

---

## Fase 3 — VM PYME-SRV (servidor monitoreado)

### 3.1 Copiar los archivos de laboratorio 🏪 PYME-SRV

```bash
sudo apt update && sudo apt full-upgrade -y
scp -r soc@192.168.100.10:/opt/sentinel-analytics/lab ~/lab
```

### 3.2 Ejecutar el setup 🏪 PYME-SRV

```bash
read -rsp 'Contraseña para el usuario de prueba analista: ' LAB_PASS; echo
sudo SENTINEL_IP=192.168.100.10 LAB_NET=192.168.100.0/24 LAB_USER=analista \
     LAB_PASS="$LAB_PASS" bash ~/lab/pyme-srv/setup.sh
unset LAB_PASS
```

`setup.sh` deja configurado lo siguiente:

- Zona horaria y NTP.
- Usuario `analista` con sudo.
- SSH con contraseña.
- UFW: deny entrante salvo SSH desde la red de laboratorio, con el log de bloqueos
  ampliado a 60/min.
- rsyslog reenviando autenticación y `[UFW BLOCK]` a Sentinel por TCP.

Al final envía una línea de prueba `setup-check`.

### 3.3 Verificar 🏪 PYME-SRV

```bash
sudo ufw status verbose                          # Logging: on (low); 22/tcp desde 192.168.100.0/24
sudo iptables -S | grep 'UFW BLOCK'              # debe mostrar --limit 60/min --limit-burst 100
systemctl is-active rsyslog ssh                  # active / active
ss -tn dst 192.168.100.10:514                    # conexión ESTAB hacia Sentinel
```

### 3.4 Verificar la llegada 🛡️ SENTINEL

```bash
grep setup-check /opt/sentinel-analytics/logs/auth.log
```

✅ **Control:** aparece la línea `setup-check` en `logs/auth.log`. No genera un evento
en el dashboard: lleva la etiqueta `sentinel-setup` para no contaminar los conteos de la
campaña (antes se registraba como un fallo SSH desde `192.0.2.1`).
📸 **Snapshot** `pyme-base`.

---

## Fase 4 — VM Kali (atacante)

### 4.1 Herramientas y archivos 💀 KALI

```bash
sudo apt update
sudo apt install -y hydra nmap sshpass
scp -r soc@192.168.100.10:/opt/sentinel-analytics/lab ~/lab
scp soc@192.168.100.10:/opt/sentinel-analytics/scripts/smoke.sh ~/lab/smoke.sh
chmod +x ~/lab/kali/run-case.sh
```

### 4.2 Prueba de conectividad 💀 KALI

```bash
nc -zv 192.168.100.20 22        # pyme-srv SSH: succeeded
nc -zv 192.168.100.10 8443      # Sentinel dashboard: succeeded
```

✅ **Control:** ambos puertos responden.
📸 **Snapshot** `kali-base`.

---

## Fase 5 — Ejecutar las pruebas

### 5.1 Antes de empezar la campaña

📸 Toma un snapshot de las 3 VMs: `campana-AAAAMMDD`.

🛡️ **SENTINEL** — anota la hora de inicio de la campaña:

```bash
date -Is | tee ~/inicio-campana.txt
```

💀 **KALI** — deja la contraseña de `analista` en la sesión (no se escribe en archivos):

```bash
cd ~/lab
read -rs 'LAB_PASS?Contraseña de analista: '; echo; export LAB_PASS   # zsh (shell de Kali)
```

### 5.2 Rutina de cada repetición

Cada caso de ataque se ejecuta **3 veces** (`rep` = 1, 2, 3). Antes de **cada**
repetición:

🛡️ **SENTINEL**

```bash
cd /opt/sentinel-analytics && docker compose restart sentinel-backend
```

El reinicio limpia el cooldown de alertas (5 min por IP) y los contadores. No pierde
datos. **No** uses `docker compose up --force-recreate` en medio de la campaña: borra
los logs del contenedor, que es donde quedan las alertas.

> **Espera a que termine la herramienta de la repetición anterior** (Hydra tarda
> ~1 min 20 s) antes de reiniciar el backend. Si reinicias mientras sigue atacando,
> sus últimos intentos disparan la alerta en el backend recién arrancado y el cooldown
> de 5 min silencia la repetición siguiente. Así se perdió P4 r2 el 2026-11-13.
>
> El reinicio entre repeticiones es un artificio de la prueba: en operación real, una
> segunda oleada desde la misma IP antes de 5 min queda almacenada pero no genera una
> alerta nueva. Decláralo como limitación al reportar los resultados.

💀 **KALI**

```bash
bash kali/run-case.sh <CASO> <REP>       # ej.: bash kali/run-case.sh P4 1
```

Cada ejecución registra inicio, fin, IP atacante y alerta esperada en
`~/lab/lab-cases.csv`. La salida de la herramienta queda en `~/lab/lab-output/`.

🖥️ **ANFITRIÓN** — 📸 captura del dashboard (feed de alertas y gráfico del caso).

### 5.3 Casos

#### P1 — Despliegue (una vez) 🛡️ SENTINEL

```bash
cd /opt/sentinel-analytics
make doctor
docker compose ps
bash scripts/collect-evidence.sh P1 --smoke
```

**Esperado:** doctor sin fallos; 3 contenedores arriba; `smoke.txt` 10/10.

#### P2 — Acceso remoto (una vez) 💀 KALI

```bash
read -rs 'SMOKE_ADMIN_PASS?Contraseña Basic Auth soc-local: '; echo; export SMOKE_ADMIN_PASS   # zsh (shell de Kali)
SMOKE_BASE_URL=https://sentinel.lab.local:8443 SMOKE_ORIGIN=https://sentinel.lab.local:8443 \
  bash ~/lab/smoke.sh
unset SMOKE_ADMIN_PASS
```

Abre también Firefox en Kali → `https://sentinel.lab.local:8443`.

**Esperado:** `Smoke Tests PASSED (2 omitida(s))`; las pruebas 5 y 10 solo aplican en
el servidor. WebSocket **online** en la UI.

#### P3 — Línea base sin ataque (×3, **en horario laboral 08:00–18:00, lun–vie**) 💀 KALI

```bash
bash kali/run-case.sh P3 1      # luego 2 y 3, reiniciando el backend antes de cada una
```

**Esperado:** evento `ssh` / Éxito / `low` desde 192.168.100.30. **Ninguna alerta.**

**Medición de falsos positivos con actividad legítima real.** Tres repeticiones no
alcanzan para la meta de < 5 %: con 0 alertas hacen falta **72 sesiones** para que
el IC 95 % quede bajo el 5 %. Para eso está `kali/legit_real.sh` (72 sesiones SSH
con comandos habituales, 20 % con un error de clave previo, de 30 a 90 s entre
sesiones; dura de 70 a 90 min). Hazlo en un bloque **sin ningún ataque**, dentro de
la jornada configurada, y cuenta las alertas antes de recrear el contenedor. El
procedimiento completo está en `scripts/kpi_v2/README.md`.

#### P4 — Fuerza bruta con Hydra (×3) 💀 KALI

```bash
bash kali/run-case.sh P4 1
```

**Esperado:** alerta **Fuerza bruta** (crítica) desde 192.168.100.30; Top IPs muestra la
IP de Kali. También pueden aparecer alertas de usuario inexistente; es normal.

#### P5 — Usuarios inexistentes (×3) 💀 KALI

```bash
bash kali/run-case.sh P5 1
```

**Esperado:** alerta **Usuario inexistente** (alta) desde 192.168.100.30.

#### P6 y P7 — Fuera de horario (×3 cada uno)

Ejecútalos **fuera de horario real** (antes de 08:00, después de 18:00 o en fin de
semana), o cambia temporalmente el horario laboral para que "ahora" quede fuera:

🛡️ **SENTINEL** — antes de P6/P7 (guarda primero la evidencia de lo anterior):

> `docker compose up -d` **recrea** el contenedor del backend, y con él se pierden
> sus logs, que es donde están las alertas. Por eso hay que ejecutar
> `collect-evidence.sh` **antes de cada `up -d`** (aquí y al restaurar el horario).
> En la fase 6 se unen todos los `backend.log` guardados.

```bash
cd /opt/sentinel-analytics
bash scripts/collect-evidence.sh antes-P6 --since "$(cat ~/inicio-campana.txt)"
sed -i 's/^SENTINEL_OFFHOURS_START=.*/SENTINEL_OFFHOURS_START=0/; s/^SENTINEL_OFFHOURS_END=.*/SENTINEL_OFFHOURS_END=0/' .env
docker compose up -d sentinel-backend
```

💀 **KALI**

```bash
bash kali/run-case.sh P6 1       # login legítimo fuera de horario
bash kali/run-case.sh P7 1       # sudo remoto fuera de horario
```

**Esperado:** P6 → "Acceso fuera de horario: analista desde 192.168.100.30"; P7 →
"Acceso fuera de horario: analista (sudo local)".

🛡️ **SENTINEL** — al terminar P6/P7, guarda la evidencia y restaura el horario:

```bash
bash scripts/collect-evidence.sh despues-P7 --since "$(cat ~/inicio-campana.txt)"
sed -i 's/^SENTINEL_OFFHOURS_START=.*/SENTINEL_OFFHOURS_START=8/; s/^SENTINEL_OFFHOURS_END=.*/SENTINEL_OFFHOURS_END=18/' .env
docker compose up -d sentinel-backend
```

#### P8 — Escaneo de puertos con nmap (×3) 💀 KALI

```bash
bash kali/run-case.sh P8 1       # pide la contraseña de kali para sudo nmap
```

**Esperado:** alerta **Escaneo de puertos** (alta) desde 192.168.100.30; el gráfico
"Tráfico bloqueado por puerto" muestra barras; la vista Eventos filtrada por Firewall
muestra los bloqueos.

#### P9 — Resiliencia (una vez)

Todo lo de P9 se anota en `~/p9.txt` para poder reportarlo (el 2026-11-10 no se
guardaron las horas ni los conteos y la prueba quedó solo con evidencia indirecta).

**a) Reinicios sin duplicados.** 🛡️ **SENTINEL**

```bash
cd /opt/sentinel-analytics
cuenta() { sqlite3 "file:data/sentinel.db?mode=ro" "SELECT COUNT(*) FROM security_events;"; }
echo "P9a antes: $(date -Is) $(cuenta)" | tee -a ~/p9.txt
docker compose restart sentinel-backend && sleep 10 && docker compose restart sentinel-backend && sleep 10
echo "P9a despues: $(date -Is) $(cuenta)" | tee -a ~/p9.txt   # debe ser el mismo número
```

**b) Sentinel caído, sin pérdida.**

```bash
# 🛡️ SENTINEL
echo "P9b antes: $(date -Is) $(cuenta)" | tee -a ~/p9.txt
docker compose stop rsyslog
echo "P9b rsyslog detenido: $(date -Is)" | tee -a ~/p9.txt
```

```bash
# 💀 KALI
bash kali/run-case.sh P5 9
```

```bash
# 🛡️ SENTINEL — espera 2 minutos y vuelve a levantar
docker compose start rsyslog
echo "P9b rsyslog iniciado: $(date -Is)" | tee -a ~/p9.txt
sleep 60
echo "P9b despues: $(date -Is) $(cuenta)" | tee -a ~/p9.txt   # debe subir en 6 (3 intentos × 2 líneas)
```

**Esperado:** los intentos de P5 r9 aparecen tras levantar rsyslog. La cola de
`pyme-srv` los reenvía. `~/p9.txt` deja las horas de parada y arranque y los conteos.
`lab-report.py` excluye las repeticiones 9 del resumen de P5; P9 se reporta aparte, en
la tabla de resiliencia, con los datos de `~/p9.txt`.

#### P10 — Superficie expuesta (una vez) 💀 KALI

```bash
bash kali/run-case.sh P10 1
cat ~/lab/lab-output/P10-r1-*.log
```

**Esperado:** `8080/tcp` closed o filtered; `8443/tcp` open; `514/tcp` open; `514/udp`
`open|filtered`.

---

## Fase 6 — Recoger resultados

### 6.1 Llevar el registro de Kali a Sentinel 💀 KALI

```bash
scp ~/lab/lab-cases.csv soc@192.168.100.10:/opt/sentinel-analytics/
```

### 6.2 Calcular resultados y evidencias 🛡️ SENTINEL

```bash
cd /opt/sentinel-analytics
bash scripts/collect-evidence.sh campana-final --since "$(cat ~/inicio-campana.txt)" --smoke
# une los logs del backend de todas las recolecciones (P6/P7 recrean el contenedor)
cat evidence/*/backend.log | sort -u > evidence/backend-campana.log
python3 scripts/lab-report.py lab-cases.csv --alerts evidence/backend-campana.log
cp ~/p9.txt evidence/ 2>/dev/null || true
ls evidence/
```

`lab-report.py` imprime por repetición: detectado, latencia, eventos, alertas y falsos
positivos. También imprime el resumen por caso (detección x/3 y latencia media ±
desviación) y guarda `evidence/lab-report-<fecha>.csv`.

- `detectado = sin_datos` significa que el registro de alertas no cubre la ventana del
  caso: **no** es una detección ni un "0 falsos positivos". Repite el caso o busca el
  `backend.log` que lo cubra.
- Cada ventana termina, como máximo, en el inicio del caso siguiente, así que una alerta
  no puede contarse en dos repeticiones.
- En P7 solo cuenta la alerta del `sudo` ("sudo local"), no la del inicio de sesión.

`collect-evidence.sh` guarda en `evidence/<fecha>-campana-final/` los archivos
`compose-ps`, `docker-stats`, `doctor`, `smoke`, `alerts.log`, `events.csv` y
`summary.txt`, sin token ni contraseñas.

### 6.3 Copiar las evidencias a tu PC 🖥️ ANFITRIÓN

PowerShell:

```powershell
scp -r soc@192.168.100.10:/opt/sentinel-analytics/evidence C:\Users\Public\sentinel-evidence
scp -r kali@192.168.100.30:~/lab/lab-output C:\Users\Public\sentinel-evidence\kali-output
```

### 6.4 Volcar al Capítulo III

> El kit `documents/_obsoletos/Capitulo_III_Kit_Resultados.md` quedó superado: los resultados van
> al Capítulo IV de la tesis (OneDrive `Proyecto_titulacion/02_capitulos_md/`,
> Tablas 20 a 22). La tabla siguiente se conserva como guía de qué salida alimenta qué dato.

| Salida | Tabla del kit (`documents/_obsoletos/Capitulo_III_Kit_Resultados.md`) |
|---|---|
| Resumen de `lab-report.py` | 3.2 Detección, 3.3 Latencia, 3.4 Falsos positivos |
| P9 (conteos y demora) | 3.5 Resiliencia |
| `kali-output/P10-*.log` | 3.6 Superficie expuesta |
| `docker-stats.txt` | 3.7 Recursos |
| `doctor.txt`, `smoke.txt`, P2 | 3.8 Despliegue y acceso |
| Capturas | Figuras 3.1–3.10 |

> `evidence/` y `lab-cases.csv` contienen IPs y usuarios. No se suben al repositorio
> (están en `.gitignore`).

---

## Solución de problemas

| Síntoma | Dónde | Qué revisar |
|---|---|---|
| Las VMs no se ven | todas | Adaptador 1 en **VMnet2**; `ip -br addr`; IP y máscara `/24` |
| Sin Internet en la VM | todas | Adaptador NAT conectado; `ip route` debe tener default por el NAT |
| `make up` falla en `apt-get` o `npm ci` | SENTINEL | DNS del NAT: `resolvectl status`; reintenta `make up` |
| `docker: permission denied` | SENTINEL | Cerrar y abrir sesión tras `usermod -aG docker` |
| No llega `setup-check` | PYME-SRV / SENTINEL | `systemctl status rsyslog`; `sudo rsyslogd -N1`; `ss -tn dst 192.168.100.10:514`; en Sentinel `docker compose logs rsyslog` y `sudo ufw status` |
| P8 sin alerta de escaneo | PYME-SRV | `sudo iptables -S \| grep 'UFW BLOCK'` debe tener `60/min`; `sudo journalctl -k \| grep 'UFW BLOCK'` |
| Hydra hace pocos intentos | KALI | Ver `lab-output/P4-*.log`; `MaxStartups` de sshd; mantener `-t 4` |
| Una repetición sin alerta | SENTINEL | Faltó reiniciar el backend antes de la repetición (cooldown 5 min) |
| Latencias negativas o enormes | todas | `timedatectl` en Kali y Sentinel: NTP `yes`; sync de VMware Tools desactivado |
| Hora del evento desfasada 5 h | SENTINEL / PYME-SRV | `SENTINEL_TZ` en `.env` y zona de pyme-srv = `America/Guayaquil` |
| Dashboard no abre desde Windows | ANFITRIÓN | `hosts` de Windows; adaptador VMnet2 del anfitrión; certificado aceptado |
| WebSocket en "reconnecting" | SENTINEL | `SENTINEL_ALLOWED_ORIGINS` debe coincidir exacto con la URL del navegador |

---

## Checklist final

- [ ] Fase 0: VMnet2 sin DHCP; 3 VMs con VMnet2 + NAT; sync de hora de VMware desactivado.
- [ ] Fase 1: IP .10 / .20 / .30; `/etc/hosts`; `America/Guayaquil` y NTP sincronizado en las 3.
- [ ] Fase 2: `make doctor` sin fallos; `make smoke` 10/10; dashboard desde Windows; snapshot.
- [ ] Fase 3: `setup-check` llegó a Sentinel; UFW con `60/min`; snapshot.
- [ ] Fase 4: Kali alcanza 20:22 y 10:8443; snapshot.
- [ ] Fase 5: P1, P2, P9 y P10 una vez; P3–P8 tres repeticiones con reinicio del backend.
- [ ] Fase 6: `lab-report.py` ejecutado; evidencias copiadas a Windows; capturas tomadas.
- [ ] Datos volcados en el Capítulo IV de la tesis (Tablas 20–22, OneDrive `Proyecto_titulacion/02_capitulos_md/`).
