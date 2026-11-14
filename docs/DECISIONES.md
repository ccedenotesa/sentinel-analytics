# Decisiones de arquitectura — Sentinel Analytics EC

Registro manual de decisiones (ADR ligero). La fecha y el contexto son parte del
registro; el commit que implementa cada decisión está en `git log`. Una decisión se reemplaza con otra, no se borra.

---

## ADR-001 — Dos despliegues independientes: Ubuntu y Windows Server

**Fecha:** 2026-10-25  
**Estado:** aceptada  
**Contexto:** El proyecto debe demostrar operación en Linux y Windows sin compartir
datos entre instalaciones.

**Decisión:** Cada servidor es una instancia completa e independiente:

- Ubuntu 24.04 LTS con Docker Engine.
- Windows Server 2022 con Desktop Experience, usando WSL2 o Hyper-V.
- Cada uno tiene su propio `.env`, token, Basic Auth, certificado, SQLite,
  logs y backups.
- No hay base de datos compartida, clúster, replicación ni panel central.

**Consecuencias:**

- (+) Aislamiento simple y demostrable; cumple la idea de instancia por cliente.
- (+) Un fallo en una VM no afecta a la otra.
- (−) Duplicación de operación, backups y rotación.
- (−) No hay vista consolidada multi-cliente.
- Seguridad: no se copian `.env` ni certificados entre VMs.

---

## ADR-002 — Windows: WSL2 para laboratorio, Hyper-V para producción

**Fecha:** 2026-10-25  
**Estado:** aceptada, sujeta a validación en VM real  
**Contexto:** El stack es Linux (Go+CGO, SQLite, nginx, syslog-ng). Windows Server
no ejecuta contenedores Linux de forma nativa sin una capa de virtualización.

**Decisión:**

- Laboratorio: WSL2 + Ubuntu 22.04 + Docker Engine + Compose plugin.
- Producción recomendada: Hyper-V con una VM Ubuntu 24.04 y red externa.
- No se usa Docker Desktop.
- Server Core no soporta la ruta WSL2 descrita; se usa Hyper-V.

**Motivos:**

- WSL2 es rápido de instalar y suficiente para una demo.
- WSL2 usa NAT, su IP interna cambia y requiere portproxy/tarea de arranque.
- Hyper-V ofrece IP estable, red puente, snapshots, backups y ciclo de vida más
  predecible.
- El soporte de Docker dentro de WSL2 depende de systemd y de la versión de WSL.

**Consecuencias:**

- (+) Camino de laboratorio económico y camino de producción más sólido.
- (−) Dos procedimientos que mantener.
- (−) Windows Server requiere validación real; no se declara verificado desde
  Linux.
- Riesgo: Windows Event Log no es una fuente soportada por el parser actual.

---

## ADR-003 — TLS autofirmado en laboratorio, TLS real/reverse proxy en producción

**Fecha:** 2026-10-25  
**Estado:** aceptada  
**Contexto:** El acceso remoto por IP/FQDN falla si el certificado solo cubre
localhost.

**Decisión:**

- Laboratorio: certificado autofirmado generado por `make secrets`, con SAN para
  `localhost`, `127.0.0.1`, FQDN e IP de la VM.
- Producción: certificado de una CA reconocida o reverse proxy con TLS real,
  preferentemente detrás de VPN y con MFA en el acceso.
- El certificado autofirmado no se reutiliza en producción.
- La huella del certificado de laboratorio se documenta; la CA local solo se
  instala en equipos de prueba.

**Consecuencias:**

- (+) El laboratorio funciona sin costo ni dominio público.
- (+) El procedimiento de SAN es explícito y verificable.
- (−) Los navegadores advierten en laboratorio; es esperado.
- Puerta humana: cambiar TLS, dominio o CA.

---

## ADR-004 — Same-origin y token inyectado por nginx

**Fecha:** 2026-10-25  
**Estado:** aceptada  
**Contexto:** El frontend necesita llamar a la API sin exponer el token en el
navegador, y el backend no implementa CORS.

**Decisión:**

- El navegador accede solo a `https://<host>:8443`.
- nginx aplica TLS, Basic Auth y rate limit.
- nginx inyecta `Authorization: Bearer <SENTINEL_API_TOKEN>` hacia el backend.
- El backend escucha en `:8080` solo dentro de la red Docker.
- El WebSocket valida `Origin` contra `SENTINEL_ALLOWED_ORIGINS`.
- No se añade CORS comodín. Un frontend en otro origen requiere reverse proxy.

