# Manual de despliegue en dos VMs — Sentinel Analytics EC

Guía operativa para desplegar dos instancias **independientes** de Sentinel
Analytics EC: una en Ubuntu 24.04 LTS y otra en Windows Server 2022. Cada
instancia tiene su propio stack, SQLite, token, Basic Auth, certificado y backups.
No se comparten secretos, bases de datos ni logs entre ambas.

> **Pruebas de validación en VMware Workstation** (3 VMs: Sentinel, servidor PYME
> monitoreado y Kali atacante; casos P1–P10 para el Capítulo III): ver
> `docs/MANUAL_PRUEBAS_VMWARE.md`. Ese manual reutiliza la Parte A con la red
> `192.168.100.0/24` y la interfaz `ens33`.

> Estado: runbook de laboratorio listo para ejecutar en Ubuntu. Los pasos de
> Windows Server están documentados pero **requieren validación en una VM real**;
> este repositorio se mantiene en Linux. Marca como pendiente todo lo que no
> puedas ejecutar.

---

## 0. Convenciones y datos de ejemplo

| Dato | Ubuntu | Windows |
|---|---|---|
| Hostname/FQDN | `sentinel-a.lab.local` | `sentinel-b.lab.local` |
| IP de la VM | `192.168.56.21` | `192.168.56.22` |
| Usuario admin web | `soc-local` | `soc-local` |
| Puerto HTTPS | `8443` | `8443` |
| Syslog | `514/udp,tcp` | `514/udp,tcp` |
| Ruta del proyecto | `/opt/sentinel-analytics` | `~/sentinel-analytics` en WSL |
| Origen WebSocket | `https://sentinel-a.lab.local:8443` | `https://sentinel-b.lab.local:8443` |

Reemplaza estos valores por los de tu red. No copies `.env`, `config/.admin_pass`,
`config/.htpasswd`, `config/certs/` ni `data/` entre VMs.

### Puertos y exposición

| Puerto | Servicio | Exposición |
|---|---|---|
| `8443/tcp` | nginx TLS + Basic Auth | Usuarios; limitar a LAN/VPN |
| `514/udp,tcp` | syslog-ng | Fuentes de logs; limitar por red/VPN |
| `8080/tcp` | backend Go | **Solo red Docker; nunca publicar** |
| `443/tcp` interno | nginx en contenedor | Solo dentro de Docker |

### Variables mínimas

```dotenv
SENTINEL_API_TOKEN=<token-de-32+-caracteres>
SENTINEL_ALLOWED_ORIGINS=https://sentinel-a.lab.local:8443
SENTINEL_BIND_IP=192.168.56.21
SENTINEL_HTTPS_PORT=8443
SENTINEL_SYSLOG_BIND_IP=192.168.56.21
SENTINEL_SYSLOG_PORT=514
SENTINEL_UID=1000   # id -u del usuario que despliega
SENTINEL_GID=1000   # id -g
```

El backend corre sin root con `SENTINEL_UID:SENTINEL_GID`. `make up` ejecuta
`scripts/fix-perms.sh`, que deja `data/` en 700 (DB 600) y `logs/` en 750; si
encuentra archivos de root (instalaciones anteriores) hace `chown` con un
contenedor efímero.

`SENTINEL_TLS_HOSTS` solo lo usa `scripts/gen-secrets.sh`, no el runtime. No es
necesario dejarlo en `.env`, pero puedes conservarlo como documentación.

### Reglas que no se negocian

1. El backend no se publica en `8080`.
2. El token no se pone en el frontend ni en variables `VITE_*`.
3. `SENTINEL_ALLOWED_ORIGINS` debe coincidir exacto con la URL del navegador.
4. El certificado debe incluir el FQDN/IP usados por el cliente en el SAN.
5. `0.0.0.0` solo con firewall/VPN.
6. El puerto 514 no tiene autenticación.
7. Producción usa TLS real, VPN/MFA y backups cifrados.
8. Los offsets del watcher se persisten: reiniciar no reingesta `logs/auth.log`.
9. El watcher solo lee `logs/auth.log`; otros archivos de `logs/` (p. ej. `auth.log.1`) se ignoran.

---

# PARTE A — Ubuntu 24.04 LTS

## A1. Preparar la VM

Requisitos recomendados: 2 vCPU, 4 GB RAM, 20 GB de disco, IP estática, NTP y
acceso SSH restringido.

```bash
sudo apt update && sudo apt full-upgrade -y
sudo apt install -y curl ca-certificates gnupg lsb-release ufw sqlite3 unzip
sudo hostnamectl set-hostname sentinel-a
```

