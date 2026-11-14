# Prompts para Chat externo — Sentinel Analytics EC

Usa estos prompts con `CONTEXT_PACK.md` y, si el modelo lo permite, con los
archivos de `artifacts/`. No adjuntes secretos reales. Reemplaza los placeholders.

---

## Prompt 1 — Auditoría del estado y harness

```text
Actúa como arquitecto de plataforma y revisor de harness engineering.

Te adjunto el context pack de Sentinel Analytics EC, un dashboard de seguridad
para PYMES ecuatorianas. El proyecto tiene dos despliegues objetivo independientes:
Ubuntu 24.04 y Windows Server 2022. El stack es Go 1.22 + SQLite + React/Vite,
orquestado con Docker Compose, con nginx, TLS, Basic Auth y un token Bearer
inyectado en el proxy.

Tu tarea es auditar el registro de estado y el diseño del harness, no reescribir
la aplicación.

Entrega:
1. Hechos comprobados vs supuestos vs contradicciones documentales.
2. Riesgos de despliegue ordenados por severidad.
3. Evaluación del harness actual: guides, sensors y human gates.
4. Sensores que faltan y cómo implementarlos sin sobrecargar el proyecto.
5. Un “definition of done” para laboratorio y para producción.
6. Un backlog priorizado (máximo 8 ítems) con criterio de aceptación.
7. Preguntas cuya respuesta solo puede dar el equipo; no inventes datos.

Restricciones:
- Código/configuración > documentación.
- No propongas Kubernetes, cloud de pago ni reescrituras de lenguaje.
- No expongas el backend en 8080.
- No inventes soporte de Windows Event Log.
- No incluyas secretos reales.
- Si falta un archivo, dilo explícitamente.

Formato: Markdown, tablas cuando aporten claridad, comandos en bloques.
```

---

## Prompt 2 — Manual Ubuntu 24.04

```text
Actúa como ingeniero de plataforma. Genera un runbook reproducible para desplegar
Sentinel Analytics EC en una VM Ubuntu 24.04 LTS, como despliegue independiente
con su propia base SQLite, certificado, credenciales y backups.

Usa el context pack y los artefactos adjuntos. No inventes archivos ni variables.
El host de ejemplo es:
- FQDN: sentinel-a.lab.local
- IP: 192.168.56.21
- Puerto HTTPS: 8443
- Admin de laboratorio: usuario soc-local, contraseña en config/.admin_pass
- Origen WebSocket: https://sentinel-a.lab.local:8443

Incluye:
1. Topología, supuestos y requisitos (CPU, RAM, disco, red, NTP).
2. Preparación de Ubuntu: actualización, hostname, IP estática, SSH, firewall.
3. Instalación de Docker Engine + Compose plugin desde repositorio oficial.
4. Copia del proyecto sin incluir .env ni secretos de otra máquina.
5. Generación de secretos y certificado autofirmado con SAN para FQDN, IP,
   localhost y 127.0.0.1. Explica qué hace y qué no hace `make secrets`.
6. Configuración de .env: bind de la VM, puerto, origins exactos, token.
7. GeoLite2, permisos de data/logs, `make doctor`, `make up`.
8. Validación: health, UI con Basic Auth, API, WebSocket 101, simulación,
   smoke tests y evidencia.
9. Acceso desde otra VM: firewall, DNS/hosts, certificado y origins.
10. Producción: TLS real/reverse proxy, VPN/MFA, hardening, backups, upgrades,
    rollback, rotación de secretos y purga de 90 días.
11. Troubleshooting: 401, 403 de origin, WS reconectando, certificado, 429,
    syslog 514, duplicados heredados, SQLite locked y GeoLite2 ausente.
12. Checklist de aceptación y comandos de evidencia.

Advertencias obligatorias:
- El backend no se publica en 8080.
- No uses 0.0.0.0 sin firewall.
- El token nunca va al navegador.
- Los offsets del watcher se persisten; reiniciar no reingesta (los duplicados antiguos ya se purgaron).
- La purga de datos requiere backup previo.

Entrega pasos numerados, comandos copiables y criterios verificables.
```