**Consecuencias:**

- (+) El token nunca se envía al cliente.
- (+) Un solo origen simplifica cookies/WebSocket y reduce superficie.
- (−) No hay frontend desacoplado en otro dominio sin proxy.
- (−) El Origin debe actualizarse al cambiar FQDN, IP o puerto.

---

## ADR-005 — Bind loopback por defecto

**Fecha:** 2026-10-25  
**Estado:** aceptada  
**Contexto:** El despliegue local debe ser seguro sin configuración adicional.

**Decisión:**

- `SENTINEL_BIND_IP=127.0.0.1` y `SENTINEL_SYSLOG_BIND_IP=127.0.0.1` por defecto.
- Para acceso remoto se usa la IP de la VM o `0.0.0.0` solo con firewall/VPN.
- El backend nunca se publica.

**Consecuencias:**

- (+) Una instalación nueva no queda expuesta por accidente.
- (−) El acceso desde otra VM requiere un cambio deliberado y documentado.
- Puerta humana: exponer 8443/514 o usar `0.0.0.0`.

---

## ADR-006 — Código y configuración como fuente de verdad

**Fecha:** 2026-10-25  
**Estado:** aceptada  
**Contexto:** La documentación tenía puertos, variables y versiones obsoletas.

**Decisión:**

1. Código/configuración ejecutable.
2. `docs/TECHNICAL.md`.
3. `docs/ESTADO_PROYECTO.md`.
4. `docs/CHANGELOG.md`.
5. `docs/DECISIONES.md`.
6. `docs/MANUAL_DESPLIEGUE_VM.md`.
7. `AGENTS.md` y `docs/HARNESS.md` como guías de trabajo.

Cada cambio de contrato debe actualizar las capas afectadas en el mismo cambio.
`make check-docs` detecta variables y puertos obsoletos.

**Consecuencias:**

- (+) Menos deriva documental.
- (−) Más disciplina en cada cambio.
- (Al redactar este ADR no había Git; desde 2026-11-09 el historial está en Git y el
  changelog lo resume.)

---

## ADR-007 — Alcance del parser: Linux solamente

**Fecha:** 2026-10-25  
**Estado:** aceptada con limitación  
**Contexto:** El parser reconoce `sshd` (y `sshd-session` de OpenSSH 9.8+), `sudo` y `su`
de Linux, y los bloqueos `[UFW BLOCK]` del cortafuegos (ADR-015). No hay parser de
Windows Event Log.

**Decisión:**

- El despliegue en Windows sigue siendo un stack Linux dentro de WSL2/Hyper-V.
- Windows puede enviar logs de aplicaciones Linux o syslog, pero no se promete
  procesar Event Log nativo.
- Integrar Event Log requiere un agente/recolector y un parser nuevos; queda como
  backlog, no como parte de esta entrega.

**Consecuencias:**

- (+) El alcance es honesto y verificable.
- (−) La demo Windows no cubre auditoría nativa de Windows.
- No inventar soporte ni campos de Event Log.

---

## ADR-008 — Duplicados por reinicio: documentar, no ocultar

**Fecha:** 2026-10-25  
**Estado:** reemplazada por ADR-013 (2026-11-09)  
**Contexto:** El watcher guarda offsets en memoria. Al reiniciar el backend vuelve
a leer `logs/auth.log` y reingesta eventos.

**Decisión:**

- No se implementa persistencia de offsets en esta fase.
- El manual advierte el efecto, recomienda respaldar/purgar y evitar reinicios
  innecesarios.
- La DB local puede contener duplicados de simulación; no se presentan como datos
  reales.
- La corrección (tabla de offsets o checkpoint por inodo) queda en backlog.

**Consecuencias:**

- (+) Se evita un cambio riesgoso en el pipeline antes de validar el despliegue.
- (−) Los KPIs pueden inflarse tras un reinicio.
- Puerta humana: purgar la DB requiere backup y aprobación.

---

## ADR-009 — Retención de 90 días como política, no como TTL automático

**Fecha:** 2026-10-25  
**Estado:** aceptada con limitación  
**Contexto:** La UI muestra 90 días, pero no existe un proceso de borrado.

**Decisión:**