Configura IP estática con `netplan` (ajusta la interfaz, gateway y DNS). El nombre
de la interfaz depende del hipervisor: `ens18` en Proxmox/KVM, `ens33` en VMware y
`eth0` en Hyper-V. Confírmalo con `ip -br link`.

```yaml
# /etc/netplan/00-installer-config.yaml
network:
  version: 2
  ethernets:
    ens18:
      dhcp4: false
      addresses: [192.168.56.21/24]
      routes:
        - to: default
          via: 192.168.56.1
      nameservers:
        addresses: [1.1.1.1, 9.9.9.9]
```

```bash
sudo netplan try
sudo netplan apply
timedatectl set-timezone America/Guayaquil
sudo systemctl enable --now systemd-timesyncd
timedatectl status
```

Firewall (ajusta la red de gestión y la de logs):

```bash
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow from 192.168.56.0/24 to any port 22 proto tcp
sudo ufw allow from 192.168.56.0/24 to any port 8443 proto tcp
sudo ufw allow from 192.168.56.0/24 to any port 514 proto udp
sudo ufw allow from 192.168.56.0/24 to any port 514 proto tcp
sudo ufw enable
sudo ufw status verbose
```

No abras 8443/514 a Internet. Para administración remota, usa VPN.

## A2. Instalar Docker Engine y Compose

No uses el paquete `docker.io` de Ubuntu si necesitas una versión moderna; usa el
repositorio oficial de Docker.

```bash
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
newgrp docker
docker run --rm hello-world
docker compose version
```

Cierra y abre la sesión si `docker` sigue pidiendo sudo.

## A3. Copiar el proyecto sin secretos

Desde tu estación, copia el árbol excluyendo runtime y secretos. Ejemplo con
`rsync`:

```bash
rsync -av --delete \
  --exclude '.env' \
  --exclude 'config/.admin_pass' \
  --exclude 'config/.htpasswd' \
  --exclude 'config/certs/' \
  --exclude 'config/GeoLite2-City.mmdb' \
  --exclude 'data/' \
  --exclude 'logs/' \
  --exclude 'frontend/node_modules/' \
  --exclude 'frontend/dist/' \
  --exclude 'dist/' \
  ./sentinel-analytics/ usuario@192.168.56.21:/opt/sentinel-analytics/
```

En la VM:

```bash
sudo chown -R "$USER":"$USER" /opt/sentinel-analytics
cd /opt/sentinel-analytics
find scripts -name '*.sh' -exec chmod +x {} \;
```

No copies `.env` de otra máquina. Cada VM genera el suyo.

## A4. Generar secretos y certificado con SAN

Define todos los nombres por los que los clientes accederán al dashboard. El
primer host será el CN; todos entran al SAN.

```bash
cd /opt/sentinel-analytics
SENTINEL_BIND_IP=192.168.56.21 \
SENTINEL_HTTPS_PORT=8443 \
SENTINEL_SYSLOG_BIND_IP=192.168.56.21 \
SENTINEL_SYSLOG_PORT=514 \
SENTINEL_ALLOWED_ORIGINS=https://sentinel-a.lab.local:8443,https://192.168.56.21:8443 \
SENTINEL_TLS_HOSTS=localhost,127.0.0.1,sentinel-a.lab.local,192.168.56.21 \
bash scripts/gen-secrets.sh
```

El script:

- Crea `.env` con token, bindings, origins y la lista de SAN.
- Crea `config/.admin_pass` y `config/.htpasswd` para `soc-local`.
- Crea `config/certs/cert.pem` y `key.pem` con SAN.
- Aplica `600` a `.env`, `.admin_pass` y `key.pem`.
- Deja `.htpasswd` en `640` si puede asignar el GID 101 de nginx; si se ejecuta
  sin privilegios, usa `644`. El worker de nginx necesita leer ese archivo; no lo
  pongas en `600` o la UI devolverá 500.

Verifica sin imprimir el token ni la contraseña:

```bash
stat -c '%a %n' .env config/.admin_pass config/.htpasswd config/certs/key.pem
openssl x509 -in config/certs/cert.pem -noout -subject -ext subjectAltName
grep -E '^SENTINEL_(ALLOWED_ORIGINS|BIND_IP|HTTPS_PORT|SYSLOG_BIND_IP|SYSLOG_PORT)=' .env
```

No ejecutes `cat .env` en una sesión compartida ni pegues la salida en un chat.

Si el certificado o `.env` ya existen y necesitas regenerarlos, haz backup y usa
`--rotate` con todas las variables de despliegue:

