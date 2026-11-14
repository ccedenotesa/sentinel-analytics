# Sentinel Analytics EC — Context Pack para Chat externo

Fecha del snapshot: 2026-11-14 (actualizado; la versión anterior era del 2026-10-25)  
Versión de aplicación: 2.1.0  
Repositorio local: `/home/ztarboy/Cibersecurity_Degree_Program/sentinel-analytics`  
Destino previsto: ChatGPT, Claude o Gemini web (sin acceso directo al repositorio).

> Este documento es autocontenido y está sanitizado. No contiene tokens,
> contraseñas, claves privadas, bases SQLite, logs ni datos personales reales.
> Si un dato no aparece aquí, no lo inventes: indica qué archivo o decisión falta.

---

## 1. Instrucción para el modelo

Actúa como arquitecto de plataforma y revisor de runbooks. Debes:

1. Distinguir hechos comprobados de supuestos.
2. Usar “código/configuración > documentación” cuando haya conflicto.
3. Señalar contradicciones y vacíos antes de proponer cambios.
4. No afirmar que Windows Server soporta el stack sin explicar WSL2/Hyper-V.
5. No generar secretos reales ni comandos destructivos sin advertencia.
6. Entregar comandos copiables, criterios de aceptación y troubleshooting.
7. Mantener dos despliegues independientes: Ubuntu y Windows Server.

---

## 2. Resumen del proyecto

Sentinel Analytics EC es un dashboard de analítica de seguridad para PYMES de
e-commerce en Ecuador. Recolecta eventos de autenticación por syslog, los parsea,
enriquece con GeoIP, los guarda en SQLite y muestra KPIs, alertas WebSocket y un
heatmap en un dashboard React.

Contexto académico: proyecto de titulación TESA. Presupuesto de infraestructura
cercano a cero; el despliegue actual es local con Docker Compose y el siguiente
paso es documentar un laboratorio con dos VMs independientes.

Regulación considerada: LOPDP Ecuador. El sistema procesa IPs, usuarios y
timestamps de autenticación; no almacena contraseñas.

---

## 3. Stack y versiones comprobadas

| Componente | Valor |
|---|---|
| Backend | Go 1.22.2, `net/http`, módulo `sentinel-analytics` |
| SQLite | `mattn/go-sqlite3` v1.14.22, WAL, CGO requerido |
| WebSocket | `gorilla/websocket` v1.5.3 |
| Watcher | `fsnotify` v1.7.0 |
| GeoIP | `oschwald/maxminddb-golang` v1.13.1 |
| Frontend | React 18.3, TypeScript 5.6, Vite 5.4, Tailwind 3.4, ECharts 6.1 |
| Runtime local | Node 18.20, npm 10.8, Docker 29.8, Compose v5.6, Python 3.12 |
| Contenedores | `sentinel-backend`, `sentinel-frontend`, `rsyslog` |

El backend registra `v2.1.0`; `/api/health` devuelve:

```json
{"status":"ok","service":"sentinel-analytics","version":"2.1.0"}
```

---

## 4. Arquitectura y flujo

```text
fuente syslog :514
  → syslog-ng → logs/auth.log
  → watcher fsnotify
  → parser (sshd/sshd-session/sudo/su + bloqueos UFW)
  → GeoIP + severidad
  → SQLite WAL
  → alert engine
  → WebSocket /api/alerts/ws
  → React dashboard
```

Servicios:

- `sentinel-backend`: API interna en `:8080`, sin puerto publicado al host.
- `sentinel-frontend`: nginx en `:443` dentro del contenedor; publicado como
  `${SENTINEL_BIND_IP}:${SENTINEL_HTTPS_PORT}` (default `127.0.0.1:8443`).
- `rsyslog`: syslog-ng en `514/udp` y `514/tcp`; publicado según
  `${SENTINEL_SYSLOG_BIND_IP}:${SENTINEL_SYSLOG_PORT}` (default `127.0.0.1:514`).

Seguridad del acceso:

- Basic Auth en nginx para todo el sitio (`soc-local` en laboratorio).
- El navegador no recibe el Bearer token.
- nginx inyecta `Authorization: Bearer ${SENTINEL_API_TOKEN}` hacia `/api/*`.
- El backend valida Bearer en REST y WebSocket.
- El WebSocket valida `Origin` contra `SENTINEL_ALLOWED_ORIGINS`.
- No se emiten cabeceras CORS; el diseño es same-origin.
- Rate limit en nginx: 30 r/m con burst 20.

---

## 5. Topología objetivo

Dos despliegues independientes, sin base de datos compartida:

