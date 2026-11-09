#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

ROTATE=false
if [[ "${1:-}" == "--rotate" ]]; then
    ROTATE=true
fi

ENV_FILE="${ROOT_DIR}/.env"
CONFIG_DIR="${ROOT_DIR}/config"
CERTS_DIR="${CONFIG_DIR}/certs"
ADMIN_PASS_FILE="${CONFIG_DIR}/.admin_pass"
HTPASSWD_FILE="${CONFIG_DIR}/.htpasswd"

env_existing() {
    local key="$1"
    if [[ -f "$ENV_FILE" ]]; then
        grep -E "^${key}=" "$ENV_FILE" 2>/dev/null | tail -n 1 | cut -d '=' -f2- || true
    fi
}

BIND_IP="${SENTINEL_BIND_IP:-$(env_existing SENTINEL_BIND_IP)}"
BIND_IP="${BIND_IP:-127.0.0.1}"
HTTPS_PORT="${SENTINEL_HTTPS_PORT:-$(env_existing SENTINEL_HTTPS_PORT)}"
HTTPS_PORT="${HTTPS_PORT:-8443}"
SYSLOG_BIND_IP="${SENTINEL_SYSLOG_BIND_IP:-$(env_existing SENTINEL_SYSLOG_BIND_IP)}"
SYSLOG_BIND_IP="${SYSLOG_BIND_IP:-127.0.0.1}"
SYSLOG_PORT="${SENTINEL_SYSLOG_PORT:-$(env_existing SENTINEL_SYSLOG_PORT)}"
SYSLOG_PORT="${SYSLOG_PORT:-514}"
ALLOWED_ORIGINS="${SENTINEL_ALLOWED_ORIGINS:-$(env_existing SENTINEL_ALLOWED_ORIGINS)}"
ALLOWED_ORIGINS="${ALLOWED_ORIGINS:-https://localhost:${HTTPS_PORT}}"
TLS_HOSTS="${SENTINEL_TLS_HOSTS:-$(env_existing SENTINEL_TLS_HOSTS)}"
TLS_HOSTS="${TLS_HOSTS:-localhost,127.0.0.1}"

mkdir -p "${CONFIG_DIR}" "${CERTS_DIR}"

write_managed_env() {
    local target="$1"
    cat > "$target" <<ENVEOF
SENTINEL_API_TOKEN=${API_TOKEN}
SENTINEL_ALLOWED_ORIGINS=${ALLOWED_ORIGINS}
SENTINEL_BIND_IP=${BIND_IP}
SENTINEL_HTTPS_PORT=${HTTPS_PORT}
SENTINEL_SYSLOG_BIND_IP=${SYSLOG_BIND_IP}
SENTINEL_SYSLOG_PORT=${SYSLOG_PORT}
SENTINEL_TLS_HOSTS=${TLS_HOSTS}
ENVEOF
}

if [[ "$ROTATE" = true || ! -f "$ENV_FILE" ]]; then
    API_TOKEN=$(openssl rand -hex 32)
    if [[ "$ROTATE" = true && -f "$ENV_FILE" ]]; then
        TMP_ENV=$(mktemp)
        TMP_MANAGED=$(mktemp)
        grep -vE '^(SENTINEL_API_TOKEN|SENTINEL_ALLOWED_ORIGINS|SENTINEL_BIND_IP|SENTINEL_HTTPS_PORT|SENTINEL_SYSLOG_BIND_IP|SENTINEL_SYSLOG_PORT|SENTINEL_TLS_HOSTS)=' "$ENV_FILE" > "$TMP_ENV" || true
        write_managed_env "$TMP_MANAGED"
        [[ -s "$TMP_ENV" ]] && printf '\n' >> "$TMP_ENV"
        cat "$TMP_MANAGED" >> "$TMP_ENV"
        rm -f "$TMP_MANAGED"
        mv "$TMP_ENV" "$ENV_FILE"
    else
        write_managed_env "$ENV_FILE"
    fi
    chmod 600 "$ENV_FILE"
    echo "[+] Generated .env with secure SENTINEL_API_TOKEN and deployment bindings"
else
    echo "[i] .env already exists (use --rotate to regenerate)"
    echo "[i] If this VM uses a non-default IP/port/origin, add the SENTINEL_* binding values manually."
fi

if [[ "$ROTATE" = true || ! -f "$HTPASSWD_FILE" || ! -f "$ADMIN_PASS_FILE" ]]; then
    USER="soc-local"
    PASS=$(openssl rand -base64 24)

    if command -v htpasswd >/dev/null 2>&1; then
        htpasswd -nbB "$USER" "$PASS" > "$HTPASSWD_FILE"
    else
        docker run --rm httpd:2.4 htpasswd -nbB "$USER" "$PASS" > "$HTPASSWD_FILE"
    fi
    if chgrp 101 "$HTPASSWD_FILE" 2>/dev/null; then
        chmod 640 "$HTPASSWD_FILE"
    else
        chmod 644 "$HTPASSWD_FILE"
    fi

    echo -n "$PASS" > "$ADMIN_PASS_FILE"
    chmod 600 "$ADMIN_PASS_FILE"

    echo "=========================================="
    echo "[!] Basic Auth Credentials Generated:"
    echo "    User:     ${USER}"
    echo "    Password: ${PASS}"
    echo "    Saved to: config/.admin_pass"
    echo "=========================================="
else
    if chgrp 101 "$HTPASSWD_FILE" 2>/dev/null; then
        chmod 640 "$HTPASSWD_FILE"
    else
        chmod 644 "$HTPASSWD_FILE"
    fi
    chmod 600 "$ADMIN_PASS_FILE"
    echo "[i] Credentials already exist (use --rotate to regenerate)"
fi

CERT_FILE="${CERTS_DIR}/cert.pem"
KEY_FILE="${CERTS_DIR}/key.pem"

if [[ "$ROTATE" = true || ! -f "$CERT_FILE" || ! -f "$KEY_FILE" ]]; then
    SAN=""
    CN=""
    IFS=',' read -r -a HOSTS <<< "$TLS_HOSTS"
    for raw in "${HOSTS[@]}"; do
        host="$(echo "$raw" | xargs)"
        [[ -z "$host" ]] && continue
        if [[ -z "$CN" ]]; then
            CN="$host"
        fi
        if [[ "$host" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
            SAN="${SAN},IP:${host}"
        else
            SAN="${SAN},DNS:${host}"
        fi
    done
    SAN="${SAN#,}"
    if [[ -z "$CN" ]]; then
        CN="localhost"
        SAN="DNS:localhost,IP:127.0.0.1"
    fi

    openssl req -x509 -newkey rsa:2048 -nodes -days 365 \
        -keyout "$KEY_FILE" \
        -out "$CERT_FILE" \
        -subj "/CN=${CN}" \
        -addext "subjectAltName=${SAN}" \
        2>/dev/null
    chmod 600 "$KEY_FILE"
    echo "[+] Self-signed TLS certificate generated in config/certs/"
    echo "    CN=${CN}"
    echo "    SAN=${SAN}"
else
    chmod 600 "$KEY_FILE" 2>/dev/null || true
    echo "[i] TLS certificates already exist (use --rotate to regenerate)"
    echo "[i] Cert SANs must include every hostname/IP clients use: ${TLS_HOSTS}"
fi