```bash
cp .env .env.bak
SENTINEL_BIND_IP=192.168.56.21 \
SENTINEL_HTTPS_PORT=8443 \
SENTINEL_SYSLOG_BIND_IP=192.168.56.21 \
SENTINEL_SYSLOG_PORT=514 \
SENTINEL_ALLOWED_ORIGINS=https://sentinel-a.lab.local:8443,https://192.168.56.21:8443 \
SENTINEL_TLS_HOSTS=localhost,127.0.0.1,sentinel-a.lab.local,192.168.56.21 \
bash scripts/gen-secrets.sh --rotate
```

`--rotate` también rota el token y la contraseña. Conserva los valores actuales
de bindings, origins y TLS, y las líneas personalizadas de `.env`; las variables
de entorno que pases tienen prioridad. Actualiza a los usuarios y elimina
`.env.bak` de forma segura cuando termines.

## A5. GeoLite2

Descarga `GeoLite2-City.mmdb` desde MaxMind (requiere cuenta gratuita) y colócalo
en `config/GeoLite2-City.mmdb`:

```bash
sudo install -m 0644 GeoLite2-City.mmdb /opt/sentinel-analytics/config/GeoLite2-City.mmdb
```

Sin este archivo el stack funciona, pero `country`/`city` quedan vacíos.

## A6. Validar configuración y arrancar

```bash
cd /opt/sentinel-analytics
make doctor
make up
docker compose ps
make smoke
```

`make doctor` debe pasar sin fallos. Si reporta que el SAN no incluye la IP, revisa
`SENTINEL_TLS_HOSTS` y regenera el certificado. El backend debe quedar `healthy`.

## A7. Validación funcional

```bash
# Health directo por TLS (certificado autofirmado: -k solo en laboratorio)
curl -k https://sentinel-a.lab.local:8443/api/health

# Sin credenciales -> 401
curl -k -o /dev/null -w '%{http_code}\n' https://sentinel-a.lab.local:8443/

# Backend no expuesto
curl -s --connect-timeout 2 http://127.0.0.1:8080/api/health || echo '8080 no expuesto'
```

En navegador:

1. Abre `https://sentinel-a.lab.local:8443`.
2. Acepta la advertencia del certificado autofirmado solo en laboratorio.
3. Autentícate con `soc-local` y la contraseña de `config/.admin_pass`.
4. Verifica KPIs, tabla, heatmap y estado del WebSocket.
5. Genera eventos y confirma que aparecen:

```bash
python3 scripts/simulate_attacks.py --scenario brute_force --count 20 --delay 0.05
```

6. Comprueba `logs/auth.log` y la DB:

```bash
tail -n 5 logs/auth.log
sqlite3 data/sentinel.db "SELECT COUNT(*), MAX(timestamp) FROM security_events;"
```

Evidencia mínima: salida de `docker compose ps`, `make smoke`, health JSON y una
captura de la UI autenticada.

## A8. Acceso desde otra VM

En el cliente (otra VM Ubuntu o Windows):

1. Resuelve el FQDN:

```bash
# Linux/macOS
echo '192.168.56.21 sentinel-a.lab.local' | sudo tee -a /etc/hosts
# Windows PowerShell (admin)
Add-Content C:\Windows\System32\drivers\etc\hosts "192.168.56.21 sentinel-a.lab.local"
```

2. Prueba TLS y health:

```bash
curl -k https://sentinel-a.lab.local:8443/api/health
```

3. Para evitar `-k`, importa `config/certs/cert.pem` como CA de confianza **solo
   en el equipo de pruebas**. En producción usa una CA real.

4. Ejecuta smoke remoto. Basta copiar `scripts/smoke.sh` al cliente: no copies
   `.env` ni `config/.admin_pass`. La contraseña se pasa por variable:

```bash
read -rsp 'Contraseña Basic Auth (soc-local): ' SMOKE_ADMIN_PASS; echo
export SMOKE_ADMIN_PASS
SMOKE_BASE_URL=https://sentinel-a.lab.local:8443 \
SMOKE_ORIGIN=https://sentinel-a.lab.local:8443 \
bash smoke.sh
```

   Las pruebas 5 (8080 local) y 10 (token en el bundle) salen `SKIP`: solo aplican
   en el servidor.

Si el WebSocket falla, el origen no coincide. Debe ser idéntico al de la barra de
direcciones: esquema, host, puerto y sin `/` final. Si usas la IP, agrega también
`https://192.168.56.21:8443`.

## A9. Producción en Ubuntu

### TLS real

Reemplaza los archivos montados por nginx con el certificado de tu CA:

```bash
sudo cp fullchain.pem /opt/sentinel-analytics/config/certs/cert.pem
sudo cp privkey.pem   /opt/sentinel-analytics/config/certs/key.pem
sudo chmod 600 /opt/sentinel-analytics/config/certs/key.pem
make restart
make smoke
```

