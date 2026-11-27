# Sentinel Analytics EC — Contexto Compartido

Este es el punto de entrada obligatorio para agentes y colaboradores. Si algo
contradice este archivo, gana el código fuente y debes actualizar la documentación.

## Identidad del proyecto

- Nombre: Sentinel Analytics EC
- Tipo: Security Analytics as a Service (SAaaS), dashboard SOC ligero
- Mercado: PYMES de e-commerce en Ecuador
- Instituto: TESA — Instituto Técnico Superior San Antonio
- Regulación: LOPDP Ecuador (Art. 9 base legal; Art. 4 definición de encargado;
  Art. 47 obligaciones del encargado; Art. 51 Registro Nacional)
- Versión: 2.1.0 (`internal/api/server.go`, `/api/health`)
- Fecha de este contexto: 2026-11-14

## Orden de fuentes de verdad

1. Código y configuración ejecutable.
2. `docs/TECHNICAL.md` para arquitectura y operación.
3. `docs/ESTADO_PROYECTO.md` para el estado actual.
4. `docs/CHANGELOG.md` para historial; no es una promesa de semver.
5. `docs/DECISIONES.md` para decisiones y tradeoffs.
6. `docs/MANUAL_DESPLIEGUE_VM.md` para Ubuntu/Windows.
7. `docs/HARNESS.md` para el protocolo de agentes, sensores y gates.

El código vive en el repositorio Git privado `ccedenotesa/sentinel-analytics`
(remoto `origin`, SSH; rama `main`). `git log` es el historial de commits y
`docs/CHANGELOG.md` el resumen legible; no inventes commits, ramas ni tags.
CI (`.github/workflows/verify.yml`) ejecuta `make verify` en cada push.

## Stack

- Backend: Go 1.22, módulo `sentinel-analytics`, `net/http` estándar.
- SQLite WAL con `mattn/go-sqlite3` v1.14.22; CGO obligatorio.
- WebSocket: `gorilla/websocket` v1.5.3.
- Watcher: `fsnotify` v1.7.0.
- GeoIP: `oschwald/maxminddb-golang` v1.13.1.
- Frontend: React 18.3 + TypeScript 5.6 + Vite 5.4 + Tailwind 3.4 + ECharts 6.1.
- Vistas: `dashboard`, `events`, `simulation`, `lopdp`; sidebar colapsable, sin React Router.
- Orquestación: Docker Compose con `sentinel-backend`, `sentinel-frontend` y
  `rsyslog` (syslog-ng).

## Estructura real

```text
sentinel-analytics/
├── cmd/sentinel/main.go          → entrada, pipeline, shutdown
├── internal/config/config.go     → SENTINEL_* y defaults
├── internal/models/event.go      → modelos Go
├── internal/parser/parser.go     → regex sshd/sshd-session/sudo/su y UFW
├── internal/enrichment/          → GeoIP y severidad
├── internal/alerts/              → reglas y engine WebSocket
├── internal/storage/             → SQLite, queries y tests
├── internal/watcher/             → fsnotify sobre auth.log y offsets persistidos en SQLite
├── internal/api/                 → rutas, auth, handlers, health
├── scripts/                      → secretos, smoke, verify, doctor, contexto
├── config/                       → syslog-ng, htpasswd, certs, GeoLite2
├── frontend/src/                 → App, componentes, hooks, API client
├── docs/                         → estado, técnico, harness, manual VM, chat
├── data/sentinel.db              → runtime, no versionar
└── logs/auth.log                 → runtime, no versionar
```

## Despliegue real

- `sentinel-backend`: API interna `:8080`, sin puerto publicado al host.
- `sentinel-frontend`: nginx en `:443` dentro del contenedor; publicado como
  `${SENTINEL_BIND_IP:-127.0.0.1}:${SENTINEL_HTTPS_PORT:-8443}`.
- `rsyslog` (`balabit/syslog-ng:4.12.0`): `514/udp` y `514/tcp`; bind configurable con
  `SENTINEL_SYSLOG_BIND_IP` y `SENTINEL_SYSLOG_PORT`. TCP acepta framing por
  salto de línea y por conteo de octetos (`transport("auto")`, ADR-014).
  `auth.log` se crea como `SENTINEL_UID:SENTINEL_GID` 640.
- `sentinel-backend` corre sin root como `${SENTINEL_UID:-1000}:${SENTINEL_GID:-1000}`,
  con `umask 077`. `make up` ejecuta `scripts/fix-perms.sh`: `data/` 700 (DB 600),
  `logs/` 750 (archivos 640).
- TLS autofirmado en `config/certs/`; Basic Auth con `config/.htpasswd`.
- nginx inyecta el Bearer token; el navegador nunca lo recibe.
- WebSocket valida `Origin` contra `SENTINEL_ALLOWED_ORIGINS`.
- No se emiten cabeceras CORS: el diseño es same-origin.
- Rate limit: 30 r/m, burst 20.

Topología objetivo: dos despliegues independientes, Ubuntu 24.04 y Windows Server
2022 (WSL2 para laboratorio; Hyper-V para producción). Cada uno con su propia DB,
TLS, credenciales y backups. El parser no procesa Windows Event Log.