- Documentar los 90 días como política de retención.
- La purga es manual, con backup previo y validación de espacio.
- Un TTL automático queda como backlog hasta definir la ventana y el job.

**Consecuencias:**

- (+) No se borran datos por accidente.
- (−) La retención no se cumple sola; requiere operación.

---

## ADR-010 — Paquete de contexto sanitizado para Chat externo

**Fecha:** 2026-10-25  
**Estado:** aceptada  
**Contexto:** Se necesita ayuda de ChatGPT/Claude/Gemini web sin dar acceso al
repositorio ni a secretos.

**Decisión:**

- `make context` genera `dist/chat-context/` con contexto, prompts y artefactos
  seleccionados.
- Se excluyen `.env`, contraseñas, htpasswd, claves, DB, logs, GeoLite2,
  `node_modules` y `dist`.
- El paquete incluye manifiesto y checksums.
- El Chat debe declarar supuestos y pedir archivos faltantes.

**Consecuencias:**

- (+) Revisión externa reproducible sin filtrar secretos.
- (−) El paquete puede quedar desactualizado; se regenera antes de cada consulta.
- `make check-secrets` debe pasar antes de compartirlo.

---

## ADR-011 — Cuarta vista de auditoría, KPIs exactos y export server-side

**Fecha:** 2026-10-26  
**Estado:** aceptada  
**Contexto:** El mockup Stitch mostraba tres vistas y la tabla existente filtraba
solo la muestra de 50 eventos en el cliente. El requisito M-04 pide cuatro
vistas con datos reales, y los KPIs calculados sobre una muestra no son exactos.

**Decisión:**

- La cuarta vista es **Eventos / auditoría**, no un historial de alertas.
- Los KPIs usan `GET /api/stats/summary`; la tabla compacta y el timeline usan
  una muestra explícita de hasta 250 eventos.
- La vista Eventos pagina y filtra en servidor con `limit`/`offset`,
  `X-Total-Count`, `q` y `event_type`.
- La exportación usa `GET /api/events/export`, máximo 10.000 filas, CSV seguro
  y JSON; no modifica la DB.
- No se añade React Router: la vista activa es estado local y el sidebar
  persiste su estado en `localStorage`.

**Consecuencias:**

- (+) KPIs verificables y tabla escalable sin cargar el rango completo.
- (+) La separación eventos/alertas evita confusiones de semántica.
- (−) Hay dos fuentes de datos para el dashboard (summary y muestra), que deben
  rotularse.
- (−) El bundle sigue creciendo; code-splitting queda en backlog.

---

## ADR-012 — RAT LOPDP imprimible sin dependencia PDF

**Fecha:** 2026-10-26  
**Estado:** aceptada  
**Contexto:** Se necesita entregar un Registro de Actividades de Tratamiento
para revisión legal, sin añadir una librería PDF ni falsear certificaciones.

**Decisión:**

- El RAT se renderiza como tabla HTML en la vista LOPDP.
- “Imprimir RAT” llama a `window.print()`; un bloque `@media print` aísla el RAT
  en A4, fondo blanco y texto negro.
- El documento se rotula como borrador técnico, no como certificación.
- La retención de 90 días se describe como política; la purga es manual y la UI
  no borra datos.

**Consecuencias:**

- (+) Sin dependencias nuevas ni superficie de ataque extra.
- (+) El usuario puede imprimir o guardar PDF desde el navegador.
- (−) El diseño print depende del CSS y debe validarse en navegadores reales.
- (−) La base legal y los plazos requieren revisión legal externa.

---

## ADR-013 — Offsets persistentes e ingesta idempotente

**Fecha:** 2026-11-09  
**Estado:** aceptada  
**Contexto:** ADR-008 dejaba los offsets en memoria. Tras varios reinicios la DB
local tenía 2364 eventos para 286 líneas distintas (~8×), inflando KPIs y
re-disparando alertas.

**Decisión:**

- Tabla `ingest_offsets(source_file, inode, byte_offset, updated_at)`; el offset
  se actualiza en la **misma transacción** que el lote de eventos. Un fallo antes
  del commit no avanza el offset (se relee, sin pérdida ni duplicado).
- Cada evento guarda `source_inode` y `source_offset`; índice `UNIQUE` sobre
  `(source_file, source_inode, source_offset)` como red de seguridad con
  `INSERT OR IGNORE`.