El certificado debe cubrir el FQDN real. No uses el autofirmado en producción.
Alternativas válidas: certificado corporativo, CA interna o reverse proxy con TLS
real delante de nginx.

### VPN y MFA

No publiques 8443 a Internet. Opciones:

- VPN (WireGuard, Tailscale, VPN corporativa) y acceso al dashboard solo por la
  interfaz VPN.
- Reverse proxy con SSO/MFA delante de nginx.
- Basic Auth se conserva como segunda barrera, no como única autenticación.

Documenta quién tiene acceso, cómo se revoca y dónde quedan los logs de acceso.

### Hardening mínimo

```bash
sudo ufw status verbose
sudo apt update && sudo apt upgrade -y
sudo systemctl status docker
docker compose ps
```

- SSH solo por clave y desde la red de gestión.
- Deshabilita login root y password auth en SSH.
- Mantén Docker y el host actualizados.
- Revisa `docker compose logs` y el crecimiento de `logs/` y `data/`.
- No publiques 514/8080 fuera de la red necesaria.
- Configura NTP; el reloj afecta timestamps, TLS y alertas.

### Backups

Backup consistente con el backend detenido (evita copiar WAL a medias):

```bash
cd /opt/sentinel-analytics
sudo install -d -m 700 /var/backups/sentinel
docker compose stop sentinel-backend
sudo tar -czf "/var/backups/sentinel/data-$(date +%F-%H%M).tar.gz" data
docker compose start sentinel-backend
```

Backup de configuración y secretos, cifrado y separado:

```bash
sudo tar -czf - .env config/.admin_pass config/.htpasswd config/certs \
  | gpg -c --output "/var/backups/sentinel/secrets-$(date +%F).tar.gz.gpg"
```

Prueba el restore en una VM limpia. Un backup no probado no cuenta.

Restore:

```bash
cd /opt/sentinel-analytics
make down
sudo tar -xzf /var/backups/sentinel/data-AAAA-MM-DD-HHMM.tar.gz -C .
sudo rm -f data/sentinel.db-wal data/sentinel.db-shm
make up
make smoke
```

### Retención de 90 días (manual)

No existe TTL automático. Con el backend detenido y backup previo:

```bash
cd /opt/sentinel-analytics
docker compose stop sentinel-backend
sudo sqlite3 data/sentinel.db \
  "DELETE FROM security_events WHERE datetime(timestamp) < datetime('now','-90 days'); VACUUM;"
docker compose start sentinel-backend
```

`VACUUM` requiere espacio libre temporal. Si la DB es grande, programa la ventana
y verifica el espacio antes.

### Posición de lectura y duplicados

Desde 2026-11-09 el watcher guarda su posición en `ingest_offsets` (por inodo) y
reiniciar no reingesta. Solo una DB creada antes de esa fecha y no actualizada
desde entonces reingesta `logs/auth.log` una última vez al primer arranque; la DB
de desarrollo ya se purgó el 2026-11-09.

- Haz backup antes de actualizar.
- Rotar `logs/auth.log` no duplica eventos: el watcher solo lee `auth.log`
  (ignora `auth.log.1` y cualquier otro archivo de `logs/`) y un inodo nuevo de
  `auth.log` se lee desde el inicio.
- syslog-ng sigue escribiendo en el archivo renombrado hasta que lo reabre. Tras
  rotar, reinicia el receptor; lo que llegue a `auth.log.1` antes del reinicio
  no se ingiere:

  ```bash
  mv logs/auth.log logs/auth.log.1
  docker compose restart rsyslog
  ```

  Para no perder líneas, detén `rsyslog` antes del `mv` y arráncalo después
  (mientras está detenido, los envíos UDP se pierden). Antes de 2026-11-26 el
  watcher leía todos los archivos de `logs/` y esta rotación duplicaba lo ya
  ingerido.
- No borres la DB ni filas sin aprobación.

Posición de lectura actual:

```bash
sqlite3 data/sentinel.db "SELECT * FROM ingest_offsets;"
```

Inspección de duplicados:

```bash
sqlite3 data/sentinel.db \
  "SELECT ip_origin, username, timestamp, COUNT(*) c FROM security_events \
   GROUP BY ip_origin, username, timestamp HAVING c > 1 ORDER BY c DESC LIMIT 20;"
```

No ejecutes un `DELETE` masivo sin backup y revisión.

### Actualización y rollback

El código se actualiza con Git (`git pull` en la rama `main`). Antes de actualizar, conserva
el árbol actual y un backup de datos, porque la base de datos no está en Git:

```bash
sudo tar -czf /var/backups/sentinel/app-$(date +%F).tar.gz \
  --exclude=data --exclude=logs --exclude=.env --exclude=config/.admin_pass \
  --exclude=config/.htpasswd --exclude=config/certs .
```

