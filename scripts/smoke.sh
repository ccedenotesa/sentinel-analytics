#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

ENV_FILE="${ROOT_DIR}/.env"
PASS_FILE="${ROOT_DIR}/config/.admin_pass"

# Uso remoto (otra VM, sin secretos copiados): exporta SMOKE_ADMIN_PASS y
# SMOKE_BASE_URL. Sin .env, las pruebas 5 (backend no publicado) y 10 (token en
# el bundle) se omiten: solo pueden comprobarse en el servidor.
# En el servidor, la URL por defecto se arma con SENTINEL_BIND_IP y
# SENTINEL_HTTPS_PORT del .env (localhost si el bind es 127.0.0.1 o 0.0.0.0).
if [[ -z "${SMOKE_ADMIN_PASS:-}" && ! -f "$PASS_FILE" ]]; then
    echo "[-] Falta config/.admin_pass. Ejecuta 'make secrets' o exporta SMOKE_ADMIN_PASS."
    exit 1
fi

API_TOKEN=""
BIND_IP=""
HTTPS_PORT=""
if [[ -f "$ENV_FILE" ]]; then
    API_TOKEN=$(grep -E '^SENTINEL_API_TOKEN=' "$ENV_FILE" | cut -d '=' -f2- || true)
    BIND_IP=$(grep -E '^SENTINEL_BIND_IP=' "$ENV_FILE" | cut -d '=' -f2- || true)
    HTTPS_PORT=$(grep -E '^SENTINEL_HTTPS_PORT=' "$ENV_FILE" | cut -d '=' -f2- || true)
fi
# En el servidor, la URL por defecto sale del .env: si nginx está publicado en una IP
# concreta (p. ej. 192.168.100.10), localhost no responde.
case "$BIND_IP" in
    ""|127.0.0.1|0.0.0.0) DEFAULT_HOST="localhost" ;;
    *) DEFAULT_HOST="$BIND_IP" ;;
esac
ADMIN_USER="${SMOKE_ADMIN_USER:-soc-local}"
ADMIN_PASS="${SMOKE_ADMIN_PASS:-$(cat "$PASS_FILE" 2>/dev/null || true)}"
SKIPPED=0
BASE_URL="${SMOKE_BASE_URL:-https://${DEFAULT_HOST}:${HTTPS_PORT:-8443}}"
BASE_URL="${BASE_URL%/}"
ORIGIN="${SMOKE_ORIGIN:-$BASE_URL}"

echo "=== Starting Smoke Tests E2E (${BASE_URL}) ==="

# Wait for a previous rate-limit window to expire so repeat runs are deterministic.
WAITED=0
for _ in $(seq 1 65); do
    CODE=$(curl -k -s -o /dev/null -w "%{http_code}" "${BASE_URL}/" || true)
    if [[ "$CODE" != "429" ]]; then
        break
    fi
    WAITED=1
    sleep 1
done
# Salir del 429 solo significa que el exceso bajó de la ráfaga (20); las
# pruebas siguientes lo volverían a llenar. A 30 r/m el exceso se vacía en
# ~40 s: espera ese margen para que la corrida sea determinista.
if [[ "$WAITED" == "1" ]]; then
    echo "[i] rate limit activo de una corrida anterior; esperando 45 s..."
    sleep 45
fi
if [[ "$CODE" == "000" ]]; then
    echo "[-] No hay conexión con ${BASE_URL}. Revisa que los contenedores estén arriba y que la"
    echo "    URL coincida con SENTINEL_BIND_IP/SENTINEL_HTTPS_PORT, o defínela con SMOKE_BASE_URL."
    exit 1
fi

# 1. https://<host>:8443/ sin credenciales -> 401
echo -n "[1/10] ${BASE_URL}/ sin credenciales -> 401... "
CODE=$(curl -k -s -o /dev/null -w "%{http_code}" "${BASE_URL}/")
if [[ "$CODE" != "401" ]]; then
    echo "FAIL (got $CODE, expected 401)"
    exit 1
fi
echo "OK"

# 2. Con Basic Auth correcto -> 200
echo -n "[2/10] Con Basic Auth correcto -> 200... "
CODE=$(curl -k -s -u "${ADMIN_USER}:${ADMIN_PASS}" -o /dev/null -w "%{http_code}" "${BASE_URL}/")
if [[ "$CODE" != "200" ]]; then
    echo "FAIL (got $CODE, expected 200)"
    exit 1
fi
echo "OK"

# 3. Con Basic Auth incorrecto -> 401
echo -n "[3/10] Con Basic Auth incorrecto -> 401... "
CODE=$(curl -k -s -u "${ADMIN_USER}:wrongpassword" -o /dev/null -w "%{http_code}" "${BASE_URL}/")
if [[ "$CODE" != "401" ]]; then
    echo "FAIL (got $CODE, expected 401)"
    exit 1
fi
echo "OK"