## Comandos

```bash
make secrets      # .env, htpasswd y certificado autofirmado
make rotate-secrets # rota token, contraseña y certificado (destructivo)
make up           # fix-perms + build + arranque
make fix-perms    # data/ 700 (DB 600), logs/ 750 (640)
make down         # detener
make restart      # down + up
make logs         # logs del backend
make test         # go test ./cmd/... ./internal/... -v -count=1
make bench        # benchmarks del parser
make smoke        # smoke E2E de 10 pruebas
make verify       # tests, vet, build/lint, compose, docs, secretos
make verify-full  # verify + smoke
make doctor       # requisitos y configuración de la VM
make context      # bundle sanitizado para Chat
make simulate     # tráfico sintético
make clean        # down -v (destructivo)
```

Docker Compose requiere `COMPOSE_API_VERSION=1.51` en este entorno; el Makefile
lo aplica. Si el daemon no responde, revisa Docker y permisos del usuario.

## Variables

| Variable | Default | Nota |
|---|---|---|
| `SENTINEL_API_TOKEN` | — | Obligatorio, >=32 chars; `make secrets` |
| `SENTINEL_ALLOWED_ORIGINS` | `https://localhost:8443` | Origen exacto, CSV, sin barra final |
| `SENTINEL_BIND_IP` | `127.0.0.1` | Bind HTTPS de Compose |
| `SENTINEL_HTTPS_PORT` | `8443` | Puerto HTTPS publicado |
| `SENTINEL_SYSLOG_BIND_IP` | `127.0.0.1` | Bind syslog |
| `SENTINEL_SYSLOG_PORT` | `514` | Puerto syslog |
| `SENTINEL_UID` / `SENTINEL_GID` | `1000` | Usuario del backend; solo Compose y fix-perms |
| `SENTINEL_TLS_HOSTS` | `localhost,127.0.0.1` | SAN del certificado; solo gen-secrets |
| `SENTINEL_LOG_DIR` | `/var/log/remote` | `/app/logs` en contenedor |
| `SENTINEL_DB_PATH` | `sentinel.db` | `/app/data/sentinel.db` en contenedor |
| `SENTINEL_GEOIP_PATH` | `data/GeoLite2-City.mmdb` | `/app/config/...` en contenedor |
| `SENTINEL_API_ADDR` | `:8080` | Interno |
| `SENTINEL_WORKERS` | `4` | Definido, pero el pipeline actual es secuencial |
| `SENTINEL_BATCH_SIZE` | `100` | Inserts por transacción |
| `SENTINEL_BATCH_TIMEOUT_MS` | `1000` | Flush de lote incompleto |
| `SENTINEL_ALERT_COOLDOWN_S` | `300` | Cooldown global por regla/IP |
| `SENTINEL_BRUTE_THRESHOLD` | `5` | Fallos que escalan a crítico |
| `SENTINEL_OFFHOURS_START` | `8` | Inicio horario laboral |
| `SENTINEL_OFFHOURS_END` | `18` | Fin horario laboral |
| `SENTINEL_PORTSCAN_THRESHOLD` | `10` | Puertos distintos bloqueados/IP/min para `port_scan` |
| `SENTINEL_TZ` | `America/Guayaquil` | Zona de los timestamps syslog (sin zona ni año) |
| `VITE_API_URL` | vacío | Solo desarrollo; por defecto same-origin |

No reintroduzcas las variables antiguas de WebSocket ni tokens de frontend.
El token de API vive solo en `.env` y en el entorno de nginx; nunca en el bundle
público.

## API

- `GET /api/health` — sin auth, JSON con `status`, `service`, `version`.
- `GET /api/events` — Bearer; filtros `q`, `event_type`, `severity`, `result`,
  `ip`, `username`, `start`/`end` RFC3339, `limit` <=500, `offset` >=0;
  devuelve `X-Total-Count`.
- `GET /api/events/export?format=csv|json` — Bearer; mismos filtros, máx. 10.000.
- `GET /api/stats/summary` — Bearer; agregados exactos para KPIs.
- `GET /api/stats/failed-by-ip` — Bearer; top IPs.
- `GET /api/stats/heatmap` — Bearer; hora × día (hora local de `SENTINEL_TZ`).
- `GET /api/stats/port-traffic` — Bearer; bloqueos de firewall por puerto/protocolo.
- `GET /api/alerts/ws` — Bearer + Origin allowlist.

El backend no aplica CORS. El acceso de navegador es a través de nginx same-origin.

## Reglas de trabajo para agentes

1. Lee `AGENTS.md`, `docs/ESTADO_PROYECTO.md`, `docs/HARNESS.md` y el código
   relevante antes de editar.
2. No preguntes lo que se puede inferir del código.
3. No edites `.env`, `config/.admin_pass`, `config/.htpasswd`, `config/certs/`,
   `data/sentinel.db` ni `logs/` sin autorización explícita.