Actualiza el código, luego:

```bash
make down
make up
make smoke
```

Rollback: restaura el árbol anterior y el backup de datos, `make down && make up`,
`make smoke`. Documenta la versión y el motivo.

### Rotación de secretos

```bash
cp .env .env.bak
SENTINEL_BIND_IP=192.168.56.21 \
SENTINEL_HTTPS_PORT=8443 \
SENTINEL_SYSLOG_BIND_IP=192.168.56.21 \
SENTINEL_SYSLOG_PORT=514 \
SENTINEL_ALLOWED_ORIGINS=https://sentinel-a.lab.local:8443 \
SENTINEL_TLS_HOSTS=localhost,127.0.0.1,sentinel-a.lab.local,192.168.56.21 \
bash scripts/gen-secrets.sh --rotate
make restart
make smoke
```

Rota token, contraseña y certificado. Actualiza a los usuarios y destruye el
backup temporal de secretos.

---

# PARTE B — Windows Server 2022

## B1. Decisión: WSL2 o Hyper-V

| Criterio | WSL2 + Docker Engine | Hyper-V + VM Ubuntu |
|---|---|---|
| Laboratorio/demo | Sí | Sí |
| Producción | No recomendado | Recomendado |
| IP estable | No (NAT; cambia) | Sí (red externa) |
| Acceso LAN | portproxy + firewall | Directo por IP de VM |
| Ciclo de vida | Ligado a WSL/Windows | Independiente y respaldable |
| Complejidad | Media | Media-alta |
| Soporte | Depende de WSL/Docker | Stack Linux estándar |

Ruta de laboratorio: WSL2. Ruta de producción: Hyper-V con Ubuntu 24.04 y luego
la Parte A. Server Core no soporta WSL2 para este escenario; usa Hyper-V.

## B2. Preparar Windows Server 2022

Requisitos: Desktop Experience, virtualización anidada habilitada en el
hipervisor anfitrión si aplica, 4 GB RAM, 40 GB libres, IP `192.168.56.22`.

PowerShell como administrador:

```powershell
Set-TimeZone -Id "SA Pacific Standard Time"
w32tm /resync
Get-Service w32time
```

Firewall (perfil Private; ajusta la red):

```powershell
New-NetFirewallRule -DisplayName "Sentinel HTTPS" -Direction Inbound `
  -Protocol TCP -LocalPort 8443 -Action Allow -Profile Private
New-NetFirewallRule -DisplayName "Sentinel Syslog UDP" -Direction Inbound `
  -Protocol UDP -LocalPort 514 -Action Allow -Profile Private
New-NetFirewallRule -DisplayName "Sentinel Syslog TCP" -Direction Inbound `
  -Protocol TCP -LocalPort 514 -Action Allow -Profile Private
```

No abras estos puertos en el perfil Public.

## B3. Instalar WSL2 y Ubuntu 22.04

```powershell
wsl --install -d Ubuntu-22.04
wsl --update
wsl --status
```

Reinicia si lo pide. Crea el usuario Linux `sentinel`.

Si `wsl --install` no está disponible en tu build de Server 2022, habilita las
características y reinicia:

```powershell
Enable-WindowsOptionalFeature -Online -FeatureName Microsoft-Windows-Subsystem-Linux -All
Enable-WindowsOptionalFeature -Online -FeatureName VirtualMachinePlatform -All
wsl --set-default-version 2
```

Luego instala la distro (`wsl --list --online`, `wsl --install -d Ubuntu-22.04`)
o importa una imagen. En Server Core esta ruta no aplica: usa Hyper-V.

Habilita systemd en la distro:

```bash
sudo tee /etc/wsl.conf >/dev/null <<'EOF'
[boot]
systemd=true
EOF
```

Desde PowerShell:

```powershell
wsl --shutdown
wsl -d Ubuntu-22.04
```

Comprueba:

```bash
systemctl is-system-running
cat /etc/os-release
```

Si `systemd` no arranca, revisa la versión de WSL (`wsl --update`) y vuelve a
intentarlo. Sin systemd, Docker no se gestiona como servicio.

## B4. Instalar Docker Engine en WSL (sin Docker Desktop)

```bash
sudo apt update && sudo apt full-upgrade -y
sudo apt install -y curl ca-certificates gnupg lsb-release sqlite3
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
newgrp docker
docker compose version
```

No instales Docker Desktop. El daemon corre dentro de la distro WSL.

## B5. Copiar el proyecto al filesystem de WSL

No ejecutes el proyecto desde `/mnt/c`; el I/O y los permisos son problemáticos.
Copia a `~/sentinel-analytics`.

Opción A, desde PowerShell con `tar`:

```powershell
tar -czf C:\Temp\sentinel-src.tar.gz `
  --exclude=sentinel-analytics/.env `
  --exclude=sentinel-analytics/config/.admin_pass `
  --exclude=sentinel-analytics/config/.htpasswd `
  --exclude=sentinel-analytics/config/certs `
  --exclude=sentinel-analytics/config/GeoLite2-City.mmdb `
  --exclude=sentinel-analytics/data `
  --exclude=sentinel-analytics/logs `
  --exclude=sentinel-analytics/frontend/node_modules `
  --exclude=sentinel-analytics/frontend/dist `
  --exclude=sentinel-analytics/dist `
  C:\ruta\sentinel-analytics
```

