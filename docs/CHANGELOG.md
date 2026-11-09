# Changelog — Sentinel Analytics EC

Historial manual. No hay repositorio Git en este entorno; no inventes commits,
ramas ni tags. Las fechas son locales del proyecto.

Formato basado en Keep a Changelog, sin promesa estricta de semver.

---

## [Unreleased] — 2026-11-09

### Seguridad
- **Permisos de datos personales.** `data/sentinel.db` (+ `-wal`/`-shm`) estaba en
  `666`, `logs/` en `777` y el backend corría como `root` (`user: "0:0"`).
  - Backend sin root: `user: "${SENTINEL_UID:-1000}:${SENTINEL_GID:-1000}"`
    (nuevas variables, solo Compose; documentadas en `.env.example`).
  - `umask 077` en el proceso y `chmod 600` de la DB al abrirla.
  - Nuevo `scripts/fix-perms.sh` / `make fix-perms` (lo ejecuta `make up`):
    `data/` 700 + archivos 600, `logs/` 750 + 640; `chown` con contenedor
    efímero si hay archivos de root.
  - `check-secrets` (en `make verify`) valida esos modos.
  - Verificado: backend `uid=1000` healthy; `make simulate` +20 eventos; syslog
    UDP → `logs/` → API OK; `make smoke` 10/10.

### Corregido
- **Duplicados por reinicio del backend.** El watcher persistía offsets solo en
  memoria y cada reinicio reingestaba `logs/auth.log` (DB local: 2364 eventos
  para 286 líneas). Ahora:
  - Nueva tabla `ingest_offsets` (archivo, inodo, byte); se actualiza en la misma
    transacción que el lote de eventos.
  - Columnas `source_inode`/`source_offset` en `security_events` (migración
    automática con `ALTER TABLE`) e índice único `idx_source_position`.
  - El watcher solo procesa líneas completas y detecta rotación (inodo) y
    truncado.
  - Ver ADR-013. Las filas previas al cambio no se purgan automáticamente.

### Añadido
- Tests `internal/watcher/watcher_test.go` (reanudación, línea parcial,
  rotación, truncado) e `internal/storage/sqlite_test.go` (idempotencia,
  persistencia de offsets, migración de esquema antiguo).

### Verificado
- Docker: tras el primer arranque, 2 reinicios sin eventos nuevos (2651 → 2651);
  `make simulate` agrega 20 líneas → +20 eventos; nuevo reinicio estable (2671).
- Backup previo en `data/backups/*.20261109-pre-offsets` (no versionado).

### Cambiado
- `.gitignore` endurecido: excluye certificados/llaves (`*.crt`, `*.p12`…),
  volcados y backups (`*.sql`, `*.bak`, `*.sqlite*`, `*.csv`), logs, artefactos
  de build/test/cobertura, caches de Python, editores/SO y config local de
  agentes IA.
- `.opencode/` y `opencode.json` dejan de versionarse en el repositorio remoto
  (siguen existiendo en local; no son necesarios para compilar ni para `make test`).

## [Unreleased] — 2026-10-27

### Añadido
- `docs/CUMPLIMIENTO_LOPDP.md`: matriz LOPDP/ciberseguridad, fuentes oficiales, plazos, sanciones y auditoría de fuentes.
- `.opencode/agents/cumplimiento-regulatorio.md`: subagente read-only para apoyo al Encargado (LOPDP + ciberseguridad), sin sustituir al DPD ni emitir certificaciones.
- Autorización del subagente `cumplimiento-regulatorio` desde `asesor`.

### Cambiado
- Migración opencode a V1: `opencode.json` a `agent`/`permission`; agentes existentes a permisos V1.
- Corrección normativa: Art. 42 = Evaluación de Impacto; Encargado Arts. 4 y 47; RAT no sustituye Registro Nacional (Art. 51). Plazos 2/5/3 aclarados.
- `AGENTS.md`, `docs/TECHNICAL.md`, `docs/Manual_Visual_Sentinel_Analytics_EC.md`, `research/MARKET_RESEARCH_SENTINEL_EC.md`, `frontend/src/components/LopdpTab.tsx`, `docs/HARNESS.md`, `.opencode/agents/documentador.md` actualizados.

### Verificado
- `opencode debug config` y `opencode agent list` OK en V1.

## [Unreleased previo] — 2026-10-26

### Añadido

