#!/usr/bin/env bash
# Ejecuta un caso de prueba controlado desde la VM Kali y registra su ventana
# de tiempo en lab-cases.csv (entrada de scripts/lab-report.py en Sentinel).
#
# Uso:
#   LAB_PASS='<contraseña de analista>' bash run-case.sh <caso> <repetición>
#
# Casos:
#   P3  login legítimo por SSH                 → sin alertas esperadas
#   P4  fuerza bruta con Hydra contra SSH      → brute_force
#   P5  intentos con usuarios inexistentes     → invalid_user
#   P6  login legítimo fuera de horario        → off_hours_access
#   P7  sudo remoto fuera de horario           → off_hours_access (sudo local)
#   P8  escaneo de puertos con nmap -sS        → port_scan
#   P10 superficie expuesta de Sentinel (nmap) → sin alertas; revisar puertos
#
# Variables: TARGET (pyme-srv, def. 192.168.100.20), SENTINEL (def. 192.168.100.10),
# LAB_NET (def. 192.168.100.0/24), LAB_USER (def. analista), LAB_PASS (P3, P6, P7),
# OUT (def. ./lab-cases.csv).
#
# SOLO contra las VMs propias del laboratorio: el script se niega a atacar
# direcciones fuera de LAB_NET.
set -euo pipefail

CASE="${1:-}"
REP="${2:-1}"
TARGET="${TARGET:-192.168.100.20}"
SENTINEL="${SENTINEL:-192.168.100.10}"
LAB_NET="${LAB_NET:-192.168.100.0/24}"
LAB_USER="${LAB_USER:-analista}"
OUT="${OUT:-$PWD/lab-cases.csv}"
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WORDLISTS="${WORDLISTS:-$HERE/../pyme-srv/wordlists}"

usage() { sed -n '2,24p' "$0" | sed 's/^# \{0,1\}//'; exit 2; }
[[ -n "$CASE" ]] || usage
[[ "$REP" =~ ^[0-9]+$ ]] || { echo "[-] repetición debe ser un número" >&2; exit 2; }

in_lab_net() {
  python3 -I -c 'import ipaddress,sys; sys.exit(0 if ipaddress.ip_address(sys.argv[1]) in ipaddress.ip_network(sys.argv[2], strict=False) else 1)' "$1" "$LAB_NET"
}
for ip in "$TARGET" "$SENTINEL"; do
  if ! in_lab_net "$ip"; then
    echo "[-] $ip está fuera de LAB_NET ($LAB_NET). Abortado." >&2
    exit 1
  fi
done

need() { command -v "$1" >/dev/null 2>&1 || { echo "[-] falta $1 (apt install $1)" >&2; exit 1; }; }
need_pass() { [[ -n "${LAB_PASS:-}" ]] || { echo "[-] define LAB_PASS para el caso $CASE" >&2; exit 1; }; }

SSH_OPTS=(-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null -o ConnectTimeout=5
          -o PreferredAuthentications=password -o PubkeyAuthentication=no -o NumberOfPasswordPrompts=1)

ATTACKER_IP="$(ip -4 route get "$TARGET" 2>/dev/null | sed -n 's/.* src \([0-9.]*\).*/\1/p')"
EXPECTED=""
DEST="$TARGET"
LOG_DIR="$(dirname "$OUT")/lab-output"
mkdir -p "$LOG_DIR"
TOOL_LOG="$LOG_DIR/${CASE}-r${REP}-$(date +%Y%m%d-%H%M%S).log"

START="$(date -Is)"
set +e
case "$CASE" in
  P3|P6)
    need sshpass; need_pass
    [[ "$CASE" == "P6" ]] && EXPECTED="off_hours_access"
    SSHPASS="$LAB_PASS" sshpass -e ssh "${SSH_OPTS[@]}" "${LAB_USER}@${TARGET}" 'hostname; date' >"$TOOL_LOG" 2>&1
    ;;
  P4)
    need hydra
    EXPECTED="brute_force"
    hydra -L "$WORDLISTS/users.txt" -P "$WORDLISTS/passwords.txt" -t 4 -I -o "$TOOL_LOG.hydra" \
      "ssh://${TARGET}" >"$TOOL_LOG" 2>&1
    ;;
  P5)
    need sshpass
    EXPECTED="invalid_user"
    for u in noexiste1 tienda_admin backup_ops; do
      SSHPASS="incorrecta" sshpass -e ssh "${SSH_OPTS[@]}" "${u}@${TARGET}" true >>"$TOOL_LOG" 2>&1
    done
    ;;
  P7)
    need sshpass; need_pass
    EXPECTED="off_hours_access"
    # La contraseña viaja por stdin a sudo -S, no en la línea de comandos remota.
    printf '%s\n' "$LAB_PASS" | SSHPASS="$LAB_PASS" sshpass -e ssh "${SSH_OPTS[@]}" \
      "${LAB_USER}@${TARGET}" 'sudo -S -p "" id' >"$TOOL_LOG" 2>&1
    ;;
  P8)
    need nmap
    EXPECTED="port_scan"
    # La redirección la hace el usuario (no root) a propósito: el log queda suyo.
    # shellcheck disable=SC2024
    sudo nmap -sS -Pn -n --top-ports 200 --max-rate 300 "$TARGET" >"$TOOL_LOG" 2>&1
    ;;
  P10)
    need nmap
    DEST="$SENTINEL"
    {
      echo "## TCP"
      sudo nmap -sS -Pn -n -p 22,514,8080,8443 "$SENTINEL"
      echo "## UDP"
      sudo nmap -sU -Pn -n -p 514 "$SENTINEL"
    } >"$TOOL_LOG" 2>&1
    ;;
  *)
    echo "[-] caso desconocido: $CASE" >&2
    usage
    ;;
esac
RC=$?
set -e
END="$(date -Is)"

if [[ ! -f "$OUT" ]]; then
  echo "case,rep,attacker_ip,target,expected_rule,start,end,tool_rc,tool_log" > "$OUT"
fi
echo "${CASE},${REP},${ATTACKER_IP},${DEST},${EXPECTED},${START},${END},${RC},$(basename "$TOOL_LOG")" >> "$OUT"

echo "[+] ${CASE} r${REP}: ${START} → ${END} (rc=${RC}), esperado: ${EXPECTED:-ninguna alerta}"
echo "[+] salida de la herramienta: $TOOL_LOG"
echo "[+] registro: $OUT"
echo "[i] Antes de la siguiente repetición reinicia el backend en Sentinel"
echo "    (docker compose restart sentinel-backend): el cooldown de alertas es de 5 min por IP."