Dentro de WSL:

```bash
mkdir -p ~/sentinel-analytics
tar -xzf /mnt/c/Temp/sentinel-src.tar.gz -C ~/sentinel-analytics --strip-components=1
cd ~/sentinel-analytics
find scripts -name '*.sh' -exec chmod +x {} \;
```

Si los scripts tienen CRLF, conviértelos:

```bash
sudo apt install -y dos2unix
find scripts -name '*.sh' -exec dos2unix {} \;
```

No copies secretos de la VM Ubuntu. Esta instancia genera los suyos.

## B6. Secretos y certificado para Windows

El certificado lo sirve nginx dentro de WSL, pero el cliente accede por el FQDN/IP
del host Windows a través de portproxy. Incluye ambos:

```bash
cd ~/sentinel-analytics
SENTINEL_BIND_IP=0.0.0.0 \
SENTINEL_HTTPS_PORT=8443 \
SENTINEL_SYSLOG_BIND_IP=0.0.0.0 \
SENTINEL_SYSLOG_PORT=514 \
SENTINEL_ALLOWED_ORIGINS=https://sentinel-b.lab.local:8443,https://192.168.56.22:8443 \
SENTINEL_TLS_HOSTS=localhost,127.0.0.1,sentinel-b.lab.local,192.168.56.22 \
bash scripts/gen-secrets.sh
```

`SENTINEL_BIND_IP=0.0.0.0` es necesario para que el portproxy de Windows alcance
el puerto publicado en WSL. Es una puerta humana: el firewall de Windows debe
limitar el acceso a la LAN/VPN. Si solo accedes desde el mismo Windows, puedes
usar `127.0.0.1` y el reenvío local de WSL, sin portproxy ni `0.0.0.0`.

Verifica:

```bash
stat -c '%a %n' .env config/.admin_pass config/.htpasswd config/certs/key.pem
openssl x509 -in config/certs/cert.pem -noout -subject -ext subjectAltName
grep -E '^SENTINEL_(ALLOWED_ORIGINS|BIND_IP|HTTPS_PORT)=' .env
```

## B7. Arrancar y validar dentro de WSL

```bash
cd ~/sentinel-analytics
make doctor
make up
docker compose ps
make smoke
```

Validación local:

```bash
curl -k https://localhost:8443/api/health
curl -k -o /dev/null -w '%{http_code}\n' https://localhost:8443/
```

Si `make doctor` falla por espacio, RAM, NTP o firewall, corrige antes de seguir.
El health del backend debe estar `healthy`.

## B8. Publicar a la LAN con portproxy

Obtén la IP de WSL (cambia al reiniciar):

```bash
ip -4 -o addr show eth0 | awk '{print $4}' | cut -d/ -f1
```

En PowerShell administrador:

```powershell
$wslIp = (wsl -d Ubuntu-22.04 hostname -I).Trim().Split()[0]
Write-Host "WSL IP: $wslIp"

netsh interface portproxy delete v4tov4 listenport=8443 listenaddress=0.0.0.0 2>$null
netsh interface portproxy add v4tov4 listenport=8443 listenaddress=0.0.0.0 `
  connectport=8443 connectaddress=$wslIp
netsh interface portproxy show v4tov4
```

`portproxy` solo reenvía TCP. Si necesitas syslog remoto, usa TCP 514:

```powershell
netsh interface portproxy add v4tov4 listenport=514 listenaddress=0.0.0.0 `
  connectport=514 connectaddress=$wslIp
```

No existe reenvío UDP con `portproxy`; para syslog UDP usa Hyper-V con red puente
o envía por TCP. En producción no dependas de WSL2 para 514.

Comprueba el servicio de portproxy:

```powershell
Get-Service iphlpsvc
Start-Service iphlpsvc
```

Desde otro equipo:

```powershell
curl.exe -k https://sentinel-b.lab.local:8443/api/health
```

Agrega el FQDN al archivo `hosts` del cliente o usa DNS:

```powershell
Add-Content C:\Windows\System32\drivers\etc\hosts "192.168.56.22 sentinel-b.lab.local"
```

