#!/usr/bin/env bash
# Prepara la VM pyme-srv (Ubuntu 24.04 LTS o posterior; validado en 26.04.1 LTS) del laboratorio VMware:
#   - zona horaria America/Guayaquil y NTP
#   - OpenSSH con autenticación por contraseña (necesaria para Hydra en laboratorio)
#   - usuario legítimo de prueba (LAB_USER) con sudo
#   - UFW: deny entrante salvo SSH desde la red de laboratorio, logging de bloqueos
#   - rsyslog reenviando auth/authpriv y [UFW BLOCK] a Sentinel por TCP
#
# Uso (en pyme-srv, como root):
#   sudo SENTINEL_IP=192.168.100.10 LAB_NET=192.168.100.0/24 LAB_USER=analista \
#        LAB_PASS='<contraseña de laboratorio>' bash setup.sh
#
# SOLO PARA LABORATORIO AISLADO: habilita contraseñas en SSH para poder
# ejecutar ataques controlados. No lo uses en un servidor real.
set -euo pipefail

: "${SENTINEL_IP:?define SENTINEL_IP (IP de la VM Sentinel)}"
: "${LAB_PASS:?define LAB_PASS (contraseña del usuario de laboratorio)}"
LAB_NET="${LAB_NET:-192.168.100.0/24}"
LAB_USER="${LAB_USER:-analista}"
TZ_NAME="${TZ_NAME:-America/Guayaquil}"
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ "$(id -u)" != "0" ]]; then
  echo "[-] ejecuta como root (sudo)" >&2
  exit 1
fi
if [[ ! "$SENTINEL_IP" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "[-] SENTINEL_IP no parece una IPv4: $SENTINEL_IP" >&2
  exit 1
fi

step() { printf '\n=== %s ===\n' "$1"; }

step "Paquetes"
apt-get update -q
DEBIAN_FRONTEND=noninteractive apt-get install -y -q openssh-server rsyslog ufw sudo

step "Hora: $TZ_NAME + NTP"
timedatectl set-timezone "$TZ_NAME"
# systemd-timesyncd no existe en todas las instalaciones (p. ej. si la VM usa
# chrony): no es motivo para abortar, pero la hora debe quedar sincronizada.
if ! systemctl enable --now systemd-timesyncd 2>/dev/null; then
  echo "[!] systemd-timesyncd no disponible; se asume otro cliente NTP (chrony)."
fi
timedatectl set-ntp true 2>/dev/null || true
if [[ "$(timedatectl show -p NTPSynchronized --value 2>/dev/null)" != "yes" ]]; then
  echo "[!] el reloj NO figura como sincronizado; revisa con: timedatectl status"
fi

step "Usuario de laboratorio: $LAB_USER"
if ! id "$LAB_USER" >/dev/null 2>&1; then
  useradd -m -s /bin/bash "$LAB_USER"
fi
echo "${LAB_USER}:${LAB_PASS}" | chpasswd
usermod -aG sudo "$LAB_USER"

step "SSH: contraseña habilitada (solo laboratorio)"
install -m 644 /dev/stdin /etc/ssh/sshd_config.d/60-sentinel-lab.conf <<'EOF'
# Laboratorio Sentinel: Hydra necesita autenticación por contraseña.
PasswordAuthentication yes
KbdInteractiveAuthentication no
PermitRootLogin no
MaxAuthTries 6
LogLevel INFO
EOF
# OpenSSH 9.8+ penaliza por defecto a la IP que acumula fallos
# (PerSourcePenalties) y Hydra aborta con "all children were disabled". Se
# desactiva solo si este sshd conoce la opción: en versiones anteriores es una
# directiva desconocida y sshd no arrancaría.
sshd_effective="$(sshd -T 2>/dev/null || true)"
if grep -qi '^persourcepenalties' <<<"$sshd_effective"; then
  echo 'PerSourcePenalties no' >> /etc/ssh/sshd_config.d/60-sentinel-lab.conf
fi
sshd -t
systemctl restart ssh

step "UFW: deny entrante, SSH solo desde $LAB_NET, logging de bloqueos"
# "ufw reset" borra todas las reglas previas. Si administras esta VM por SSH desde una
# red distinta de LAB_NET (p. ej. la NAT), perderás el acceso: hazlo desde la consola
# de VMware o desde una IP de LAB_NET.
if [[ -n "${SSH_CONNECTION:-}" ]]; then
  ssh_client_ip="${SSH_CONNECTION%% *}"
  echo "[!] Sesión SSH desde ${ssh_client_ip}. Tras el reset solo se permitirá SSH desde ${LAB_NET}."
  if [[ "${UFW_RESET_OK:-}" != "1" ]]; then
    echo "    Si esa IP no está en ${LAB_NET}, perderás la conexión. Repite con UFW_RESET_OK=1 para continuar."
    exit 1
  fi
fi
ufw --force reset >/dev/null
ufw default deny incoming
ufw default allow outgoing
ufw allow from "$LAB_NET" to any port 22 proto tcp
ufw logging low
# UFW limita el log de bloqueos a 3/min (ráfaga 10): un escaneo apenas
# superaría el umbral de port_scan. En laboratorio se amplía a 60/min, ráfaga 100.
# El cambio se aplica con "systemctl restart ufw": en el laboratorio,
# "ufw reload" regeneró las reglas y devolvió el límite a 3/min.
ufw --force enable
changed=0
for f in /etc/ufw/user.rules /etc/ufw/user6.rules /etc/ufw/before.rules /etc/ufw/after.rules; do
  [[ -f "$f" ]] || continue
  if grep -q -- '--limit 3/min --limit-burst 10' "$f"; then
    sed -i 's#--limit 3/min --limit-burst 10#--limit 60/min --limit-burst 100#g' "$f"
    changed=1
  fi
done
systemctl restart ufw
if [[ "$changed" == "0" ]]; then
  echo "[!] no se encontró el límite de log 3/min en /etc/ufw/*.rules; revisa con:"
  echo "    sudo iptables -S | grep 'UFW BLOCK'"
fi
# iptables muestra 60/min normalizado como 1/sec.
ufw_block_rules="$(iptables -S | grep -F 'UFW BLOCK' || true)"
if grep -q -- '--limit 3/min' <<<"$ufw_block_rules"; then
  echo "[!] el límite de log de UFW sigue en 3/min: el escaneo (P8) no alcanzará el umbral."
fi
iptables -S | grep -F 'UFW BLOCK' || true
ufw status verbose

step "rsyslog: reenvío a Sentinel ($SENTINEL_IP:514/tcp)"
sed "s/SENTINEL_IP/${SENTINEL_IP}/" "$HERE/60-sentinel-forward.conf" > /etc/rsyslog.d/60-sentinel-forward.conf
chmod 644 /etc/rsyslog.d/60-sentinel-forward.conf
rsyslogd -N1
systemctl restart rsyslog

step "Prueba de reenvío"
# Etiqueta propia (no "sshd"): la línea llega a Sentinel por la misma vía, pero el parser
# no la convierte en un evento SSH, así que no ensucia los conteos de las pruebas.
logger -p authpriv.info -t "sentinel-setup[$$]" "setup-check: prueba de reenvio desde $(hostname)"
echo "[+] Línea de prueba enviada. En Sentinel: grep setup-check logs/auth.log"
echo "[+] pyme-srv listo. Toma un snapshot de VMware: 'pyme-base'."
