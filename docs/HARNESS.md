# Harness Engineering — Sentinel Analytics EC

Este documento define cómo trabajan los agentes y humanos sobre el proyecto:
qué guías leen, qué sensores ejecutan, qué puertas requieren aprobación y cómo se
declara una tarea terminada.

## Principio

El harness no es un conjunto de prompts “inteligentes”. Es un sistema de control:

```text
guides (contexto) → acción → sensors (evidencia) → human gate (si aplica) → registro
```

Un agente no puede sustituir un sensor con una afirmación. Si no ejecutó la
prueba, debe decir “no verificado”. Si un paso requiere una VM que no existe en
el entorno, se marca como pendiente, no como completado.

## Capas

### 1. Guides — contexto obligatorio

Orden de lectura:

1. `AGENTS.md` — reglas, stack, variables, límites.
2. `docs/ESTADO_PROYECTO.md` — qué está hecho y qué no.
3. `docs/TECHNICAL.md` — arquitectura, API, datos y operación.
4. `docs/DECISIONES.md` — por qué la topología es dual y qué se descartó.
5. `docs/MANUAL_DESPLIEGUE_VM.md` — runbook Ubuntu/Windows.
6. `docs/CUMPLIMIENTO_LOPDP.md` — matriz legal y auditoría de fuentes.
7. Código/configuración del área afectada.

Regla: código/configuración > documentación. Si hay conflicto, se corrige la
documentación en el mismo cambio.

### 2. Sensors — evidencia ejecutable

| Sensor | Comando | Qué prueba | Cuándo |
|---|---|---|---|
| Unit tests | `make test` | Alerts, api (auth, health, handlers), parser, storage, watcher | Cada cambio Go |
| Lab report | `python3 scripts/test_lab_report.py` | Ventanas, P7 por sudo, `sin_datos` y exclusión de P9 en `lab-report.py` | Cada cambio de `scripts/lab-report.py` |
| Vet | `go vet ./...` | Errores estáticos probables | Cada cambio Go |
| Frontend build | `cd frontend && npm run build` | TypeScript + bundle | Cada cambio UI |
| Frontend lint | `cd frontend && npm run lint` | Reglas ESLint | Cada cambio UI |
| Compose config | `docker compose config -q` | Interpolación y sintaxis | Cada cambio de compose/nginx/env |
| Docs | `make check-docs` | Fuentes canónicas y variables obsoletas | Cada cambio de docs/config |
| Secretos | `make check-secrets` | Permisos, fugas y bundle | Antes de compartir/desplegar |
| Smoke | `make smoke` | 10 pruebas E2E | Cambios de auth/red/TLS/UI |
| Doctor | `make doctor` | Prerrequisitos de VM | Antes de desplegar |
| Verify | `make verify` | Todo lo anterior salvo smoke | Cierre de cambio |
| Verify full | `make verify-full` | Verify + smoke | Cierre de cambio sensible |
| Context | `make context` | Bundle sanitizado para Chat | Antes de consultar un modelo externo |

Los smoke tests actuales cubren:

1. `/api/health` sin auth.
2. `/api/events` sin token → 401.
3. `/api/events` con Basic Auth + Bearer inyectado → 200.
4. `/api/health` reporta `service` y `version`.
5. Backend no publicado en `:8080` desde el host.
6. WebSocket con Origin permitido → 101.
7. WebSocket sin token → 401.
8. Rate limit → 429 tras ráfaga.
9. Bearer falso → 401.
10. Sin cabecera CORS comodín y token ausente del bundle público.

### 3. Human gates — decisiones que un agente no toma solo

Requieren aprobación explícita:

- Publicar 8443 o 514 fuera de loopback.
- Usar `SENTINEL_BIND_IP=0.0.0.0`.
- Cambiar TLS, dominio, CA o reverse proxy.
- Rotar secretos o revocar credenciales.
- Purgar/borrar la base SQLite o logs.
- Habilitar WSL2, Hyper-V, portproxy o firewall en Windows.
- Desplegar en producción o con datos reales.
- Aprobar el manual final y sus afirmaciones sobre Windows.
- Añadir una dependencia, servicio o proveedor cloud.

### 4. Registro — changelog y estado

Cada cambio relevante actualiza:

- `docs/CHANGELOG.md` — qué cambió y cómo se verificó.
- `docs/ESTADO_PROYECTO.md` — si cambió el estado, pendientes o riesgos.
- `AGENTS.md` / `docs/TECHNICAL.md` — si cambió contrato, variable, puerto o API.

El historial está en Git (`ccedenotesa/sentinel-analytics`, rama `main`) y `docs/CHANGELOG.md` lo resume; no inventes commits, ramas ni tags.

## Contrato de tarea para un agente

Antes de actuar, el agente debe poder responder:

1. ¿Qué archivo o comportamiento es la fuente de verdad?
2. ¿Qué sensor demuestra que el cambio funciona?
3. ¿Qué parte no se puede verificar en este entorno?
4. ¿Qué humano debe aprobar el paso?
5. ¿Qué documento hay que actualizar?

Durante la ejecución:

- Preferir cambios pequeños y reversibles.
- No tocar secretos ni runtime sin autorización.
- No inventar archivos, endpoints, versiones ni soporte de plataforma.
- Si un sensor falla, corregir o reportar; no ocultar.

Al cerrar:

```text
Hecho:
- ...
Verificado:
- comando → resultado
No verificado / pendiente:
- ...
Riesgos:
- ...
Archivos actualizados:
- ...
```

## Niveles de verificación

### Nivel 0 — lectura

Solo se inspeccionó el código. No se declara funcionando.

### Nivel 1 — estático

`go test`, `go vet`, build/lint frontend, `compose config`, docs y secretos.

### Nivel 2 — integración local

Stack levantado, health, auth, API, WS, simulador, smoke 10/10.

### Nivel 3 — VM de laboratorio

Ubuntu o Windows real, TLS con SAN, acceso desde otra VM, firewall, backup y
restore.

### Nivel 4 — producción

TLS real, VPN/MFA, hardening, backups cifrados, monitoreo, purga y validación
legal. Requiere aprobación humana y no se prueba en este repositorio.

Una tarea de documentación puede cerrar en Nivel 1. Una tarea de despliegue no
puede declararse terminada sin Nivel 3. Producción siempre es Nivel 4.

## Anti-patrones prohibidos

- “Debería funcionar” sin comando ni salida.
- Añadir CORS comodín para “arreglar” el frontend.
- Exponer 8080 para “probar más rápido”.
- Poner el token en `VITE_*` o en el HTML.
- Usar `0.0.0.0` sin firewall.
- Aceptar cualquier `Origin` en el WebSocket.
- Reiniciar el backend y llamar “limpia” a una DB con duplicados.
- Presentar WSL2 como equivalente a producción.
- Afirmar que Windows Event Log está soportado.
- Incluir `.env`, claves o DB en el bundle de Chat.
- Editar `docs/CHANGELOG.md` con fechas o commits inventados.

## Checklist de cierre

- [ ] Guías leídas y contradicciones resueltas.
- [ ] Cambio implementado en código/configuración.
- [ ] `make verify` en verde (o explicación del fallo).
- [ ] `make smoke` si cambió auth/red/TLS/UI.
- [ ] `make doctor` si el cambio es de VM.
- [ ] `make check-secrets` si se comparte el proyecto.
- [ ] Docs, changelog y estado actualizados.
- [ ] Pendientes y riesgos declarados.
- [ ] Puerta humana identificada y, si aplica, aprobada.
