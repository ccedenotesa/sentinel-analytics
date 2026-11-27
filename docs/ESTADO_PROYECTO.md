# Estado del Proyecto — Sentinel Analytics EC

**Última actualización:** 2026-11-26  
**Versión:** 2.1.0 (`internal/api/server.go`; el mensaje del commit inicial decía 2.1.1, pero el código y `/api/health` siempre han expuesto 2.1.0)  
**Alcance de esta fase:** adaptación del diseño Stitch, shell con sidebar, cuarta
vista Eventos, KPIs exactos, auditoría/exportación y RAT LOPDP imprimible.

Repositorio Git privado `ccedenotesa/sentinel-analytics`; resumen legible en `docs/CHANGELOG.md`.

---

## 1. Resumen ejecutivo

El sistema funciona en Docker local: dashboard React servido por nginx con TLS,
Basic Auth y rate limit; backend Go interno en `:8080`; SQLite WAL; syslog-ng en
`:514`; WebSocket autenticado con allowlist de origen. La versión `2.1.0` se
expone en `/api/health` y en el footer del dashboard.

La documentación fue corregida para dejar de describir puertos, variables y
topologías que ya no existen. El siguiente hito es validar el manual en dos VMs
reales (Ubuntu 24.04 y Windows Server 2022) y cerrar los pendientes de operación.

---

## 2. Completado

### Aplicación

- Backend Go con pipeline syslog → parser → GeoIP → severidad → SQLite →
  alertas → WebSocket.
- Parser Linux para `sshd` (incluido `sshd-session` de OpenSSH 9.8+), `sudo`, `su` y
  bloqueos `[UFW BLOCK]`, con tests y benchmarks.
- Cuatro reglas de alerta: `brute_force`, `invalid_user`, `off_hours_access` y `port_scan`.
- SQLite WAL, índices, inserción por lotes y consultas de eventos, top IPs,
  heatmap y conteo reciente.
- API REST con Bearer (incluye `/api/stats/port-traffic`); health sin auth; WebSocket
  con Bearer + Origin allowlist.
- Frontend React con shell responsive y 4 vistas: dashboard, eventos,
  simulación y LOPDP.
- Sidebar colapsable con persistencia en `localStorage`; drawer móvil con
  overlay, `Escape` y foco al cierre.
- KPIs exactos desde `/api/stats/summary`; separación entre eventos críticos
  (DB) y alertas críticas (WebSocket).
- Vista Eventos con búsqueda, filtros, paginación server-side, `X-Total-Count`,
  detalle `raw_line` y exportación CSV/JSON (máx. 10.000).
- RAT LOPDP imprimible en A4 con `window.print()` y CSS print, sin librería PDF.
- Favicon local `public/sentinel.svg`; sin hotlink de marca.
- Estados de WebSocket `online/reconnecting/offline` con backoff y reconexión
  manual.
- Health tipado con `service` y `version`; footer `v2.1.0`.
- Tests de alerts, api, parser, storage y watcher (49 en total al 2026-11-14) y de
  `scripts/lab-report.py`; build y lint de frontend.

### Seguridad y despliegue

- nginx con TLS, Basic Auth, rate limit, headers de seguridad y proxy
  same-origin.
- Token Bearer inyectado por nginx; no viaja al navegador.
- Backend sin puerto publicado al host.
- `make secrets` genera `.env`, htpasswd y certificado con SAN configurable.
- Bindings parametrizados para HTTPS y syslog.
- `make doctor`, `make smoke`, `make verify`, `make verify-full`.
- `make check-docs` y `make check-secrets`.
- `make context` genera bundle sanitizado para ChatGPT/Claude/Gemini.
- Manual dual Ubuntu/Windows con laboratorio y producción.

### Documentación