# 4. /api/events con Basic Auth -> 200 (inyección de Bearer por proxy)
echo -n "[4/10] /api/events con Basic Auth -> 200... "
CODE=$(curl -k -s -u "${ADMIN_USER}:${ADMIN_PASS}" -o /dev/null -w "%{http_code}" "${BASE_URL}/api/events")
if [[ "$CODE" != "200" ]]; then
    echo "FAIL (got $CODE, expected 200)"
    exit 1
fi
echo "OK"

# 5. En el servidor (hay .env), el backend :8080 no debe estar publicado ni en localhost
#    ni en la IP de publicación.
if [[ -f "$ENV_FILE" ]]; then
    echo -n "[5/10] backend :8080 no publicado (localhost${BIND_IP:+ y $BIND_IP})... "
    for h in localhost ${BIND_IP:+$BIND_IP}; do
        [[ "$h" == "0.0.0.0" ]] && continue
        if curl -s --connect-timeout 2 "http://${h}:8080/api/health" >/dev/null 2>&1; then
            echo "FAIL (puerto 8080 expuesto en ${h})"
            exit 1
        fi
    done
    echo "OK"
else
    echo "[5/10] SKIP: comprobación de backend local no aplica a ${BASE_URL}"
    SKIPPED=$((SKIPPED + 1))
fi

# 6. Handshake WS a /api/alerts/ws con Basic Auth -> 101
echo -n "[6/10] Handshake WS con Basic Auth -> 101... "
WS_STATUS=$(curl -k -i -N \
    --http1.1 \
    -u "${ADMIN_USER}:${ADMIN_PASS}" \
    -H "Connection: Upgrade" \
    -H "Upgrade: websocket" \
    -H "Sec-WebSocket-Version: 13" \
    -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
    -H "Origin: ${ORIGIN}" \
    --connect-timeout 3 \
    --max-time 3 \
    "${BASE_URL}/api/alerts/ws" 2>/dev/null | head -n 1 | awk '{print $2}' || true)

if [[ "$WS_STATUS" != "101" ]]; then
    echo "FAIL (got '$WS_STATUS', expected 101; check SENTINEL_ALLOWED_ORIGINS=${ORIGIN})"
    exit 1
fi
echo "OK"

# 7. 40 peticiones rápidas sin credenciales -> alguna responde 429
echo -n "[7/10] Rate limit (40 peticiones rapidas a /) -> alguna responde 429... "
GOT_429=false
for i in {1..40}; do
    CODE=$(curl -k -s -o /dev/null -w "%{http_code}" "${BASE_URL}/" || true)
    if [[ "$CODE" == "429" ]]; then
        GOT_429=true
        break
    fi
done
if [[ "$GOT_429" != true ]]; then
    echo "FAIL (ninguna peticion devolvio 429)"
    exit 1
fi
echo "OK"

# 8. Bearer falso sin Basic -> 401 (el proxy no acepta tokens del cliente)
echo -n "[8/10] Bearer falso sin Basic -> 401... "
CODE=$(curl -k -s -H "Authorization: Bearer fake-token-that-should-be-overwritten" -o /dev/null -w "%{http_code}" "${BASE_URL}/api/events")
if [[ "$CODE" != "401" ]]; then
    echo "FAIL (got $CODE, expected 401)"
    exit 1
fi
echo "OK"

# 9. Cabecera Access-Control-Allow-Origin ausente
echo -n "[9/10] Access-Control-Allow-Origin ausente... "
CORS_HEADER=$(curl -k -s -I -u "${ADMIN_USER}:${ADMIN_PASS}" "${BASE_URL}/api/events" | grep -i "Access-Control-Allow-Origin" || true)
if [[ -n "$CORS_HEADER" ]]; then
    echo "FAIL (encontrada cabecera CORS: $CORS_HEADER)"
    exit 1
fi
echo "OK"

# 10. Escanea el JS compilado y confirma que NO contiene el valor de SENTINEL_API_TOKEN
echo -n "[10/10] SENTINEL_API_TOKEN ausente en JS frontend... "
if [[ -z "$API_TOKEN" ]]; then
    echo "SKIP (sin .env: ejecútala en el servidor)"
    SKIPPED=$((SKIPPED + 1))
else
if [[ -d "${ROOT_DIR}/frontend/dist" ]]; then
    if grep -r "$API_TOKEN" "${ROOT_DIR}/frontend/dist" >/dev/null 2>&1; then
        echo "FAIL (secreto encontrado en frontend/dist)"
        exit 1
    fi
fi
INDEX_HTML=$(curl -k -s -u "${ADMIN_USER}:${ADMIN_PASS}" "${BASE_URL}/")
if echo "$INDEX_HTML" | grep -q "$API_TOKEN"; then
    echo "FAIL (secreto encontrado en respuesta index.html)"
    exit 1
fi
echo "OK"
fi

if [[ "$SKIPPED" -gt 0 ]]; then
    echo "=== Smoke Tests PASSED ($SKIPPED omitida(s); ver SKIP arriba) ==="
else
    echo "=== All 10 Smoke Tests PASSED ==="
fi