```text
VM Ubuntu 24.04                         VM Windows Server 2022
┌─────────────────────────┐             ┌─────────────────────────────┐
│ Docker Engine           │             │ WSL2 + Ubuntu 22.04         │
│ Sentinel stack A        │             │ Docker Engine + stack B     │
│ SQLite A                │             │ SQLite B                    │
│ TLS A / Basic Auth A    │             │ TLS B / Basic Auth B        │
│ https://<ubuntu>:8443   │             │ https://<windows>:8443      │
└─────────────────────────┘             └─────────────────────────────┘
```

Decisiones acordadas:

- Ubuntu 24.04 LTS es la ruta principal para laboratorio y producción.
- Windows Server 2022 con Desktop Experience usa WSL2 + Docker Engine para
  laboratorio. No se asume Docker Desktop.
- Para producción en Windows se recomienda Hyper-V con una VM Ubuntu, por
  soporte, red estable y ciclo de vida; WSL2 tiene NAT y el IP interno cambia.
- Windows Server Core no soporta la ruta WSL2 descrita; usar Hyper-V.
- El parser actual solo entiende logs Linux de `sshd` (incluido `sshd-session` de
  OpenSSH 9.8+), `sudo`, `su` y bloqueos `[UFW BLOCK]` del cortafuegos. No procesa
  Windows Event Log. Integrar Windows como fuente de logs queda fuera de alcance
  hasta implementar un agente/parser específico.
- Laboratorio: TLS autofirmado. Producción: certificado real o reverse proxy
  con TLS real, VPN/MFA y hardening.

---

## 6. Variables relevantes

| Variable | Uso | Default / nota |
|---|---|---|
| `SENTINEL_API_TOKEN` | Bearer interno | Obligatorio, >=32 chars; `make secrets` |
| `SENTINEL_ALLOWED_ORIGINS` | Allowlist WS | Exacto, CSV, sin barra final |
| `SENTINEL_BIND_IP` | Bind HTTPS en Compose | `127.0.0.1`; usar IP de VM en LAN |
| `SENTINEL_HTTPS_PORT` | Puerto HTTPS | `8443` |
| `SENTINEL_SYSLOG_BIND_IP` | Bind syslog | `127.0.0.1` |
| `SENTINEL_SYSLOG_PORT` | Puerto syslog | `514` |
| `SENTINEL_TLS_HOSTS` | SAN del cert autofirmado | `localhost,127.0.0.1` |
| `SENTINEL_LOG_DIR` | Directorio de logs | `/app/logs` en contenedor |
| `SENTINEL_DB_PATH` | SQLite | `/app/data/sentinel.db` |
| `SENTINEL_GEOIP_PATH` | MaxMind | `/app/config/GeoLite2-City.mmdb` |
| `SENTINEL_WORKERS` | Config histórica | Definido, pero el pipeline actual es secuencial |
| `SENTINEL_UID` / `SENTINEL_GID` | Usuario del backend | `1000`; solo Compose y `fix-perms` |
| `SENTINEL_PORTSCAN_THRESHOLD` | Regla `port_scan` | `10` puertos distintos bloqueados/IP/min |
| `SENTINEL_TZ` | Zona de los timestamps syslog | `America/Guayaquil` |
| `VITE_API_URL` | Frontend opcional | Vacío = same-origin; no usar para tokens |

Variables retiradas: las antiguas de WebSocket y el token de frontend ya no son
la fuente de verdad; no deben reintroducirse.

---

## 7. Estado actual

Completado y verificado:

- Rediseño visual del dashboard según manual de diseño.
- Componentes: Header, KPIs, alertas, tabla de eventos, simulación, LOPDP,
  timeline, top atacantes, donut, heatmap y skeletons.
- WebSocket con estados `online/reconnecting/offline`, backoff y reconexión manual.
- Heatmap integrado, orden lunes-domingo y corrección SQL de `strftime`.
- Health tipado y versión visible.
- Tests: alerts, api, parser, storage y watcher (49 al 2026-11-14); build/lint frontend; smoke 10/10.
- Cuatro reglas: `brute_force`, `invalid_user`, `off_hours_access` y `port_scan` (ADR-015),
  con el gráfico de tráfico bloqueado por puerto (`/api/stats/port-traffic`).
- Laboratorio VMware de 3 VMs (P1–P10) ejecutado el 2026-11-13; ver
  `docs/MANUAL_PRUEBAS_VMWARE.md` y `docs/CHANGELOG.md`.
- Docker local reconstruido y contenedores healthy.
- Documentación canónica, harness y prompts de Chat completados en esta fase.

Pendiente o incompleto:

