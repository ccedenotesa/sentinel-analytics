# Changelog — Sentinel Analytics EC

Resumen legible del historial. Los commits están en el repositorio Git
`ccedenotesa/sentinel-analytics`; no inventes commits, ramas ni tags. Las fechas
son locales del proyecto.

Formato basado en Keep a Changelog, sin promesa estricta de semver.

---

## [Unreleased] — 2026-11-26

### Corregido
- **El watcher reingestaba los logs rotados.** `internal/watcher/watcher.go` leía todos los archivos de `SENTINEL_LOG_DIR`, al arrancar y en cada evento de fsnotify, y los offsets se guardan por ruta. Con `mv logs/auth.log logs/auth.log.1` (como hace logrotate por defecto) el archivo rotado se leía desde el inicio: en una instancia limpia de v2.1.0, con 3 líneas ya ingeridas y 1 nueva, la base subió 4 eventos (3 duplicados). Ahora el watcher solo lee `auth.log` (`watcher.LogFileName`, el archivo de `config/syslog-ng.conf`) y no hay variable nueva. syslog-ng sigue escribiendo en el archivo renombrado hasta que se reinicia `rsyslog`; esas líneas no se ingieren (documentado en el manual).
- Pruebas nuevas en `internal/watcher/start_test.go`: `auth.log.1` y otros archivos se ignoran al arrancar y en los eventos; la rotación por cambio de inodo, en caliente y tras reiniciar con el offset guardado, relee `auth.log` desde el inicio sin duplicar. Con el watcher anterior, las tres fallan con los mismos 3 duplicados.

### Añadido
- `scripts/kpi_v2/`: campaña de KPIs sobre la versión 2.1.0. Incluye `driver_v2.py` (130 episodios con `port_scan`, ruido de UFW y accesos nocturnos declarados, en formato `sshd-session`), `analyze_v2.py` (dos réplicas, IC de Clopper-Pearson y controles) y `campana_v2.sh` (también `docker stats` de los tres contenedores bajo carga). Lleva README. Antes solo estaban en OneDrive.
- `lab/kali/legit_real.sh`: P3 con actividad legítima real (72 sesiones SSH) para medir falsos positivos. `FIN_SEGURO` ajusta la hora de corte.
- `docs/MANUAL_DESPLIEGUE_VM.md`: troubleshooting del fallo de DNS al construir las imágenes.

### Cambiado
- `scripts/kpi/ws_client.py` y `load.py` toman la raíz del repositorio desde su ubicación (o `SENTINEL_ROOT`), no desde una ruta personal.
- `docs/MANUAL_PRUEBAS_VMWARE.md` (P3), `docs/ESTADO_PROYECTO.md` y `AGENTS.md` reflejan la campaña repetida.

### Medición (sobre la etiqueta `v2.1.0`, commit `c13c056`)
- **Entorno A, 2026-11-24:**
  - 100/100 detectados, incluido `port_scan` 20/20; 0/150 falsos positivos;
  - 10/10 accesos nocturnos legítimos alertados por diseño;
  - latencia hasta el cliente WebSocket con mediana de 0,97 ms y p95 de 1,41 ms;
  - 61.720 de 61.720 eventos almacenados.
  Bajo carga de 100 eventos/s:
  - motor: como máximo 0,75 % de CPU (4 vCPU) y 38,8 MB;
  - servicio completo: como máximo 1,25 % y 71,3 MiB;
  - la memoria del motor crece 2,51 MB/min y no se estabiliza en 10 min;
  - las alertas repetidas por IP llegan cada 300–304 s, igual que el cooldown.
- **VMware, 2026-11-26:** P4–P8 15/15, con bitácora de todas las ejecuciones (ninguna fallida). En P8, la alerta llega 2 s o menos después del primer bloqueo de UFW. P3: 72 sesiones legítimas reales y 0 alertas, con `SENTINEL_OFFHOURS_END=20` temporal, restaurado al terminar. `make doctor` sin fallos y smoke 10/10.

## [Unreleased] — 2026-11-14

