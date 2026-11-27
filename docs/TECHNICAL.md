# Sentinel Analytics EC — Documentación Técnica

**Security Analytics as a Service (SAaaS)** · SOC Dashboard ligero para PYMES de E-Commerce en Ecuador.

---

## Tabla de Contenido

- [1. Portada / README](#1-portada--readme)
- [2. Arquitectura del Sistema](#2-arquitectura-del-sistema)
- [3. Requisitos del Entorno](#3-requisitos-del-entorno)
- [4. Variables de Entorno](#4-variables-de-entorno)
- [5. Guía de Despliegue](#5-gua-de-despliegue)
- [6. API REST — Referencia](#6-api-rest--referencia)
- [7. WebSocket de Alertas](#7-websocket-de-alertas)
- [8. Modelo de Datos](#8-modelo-de-datos)
- [9. Reglas de Alertas](#9-reglas-de-alertas)
- [10. Motor de Parseo](#10-motor-de-parseo)
- [11. Enriquecimiento](#11-enriquecimiento)
- [12. Persistencia](#12-persistencia)
- [13. Frontend](#13-frontend)
- [14. Herramienta de Simulación](#14-herramienta-de-simulacin)
- [15. Testing y Benchmarks](#15-testing-y-benchmarks)
- [16. Troubleshooting](#16-troubleshooting)
- [17. Cumplimiento LOPDP](#17-cumplimiento-lopdp)
- [18. Glosario](#18-glosario)

---

## 1. Portada / README

![Status](https://img.shields.io/badge/status-active-green)

**Sentinel Analytics EC** es una plataforma de analítica de seguridad en tiempo real para PYMES de comercio electrónico en Ecuador. Recolecta logs de autenticación vía Syslog, los procesa en un motor **Golang** de baja latencia, los enriquece con geolocalización GeoIP, los almacena en SQLite en modo WAL, y presenta alertas en tiempo real mediante un dashboard **Dark Mode** con React y ECharts.

### Inicio rápido (Make)

| Comando | Descripción |
|---|---|
| `make up` | Construye y levanta los servicios en segundo plano con Docker |
| `make test` | Ejecuta los tests unitarios en Go |
| `make simulate` | Ejecuta simulación de tráfico y ataques (fuerza bruta, etc.) |
| `make down` | Detiene y remueve los contenedores de Docker |

### Arquitectura de alto nivel

```
┌─────────────────── RECOLECCIÓN ───────────────────┐
│  rsyslog/syslog-ng (puerto 514 UDP/TCP)           │
│  → /var/log/remote/auth.log → watcher (fsnotify)  │
└──────────────────────┬────────────────────────────┘
                       ▼
┌─────────────────── PROCESAMIENTO ─────────────────┐
│  parser → enriquecimiento → severidad → SQLite    │
│  → motor de alertas (WebSocket)                   │
└──────────────────────┬────────────────────────────┘
                       ▼
┌─────────────────── PRESENTACIÓN ──────────────────┐
│  nginx :443 → :8443 (TLS + Basic Auth + rate limit)│
│  API interna :8080 · WebSocket /api/alerts/ws      │
│  Frontend React + ECharts (same-origin)            │
└───────────────────────────────────────────────────┘
```

### Stack tecnológico

| Componente | Tecnología | Versión | Propósito |
|---|---|---|---|
| Motor de procesamiento | Go | 1.22 | Parseo seguro para concurrencia; pipeline secuencial |
| Notificación de archivos | fsnotify | v1.7.0 | Monitoreo kernel (inotify) de logs |
| WebSocket | gorilla/websocket | v1.5.3 | Stream de alertas en tiempo real |
| Base de datos | SQLite (mattn/go-sqlite3) | v1.14.22 | Persistencia en modo WAL |
| GeoIP | oschwald/maxminddb-golang | v1.13.1 | Geolocalización de IPs |
| Frontend | React + TypeScript | 18.3.1 / ~5.6.2 | Dashboard Single-Page App |
| Build frontend | Vite | 5.4.10 | Build y dev server |
| Estilos | Tailwind CSS | 3.4.1 | Diseño Dark Mode |
| Gráficos | ECharts + echarts-for-react | 6.1.0 / 3.0.6 | Visualizaciones |
| Iconos | lucide-react | 1.38.0 | Iconografía de UI |
| Contenedores | Docker Engine + Compose | v2+ / API 1.51 | Orquestación de servicios |

---

## 2. Arquitectura del Sistema

### 2.1 Pipeline de procesamiento

```
watcher → parser.ParseLine() → geo.Enrich() → severityEngine.Classify()
        → store.Insert() → alertEngine.Evaluate() → [WebSocket push si alerta]
```

### 2.2 Capas del sistema

- **Recolección (rsyslog/syslog-ng):** recibe logs vía UDP/TCP en el puerto 514, acepta `facility(auth, authpriv)` y, de `kern`, solo las líneas `[UFW BLOCK]` (ADR-015), y los escribe en `/var/log/remote/auth.log`.
- **Parseo (Go regex):** el `Watcher` con `fsnotify` (inotify) vigila el directorio, pero solo tail-a `auth.log` (constante `watcher.LogFileName`, el archivo que escribe syslog-ng); cualquier otro archivo de la carpeta, como un `auth.log.1` rotado, se ignora al arrancar y en los eventos. Solo procesa líneas completas (terminadas en `\n`); la posición de lectura (inodo + byte) se guarda en `ingest_offsets` en la misma transacción que los eventos, por lo que un reinicio continúa donde quedó y una rotación (inodo distinto) o truncado reinicia desde 0. Cada línea nueva pasa por `parser.ParseLine()`, que aplica 6 patrones regex compilados al arranque (UFW, SSH fallido, SSH aceptado, sudo, usuario inválido y su; los de SSH aceptan `sshd` y `sshd-session`). Los benchmarks del parser están disponibles con `make bench`; no representan por sí solos el throughput E2E con SQLite y GeoIP.
- **Enriquecimiento (GeoIP + severidad):** `geo.Enrich()` agrega país, ciudad, latitud y longitud; `severityEngine.Classify()` puede escalar la severidad según contexto acumulado (ventana deslizante).
- **Almacenamiento (SQLite WAL):** los eventos se insertan en lotes dentro de una transacción, con WAL para lecturas concurrentes.
- **Alertas (sliding window):** `alertEngine.Evaluate()` evalúa reglas (`brute_force`, `off_hours_access`, `invalid_user`, `port_scan`) y empuja alertas a los suscriptores WebSocket. Reemplaza el polling de 30 s (`dcc.Interval`) de la versión Python por push sub-segundo.
- **Presentación (React + ECharts):** el dashboard Dark Mode consume la API REST y el stream WebSocket.

### 2.3 Red Docker

```
   ┌──────────────────────┐   :443 interno   ┌──────────────────────┐
   │ sentinel-frontend    │◄─────────────────┤ navegador autenticado│
   │ nginx TLS/Basic Auth │  :8443 publicado │ (same-origin)        │
   └──────────┬───────────┘                  └──────────────────────┘
              │ proxy /api/* y /api/alerts/ws
              │ Authorization: Bearer inyectado
              ▼
   ┌──────────────────────┐
   │ sentinel-backend     │  :8080 solo en la red interna
   │ API + WebSocket      │  no publicado al host
   └──────────┬───────────┘
              │ lee
              ▼
   ┌──────────────────────┐   :514 UDP/TCP   ┌──────────────────────┐
   │ rsyslog (syslog-ng)  │◄─────────────────┤ fuentes de logs      │
   └──────────────────────┘                  └──────────────────────┘
              (red: sentinel-network, driver bridge)
```

El único acceso de usuario es `https://<host>:8443`. El backend nunca se publica
en el host. En una VM, `SENTINEL_BIND_IP` decide si el puerto queda en loopback o
en la interfaz de red; el firewall debe limitar el acceso.

### 2.4 Modelo de seguridad del acceso

- TLS termina en nginx; el certificado autofirmado vive en `config/certs/`.
- Basic Auth protege todo el sitio; el usuario de laboratorio es `soc-local`.
- nginx inyecta `Authorization: Bearer <SENTINEL_API_TOKEN>` en `/api/*`; el
  navegador nunca recibe el token.
- El backend valida Bearer en REST y en el upgrade WebSocket.
- El WebSocket valida `Origin` contra `SENTINEL_ALLOWED_ORIGINS`; debe coincidir
  exactamente con `scheme://host:puerto`, sin barra final.
- No se emiten cabeceras CORS: el flujo soportado es same-origin a través de
  nginx. Un frontend en otro origen requeriría un reverse proxy, no CORS.
- Rate limit: 30 r/m con burst 20; los smoke tests repetidos pueden recibir 429.

---

## 3. Requisitos del Entorno

| Componente | Requisito | Notas |
|---|---|---|
| Go | 1.22 | Solo para desarrollo/verificación local |
| CGO | Habilitado | Requerido por `mattn/go-sqlite3` |
| MaxMind GeoLite2 | `GeoLite2-City.mmdb` | Descarga manual; sin él no hay país/ciudad |
| Node.js | 22 (Docker `node:22-alpine`) | Build del frontend |
| Docker | Docker Engine + Compose v2+ | Tres servicios; no se usa Docker Desktop |
| syslog-ng | v3.38 (`balabit/syslog-ng`) | Recolector de logs |
| SO laboratorio | Ubuntu 24.04 LTS o Windows Server 2022 + WSL2 | Windows requiere validación en VM |
| RAM | 4 GB recomendados | 2 GB puede alcanzar para laboratorio, no para producción |
| Disco | 20 GB recomendados | DB, logs, imágenes y backups |
| Red | NTP, DNS y firewall | El reloj afecta timestamps y TLS |

Producción en Windows: se recomienda Hyper-V con una VM Ubuntu 24.04 por soporte,
red estable y ciclo de vida. WSL2 es aceptable para laboratorio; su IP interna
cambia al reiniciar y requiere portproxy.

Para desarrollo local sin contenedores, `npm run dev` no incluye proxy `/api`;
el flujo completo soportado es Docker Compose.

---

## 4. Variables de Entorno

Valores leídos de `internal/config/config.go`, `docker-compose.yml` y
`scripts/gen-secrets.sh`.

| Variable | Tipo | Default | Descripción |
|---|---|---|---|
| `SENTINEL_API_TOKEN` | string | — | Bearer interno obligatorio, >=32 chars |
| `SENTINEL_ALLOWED_ORIGINS` | CSV | `https://localhost:8443` | Allowlist exacta del Origin WebSocket |
| `SENTINEL_BIND_IP` | string | `127.0.0.1` | IP de publicación HTTPS en Compose |
| `SENTINEL_HTTPS_PORT` | int | `8443` | Puerto HTTPS publicado |
| `SENTINEL_SYSLOG_BIND_IP` | string | `127.0.0.1` | IP de publicación syslog |
| `SENTINEL_SYSLOG_PORT` | int | `514` | Puerto syslog UDP/TCP |
| `SENTINEL_UID` / `SENTINEL_GID` | int | `1000` | uid:gid sin privilegios del backend (Compose); dueño de `data/` y `logs/` |
| `SENTINEL_TLS_HOSTS` | CSV | `localhost,127.0.0.1` | SAN del certificado autofirmado |
| `SENTINEL_LOG_DIR` | string | `/var/log/remote` | Directorio de logs; `/app/logs` en contenedor |
| `SENTINEL_DB_PATH` | string | `sentinel.db` | Ruta SQLite; `/app/data/sentinel.db` en contenedor |
| `SENTINEL_GEOIP_PATH` | string | `data/GeoLite2-City.mmdb` | Ruta MaxMind |
| `SENTINEL_API_ADDR` | string | `:8080` | Escucha interna del backend |
| `SENTINEL_WORKERS` | int | `4` | Config histórica; el pipeline actual es secuencial |
| `SENTINEL_BATCH_SIZE` | int | `100` | Eventos por transacción |
| `SENTINEL_BATCH_TIMEOUT_MS` | int (ms) | `1000` | Flush de lote incompleto |
| `SENTINEL_ALERT_COOLDOWN_S` | int (s) | `300` | Cooldown por regla/IP |
| `SENTINEL_BRUTE_THRESHOLD` | int | `5` | Fallos que escalan a crítico |
| `SENTINEL_OFFHOURS_START` | int | `8` | Inicio de horario laboral |
| `SENTINEL_OFFHOURS_END` | int | `18` | Fin de horario laboral |
| `SENTINEL_PORTSCAN_THRESHOLD` | int | `10` | Puertos distintos bloqueados por IP y minuto que disparan `port_scan` |
| `SENTINEL_TZ` | string | `America/Guayaquil` | Zona IANA de los timestamps syslog |
| `VITE_API_URL` | string | vacío | Solo desarrollo; vacío = same-origin |

No existen variables de token para el frontend. Las variables WS antiguas fueron
retiradas; la fuente de verdad es `SENTINEL_ALLOWED_ORIGINS`. El token nunca debe
llegar al bundle del navegador.

### 4.1 Generación de secretos

```bash
make secrets
```

Genera `.env` (permisos 600), `config/.admin_pass`, `config/.htpasswd` y el
certificado autofirmado. Conserva secretos existentes salvo `--rotate`. Para
acceso remoto, define los SAN antes de generar:

```bash
SENTINEL_TLS_HOSTS=localhost,127.0.0.1,sentinel-a.lab.local,192.168.56.21 make secrets
```

---

## 5. Guía de Despliegue

### 5.1 Despliegue con Docker Compose

```bash
make secrets   # primera vez o rotación
make up        # COMPOSE_API_VERSION=1.51 docker compose up -d --build
make smoke     # 10 pruebas E2E
```

Servicios:

| Servicio | Imagen/Build | Puertos | Volúmenes |
|---|---|---|---|
| `sentinel-backend` | Dockerfile local | interno `:8080`, sin publicar | `./logs:/app/logs:ro` · `./data:/app/data` · `./config:/app/config:ro` |
| `sentinel-frontend` | `frontend/Dockerfile` (Vite→nginx) | `${SENTINEL_BIND_IP}:${SENTINEL_HTTPS_PORT} → 443` | `./config/certs:/etc/nginx/certs:ro` · `./config/.htpasswd:/etc/nginx/.htpasswd:ro` |
| `rsyslog` | `balabit/syslog-ng:4.12.0` | `${SENTINEL_SYSLOG_BIND_IP}:${SENTINEL_SYSLOG_PORT} → 514/udp,tcp` | `./logs:/var/log/remote` · `./config/syslog-ng.conf` |

El backend no se publica al host. El acceso es `https://<host>:8443`; en una VM
hay que cambiar `SENTINEL_BIND_IP`, el SAN del certificado y los origins.

### 5.1.1 Acceso desde otra VM

1. Asigna IP estática o reserva DHCP a la VM.
2. Define `SENTINEL_BIND_IP=<IP_VM>` o `0.0.0.0` con firewall.
3. Regenera el certificado con el FQDN/IP en `SENTINEL_TLS_HOSTS`.
4. Ajusta `SENTINEL_ALLOWED_ORIGINS=https://<FQDN>:8443,https://<IP>:8443`.
5. Abre solo 8443/tcp y 514/udp,tcp desde la red de logs.
6. Verifica desde el cliente con `curl -k https://<FQDN>:8443/api/health` y
   `make smoke SMOKE_BASE_URL=... SMOKE_ORIGIN=...`.

No uses `0.0.0.0` sin firewall. El puerto 514 no tiene autenticación; restringe
el origen por red/VPN.

### 5.2 Despliegue local (sin Docker)

El backend puede compilarse y ejecutarse localmente para desarrollo. El frontend
con `npm run dev` no tiene proxy `/api`; úsalo solo para trabajo visual aislado.

```bash
SENTINEL_LOG_DIR=logs SENTINEL_API_TOKEN=<token> go run ./cmd/sentinel/

cd frontend
npm ci
npm run dev
```

### 5.3 Otros comandos Makefile

| Target | Comando |
|---|---|
| `make secrets` | Genera `.env`, htpasswd y certificado si faltan |
| `make rotate-secrets` | Rota token, contraseña y certificado |
| `make restart` | `down` + `up` |
| `make logs` | `docker compose logs -f sentinel-backend` |
| `make verify` | Tests, vet, build/lint, compose, docs y secretos |
| `make verify-full` | `verify` + `smoke` |
| `make doctor` | Valida prerequisitos y configuración de la VM |
| `make fix-perms` | `data/` 700 + DB 600, `logs/` 750 + 640; `chown` vía contenedor efímero si hay archivos de root. `make up` lo ejecuta |
| `make context` | Bundle sanitizado para Chat externo |
| `make bench` | `go test -bench=. -benchmem ./internal/parser/` |
| `make clean` | `COMPOSE_API_VERSION=1.51 docker compose down -v` |

---

## 6. API REST — Referencia

Base URL interna: `http://sentinel-backend:8080` (solo red Docker).
Base URL de usuario: `https://<host>:8443`.

Autenticación: todas las rutas salvo `/api/health` requieren
`Authorization: Bearer <SENTINEL_API_TOKEN>`. El navegador no envía ese token;
nginx lo inyecta después de Basic Auth.

CORS: no se emiten cabeceras CORS. El flujo soportado es same-origin a través de
nginx. Un origen de frontend distinto requiere reverse proxy, no abrir CORS.

### 6.1 `GET /api/health`

Comprobación de disponibilidad.

**Parámetros:** ninguno.

**Respuesta exitosa (`200`):**

```json
{"status": "ok", "service": "sentinel-analytics", "version": "2.1.0"}
```

### 6.2 `GET /api/events`

Eventos de seguridad paginados con filtros, ordenados por `timestamp DESC`.

**Parámetros de query:**

| Nombre | Tipo | Default | Descripción |
|---|---|---|---|
| `ip` | string | — | Filtrar por IP de origen |
| `username` | string | — | Filtrar por usuario |
| `result` | string | — | `success`, `fail`, `blocked` o `unknown` |
| `severity` | string | — | `low`, `medium`, `high` o `critical` |
| `event_type` | string | — | `ssh`, `sudo`, `su` o `firewall` |
| `q` | string | — | Búsqueda textual en IP, usuario, país o ciudad (máx. 120) |
| `limit` | int | 50 | Tamaño de página (máx. 500) |
| `offset` | int | 0 | Desplazamiento de paginación |
| `start` | RFC3339 o `YYYY-MM-DD` | 24 h atrás | Inicio del rango |
| `end` | RFC3339 o `YYYY-MM-DD` | ahora | Fin del rango |

`start`/`end` aceptan RFC3339 (recomendado) o fecha legacy. Si el rango supera 365 días, se recorta; si es inválido, se usa 24 h. El header **`X-Total-Count`** devuelve el total exacto de coincidencias con los filtros, independiente de `limit`/`offset`.

**Respuesta exitosa (`200`) — array de `SecurityEvent`:**

```json
[
  {
    "id": 1,
    "timestamp": "2026-09-01T14:22:01-05:00",
    "ip_origin": "198.51.100.25",
    "username": "root",
    "result": "fail",
    "event_type": "ssh",
    "severity": "critical",
    "country": "United States",
    "city": "Anycity",
    "latitude": 40.0,
    "longitude": -74.0,
    "raw_line": "Sep  1 14:22:01 ubuntu-server sshd[2222]: Failed password for root from 198.51.100.25 port 50000 ssh2",
    "source_file": "/var/log/remote/auth.log"
  }
]
```

### 6.3 `GET /api/stats/failed-by-ip`

Top N IPs por intentos fallidos.

**Parámetros de query:**

| Nombre | Tipo | Default | Descripción |
|---|---|---|---|
| `start` | RFC3339 o `YYYY-MM-DD` | 30 días atrás | Inicio del rango |
| `end` | RFC3339 o `YYYY-MM-DD` | ahora | Fin del rango |
| `limit` | int | 10 | Número de resultados (máx. 100) |

**Respuesta exitosa (`200`) — array de `StatsFailedByIP`:**

```json
[
  {"ip_origin": "198.51.100.25", "country": "United States", "count": 12}
]
```

### 6.4 `GET /api/stats/heatmap`

Conteo de eventos por hora × día de semana, en la hora local de `SENTINEL_TZ`.

**Parámetros de query:** `start`, `end` (RFC3339 recomendado; fecha legacy aceptada).

**Respuesta exitosa (`200`) — array de `StatsHeatmapCell`:**

```json
[
  {"hour": 3, "weekday": 2, "count": 8}
]
```

### 6.4b `GET /api/stats/port-traffic`

Conexiones bloqueadas por el firewall (eventos `firewall`) agrupadas por puerto de
destino y protocolo, de mayor a menor.

**Parámetros de query:** `start`, `end`, `limit` (default 20, máx. 100).

**Respuesta exitosa (`200`) — array de `StatsPortTraffic`:**

```json
[
  {"port": 22, "protocol": "tcp", "severity": "low", "count": 14, "source_ips": 2}
]
```

`port` es `0` para ICMP. `source_ips` cuenta las IPs de origen distintas.

### 6.5 `GET /api/stats/summary`

Agregados exactos para los KPIs del dashboard.

**Parámetros de query:** `start`, `end`.

**Respuesta exitosa (`200`) — `StatsSummary`:**

```json
{
  "range": {"start": "2026-10-25T00:00:00Z", "end": "2026-10-26T00:00:00Z"},
  "events_total": 1842,
  "failed_total": 311,
  "failed_rate": 0.1688,
  "critical_events": 24,
  "unique_failed_ips": 17,
  "last_event_at": "2026-10-25T23:58:11Z",
  "by_type": [{"key": "ssh", "count": 1500}],
  "by_severity": [{"key": "critical", "count": 24}]
}
```

`failed_rate` es una fracción `0..1`; la UI la muestra como porcentaje. `by_type` y `by_severity` salen de `GROUP BY` en SQLite. No hay migración de schema.

### 6.6 `GET /api/events/export`

Exporta los eventos filtrados (mismos parámetros que `/api/events`) sin paginación de UI.

**Parámetros adicionales:**

| Nombre | Tipo | Default | Descripción |
|---|---|---|---|
| `format` | string | `csv` | `csv` o `json` |

- Máximo **10.000 filas** (`maxExportRows`).
- CSV con BOM UTF-8, cabecera y escape de celdas que empiezan con `=`, `+`, `-`, `@` para mitigar fórmulas.
- `Content-Disposition: attachment; filename="sentinel-eventos-<timestamp>.<ext>"`.
- No modifica la base ni la retención.

---

## 7. WebSocket de Alertas

- **Ruta:** `/api/alerts/ws`
- **Biblioteca:** `github.com/gorilla/websocket`
- **Autenticación:** Bearer token en el upgrade; el header `Origin` debe estar
  exactamente en `SENTINEL_ALLOWED_ORIGINS`.
- **Orígenes:** allowlist explícita; no se acepta comodín. Un origen ausente o
  distinto produce fallo de upgrade (el frontend muestra reconexión).
- **Formato de mensaje:** JSON serializado de `models.Alert`, enviado como `websocket.TextMessage`.
- **Buffer del canal:** 32 mensajes. Si el canal está lleno, la alerta se **descarta** (broadcast no bloqueante).
- **ID de suscriptor:** `ws-<unix_nano>`.

**Lógica de reconexión del frontend (`client.ts`):**

| Parámetro | Valor |
|---|---|
| `maxReconnectAttempts` | 10 |
| `reconnectDelay` (inicial) | 1000 ms |
| Fórmula de backoff | `delay * 2^attempts` |

**Ejemplo de mensaje JSON de alerta (struct `Alert`):**

```json
{
  "id": "bf-198.51.100.25-1690000000",
  "rule_name": "brute_force",
  "severity": "critical",
  "message": "ALERTA: Posible brute-force detectado desde 198.51.100.25 (6 intentos fallidos)",
  "source_ip": "198.51.100.25",
  "username": "root",
  "count": 6,
  "timestamp": "2026-09-01T14:22:01Z"
}
```

---

## 8. Modelo de Datos

### 8.1 Schema SQL (`internal/storage/sqlite.go`)

```sql
CREATE TABLE IF NOT EXISTS security_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp DATETIME NOT NULL,
    ip_origin TEXT NOT NULL DEFAULT '',
    username TEXT NOT NULL DEFAULT '',
    result TEXT NOT NULL DEFAULT 'unknown',
    event_type TEXT NOT NULL DEFAULT 'ssh',
    severity TEXT NOT NULL DEFAULT 'low',
    country TEXT NOT NULL DEFAULT '',
    city TEXT NOT NULL DEFAULT '',
    latitude REAL NOT NULL DEFAULT 0,
    longitude REAL NOT NULL DEFAULT 0,
    raw_line TEXT NOT NULL DEFAULT '',
    source_file TEXT NOT NULL DEFAULT '',
    source_inode INTEGER,   -- agregado por migración; NULL en filas antiguas
    source_offset INTEGER   -- byte siguiente a la línea; NULL en filas antiguas
);

-- Posición de lectura del watcher por archivo (idempotencia de ingesta)
CREATE TABLE IF NOT EXISTS ingest_offsets (
    source_file TEXT PRIMARY KEY,
    inode INTEGER NOT NULL DEFAULT 0,
    byte_offset INTEGER NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL
);
```

`source_inode`/`source_offset` no se exponen en la API (`json:"-"`). La migración
las agrega con `ALTER TABLE` si la DB es anterior.

### 8.1.1 Permisos de archivos

La DB y `auth.log` contienen IP y usuario (datos personales, LOPDP).

| Ruta | Modo | Dueño |
|---|---|---|
| `data/` y `data/backups/` | `700` | `SENTINEL_UID:SENTINEL_GID` |
| `data/sentinel.db`, `-wal`, `-shm`, backups | `600` | idem |
| `logs/` | `750` | idem |
| `logs/*.log` | `640` | idem (syslog-ng crea `auth.log` como `SENTINEL_UID:SENTINEL_GID` 640) |

El backend fija `umask 077` y al abrir la DB aplica `chmod 600`. `make verify`
(check-secrets) falla si los modos no coinciden.

### 8.2 Índices

| Índice | Columnas |
|---|---|
| `idx_timestamp` | `timestamp` |
| `idx_ip_origin` | `ip_origin` |
| `idx_result` | `result` |
| `idx_severity` | `severity` |
| `idx_source_position` (UNIQUE) | `source_file, source_inode, source_offset` |

El índice único hace que `INSERT OR IGNORE` descarte una línea ya guardada aunque
se pierda un offset. Líneas idénticas en posiciones distintas (p. ej. brute force
rápido) se conservan, porque son eventos reales.

### 8.3 Pragmas DSN

| Pragma | Valor | Propósito |
|---|---|---|
| `_journal_mode` | `WAL` | Lectura concurrente con escritura |
| `_synchronous` | `NORMAL` | Balance entre seguridad y rendimiento |
| `_busy_timeout` | `5000` | ms de espera ante bloqueo |
| `_cache_size` | `-20000` | Caché de página de 20 MB |

### 8.4 Campos de `SecurityEvent`

| Campo Go | JSON tag | Tipo Go | Columna DB |
|---|---|---|---|
| `ID` | `id` | int64 | id |
| `Timestamp` | `timestamp` | time.Time | timestamp |
| `IPOrigin` | `ip_origin` | string | ip_origin |
| `Username` | `username` | string | username |
| `Result` | `result` | EventResult | result |
| `EventType` | `event_type` | EventType | event_type |
| `Severity` | `severity` | Severity | severity |
| `Country` | `country` | string | country |
| `City` | `city` | string | city |
| `Latitude` | `latitude` | float64 | latitude |
| `Longitude` | `longitude` | float64 | longitude |
| `RawLine` | `raw_line` | string | raw_line |
| `SourceFile` | `source_file` | string | source_file |

### 8.5 Enums

```go
EventResult: "success", "fail", "unknown"
EventType:   "ssh", "sudo", "su"
Severity:    "low", "medium", "high", "critical"
```

### 8.6 Otras estructuras

**`Alert`** — `id` (string), `rule_name` (string), `severity` (Severity), `message` (string), `source_ip` (string, omitempty), `username` (string, omitempty), `count` (int), `timestamp` (time.Time).

**`StatsFailedByIP`** — `ip_origin` (string), `country` (string), `count` (int).

**`StatsHeatmapCell`** — `hour` (int), `weekday` (int), `count` (int).

**`StatsPortTraffic`** — `port` (int), `protocol` (string), `severity` (Severity), `count` (int), `source_ips` (int). Lo devuelve `GET /api/stats/port-traffic`.

### 8.7 Inserción en lote

Los eventos se acumulan en un buffer interno; cuando se alcanza `batchSize` (default 100) se vacían en una sola transacción. Un `flushLoop` en segundo plano (ticker de `batchTimeout`, default 1000 ms) vacía los lotes incompletos en períodos de bajo tráfico. `Close()` vacía el lote restante antes de cerrar.

---

## 9. Reglas de Alertas

Definidas en `internal/alerts/rules.go`, evaluadas por `internal/alerts/engine.go`.

| Nombre | Severidad | Cooldown | Condición | Formato ID | Mensaje |
|---|---|---|---|---|---|
| `brute_force` | critical | 5 min | `result == fail` y conteo de fallos ≥ umbral (default 5) | `bf-<IP>-<unix>` | `ALERTA: Posible brute-force detectado desde <IP> (<count> intentos fallidos)` |
| `off_hours_access` | medium | 15 min | `result == success` y (fin de semana o fuera de 08:00–18:00) | `oh-<IP>-<unix>` | `Acceso fuera de horario: <user> desde <IP> a las <HH:MM>` |
| `invalid_user` | high | 5 min | `severity == high` y `result == fail` | `iu-<IP>-<unix>` | `Intento con usuario inexistente '<user>' desde <IP>` |
| `port_scan` | high | 5 min | `event_type == firewall` y ≥ `SENTINEL_PORTSCAN_THRESHOLD` (default 10) puertos/protocolo distintos bloqueados desde la misma IP en el minuto | `ps-<IP>-<unix>` | `Posible escaneo de puertos desde <IP> (<n> puertos distintos bloqueados)` |

`brute_force` solo cuenta eventos `ssh`. Los eventos `firewall` usan `result == blocked`, así que no entran en fuerza bruta, KPIs de fallos ni Top IPs. Para `sudo`/`su` (sin IP), `off_hours_access` dice `<user> (sudo local)` y su ID usa `user-<usuario>`.

**Lógica de reset:** los contadores de fuerza bruta (`RecentFailsByIP`) y de puertos (`PortsByIP`) se limpian cada 1 minuto mediante un goroutine en `main.go` que llama a `alertEngine.ResetCounters()`. El engine además aplica cooldown por regla y origen (`regla:ip:<IP>`, o `regla:user:<usuario>` si el evento no trae IP); si está activo, la alerta se omite. `SENTINEL_ALERT_COOLDOWN_S` no se aplica: los cooldowns son fijos por regla.

---

## 10. Motor de Parseo

Definido en `internal/parser/parser.go`. Aplica 6 patrones regex compilados al arranque y reutilizados por todas las goroutines (principal ventaja de rendimiento frente a `re.search` de Python).

| Patrón | Ejemplo de línea | Result | EventType | Severidad base |
|---|---|---|---|---|
| SSH fallido | `Failed password for root from 1.2.3.4 port 22 ssh2` | fail | ssh | medium |
| SSH aceptado | `Accepted password for user from 1.2.3.4 port 22 ssh2` | success | ssh | low |
| Sudo | `user : TTY=pts/0 ; PWD=/home/user ; USER=root ; COMMAND=/bin/ls` | success | sudo | medium |
| Usuario inválido | `Invalid user admin from 1.2.3.4 port 22` | fail | ssh | high |
| sesión su | `su: (to root) user on pts/0` | success | su | medium |
| Bloqueo UFW | `kernel: [UFW BLOCK] ... SRC=1.2.3.4 ... PROTO=TCP ... DPT=3306` | blocked | firewall | low |

El bloqueo UFW guarda además `dst_port` (0 en ICMP) y `protocol`. syslog-ng solo
deja pasar mensajes `kern` que contienen `[UFW BLOCK]` (`config/syslog-ng.conf`).

**Normalización de timestamps:** el formato syslog (`Jan 31 14:22:01`) no trae año ni zona. Se corrige el doble espacio de los días de un dígito con `strings.Fields` y se interpreta la hora en `SENTINEL_TZ` (default `America/Guayaquil`; zoneinfo embebido con `time/tzdata`). El año es el actual, o el anterior si la fecha quedaría más de un día en el futuro (líneas de diciembre leídas en enero). Se almacena en UTC (RFC3339 `Z`); el heatmap agrupa en hora local.

**Concurrencia:** `ParseLine()` es segura para uso concurrente, pero el pipeline
actual procesa los eventos de forma secuencial. `SENTINEL_WORKERS` se conserva
como configuración histórica y se registra en el arranque; no crea un pool de
parseo. No prometas paralelismo por esa variable sin cambiar el pipeline.

**Alcance:** solo líneas Linux de `sshd`, `sudo`, `su` y bloqueos de UFW. No se procesan Windows
Event Log, JSON de otros agentes ni logs de aplicaciones.

---

## 11. Enriquecimiento

### 11.1 GeoIP (`internal/enrichment/geoip.go`)

Usa MaxMind GeoLite2-City vía `github.com/oschwald/maxminddb-golang`.

- Enriquece `country`, `city`, `latitude`, `longitude`.
- **IPs privadas/loopback/link-local:** se asigna `country = "local"` y `city = "local"` sin consultar la base.
- **IP no parseable:** se devuelve sin cambios.
- **Error de lookup:** `country = "unknown"`.
- **Caché en memoria:** `map[string]*geoResult` con capacidad inicial 1024, protegida con `sync.RWMutex` (~80% de hit rate esperado en fuerza bruta).
- **Degradación elegante:** si falta `GeoLite2-City.mmdb` al arrancar (`main.go`), el enriquecimiento se omite y los campos país/ciudad quedan vacíos.

### 11.2 Severidad (`internal/enrichment/severity.go`)

Clasifica severidad mediante ventana deslizante (por defecto 1 minuto, umbral 5):

| Condición | Severidad resultante |
|---|---|
| SSH fallido + conteo de fallos ≥ umbral en la ventana | critical |
| SSH fallido con usuario inválido (base del parser) | high |
| SSH fallido normal (base del parser) | medium |
| Sudo / su (base del parser) | medium |
| Login exitoso (base del parser) | low |
| Login exitoso fuera de horario laboral o fin de semana | medium |

---

## 12. Persistencia

Motor **SQLite** en modo **WAL** (`github.com/mattn/go-sqlite3`, requiere CGO). Los pragmas y la estrategia de inserción en lote se documentaron en [Sección 8](#8-modelo-de-datos).

Consultas principales (`internal/storage/queries.go`):

| Consulta | Descripción |
|---|---|
| `QueryEvents(filter)` | Eventos paginados y filtrados, `ORDER BY timestamp DESC LIMIT ? OFFSET ?` |
| `CountEvents(filter)` | Total exacto con los mismos filtros; alimenta `X-Total-Count` |
| `QuerySummary(start, end)` | Agregados exactos: totales, fallos, críticos, IPs únicas, último evento y `GROUP BY` de tipo/severidad |
| `QueryFailedByIP(start, end, limit)` | Top IPs por fallos (`GROUP BY ip_origin`) |
| `QueryHeatmap(start, end)` | Conteo por `strftime('%H')` × `strftime('%w')` |
| `QueryRecentFailedCount(minutes)` | Conteo de fallos en los últimos N minutos |

Los timestamps se almacenan en formato **RFC3339**. Las inserciones usan `INSERT OR IGNORE` con una transacción por lote. **No existe retención automática (TTL) de datos** — los 90 días son configurables en la UI, no aplicados por un proceso de borrado (ver [Sección 16](#16-troubleshooting)).

---

## 13. Frontend

Directorio: `frontend/`. Stack: React 18 + Vite 5 + Tailwind 3 + ECharts + TypeScript.

### 13.1 Dependencias (`frontend/package.json`)

| Paquete | Versión | Propósito |
|---|---|---|
| `react` / `react-dom` | ^18.3.1 | Biblioteca de UI |
| `echarts` | ^6.1.0 | Gráficos |
| `echarts-for-react` | ^3.0.6 | Integración ECharts↔React |
| `lucide-react` | ^1.38.0 | Iconos |
| `vite` | ^5.4.10 | Build / dev server |
| `@vitejs/plugin-react` | ^4.3.3 | Soporte React de Vite |
| `tailwindcss` | ^3.4.1 | Estilos utilitarios |
| `typescript` | ~5.6.2 | Tipado estático |
| `postcss` | ^8.4.35 | Procesado CSS |
| `autoprefixer` | ^10.4.18 | Prefijos CSS |
| `eslint` | ^9.13.0 | Linting |

### 13.2 Árbol de `frontend/src/`

```
src/
├── App.tsx            → Shell + 4 vistas (dashboard, events, simulation, lopdp)
├── main.tsx           → Punto de entrada React
├── index.css          → Tokens, animaciones y @media print del RAT
├── api/
│   └── client.ts      → ApiClient (fetch, export, WebSocket con reconexión)
├── hooks/
│   └── useApi.ts      → Hooks de polling (summary, events, stats, WS)
├── components/
│   ├── layout/
│   │   └── Sidebar.tsx → Sidebar colapsable + drawer móvil
│   ├── Header.tsx     → Topbar contextual con controles globales
│   ├── EventsView.tsx → Vista Eventos: filtros, tabla server-side, export
│   ├── EventsTable.tsx → Tabla reutilizable (completa o compacta)
│   ├── LopdpTab.tsx   → Datos LOPDP + RAT imprimible
│   └── Skeletons.tsx  → Loaders (KpiSkeletonLoader, ChartSkeletonLoader, TableRowSkeleton)
├── theme/
│   └── chart.ts       → Tema ECharts dark + colores de severidad
├── types/
│   └── index.ts       → Tipos TypeScript espejo de los modelos Go
└── assets/            → Recursos estáticos
```

El favicon es local: `public/sentinel.svg`. No se hotlinkean logos.


### 13.3 Hooks de polling (`hooks/useApi.ts`)

| Hook | Endpoint | Intervalo | Propósito |
|---|---|---|---|
| `useHealth` | `GET /api/health` | 30 s | Estado del servicio |
| `useSummary` | `GET /api/stats/summary` | 15 s | KPIs y distribución exactos |
| `useEvents` | `GET /api/events` | 10 s | Muestra para timeline/tabla compacta |
| `useEventsPage` | `GET /api/events` | 15 s | Página + total (`X-Total-Count`) |
| `useFailedByIP` | `GET /api/stats/failed-by-ip` | 30 s | Top IPs atacantes |
| `useHeatmap` | `GET /api/stats/heatmap` | 60 s | Heatmap hora×día |
| `usePortTraffic` | `GET /api/stats/port-traffic` | 30 s | Tráfico bloqueado por puerto |
| `useAlertsWS` | WebSocket `/api/alerts/ws` | push | Alertas en vivo (cap 100) |
| `useDateRange` | — | 60 s | Rangos `1h`, `6h`, `24h`, `7d`; envía RFC3339 |

`useEvents` pide `limit=250` para las visualizaciones del dashboard; no se usa para KPIs. `useEventsPage` es la fuente de la vista Eventos y no carga todo el rango.


### 13.4 Colores de severidad (`theme/chart.ts`)

| Clave | Color |
|---|---|
| `critical` | `#FF4444` |
| `high` | `#FF8C00` |
| `medium` | `#F5C542` |
| `low` | `#22C55E` |
| `info` | `#33B1E5` |

### 13.5 Tipos TypeScript clave (`types/index.ts`)

```ts
interface SecurityEvent {
  id: number;
  timestamp: string;
  ip_origin: string;
  username: string;
  result: 'success' | 'fail' | 'blocked' | 'unknown';
  event_type: 'ssh' | 'sudo' | 'su' | 'firewall';
  severity: 'low' | 'medium' | 'high' | 'critical';
  country: string;
  city: string;
  latitude: number;
  longitude: number;
  raw_line: string;
  source_file: string;
}
```

### 13.6 Vistas de `App.tsx`

El dashboard tiene 4 vistas, navegables desde el sidebar:

1. **`dashboard`** — KPIs exactos, top IPs, timeline, distribución por tipo, heatmap, feed de alertas y muestra de últimos eventos.
2. **`events`** — Registro de auditoría con búsqueda, filtros, paginación server-side, detalle `raw_line` y exportación CSV/JSON.
3. **`simulation`** — Generador seguro de comandos para tráfico sintético; no ejecuta scripts.
4. **`lopdp`** — Datos personales, medidas técnicas, retención manual y RAT imprimible.

El shell usa `Sidebar` + `Header`; no hay React Router. El sidebar colapsado se persiste en `localStorage` y en móvil se convierte en drawer con overlay, `Escape` y foco al cierre.

---

## 14. Herramienta de Simulación

Script: `scripts/simulate_attacks.py` — genera líneas auténticas de `auth.log` sin necesidad de Hydra.

```bash
python3 scripts/simulate_attacks.py --scenario brute_force --count 20 --delay 0.05
```

### 14.1 Flags CLI

| Flag | Tipo | Default | Descripción |
|---|---|---|---|
| `--scenario` | string | `brute_force` | `normal`, `brute_force`, `off_hours`, `port_scan` o `all` |
| `--count` | int | 15 | Cantidad de eventos a generar |
| `--delay` | float | 0.1 | Retardo en segundos entre eventos |
| `--syslog` | `HOST[:PUERTO]` | — | Envía las líneas por syslog TCP (como rsyslog) en vez de escribir `logs/auth.log` |

### 14.2 Escenarios

| Escenario | Comportamiento | Distribución de eventos |
|---|---|---|
| `normal` | Acceso legítimo desde IPs privadas | 80% SSH accepted, 20% sudo |
| `brute_force` | Intentos rápidos desde una IP pública | 50% `Failed password for invalid user`, 50% `Failed password for` |
| `off_hours` | Logins exitosos con timestamp nocturno (03:15 AM) | 100% `Accepted password for` |
| `port_scan` | Bloqueos de UFW desde una IP a puertos distintos | 100% líneas `kernel: [UFW BLOCK]` |
| `all` | Secuencia combinada | `normal(5)` → `brute_force(count)` → `off_hours(3)` |

### 14.3 IPs usadas

- **Públicas:** `198.51.100.25`, `203.0.113.88`, `185.220.101.5`, `45.33.32.156`, `104.244.72.115`, `194.26.29.112`
- **Privadas:** `192.168.1.105`, `192.168.1.50`, `10.0.0.15`, `172.16.0.4`

### 14.4 Salida

Los logs se escriben (añadiendo al final) en `logs/auth.log`, creando el directorio `logs/` si no existe. `make simulate` usa `--scenario brute_force --count 20 --delay 0.05`.

---

## 15. Testing y Benchmarks

```bash
make test     # go test ./... -v -count=1
make bench    # go test -bench=. -benchmem ./internal/parser/
```

Los benchmarks se definen en `internal/parser/parser_test.go`:

- **`BenchmarkParseLine`** — parsing de una línea de login SSH fallido.
- **`BenchmarkParseAccepted`** — parsing de una línea de SSH aceptado.

Ambos usan `b.ReportAllocs()` para medir asignaciones de memoria por operación.

---

## 16. Troubleshooting

- No existe TTL automático: los 90 días son una política/documento, no un proceso de borrado.
- El bundle del frontend puede exceder 500 kB sin code-splitting.
- El WebSocket rechaza origins no listados; revisa `SENTINEL_ALLOWED_ORIGINS` y el SAN.
- `GeoLite2-City.mmdb` debe descargarse manualmente; si falta, `country`/`city` quedan vacíos.
- Los offsets del watcher se persisten (`ingest_offsets`); reiniciar no reingesta. Las filas duplicadas anteriores al 2026-11-09 se purgaron ese día (backup en `data/backups/*.20261109-pre-purge`).
- Rotación de `logs/auth.log`: desde 2026-11-26 el watcher solo lee `auth.log`, así que un `auth.log.1` en la misma carpeta ya no se reingesta (antes, `mv auth.log auth.log.1` duplicaba todo lo ya ingerido). syslog-ng sigue escribiendo en el archivo renombrado hasta que lo reabre: tras rotar, reinicia el servicio `rsyslog`; las líneas que llegan al archivo renombrado antes de ese reinicio no se ingieren. Ver `docs/MANUAL_DESPLIEGUE_VM.md`, «Posición de lectura y duplicados».
- Timestamps desfasados: `SENTINEL_TZ` y la zona horaria de los servidores monitoreados deben coincidir (syslog no transmite la zona). Las filas guardadas antes del 2026-11-09 tienen la hora local marcada como UTC.
- `config/.htpasswd` debe ser legible por el worker de nginx: `640` (gid 101) o `644`; `600` produce 500.
- `SENTINEL_WORKERS` no paraleliza el pipeline actual.
- El parser no soporta Windows Event Log.
- El puerto 514 es UDP/TCP sin autenticación; restringe firewall/VPN.
- En WSL2, el IP interno cambia y el acceso LAN requiere portproxy + firewall.
- 429 en smoke tests: espera la ventana de rate limit o usa una ventana nueva.

---

## 17. Cumplimiento LOPDP

**Ley Orgánica de Protección de Datos Personales (LOPDP) de Ecuador.**

### 17.1 Datos personales procesados y base legal

| Dato | Base legal (LOPDP) |
|---|---|
| Dirección IP de origen | Interés legítimo en seguridad (Art. 9) |
| Usuario (`username`) | Interés legítimo en seguridad (Art. 9) |
| Timestamp del evento | Interés legítimo en auditoría (Art. 9) |
| País/ciudad geolocalizados | Derivados de IP pública; minimización (Art. 9) |

### 17.2 Rol de Sentinel Analytics EC

Sentinel Analytics EC actúa como **Encargado del Tratamiento** respecto de los datos de autenticación procesados en nombre de la PYME (responsable del tratamiento). La definición de encargado está en el Art. 4 de la LOPDP y sus obligaciones en el Art. 47; el Art. 42 regula la Evaluación de Impacto. La matriz completa está en `docs/CUMPLIMIENTO_LOPDP.md`.

### 17.3 Retención configurada

Retención configurada de **90 días** en la UI. No existe un proceso automático (TTL) de borrado a nivel de base de datos. La purga es manual, con backend detenido y backup previo; la UI no ejecuta borrados. El RAT imprimible documenta esta limitación.

### 17.3.1 RAT imprimible

La vista LOPDP incluye un Registro de Actividades de Tratamiento en pantalla y un modo de impresión A4 (`@media print`) que oculta el shell y deja solo el RAT. Se genera con `window.print()`; no se añade una librería PDF. Es un borrador técnico, no una certificación legal.

El RAT es un instrumento interno de responsabilidad proactiva. No sustituye el **Registro Nacional de Protección de Datos Personales** del Art. 51 de la LOPDP, que corresponde al responsable del tratamiento. El Art. 42 regula la Evaluación de Impacto, no el RAT.

### 17.4 Medidas técnicas

- Aislamiento por instancia (cada cliente en su despliegue Docker).
- Las IPs privadas no se geolocalizan (`country`/`city` = `local`).
- No se almacenan contraseñas ni credenciales, solo metadatos de autenticación.

### 17.5 Recomendación

Se recomienda validación legal (oficial de protección de datos) antes del primer cliente de producción, dado que la LOPDP exige formalidades contractuales y de registro que deben revisarse caso a caso.

---

## 18. Glosario

- **WAL** — Modo Write-Ahead Logging de SQLite que permite lecturas concurrentes.
- **GeoIP** — Geolocalización de direcciones IP mediante una base de datos.
- **Goroutine** — Hilo ligero gestionado por el runtime de Go.
- **pipeline** — Secuencia de etapas de procesamiento de un evento.
- **sliding window** — Ventana temporal deslizante para conteo de intentos.
- **brute-force** — Ataque por fuerza bruta de credenciales.
- **batch insert** — Inserción de muchos registros en una sola transacción.
- **syslog** — Estándar y protocolo de registro de eventos del sistema.
- **WebSocket** — Protocolo de comunicación bidireccional en tiempo real.
- **LOPDP** — Ley Orgánica de Protección de Datos Personales (Ecuador).
- **SAaaS** — Security Analytics as a Service.
- **SIEM** — Security Information and Event Management.
- **SOC** — Security Operations Center.
- **fsnotify** — Biblioteca Go de notificación de archivos (inotify).
- **uvicorn** — Servidor ASGI del baseline Python v1.0 (no usado en v2.1).
- **ECharts** — Biblioteca de visualización de datos por Apache.
- **event loop** — Bucle de eventos del runtime.
- **cooldown** — Enfriamiento temporal para evitar alertas repetidas.
- **watcher** — Componente que monitorea y tail-a archivos de log.
- **polling** — Consulta periódica de datos (reemplazada por push WebSocket).

---

*Documentación técnica generada a partir del código fuente real de Sentinel Analytics EC — TESA 2026.*