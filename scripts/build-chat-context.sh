#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

DEST="${ROOT_DIR}/dist/chat-context"
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
ARCHIVE_BASE="${ROOT_DIR}/dist/sentinel-chat-context-${STAMP}"

rm -rf "$DEST"
mkdir -p "$DEST/artifacts"

copy_file() {
  local rel="$1"
  if [[ ! -f "$ROOT_DIR/$rel" ]]; then
    echo "[WARN] falta $rel; se omite del bundle"
    return
  fi
  mkdir -p "$DEST/artifacts/$(dirname "$rel")"
  cp "$ROOT_DIR/$rel" "$DEST/artifacts/$rel"
}

# docs/chat/ y la documentación interna se mantienen solo en local (fuera de Git desde 2026-11-27).
for f in CONTEXT_PACK.md PROMPTS.md; do
  if [[ -f "$ROOT_DIR/docs/chat/$f" ]]; then cp "$ROOT_DIR/docs/chat/$f" "$DEST/$f"; else echo "[WARN] falta docs/chat/$f; se omite del bundle"; fi
done

ARTIFACTS=(
  AGENTS.md
  .env.example
  docker-compose.yml
  Makefile
  Dockerfile
  frontend/Dockerfile
  frontend/nginx.conf.template
  frontend/package.json
  config/syslog-ng.conf
  scripts/gen-secrets.sh
  scripts/smoke.sh
  scripts/verify.sh
  scripts/check-docs.sh
  scripts/check-secrets.sh
  scripts/doctor.sh
  scripts/build-chat-context.sh
  scripts/simulate_attacks.py
  scripts/lab-report.py
  scripts/collect-evidence.sh
  lab/pyme-srv/setup.sh
  lab/pyme-srv/60-sentinel-forward.conf
  lab/kali/run-case.sh
  internal/config/config.go
  internal/api/server.go
  internal/api/handlers.go
  internal/api/auth.go
  internal/storage/sqlite.go
  internal/storage/queries.go
  internal/watcher/watcher.go
  internal/parser/parser.go
  internal/alerts/rules.go
  internal/alerts/engine.go
  internal/models/event.go
  internal/enrichment/severity.go
  cmd/sentinel/main.go
  docs/ESTADO_PROYECTO.md
  docs/CHANGELOG.md
  docs/TECHNICAL.md
  docs/DECISIONES.md
  docs/HARNESS.md
  docs/MANUAL_DESPLIEGUE_VM.md
  docs/MANUAL_PRUEBAS_VMWARE.md
  docs/CUMPLIMIENTO_LOPDP.md
)

for rel in "${ARTIFACTS[@]}"; do
  copy_file "$rel"
done

cat > "$DEST/README.md" <<EOF
# Sentinel Analytics EC — Chat context bundle

Generated: ${STAMP} UTC
Source: ${ROOT_DIR}

This bundle is sanitized for ChatGPT, Claude, Gemini or another external Chat.
It intentionally contains **no** .env, passwords, private keys, SQLite databases,
runtime logs, GeoLite2 database, node_modules or build output.

## How to use

1. Upload \`CONTEXT_PACK.md\` first.
2. Paste one prompt from \`PROMPTS.md\`.
3. Attach only the files under \`artifacts/\` that the prompt asks for.
4. Ask the model to mark assumptions and to list missing files instead of inventing details.

## Contents

- \`CONTEXT_PACK.md\` — canonical, self-contained project context.
- \`PROMPTS.md\` — audit, Ubuntu, Windows Server and cross-review prompts.
- \`artifacts/\` — source-of-truth files selected for review.
- \`MANIFEST.txt\` — generation metadata and file list.
- \`CHECKSUMS.sha256\` — integrity hashes.

## Security

Never add real secrets to the Chat. If a prompt requires a credential, use a
placeholder such as \`<ADMIN_PASSWORD>\` or \`<API_TOKEN>\`.

## Known limitations

- This bundle is not a Git export; the project may not be a Git repository.
- Windows Server steps still require validation on a real VM.
- The database may contain legacy duplicated events from before persistent watcher offsets (2026-11-09).
EOF

{
  echo "bundle=sentinel-chat-context"
  echo "generated_utc=${STAMP}"
  echo "source=${ROOT_DIR}"
  echo "host=$(uname -srm)"
  echo "go=$(go version 2>/dev/null || echo unavailable)"
  echo "node=$(node --version 2>/dev/null || echo unavailable)"
  echo "npm=$(npm --version 2>/dev/null || echo unavailable)"
  echo "docker=$(docker --version 2>/dev/null || echo unavailable)"
  echo "compose=$(docker compose version --short 2>/dev/null || echo unavailable)"
  echo
  echo "files:"
  (cd "$DEST" && find . -type f ! -name MANIFEST.txt ! -name CHECKSUMS.sha256 -print | sort)
} > "$DEST/MANIFEST.txt"

(
  cd "$DEST"
  find . -type f ! -name CHECKSUMS.sha256 -print0 | sort -z | xargs -0 sha256sum
) > "$DEST/CHECKSUMS.sha256"

if [[ -x "$ROOT_DIR/scripts/check-secrets.sh" ]]; then
  bash "$ROOT_DIR/scripts/check-secrets.sh" >/dev/null
fi

tar -czf "${ARCHIVE_BASE}.tar.gz" -C "$DEST" .

if command -v zip >/dev/null 2>&1; then
  (cd "$DEST" && zip -qr "${ARCHIVE_BASE}.zip" .)
fi

echo "[+] Chat context bundle: $DEST"
echo "[+] Tarball: ${ARCHIVE_BASE}.tar.gz"
if [[ -f "${ARCHIVE_BASE}.zip" ]]; then
  echo "[+] Zip: ${ARCHIVE_BASE}.zip"
fi
echo "[+] Size: $(du -sh "$DEST" | awk '{print $1}')"
echo "[+] Verify: make check-secrets"