- Validación real en VM Windows Server (WSL2 y Hyper-V).
- Certificados para IP/FQDN remoto y prueba de origins desde otra máquina.
- Backups/restore y rotación de secretos probados en VM limpia.
- Retención automática de 90 días no implementada.
- Bundle frontend puede superar 500 kB.
- Laboratorio VMware: falta repetir P3, P4 repetición 2, P9 y P2.
- No hay validación comercial con una PYME.

---

## 8. Problemas conocidos que el manual debe tratar

1. **Posición de lectura:** desde 2026-11-09 los offsets del watcher se
   persisten en `ingest_offsets` y reiniciar no reingesta. Los duplicados
   anteriores se purgaron ese día con backup previo.
2. **Bind local por defecto:** `127.0.0.1` impide acceso desde otra VM. El manual
   debe cambiar a la IP de la VM o `0.0.0.0` con firewall, nunca sin restricción.
3. **Certificado localhost:** el certificado por defecto solo cubre localhost y
   127.0.0.1. Para acceso remoto hay que regenerarlo con SAN de IP/FQDN.
4. **Origin del WebSocket:** un origin distinto produce fallo de upgrade. Debe
   coincidir exactamente con `https://host:puerto`, sin barra final.
5. **Windows/WSL2:** el IP de WSL cambia; se requiere portproxy, firewall y tarea
   de arranque, o mejor Hyper-V con IP estable.
6. **Windows Event Log:** no soportado por el parser actual.
7. **Sin TTL:** la purga es manual; documentar SQL seguro y backup previo.
8. **Rate limit:** 30 r/m; los smoke tests repetidos pueden necesitar espera.
9. **GeoLite2:** se descarga manualmente; sin archivo el dashboard funciona sin
   país/ciudad.
10. **Token:** el backend aborta si falta o tiene menos de 32 caracteres.

---

## 9. Sensores y comandos

```bash
make secrets      # genera .env, htpasswd y certificado autofirmado
make up           # build + arranque
make smoke        # 10 pruebas E2E
make verify       # tests, vet, build/lint, compose, docs, secretos
make verify-full  # verify + smoke
make doctor       # requisitos y configuración de la VM
make context      # bundle sanitizado para Chat
```

`make doctor` revisa Docker, Compose, token, permisos, bindings, origins, SAN,
GeoLite2, espacio, RAM, NTP y firewall. Los smoke tests cubren 401/200, API,
backend no expuesto, WS 101, rate limit, Bearer falso, ausencia de CORS y token
fuera del frontend.

---

## 10. Lo que se espera del Chat

El Chat debe producir, según el prompt recibido:

1. Una auditoría del estado y del harness, con contradicciones y riesgos.
2. Un runbook Ubuntu 24.04 reproducible, con laboratorio y producción.
3. Un runbook Windows Server 2022 independiente, con WSL2 y Hyper-V.
4. Una revisión cruzada que detecte pasos inseguros, faltantes o no verificables.
5. Una lista de archivos/datos faltantes en lugar de inventar detalles.

Criterios de aceptación:

- Dos servidores independientes, cada uno con su DB, TLS y credenciales.
- Ningún puerto 8080 expuesto.
- Token nunca visible en el navegador.
- Origen WS exacto y TLS con SAN correcto.
- Backend health, UI autenticada, API, WS y simulador verificados.
- Backup/restore, rotación y purga documentados.
- Windows marcado como “requiere validación en VM” cuando corresponda.

---

## 11. Archivos adjuntos recomendados

Adjuntar, si el modelo lo permite:

- `artifacts/AGENTS.md`
- `artifacts/docker-compose.yml`
- `artifacts/frontend/nginx.conf.template`
- `artifacts/.env.example`
- `artifacts/scripts/gen-secrets.sh`
- `artifacts/scripts/smoke.sh`
- `artifacts/internal/config/config.go`
- `artifacts/internal/api/server.go`
- `artifacts/internal/api/handlers.go`
- `artifacts/docs/ESTADO_PROYECTO.md`
- `artifacts/docs/TECHNICAL.md`
- `artifacts/docs/MANUAL_DESPLIEGUE_VM.md`
- `artifacts/docs/HARNESS.md`

No adjuntar: `.env`, `config/.admin_pass`, `config/.htpasswd`, `config/certs/`,
`data/sentinel.db`, `logs/`, `frontend/node_modules/` ni `frontend/dist/`.

---

## 12. Regla final

Si el contexto no alcanza para un paso crítico, responde:

> “Falta el archivo/decisión X; no puedo verificar Y sin él.”

No rellenes vacíos con supuestos silenciosos.