- Shell responsive con sidebar colapsable (`localStorage`) y drawer móvil con
  overlay, `Escape`, foco al cierre y cierre al elegir vista.
- Cuarta vista **Eventos / auditoría** con búsqueda (`q`), filtro
  `event_type`, severidad/resultado, paginación server-side, `X-Total-Count` y
  detalle `raw_line`.
- Endpoint `GET /api/stats/summary` con agregados exactos: totales, fallos,
  tasa, críticos, IPs únicas, último evento y `GROUP BY` de tipo/severidad.
- Endpoint `GET /api/events/export?format=csv|json` con los mismos filtros,
  límite de 10.000, BOM UTF-8 y escape de fórmulas CSV.
- RAT LOPDP imprimible con `window.print()` y CSS `@media print`; sin librería
  PDF ni servicios externos.
- Favicon local `public/sentinel.svg`; título de pestaña ajustado.
- Tests de storage/API para summary, conteos, filtros y exportación.

### Cambiado

- KPIs migrados de la muestra de `/api/events` a `/api/stats/summary`; el
  dashboard rotula que timeline/tabla usan una muestra de hasta 250 eventos.
- `useDateRange` envía RFC3339 en lugar de `YYYY-MM-DD`; se corrige el rango
  efectivo de 1h/6h.
- Tabla de eventos migrada de filtros/paginación en cliente a servidor.
- `Header` pasa de pestañas a topbar contextual; la navegación vive en el
  sidebar. Sin React Router.
- Documentación actualizada: manual visual, `TECHNICAL.md`, `ESTADO_PROYECTO.md`,
  `AGENTS.md`, `frontend/README.md` y marcado de `DESIGN.md` como referencia.
- `/api/events` acepta RFC3339 o fecha legacy y documenta `q`/`event_type`.

### Corregido

- El selector 1h/6h consultaba el día completo por enviar solo fecha.
- El total de eventos ya no depende del tamaño de la muestra; se usa el header
  `X-Total-Count` o el summary exacto.
- Exportación CSV neutraliza celdas que empiezan con `=`, `+`, `-`, `@`.
- La UI distingue “eventos críticos” (DB) de “alertas críticas” (WebSocket).

### Verificado

- `make verify` → PASS (Go test/vet, frontend build/lint, Compose, docs y
  secretos), 2026-10-26.
- Bundle frontend: 1.37 MB minificado / 454 kB gzip; warning de tamaño.

### Pendiente

- `make smoke` y `make doctor` no se repitieron en esta fecha.
- Validación visual en navegadores/dispositivos reales.
- Validación legal del RAT y prueba en VM limpia.

---

## [2.1.0] — 2026-10-25

### Añadido

- Endpoint `/api/health` con `service` y `version`; constantes `ServiceName` y
  `Version` en `internal/api/server.go`.
- Test `internal/api/health_test.go`.
- Footer del dashboard con `v2.1.0`.
- Harness engineering: `docs/HARNESS.md`, sensores `make verify`, `make doctor`,
  `make context`.
- `scripts/verify.sh`: tests Go (`./cmd/... ./internal/...`), vet, build/lint
  frontend, compose config, docs y secretos.
- `scripts/doctor.sh`: Docker, Compose, token, permisos, bindings, origins, SAN,
  GeoLite2, espacio, RAM, NTP y firewall.
- `scripts/build-chat-context.sh`: bundle sanitizado con manifiesto y checksums.
- `scripts/check-docs.sh`: valida fuentes canónicas y variables/puertos obsoletos.
- `scripts/check-secrets.sh`: permisos, fugas y archivos prohibidos en el bundle.
- `docs/chat/CONTEXT_PACK.md` y `docs/chat/PROMPTS.md` para ChatGPT/Claude/Gemini.
- `docs/MANUAL_DESPLIEGUE_VM.md`: runbook Ubuntu 24.04 y Windows Server 2022,
  laboratorio y producción.
- `docs/DECISIONES.md`: ADR de topología dual, WSL2/Hyper-V, TLS, token y límites.
- `.env.example` como referencia de variables actuales.

### Cambiado

- `docker-compose.yml` parametrizado:
  - `SENTINEL_BIND_IP`, `SENTINEL_HTTPS_PORT`.
  - `SENTINEL_SYSLOG_BIND_IP`, `SENTINEL_SYSLOG_PORT`.
  - `SENTINEL_ALLOWED_ORIGINS` reemplaza la variable WS antigua.
  - `SENTINEL_API_TOKEN` obligatorio para el frontend.
  - Backend sin publicar en el host.