### Corregido (medición del laboratorio)
- **`scripts/lab-report.py` inflaba resultados.**
  - Las ventanas de los casos se solapaban: una alerta de la repetición siguiente contaba como detección de la anterior. Así salía detectada P4 repetición 2.
  - En P7 contaba la alerta del inicio de sesión en lugar de la del `sudo`.
  - Una ventana sin registro de alertas salía como "0 falsos positivos", como pasó con P3.
  Ahora cada ventana termina en el inicio del caso siguiente, P7 exige la alerta "sudo local", las ventanas sin cobertura se marcan `sin_datos` y las repeticiones ≥ 9 (P9) no entran en el resumen de P5. Nuevas pruebas en `scripts/test_lab_report.py`, incluidas en `make verify`.
  Al reprocesar la evidencia del 2026-11-13: P4 queda en 2/3, P3 en `sin_datos`, y la latencia de P7 medida contra el `sudo` es de 1,3 a 1,7 s.
- **`docs/MANUAL_PRUEBAS_VMWARE.md`:**
  - avisa de que `up -d` en P6/P7 recrea el contenedor y borra las alertas, y que hay que ejecutar `collect-evidence.sh` antes;
  - pide esperar a que termine la herramienta anterior antes de reiniciar el backend;
  - registra P9 en `~/p9.txt`;
  - la fase 6.2 une todos los `backend.log` y los pasa con `--alerts`.
- **`lab/pyme-srv/setup.sh`:** el `ufw reset` se detiene si la sesión SSH podría quedarse sin acceso (continuar con `UFW_RESET_OK=1`). La línea `setup-check` lleva una etiqueta propia para no crear un evento SSH falso.

- **`scripts/smoke.sh` en la VM probaba `https://localhost:8443`**, pero nginx solo escucha en `SENTINEL_BIND_IP` (192.168.100.10). La prueba 1 abortaba sin mensaje, que es lo que le pasó a `collect-evidence.sh --smoke` el 2026-11-14.
  - En el servidor, la URL por defecto ahora se arma con `SENTINEL_BIND_IP` y `SENTINEL_HTTPS_PORT` del `.env`.
  - Si no hay conexión, el script lo dice explícitamente.
  - La prueba 5 (backend `:8080` no publicado) se ejecuta siempre en el servidor, en localhost y en la IP de publicación.

- **`scripts/doctor.sh` informaba "ufw no está activo" aunque lo estuviera.** `ufw status` exige root y el diagnóstico corre sin `sudo`. Ahora, sin root, lee `ENABLED` de `/etc/ufw/ufw.conf`. Ese aviso falso aparecía en las evidencias del 13 y 14 de noviembre.

- **Versión de Ubuntu de `pyme-srv`.** `setup.sh` y `docs/MANUAL_PRUEBAS_VMWARE.md` decían Ubuntu 24.04, pero la VM del laboratorio ejecuta **Ubuntu 26.04.1 LTS** (OpenSSH 10.2), según `lsb_release -a` del 2026-11-14. El script se validó en esa versión. El manual añade los recursos medidos de las tres VMs.

### Añadido
- `scripts/kpi/`: scripts de la campaña de KPIs del 2026-11-09, que antes solo estaban en OneDrive, con README.
- `scripts/check-docs.sh` compara la documentación con el código: versión, rutas de la API, reglas de alerta y frases obsoletas.
- El paquete de contexto para chat incluye el laboratorio, `lab-report.py`, `CUMPLIMIENTO_LOPDP.md`, el modelo de eventos y la severidad.

### Documentación
- Alineada con el código:
  - `ESTADO_PROYECTO.md`: la versión es 2.1.0, no 2.1.1;
  - `TECHNICAL.md`: 6 regex, filtro UFW, permisos de `auth.log`, flags del simulador, glosario;
  - `DECISIONES.md` (ADR-007), `Manual_Visual` (`port_scan`), `MANUAL_DESPLIEGUE_VM.md` (Git, duplicados), `HARNESS.md`, `AGENTS.md` (reglas), `chat/CONTEXT_PACK.md`, `chat/PROMPTS.md` y `frontend/README.md` (Node 22).
- LOPDP: `CUMPLIMIENTO_LOPDP.md` y el RAT de la pestaña LOPDP declaran los bloqueos de UFW, cuya `raw_line` conserva direcciones MAC.
- `config/syslog-ng.conf`: `@version` pasa a 4.12. Validado con `syslog-ng --syntax-only` en la imagen 4.12.0; se aplica en el próximo `make up`.

