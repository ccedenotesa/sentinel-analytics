#!/usr/bin/env bash
# Actividad legítima REAL contra pyme-srv para medir falsos positivos (obs. 2.4).
# Se ejecuta en KALI, un día hábil, dentro de la jornada configurada en Sentinel
# (SENTINEL_OFFHOURS_START/END, por defecto 08:00-18:00), SIN ataques en curso.
# Uso:  export LAB_PASS=...   (contraseña de analista; no se guarda)
#       bash kali/legit_real.sh 72 ~/lab/legit-real-AAAAMMDD.csv
# Variables: PYME (def. 192.168.100.20), LAB_USER (def. analista), H_INI (def. 8) y
# FIN_SEGURO (def. 17): hora en que deja de abrir sesiones. Debe quedar al menos una hora
# antes de SENTINEL_OFFHOURS_END, porque cada sesión y su pausa duran hasta 1,5 min.
# Cada sesión: (20%) un intento con clave equivocada + acceso correcto + comandos normales.
set -u
N=${1:-72}; OUT=${2:-~/lab/legit-real-$(date +%Y%m%d).csv}
H=${PYME:-192.168.100.20}; U=${LAB_USER:-analista}
: "${LAB_PASS:?exporta LAB_PASS primero}"
H_INI=${H_INI:-8}; FIN_SEGURO=${FIN_SEGURO:-17}
[ "$(date +%u)" -ge 6 ] && { echo "Hoy es fin de semana: la regla de horario alerta por diseño. No ejecutar."; exit 1; }
echo "sesion,tipo,inicio,fin,resultado" > "$OUT"
for i in $(seq 1 "$N"); do
  h=$(date +%H); h=$((10#$h))
  if [ $h -lt $H_INI ] || [ $h -ge $FIN_SEGURO ]; then echo "Fuera de la franja segura ($H_INI:00 a $FIN_SEGURO:00). Detengo en la sesión $i."; break; fi
  t0=$(date -Is); tipo=normal
  if [ $((RANDOM % 5)) -eq 0 ]; then
    tipo=error_clave
    sshpass -p "clave-equivocada" ssh -o StrictHostKeyChecking=no -o PubkeyAuthentication=no -o NumberOfPasswordPrompts=1 "$U@$H" true 2>/dev/null
    sleep 2
  fi
  sshpass -p "$LAB_PASS" ssh -o StrictHostKeyChecking=no -o PubkeyAuthentication=no "$U@$H" \
    'uptime; df -h / | tail -1; ls ~ >/dev/null; systemctl is-active ssh' >/dev/null 2>&1
  r=$?; t1=$(date -Is)
  echo "$i,$tipo,$t0,$t1,$r" >> "$OUT"; echo "[$i/$N] $tipo rc=$r"
  sleep $((30 + RANDOM % 61))   # 30 a 90 s entre sesiones, como uso normal
done
echo "Listo: $OUT"