- `Dockerfile` y `frontend/nginx.conf.template` alineados con
  `SENTINEL_ALLOWED_ORIGINS` y `server_name _`.
- `scripts/gen-secrets.sh`: genera `.env`, bindings, origins, htpasswd y
  certificado con SAN configurable; conserva secretos salvo `--rotate`.
- `scripts/smoke.sh`: 10 pruebas parametrizadas por `SMOKE_BASE_URL`,
  `SMOKE_ORIGIN` y `SMOKE_ADMIN_USER`; espera la ventana de rate limit.
- `Makefile`: targets `secrets`, `up`, `down`, `restart`, `logs`, `test`,
  `smoke`, `verify`, `verify-full`, `doctor`, `context`, `check-docs`,
  `check-secrets`, `bench`, `simulate`, `clean`.
- `AGENTS.md` reescrito a la realidad 2.1.0.
- `docs/TECHNICAL.md` corregido: arquitectura, puertos, variables, auth, CORS,
  TLS, parser y límites.
- `docs/ESTADO_PROYECTO.md` reemplazado por el estado 2026-10-25.
- `frontend/README.md` reemplazado por documentación real, no boilerplate Vite.

### Corregido

- Health devolvía `1.0.0`; ahora `2.1.0`.
- `TestHealthEndpoint` esperaba ausencia de `service`/`version`; se alineó con el
  contrato 2.1.0.
- `.htpasswd` en `600` impedía al worker de nginx leerlo (500). Ahora `640` con
  gid 101 o `644` como fallback sin privilegios.
- `gen-secrets.sh --rotate` preserva bindings, origins, TLS y líneas
  personalizadas de `.env`; antes las sobrescribía con defaults.
- `make test`/`make verify` limitan Go a `./cmd/... ./internal/...` para no
  escanear `frontend/node_modules` ni el bundle de Chat dentro de `dist/`.
- El manual Windows aclara que `portproxy` solo reenvía TCP y que syslog UDP
  requiere Hyper-V o TCP.
- Documentación describía frontend en `:3000`, backend publicado en `8080:8080`,
  CORS comodín y variables WS/token de frontend que ya no existen.
- Certificado localhost-only impedía acceso remoto; ahora SAN configurable.
- Smoke tests fallaban por rate limit al repetirse; ahora esperan la ventana.
- nginx ahora usa `server_name _` y reenvía `X-Forwarded-Host`.

### Limitaciones conocidas al cierre

- Windows Server no validado en hardware real.
- Offsets del watcher en memoria: reiniciar reingesta `logs/auth.log`.
- DB local con eventos simulados duplicados.
- Parser solo Linux; Windows Event Log no soportado.
- Sin TTL automático de 90 días.
- `SENTINEL_WORKERS` no paraleliza el pipeline.
- `StatsPortTraffic` sin endpoint.
- Bundle frontend puede superar 500 kB.
- Sin repositorio Git.
- Sin validación comercial con una PYME.

---

## [2.0.0] — 2026-09-02

### Añadido

- Rediseño visual del dashboard según manual de diseño.
- Componentes de KPIs, alertas, tabla de eventos, simulación, LOPDP, timeline,
  top atacantes, donut y heatmap.
- WebSocket con estados `online/reconnecting/offline`, backoff y reconexión
  manual.
- Heatmap con orden lunes-domingo y corrección SQL de `strftime`.
- Tests de parser, auth y heatmap.
- Docker Compose con backend, frontend y syslog-ng.
- Smoke tests E2E y simulación de ataques.

### Cambiado

- Migración del baseline Python a Go 1.22 + React 18.
- SQLite en modo WAL con inserciones por lote.
- Auth Bearer y proxy nginx.

---

## [1.0.0] — baseline académico

- Dashboard Python con Dash/Plotly, polling y parser básico.
- Pipeline de logs de autenticación y visualización inicial.
- Documento técnico y manual visual.
- Sin TLS, sin auth robusta y sin despliegue en dos VMs.

---

## Plantilla para próximos cambios

```markdown
## [X.Y.Z] — AAAA-MM-DD

### Añadido
- ...

### Cambiado
- ...

### Corregido
- ...

### Verificado
- `make verify` → ...
- `make smoke` → ...
- `make doctor` → ...

### Pendiente
- ...
```