- `AGENTS.md` actualizado a la realidad 2.1.0.
- `docs/TECHNICAL.md` corregido: puertos, variables, TLS, CORS, auth, límites.
- `docs/DECISIONES.md` con ADR de topología dual, WSL2/Hyper-V, TLS y token.
- `docs/HARNESS.md` con guides, sensors, human gates y contrato de tarea.
- `docs/CUMPLIMIENTO_LOPDP.md` con matriz legal.
- `.opencode/agents/cumplimiento-regulatorio.md` (subagente read-only).
- `docs/MANUAL_DESPLIEGUE_VM.md` con Ubuntu y Windows Server.
- `docs/chat/CONTEXT_PACK.md` y `docs/chat/PROMPTS.md`.
- `frontend/README.md` y `.env.example` corregidos.

---

## 3. Verificación ejecutada

Evidencia local (2026-10-26, `make verify`):

| Sensor | Resultado |
|---|---|
| `go test ./cmd/... ./internal/... -count=1` | PASS (alerts, api, parser, storage, watcher; 49 tests al 2026-11-14) |
| `go vet ./...` | PASS |
| `npm run build` | PASS; warning: bundle 1.37 MB (gzip 454 kB) |
| `npm run lint` | PASS |
| `docker compose config -q` | PASS |
| `make check-docs` | PASS |
| `make check-secrets` | PASS (0 warnings) |
| `make verify` | PASS completo |

Evidencia previa (2026-10-25): `make doctor` 29 OK / 3 warnings, `make smoke`
10/10 y `make context` 344K. **No se repitieron smoke/doctor el 2026-10-26**;
hacerlo si se validan Docker, nginx o una VM limpia. No sustituyas esta tabla por
una afirmación: si vuelves a cambiar código o configuración, ejecuta los
sensores otra vez.

---

## 4. En progreso

- **Laboratorio VMware para el Capítulo III** (2026-11-09): manual
  `docs/MANUAL_PRUEBAS_VMWARE.md`, configuración de `pyme-srv` y Kali en `lab/`,
  evidencias con `scripts/collect-evidence.sh` y medición con `scripts/lab-report.py`.
  Probado en local con tráfico simulado (P4/P8: detección 2/2, latencia ~0,6 s).
  Campaña en VMware ejecutada el 2026-11-13 con Hydra y nmap reales, tras corregir
  el parser para OpenSSH 9.8+ (`sshd-session`). **Repetida sobre la etiqueta
  `v2.1.0`** (ver CHANGELOG):
  - entorno A, 2026-11-24 (`scripts/kpi_v2/`): 100/100 detectados, 0/150 falsos
    positivos, latencia p95 de 1,41 ms; servicio completo bajo carga, como máximo
    1,25 % de CPU y 71,3 MiB;
  - VMware, 2026-11-26: P4–P8 15/15 con bitácora, sin ejecuciones fallidas, y P3
    con 72 sesiones legítimas reales (`lab/kali/legit_real.sh`) y 0 alertas.
  Queda abierto: la memoria del motor crece bajo carga (2,51 MB/min en 10 min).

- Validación visual de la nueva UI en navegadores/dispositivos reales (no hay
  sensor automatizado de layout).
- Prueba del bundle de Chat en un modelo externo y revisión de fugas.
- Validación del manual Ubuntu en una VM limpia.
- Validación del manual Windows Server en VM real (WSL2 y Hyper-V).
- Ensayo de backup/restore y rotación de secretos en VM limpia.

---

## 5. Pendientes y riesgos

### Alto

1. **Windows Server no validado.** WSL2, systemd, Docker Engine, portproxy,
   firewall y Hyper-V están documentados, no probados en hardware real.
2. **TLS/origin remoto.** Un SAN incompleto o un origin con barra final rompe el
   dashboard o el WebSocket. El manual lo cubre; falta prueba en VM.
3. **Backups/restore no probados.** SQLite WAL exige detener el backend o usar
   `.backup`; el procedimiento debe ensayarse en una VM limpia.
4. **Duplicados heredados (resuelto 2026-11-09).** Origen corregido con offsets
   persistidos (ADR-013). Purga aprobada y ejecutada: 2364 filas sin
   `source_offset` eliminadas (todas tenían copia posicional), 2692 → 328
   eventos. Backup en `data/backups/sentinel.db.20261109-pre-purge`.
5. **Producción sin MFA/VPN.** Basic Auth es una barrera, no autenticación
   multifactor. Producción requiere VPN/SSO/MFA y TLS real.