### Verificación
- `make verify` en verde, con 6 pruebas de `lab-report.py`.
- `make context` regenerado; los paquetes de chat del 2026-10-26 se borraron.
- `check-docs.sh` detecta una versión y una ruta inyectadas a propósito en una copia.

## [Unreleased] — 2026-11-13

### Corregido (laboratorio VMware)
- **El parser no reconocía OpenSSH 9.8+ (commit `6f7d446`).** Desde 9.8 el demonio
  registra los eventos de sesión como `sshd-session[pid]`; las regex exigían
  `sshd[pid]`, así que los logs llegaban pero no generaban eventos ni alertas SSH.
  Ahora aceptan `sshd(?:-session)?`. Tests nuevos con líneas reales de `pyme-srv`
  (OpenSSH 10.2).
- `lab/pyme-srv/setup.sh`:
  - no aborta si falta `systemd-timesyncd`; avisa si el reloj no está sincronizado;
  - añade `PerSourcePenalties no` cuando el sshd lo soporta (sin esto Hydra aborta
    con "all children were disabled");
  - aplica el límite de log de UFW con `systemctl restart ufw` en vez de
    `ufw reload`, que lo devolvía a 3/min, y avisa si sigue en 3/min.
  Pendiente: validar el script corregido en una `pyme-srv` limpia.

### Ejecutado (laboratorio VMware, campaña del 2026-11-13)
- P5, P6, P7 y P8: 3/3 detectados, sin falsos positivos (`alerts.log` de la campaña).
- P4: 2/3 en ventana propia. La repetición 2 no generó alerta: el backend se reinició
  con el Hydra de la repetición 1 aún activo y el cooldown de `brute_force` quedó
  vigente. `lab-report.py` la marca detectada (122 s) porque la alerta de la
  repetición 3 cae en su margen de gracia de 60 s.
- P3 (línea base): sin validar. Se ejecutó el 2026-11-10 a las 03:08, fuera del
  horario laboral que pide el manual, y `alerts.log` no cubre esa fecha.
  El parser ya estaba corregido en la VM (primer evento `sshd-session` almacenado:
  2026-11-10 01:26).
- P8 repetición 1: los 24,7 s de latencia son un artefacto de medición. Los bloqueos
  de UFW tienen hora 01:27:50 y la alerta salió a las 01:27:51 (~1 s real); el resto
  transcurrió en Kali antes de que nmap enviara paquetes.
- P10: en Sentinel, 8080 filtrado y 22, 514 y 8443 abiertos (22 es el SSH de
  administración). Solo se sondearon esos cuatro puertos TCP y 514/udp.
- P2: sin evidencia en `evidence/`.
- P9 (resiliencia): evidencia indirecta solo de la parte (b). Las cuatro ejecuciones
  "P5 r9" del 2026-11-10 se hicieron con el receptor detenido y sus 24 eventos quedaron
  almacenados tras cada arranque de syslog-ng (`events.csv`, `rsyslog.log`). No se
  guardaron los conteos de la parte (a) ni las horas de detención.
- Pendiente: repetir P3 (08:00–18:00, lun–vie), P4 repetición 2 (reiniciando el
  backend después de que termine el Hydra anterior) y P9 guardando la salida.

## 2026-11-09

### Añadido (laboratorio VMware / Capítulo III)
- **Detección de escaneos de puertos (ADR-015).**
  - syslog-ng acepta `kern` con `[UFW BLOCK]`.
  - El parser crea eventos `firewall`/`blocked` con `dst_port` y `protocol` (columnas
    nuevas, migración automática).
  - Nueva regla `port_scan` (`SENTINEL_PORTSCAN_THRESHOLD`, 10).
  - Nuevo `GET /api/stats/port-traffic` y gráfico "Tráfico bloqueado por puerto".
  - Filtros `firewall` y `blocked` en la vista Eventos.
- `simulate_attacks.py`: escenario `port_scan` y `--syslog HOST[:PUERTO]` para enviar
  por syslog TCP en vez de escribir el archivo.
- `docs/MANUAL_PRUEBAS_VMWARE.md`: runbook por VM (anfitrión, sentinel, pyme-srv,
  kali) para VMware Workstation: descarga por `git clone` con deploy key de solo
  lectura y casos P1–P10.
