#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

ENV_FILE="${ROOT_DIR}/.env"
PASS_FILE="${ROOT_DIR}/config/.admin_pass"

if [[ ! -f "$ENV_FILE" || ! -f "$PASS_FILE" ]]; then
    echo "[-] Missing .env or config/.admin_pass. Run 'make secrets' first."
    exit 1
fi

API_TOKEN=$(grep -E '^SENTINEL_API_TOKEN=' "$ENV_FILE" | cut -d '=' -f2-)
ADMIN_USER="${SMOKE_ADMIN_USER:-soc-local}"
ADMIN_PASS=$(cat "$PASS_FILE")
BASE_URL="${SMOKE_BASE_URL:-https://localhost:8443}"
BASE_URL="${BASE_URL%/}"
ORIGIN="${SMOKE_ORIGIN:-$BASE_URL}"

echo "=== Starting Smoke Tests E2E (${BASE_URL}) ==="

# Wait for a previous rate-limit window to expire so repeat runs are deterministic.
for _ in $(seq 1 65); do
    CODE=$(curl -k -s -o /dev/null -w "%{http_code}" "${BASE_URL}/" || true)
    if [[ "$CODE" != "429" ]]; then
        break
    fi
    sleep 1
done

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

# 5. En local, http://localhost:8080/api/health no debe estar expuesto.
if [[ "$BASE_URL" == "https://localhost:8443" || "$BASE_URL" == "https://127.0.0.1:8443" ]]; then
    echo -n "[5/10] http://localhost:8080/api/health rechazado desde host... "
    if curl -s --connect-timeout 2 http://localhost:8080/api/health >/dev/null 2>&1; then
        echo "FAIL (puerto 8080 está expuesto al host)"
        exit 1
    fi
    echo "OK"
else
    echo "[5/10] SKIP: comprobación de backend local no aplica a ${BASE_URL}"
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

echo "=== All 10 Smoke Tests PASSED ==="