## B9. Tarea de arranque para WSL2

El IP de WSL cambia y el portproxy queda obsoleto. Crea un script en Windows:

```powershell
# C:\sentinel\refresh-portproxy.ps1
$ErrorActionPreference = "Stop"
$distro = "Ubuntu-22.04"
wsl -d $distro -u root -e systemctl start docker
Start-Sleep -Seconds 5
$wslIp = (wsl -d $distro hostname -I).Trim().Split()[0]
netsh interface portproxy delete v4tov4 listenport=8443 listenaddress=0.0.0.0 2>$null | Out-Null
netsh interface portproxy add v4tov4 listenport=8443 listenaddress=0.0.0.0 connectport=8443 connectaddress=$wslIp
Write-Output "portproxy 8443 -> $wslIp"
```

Registra una tarea al inicio (PowerShell administrador):

```powershell
schtasks /Create /TN "Sentinel WSL PortProxy" /SC ONSTART /RU SYSTEM /RL HIGHEST `
  /TR "powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\sentinel\refresh-portproxy.ps1"
```

Prueba la tarea:

```powershell
schtasks /Run /TN "Sentinel WSL PortProxy"
Get-ScheduledTask -TaskName "Sentinel WSL PortProxy" | Get-ScheduledTaskInfo
netsh interface portproxy show v4tov4
```

Este script es una plantilla: valida en tu VM que Docker arranca, que el usuario
`root` de WSL puede ejecutar `systemctl` y que el puerto responde tras reiniciar.
Si no puedes validarlo, no lo presentes como producción.

## B10. Producción en Windows: Hyper-V

1. Habilita Hyper-V (PowerShell administrador) y reinicia:

```powershell
Enable-WindowsOptionalFeature -Online -FeatureName Microsoft-Hyper-V-All -All
```

2. Crea un switch externo sobre la NIC física:

```powershell
New-VMSwitch -Name "SentinelExternal" -NetAdapterName "Ethernet" -AllowManagementOS $true
```

3. Crea una VM Generation 2 con Ubuntu Server 24.04: 2 vCPU, 4 GB RAM, 40 GB,
   switch `SentinelExternal`, IP `192.168.56.22` (o DHCP reservado).
4. Instala Ubuntu y sigue la **Parte A** dentro de la VM.
5. No reutilices el certificado ni el `.env` de la VM Ubuntu original; esta es
   otra instancia independiente.

Ventajas: IP estable, acceso LAN directo, snapshots, backups de VM y un stack Linux
estándar. Es la ruta recomendada para producción en Windows. Requiere validación
en hardware real.

## B11. Operación, backups y límites en Windows

- Backups: dentro de WSL, usa el procedimiento de la Parte A. Además, programa
  `wsl --export Ubuntu-22.04` para una imagen completa o usa snapshots de Hyper-V
  en producción.
- Restore WSL: `wsl --import` requiere detener la distro; es una operación
  destructiva. Haz backup del `.vhdx` antes.
- Reloj: WSL puede desviarse tras suspensión. Verifica `timedatectl` y
  `w32tm /resync` en Windows.
- Parser: no procesa Windows Event Log. No prometas esa cobertura.
- Syslog remoto: WSL2+portproxy no es fiable para UDP; usa Hyper-V.
- Firewall: el de Windows manda en el tráfico LAN; el de WSL no sustituye esa capa.
- Actualizaciones de WSL/Docker pueden cambiar el comportamiento; prueba tras
  actualizar.

---

# PARTE C — Operación común

## C1. Comandos de evidencia

```bash
make doctor
make verify
make smoke
docker compose ps
curl -k https://<host>:8443/api/health
sqlite3 data/sentinel.db "SELECT COUNT(*), MAX(timestamp) FROM security_events;"
```

Guarda la salida con fecha y versión. No pegues secretos.

## C2. Troubleshooting

### `make up` falla en `apt-get update` ("Temporary failure resolving")

- La construcción de la imagen no resuelve DNS, aunque el host y los contenedores
  sí lo hagan (visto en WSL2 el 2026-11-24).
- Construye las imágenes con la red del host y levanta sin reconstruir:
  `docker build --network host -t sentinel-analytics-sentinel-backend .`,
  `docker build --network host -t sentinel-analytics-sentinel-frontend ./frontend`,
  `bash scripts/fix-perms.sh` y `docker compose up -d`.

### La UI devuelve 401

- Basic Auth incorrecto o `.htpasswd` no montado.
- Verifica `config/.htpasswd` y reinicia `sentinel-frontend`.
- No confundas 401 de Basic Auth con 401 del Bearer interno.

### La UI devuelve 429

- Rate limit de nginx: 30 r/m, burst 20.
- Espera 60 segundos. `make smoke` ya espera la ventana.

### La UI devuelve 502

- Backend caído o sin health.
- `docker compose ps`, `docker compose logs sentinel-backend`.
- Verifica `SENTINEL_API_TOKEN` y que el backend escuche en `:8080` interno.

### WebSocket en “reconnecting”

- `SENTINEL_ALLOWED_ORIGINS` no coincide con la URL exacta.
- Revisa esquema, FQDN/IP, puerto y ausencia de `/` final.
- Revisa que el certificado cubra el host usado.
- En navegador, abre DevTools → Network → WS y mira el código del upgrade.

### Error de certificado

- El SAN no incluye el FQDN/IP. Regenera con `SENTINEL_TLS_HOSTS`.
- El cliente no confía en la CA autofirmada. Importa `cert.pem` solo en pruebas.
- En producción usa un certificado real; no distribuyas la clave privada.

### No llegan eventos

- `docker compose logs rsyslog`.
- `tail -f logs/auth.log`.
- Envía una línea de prueba desde otra VM:

```bash
logger --server 192.168.56.21 --port 514 --udp -p authpriv.info -t 'sshd[2222]' \
  "Failed password for root from 198.51.100.25 port 22 ssh2"