- `.dockerignore` excluye `lab/`, `.github/` y evidencias del contexto de build.
- `lab/pyme-srv/` (setup, reenvío rsyslog, wordlists) y `lab/kali/run-case.sh`.
- `scripts/collect-evidence.sh` (evidencias sin secretos) y `scripts/lab-report.py`
  (detección, latencia y falsos positivos por caso).

### Corregido (laboratorio)
- **Timestamps (ADR-016).** El parser interpreta la hora en `SENTINEL_TZ`
  (`America/Guayaquil`) y deduce el año. Se guarda en UTC y el heatmap agrupa en hora
  local. Antes la hora local se guardaba como UTC: la UI quedaba desfasada 5 h y el
  año se fijaba al arrancar.
- `brute_force` y la severidad por ráfaga cuentan solo eventos SSH.
- `smoke.sh` funciona desde otra VM sin secretos (`SMOKE_ADMIN_PASS`; la prueba 10
  se omite sin `.env`). Las corridas seguidas ya no fallan por el rate limit de la
  anterior.
- `MANUAL_DESPLIEGUE_VM.md`: interfaz por hipervisor, smoke remoto sin copiar
  secretos y ejemplo de logger por TCP.

### Verificado (laboratorio, en local con tráfico simulado)
- `go test -race` y `make verify` en verde; build y lint del frontend.
- Por syslog TCP: 12 bloqueos UFW → `port_scan`; 8 fallos SSH → `brute_force`. Las
  líneas `kern` ajenas a UFW se descartan.
- `lab-report.py`: P4 y P8, 2/2 detectados, latencia 0,6 ± 0,1 s.
- `collect-evidence.sh`: salida sin token ni contraseña.
- Smoke local 10/10 y remoto sin secretos (1 SKIP).
- Pendiente: ejecutar el laboratorio en VMware con Hydra y nmap reales.

### Corregido (tarde)
- **Syslog TCP descartaba mensajes.** `syslog(transport("tcp"))` solo aceptaba
  framing por conteo de octetos (RFC 6587); `logger -T` y rsyslog envían por
  salto de línea. Ahora `transport("auto")` (ADR-014). Verificado: TCP LF y
  octet-count, RFC 3164 y 5424, y UDP → `logs/auth.log` → API.
- **`auth.log` volvía a root 644.** syslog-ng lo creaba con `owner("root")` y
  `perm(0644)`, deshaciendo `fix-perms`. Ahora `SENTINEL_UID:SENTINEL_GID` 640
  (variables pasadas al contenedor `rsyslog`).
- **Alerta fuera de horario para `sudo`/`su`.** El mensaje decía
  `desde  a las …` (sin IP) y todas las alertas sin IP compartían un cooldown:
  la de un usuario silenciaba la de otro durante 15 min. Ahora el mensaje dice
  `(sudo local)` y el cooldown se agrupa por IP o, sin IP, por usuario.
- **Carrera de datos en el motor de alertas.** `ResetCounters` (ticker) y
  `Evaluate` (pipeline) modificaban el contador de fallos sin el mismo lock.

### Datos
- Purga aprobada de las 2364 filas heredadas sin `source_offset` (todas con
  copia posicional por `raw_line`): 2692 → 328 eventos; `integrity_check` ok;
  reinicio estable. Backup en `data/backups/sentinel.db.20261109-pre-purge`.

### Añadido (tarde)
- `internal/alerts/alerts_test.go`: 10 tests de reglas y motor (umbral de brute
  force, horario y bordes, usuario inexistente, cooldown por IP/usuario, reset,
  suscriptor lento, concurrencia con `-race`).
- CI: `.github/workflows/verify.yml` ejecuta `make verify` en cada push y PR.
- `README.md` en la raíz.
- `frontend/.dockerignore`: el `COPY . .` del build ya no pisa `node_modules`.
- `check-secrets` omite `config/.htpasswd` si no existe (checkout limpio/CI),
  como ya hacía con los demás archivos.

### Cambiado (tarde)
- Frontend build con `node:22-alpine` (Node 18 sin soporte) y `npm ci`.
- `balabit/syslog-ng` fijado en `4.12.0` (antes `latest`).
- `AGENTS.md`, `docs/ESTADO_PROYECTO.md`, `docs/DECISIONES.md`: ya no dicen
  "sin repositorio Git".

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