### Medio

6. **Parser solo Linux.** No procesa Windows Event Log ni logs de aplicaciones.
7. **Sin TTL automático.** Los 90 días son política; la purga es manual.
8. **`SENTINEL_WORKERS` no paraleliza.** El pipeline actual es secuencial.
9. **Timestamps (corregido 2026-11-09).** El parser interpreta la hora en
   `SENTINEL_TZ` y deduce el año; se guarda en UTC. Requiere que los servidores
   monitoreados usen la misma zona. Las filas anteriores tienen la hora local
   marcada como UTC (desfase de 5 h).
10. **Escaneos de puertos (añadido 2026-11-09).** Solo vía logs `[UFW BLOCK]` de
    los servidores monitoreados; sin UFW con logging no hay detección. El límite
    por defecto de UFW (3/min) debe ampliarse (lo hace `lab/pyme-srv/setup.sh`).
11. **Bundle frontend >500 kB.** 1.37 MB minificado / 454 kB gzip; sin code-splitting.
12. **GeoLite2 manual.** Sin el archivo no hay país/ciudad.
13. **Puerto 514 sin autenticación.** Restringir por red/VPN.
14. **Rollback de datos.** El código tiene historia en Git; la DB no: su
    rollback depende de los backups en `data/backups/`.
15. **Sin validación comercial.** No hay piloto con una PYME.

### Bajo

16. **WSL2 IP dinámica.** Requiere portproxy y tarea de arranque; no es producción.
17. **Syslog UDP en WSL2.** El portproxy no es fiable para UDP.
18. **Reloj.** WSL puede desviarse tras suspensión; afecta timestamps y TLS.
19. **Contraseña de laboratorio en archivo.** `config/.admin_pass` es 600; no debe
    copiarse ni adjuntarse a chats.
20. **Permisos de datos (corregido 2026-11-09).** `data/` y `logs/` eran 755/777 y la
    DB 666 con backend como root. Ahora backend sin root, `fix-perms` y check en
    `verify`. Pendiente: validarlo en VM limpia con un uid distinto de 1000.

---

## 6. Supuestos vigentes

- Ubuntu 24.04 LTS para la VM Linux.
- Windows Server 2022 con Desktop Experience para la VM Windows.
- WSL2 + Ubuntu 22.04 + Docker Engine para laboratorio Windows.
- Hyper-V + Ubuntu 24.04 como ruta recomendada de producción Windows.
- No se usa Docker Desktop.
- Cada VM es una instancia independiente; no hay clustering ni DB compartida.
- Laboratorio con certificado autofirmado; producción con TLS real.
- El puerto 8443 es el acceso de usuario; 514 es solo para fuentes de logs.
- El backend nunca se publica en 8080.

---

## 7. Próximos pasos

1. Prueba de carga de varias horas para saber si la memoria del motor se estabiliza,
   y medición de la latencia de visualización en el navegador (grabación con reloj).
2. Ejecutar `make doctor` en la VM Ubuntu limpia.
3. Validar acceso desde otra VM: DNS/hosts, TLS, origin y smoke remoto.
4. Probar backup, restore, purga y rotación de secretos.
5. Validar Windows Server WSL2 en VM real y documentar desviaciones.
6. Validar Hyper-V con Ubuntu 24.04 como ruta de producción.
7. Revisar el bundle `make context` y consultar un modelo externo.
8. Decidir si se corrige el TTL y el parser Windows.
9. Revisión legal LOPDP antes del primer cliente real.

---

## 8. Criterio de cierre de esta fase

- [x] `make verify` en verde (2026-10-26).
- [x] `make smoke` 10/10 en local (2026-10-25).
- [ ] `make doctor` sin fallos en Ubuntu (local WSL2: 29 OK, 3 warnings).
- [ ] Manual Ubuntu ejecutado en VM limpia.
- [ ] Manual Windows ejecutado o marcado explícitamente como no validado.
- [ ] Bundle de Chat sin secretos y con checksums.
- [ ] Changelog y estado actualizados con evidencia.
- [ ] Riesgos altos con dueño y siguiente acción.