```

Por TCP (lo que usa rsyslog al reenviar), cambia `--udp` por `--tcp`. syslog-ng
acepta framing por salto de línea y por conteo de octetos.

Sin `logger --server`, usa el simulador por red desde cualquier equipo con Python:
`python3 scripts/simulate_attacks.py --scenario brute_force --syslog 192.168.56.21`.
El parser necesita el prefijo `sshd[<pid>]:`.

- Revisa firewall y que el puerto 514 esté bindeado a la interfaz correcta.
- Si el parser no reconoce el formato, no aparecerá; solo soporta Linux
  `sshd`/`sudo`/`su`.

### Duplicados tras reiniciar

- No es esperado desde 2026-11-09 (offsets persistidos) ni, desde 2026-11-26,
  al rotar `auth.log` dentro de `logs/`. Revisa
  `SELECT * FROM ingest_offsets;` y los logs `[watcher]` del backend.
- Si son filas antiguas (`source_offset IS NULL`), son heredadas: haz backup y
  decide si purgas con aprobación.

### SQLite “database is locked”

- No ejecutes `sqlite3` contra la DB mientras el backend escribe.
- Detén el backend para backup/purga.
- Revisa permisos de `data/` (`make fix-perms`; `SENTINEL_UID` debe ser dueño) y espacio en disco.

### GeoLite2 ausente

- El stack arranca sin geolocalización.
- Coloca `config/GeoLite2-City.mmdb` y reinicia el backend.
- No descargues la DB en un chat ni la publiques.

### Windows/WSL no responde en LAN

- `wsl --status`, `wsl --update`, `systemctl is-system-running`.
- Verifica la IP de WSL y vuelve a crear el portproxy.
- Revisa `iphlpsvc` y la regla de firewall del perfil correcto.
- Para syslog UDP, migra a Hyper-V.

## C3. Checklist de aceptación

### Ubuntu

- [ ] IP estática, DNS/hosts y NTP correctos.
- [ ] Docker Engine y Compose funcionan sin sudo.
- [ ] `.env` con token >=32, bindings y origins exactos.
- [ ] Certificado con SAN para FQDN/IP/localhost.
- [ ] `make doctor` sin fallos.
- [ ] `make up` y contenedores healthy.
- [ ] `make smoke` 10/10.
- [ ] Acceso desde otra VM con TLS y WebSocket.
- [ ] 8080 no expuesto; 514 restringido.
- [ ] Backup, restore y purga probados.
- [ ] Rotación de secretos documentada.

### Windows Server

- [ ] Virtualización/WSL2 o Hyper-V habilitados.
- [ ] systemd activo en WSL (o VM Hyper-V con Ubuntu).
- [ ] Docker Engine sin Docker Desktop.
- [ ] Proyecto en filesystem Linux, no en `/mnt/c`.
- [ ] Certificado con SAN del FQDN/IP de Windows.
- [ ] `make doctor` y `make smoke` en WSL/VM.
- [ ] portproxy + firewall probados tras reinicio (si WSL2).
- [ ] Acceso LAN validado.
- [ ] Backup/restore validados.
- [ ] Limitaciones (Event Log, UDP, IP dinámica) aceptadas por escrito.

## C4. Pendientes que este manual no resuelve

- TTL automático de 90 días.
- Parser de Windows Event Log.
- Validación en hardware Windows Server real.
- Prueba de carga y capacidad con volumen de producción.
- Validación legal LOPDP para el primer cliente.