- No se deduplica por `raw_line`: líneas idénticas en posiciones distintas son
  eventos reales (brute force rápido con el mismo PID en el mismo segundo).
- El watcher solo emite líneas completas; inodo distinto o archivo más corto que
  el offset reinicia la lectura desde 0 (rotación/truncado).

**Consecuencias:**

- (+) Reinicios idempotentes; KPIs y alertas sin inflar.
- (−) El primer arranque tras actualizar reingesta una vez (las filas antiguas no
  tienen posición). Las filas heredadas no se purgan automáticamente.
- (−) El inodo solo existe en Unix; en otras plataformas solo se detecta truncado.
- Puerta humana: purgar duplicados heredados requiere backup y aprobación.

---

## ADR-014 — Syslog TCP con detección automática de framing

**Fecha:** 2026-11-09  
**Estado:** aceptada  
**Contexto:** `syslog(transport("tcp"))` solo acepta framing RFC 6587 por conteo
de octetos. `logger -T` y rsyslog (`omfwd` TCP) envían por defecto mensajes
terminados en salto de línea, que syslog-ng descartaba sin error. UDP sí funcionaba.

**Decisión:** el listener TCP de 514 usa `syslog(transport("auto"))`, que detecta
el framing por conexión y acepta RFC 3164 y RFC 5424. La imagen se fija en
`balabit/syslog-ng:4.12.0` (antes `latest`).

**Consecuencias:**

- (+) Cualquier emisor TCP común funciona sin configuración extra ni un segundo puerto (601).
- (+) Versión de syslog-ng reproducible.
- (−) Actualizar syslog-ng pasa a ser un cambio explícito del tag.
- Verificado: logger TCP (LF y octet-count, RFC 3164 y 5424) y UDP → `logs/` → API.

---

## ADR-015 — Detección de escaneos de puertos con logs de UFW

**Fecha:** 2026-11-09  
**Estado:** aceptada  
**Contexto:** la propuesta de titulación (actividades 3 y 4) promete detectar
escaneos y mostrar tráfico por puerto. El sistema solo leía `sshd`, `sudo` y `su`, y
`StatsPortTraffic` no tenía endpoint.

**Decisión:**

- La fuente son los bloqueos del firewall del servidor monitoreado (`[UFW BLOCK]`,
  facilidad `kern`), reenviados por rsyslog. No se usa captura de paquetes ni IDS.
- syslog-ng solo acepta mensajes `kern` que contienen `[UFW BLOCK]` (minimización).
- Los eventos son `event_type=firewall` y `result=blocked`, con `dst_port` y
  `protocol`. `blocked` no es `fail`: no alimentan `brute_force`, KPIs de fallos ni Top IPs.
- Nueva regla `port_scan`: ≥ `SENTINEL_PORTSCAN_THRESHOLD` (10) puertos distintos
  bloqueados desde una IP en el minuto. Nuevo endpoint `GET /api/stats/port-traffic`
  y un gráfico en el dashboard.

**Consecuencias:**

- (+) Cumple el alcance de la propuesta con la misma ruta syslog y sin agentes nuevos.
- (−) Solo ve lo que UFW bloquea y registra: puertos abiertos permitidos no cuentan,
  y el límite de log de UFW (3/min) debe ampliarse para detectar escaneos rápidos.
- (−) Requiere UFW con logging en cada servidor monitoreado.

---

## ADR-016 — Zona horaria explícita para timestamps syslog

**Fecha:** 2026-11-09  
**Estado:** aceptada  
**Contexto:** `auth.log` no trae zona ni año. El parser asumía UTC y fijaba el año al
arrancar. La UI mostraba las horas desplazadas 5 h y la latencia de detección del
Capítulo III no se podía medir. En el cambio de año, las líneas de diciembre caían en
el año equivocado.

**Decisión:** `SENTINEL_TZ` (default `America/Guayaquil`, zoneinfo embebido). El
parser interpreta la hora en esa zona. El año es el actual, o el anterior si la fecha
queda más de un día en el futuro. Se almacena en UTC, y los límites de consulta se
convierten a UTC. El heatmap agrupa en hora local.

**Consecuencias:**

- (+) Horas correctas en la UI, en los filtros y en `off_hours_access`.
- (−) Todos los servidores monitoreados deben usar la zona de `SENTINEL_TZ`.
- (−) Las filas guardadas antes del cambio conservan la hora local marcada como UTC.