4. No agregues secretos, tokens reales ni datos personales a docs, tests o logs.
5. No inventes versiones, rutas, variables, endpoints ni soporte de Windows.
6. Usa `make verify` antes de declarar terminado un cambio de código.
7. Usa `make verify-full` si tocaste Docker, nginx, auth, red o dependencias.
8. Actualiza `docs/CHANGELOG.md` y, si cambia el estado, `docs/ESTADO_PROYECTO.md`.
9. Si cambias contrato de API, variables o puertos, actualiza AGENTS, TECHNICAL y
   el manual de despliegue en el mismo cambio.
10. Si un paso no se puede verificar aquí, dilo y regístralo como pendiente.

## Sensores y puertas humanas

- `make verify`: Go test/vet, frontend build/lint, compose config, docs,
  secretos.
- `make verify-full`: agrega smoke E2E.
- `make doctor`: valida la VM antes de desplegar.
- `make context`: genera el paquete sanitizado para Chat.
- Puertas humanas: exponer 8443/514, usar `0.0.0.0`, rotar secretos, cambiar
  TLS, habilitar WSL2/Hyper-V, purgar DB, desplegar producción y aprobar el
  manual final.

## Reglas de alerta

`internal/alerts/rules.go`: `brute_force` (critical, 5 min), `invalid_user` (high, 5 min),
`off_hours_access` (medium, 15 min) y `port_scan` (high, 5 min; ADR-015).

## Limitaciones conocidas

- TTL de 90 días documentado, sin borrado automático; purga manual e informativa.
- KPIs usan `/api/stats/summary`; timeline/tabla compacta usan una muestra de 250.
- RAT LOPDP imprimible con `window.print()`; no es certificación legal.
- Bundle frontend puede superar 500 kB.
- GeoLite2 se descarga manualmente; sin él no hay país/ciudad.
- Watcher con offsets persistidos (`ingest_offsets`, por inodo) desde 2026-11-09:
  reiniciar ya no reingesta. Las filas heredadas sin `source_offset` se purgaron
  el 2026-11-09 (backup en `data/backups/*.20261109-pre-purge`).
- Watcher limitado a `auth.log` (`watcher.LogFileName`) desde 2026-11-26: un
  `auth.log.1` u otro archivo de `logs/` se ignora, así que rotar con `mv` dentro
  de la carpeta ya no duplica eventos. syslog-ng sigue escribiendo en el archivo
  renombrado hasta reiniciar `rsyslog`; esas líneas no se ingieren.
- `SENTINEL_ALERT_COOLDOWN_S` se lee pero no se aplica: cada regla tiene su
  cooldown fijo en `internal/alerts/rules.go` (5/15/5 min).
- Parser solo Linux (`sshd` y `sshd-session` de OpenSSH 9.8+, `sudo`, `su` y bloqueos
  `[UFW BLOCK]`); Windows Event Log no soportado. Las reglas SSH solo aceptan origen IPv4.
- Laboratorio VMware (3 VMs, casos P1–P10): `docs/MANUAL_PRUEBAS_VMWARE.md`,
  `lab/`, `scripts/collect-evidence.sh` y `scripts/lab-report.py`. Campaña repetida
  sobre la etiqueta `v2.1.0`: entorno A el 2026-11-24 (`scripts/kpi_v2/`) y P3 a P8 en
  VMware el 2026-11-26 (P3 con `lab/kali/legit_real.sh`). Ver `docs/CHANGELOG.md`.
- Bind y certificado por defecto son localhost; para VM hay que cambiarlos.
- Sin validación comercial con una PYME.

## Seguridad y LOPDP

- El sistema procesa IP, usuario, timestamp y geolocalización derivada; no
  almacena contraseñas.
- Base legal: interés legítimo en seguridad (Art. 9) y encargado del tratamiento
  (definición en Art. 4; obligaciones en Art. 47) respecto de la PYME.
- El Art. 42 regula la Evaluación de Impacto, no el encargo ni el RAT. El
  Registro Nacional corresponde al responsable (Art. 51).
- Cada cliente/instancia debe tener su propia DB, TLS, credenciales y backups.
- Producción requiere TLS real, reverse proxy/VPN, MFA en el acceso, firewall,
  backups cifrados y revisión legal.
- El laboratorio puede usar self-signed, pero debe documentar la huella o
  instalar la CA local solo en el entorno de pruebas.

## Lecturas obligatorias

- `docs/HARNESS.md` — guías, sensores, gates y contrato de tarea.
- `docs/CUMPLIMIENTO_LOPDP.md` — matriz LOPDP/ciberseguridad y citas oficiales.
- `docs/TECHNICAL.md` — arquitectura, API, datos y operación.
- `docs/ESTADO_PROYECTO.md` — estado actual y pendientes.
- `docs/CHANGELOG.md` — historial reconstruido.
- `docs/DECISIONES.md` — topología dual, TLS, WSL2/Hyper-V y límites.
- `docs/MANUAL_DESPLIEGUE_VM.md` — runbook Ubuntu/Windows.
- `docs/chat/CONTEXT_PACK.md` — paquete para Chat externo.