---

## Prompt 3 — Manual Windows Server 2022

```text
Actúa como ingeniero de plataforma especializado en Windows Server y WSL2.
Genera un runbook para un despliegue independiente de Sentinel Analytics EC en
Windows Server 2022 con Desktop Experience, usando contenedores Linux.

Usa el context pack y los artefactos adjuntos. No asumas Docker Desktop.

Decisión de arquitectura:
- Ruta de laboratorio: WSL2 + Ubuntu 22.04 + Docker Engine + Compose plugin.
- Ruta recomendada para producción: Hyper-V con VM Ubuntu 24.04, porque WSL2
  usa NAT, el IP cambia y el ciclo de vida es menos predecible.
- Server Core no soporta la ruta WSL2; usa Hyper-V.
- El parser actual no procesa Windows Event Log; no lo presentes como soportado.

Datos de ejemplo:
- FQDN: sentinel-b.lab.local
- IP del host Windows: 192.168.56.22
- Puerto HTTPS: 8443
- Origen WebSocket: https://sentinel-b.lab.local:8443
- Usuario WSL: sentinel

Incluye:
1. Matriz de decisión WSL2 vs Hyper-V y requisitos de virtualización.
2. Instalación de WSL2 y Ubuntu 22.04 en Windows Server 2022.
3. systemd en WSL, Docker Engine y Compose plugin sin Docker Desktop.
4. Ubicación del proyecto en el filesystem de WSL, no en /mnt/c.
5. Generación de secretos y certificado con SAN para FQDN del host, IP de Windows,
   localhost y 127.0.0.1.
6. Bind del stack y publicación segura: 127.0.0.1 para laboratorio local,
   portproxy + Windows Firewall para LAN. Explica que el IP de WSL cambia.
7. Script/tarea de arranque para levantar WSL, Docker y refrescar portproxy.
8. Validación: health, UI, API, WS, simulador, smoke y evidencia.
9. Producción con Hyper-V: red externa, IP estable, TLS real/reverse proxy, VPN.
10. Backups, upgrades, rollback, rotación y purga.
11. Troubleshooting específico: WSL no arranca, systemd inactivo, Docker no
    responde, portproxy obsoleto, firewall, certificado, origin 403 y reloj.
12. Checklist de aceptación y limitaciones explícitas.

Marca cada paso que no pueda verificarse sin una VM Windows real.
No inventes rutas, comandos ni soporte oficial.
```

---

## Prompt 4 — Revisión cruzada de ambos manuales

```text
Actúa como revisor de seguridad y operaciones. Te entrego dos runbooks:
Ubuntu 24.04 y Windows Server 2022 (WSL2/Hyper-V) para Sentinel Analytics EC.

Revisa ambos contra el context pack y detecta:
1. Contradicciones entre manuales (puertos, variables, origins, TLS, backups).
2. Pasos que exponen 8080, 514 o el dashboard sin restricción.
3. Secretos que podrían quedar en historial, logs o artefactos.
4. Diferencias de comportamiento entre Docker nativo y WSL2.
5. Certificados sin SAN, origins con barra final o comodines.
6. Backups inconsistentes por SQLite/WAL.
7. Duplicados heredados de antes de los offsets persistentes.
8. Pasos no verificables o que asumen Windows Event Log.
9. Falta de rollback, rotación, purga o evidencia de aceptación.

Entrega una tabla: hallazgo | severidad | archivo/sección | corrección propuesta.
No reescribas los manuales completos; entrega parches concretos.
```

---

## Prompt corto para modelos con poco contexto

```text
Revisa este context pack de Sentinel Analytics EC. Necesito:
1) contradicciones y riesgos;
2) checklist de despliegue Ubuntu 24.04;
3) checklist de despliegue Windows Server 2022 con WSL2/Hyper-V;
4) diferencias lab vs producción;
5) archivos que faltan para verificar.

No inventes. No incluyas secretos. No asumas Windows Event Log. El backend no se
expone en 8080. El token va solo en nginx, no en el navegador. Los despliegues son
independientes y cada uno tiene su propia DB, TLS y credenciales.
```
