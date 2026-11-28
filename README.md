# Sentinel Analytics EC

Dashboard SOC ligero para PYMES de e-commerce en Ecuador: recibe logs de
autenticación Linux (`sshd`, `sudo`, `su`) y bloqueos del firewall UFW por syslog, los procesa en Go, los
guarda en SQLite y muestra KPIs, eventos y alertas en tiempo real en un
dashboard React. Proyecto académico de TESA (Instituto Técnico Superior San
Antonio), con enfoque en la LOPDP de Ecuador.

## Arquitectura

```text
emisores syslog ──514/udp,tcp──▶ rsyslog (syslog-ng) ──▶ logs/auth.log
                                                             │ fsnotify
                                                             ▼
navegador ──https :8443──▶ sentinel-frontend (nginx) ──▶ sentinel-backend :8080
          TLS + Basic Auth      inyecta Bearer token      parser → severidad →
          rate limit                                      SQLite (data/) → alertas WS
```

## Requisitos

- Docker Engine con Compose v2.
- Go 1.22 con CGO (gcc) y Node.js 22 para `make test` / `make verify`.
- Python 3 para `make simulate`.

## Inicio rápido

```bash
make secrets   # genera .env, certificado TLS y credenciales Basic Auth
make up        # ajusta permisos de data/ y logs/, construye y levanta
make simulate  # tráfico sintético de prueba
```

Abre `https://localhost:8443` (certificado autofirmado). Usuario de Basic
Auth: `soc-local`; la contraseña la genera `make secrets` y queda en
`config/.admin_pass`.

Para enviar logs reales, apunta el syslog del servidor a `127.0.0.1:514`
(UDP o TCP; por defecto solo escucha en localhost).

## Comandos

| Comando | Qué hace |
|---|---|
| `make up` / `make down` | Levanta / detiene el stack |
| `make logs` | Logs del backend |
| `make test` | Tests de Go |
| `make verify` | Tests, vet, build/lint del frontend, compose, docs y secretos |
| `make verify-full` | `verify` + smoke E2E (requiere el stack levantado) |
| `make doctor` | Valida la VM antes de desplegar |
| `make fix-perms` | `data/` 700 (archivos 600), `logs/` 750 (archivos 640) |

`make help` lista todos. CI ejecuta `make verify` en cada push
(`.github/workflows/verify.yml`).

## Documentación

- [`AGENTS.md`](AGENTS.md) — contexto completo, variables, API y reglas de trabajo.
- [`docs/MANUAL_DESPLIEGUE_VM.md`](docs/MANUAL_DESPLIEGUE_VM.md) — despliegue en Ubuntu y Windows Server.
- [`docs/MANUAL_PRUEBAS_VMWARE.md`](docs/MANUAL_PRUEBAS_VMWARE.md) — laboratorio de 3 VMs en VMware y casos de prueba P1–P10.
- [`scripts/kpi_v2/README.md`](scripts/kpi_v2/README.md) — campaña de KPIs sobre la versión 2.1.0 y P3 con actividad legítima real.
- [`docs/CUMPLIMIENTO_LOPDP.md`](docs/CUMPLIMIENTO_LOPDP.md) — matriz LOPDP y de ciberseguridad.

El historial de cambios es `git log`. La documentación interna de trabajo (estado, decisiones, changelog, paquete para chat) se mantiene fuera del repositorio desde el 2026-11-27; la versión `v2.1.0` todavía la incluye.

## Datos personales

La base de datos y los logs contienen IPs y nombres de usuario (datos
personales según la LOPDP). No se versionan (`.gitignore`) y solo su dueño
puede leerlos. No subas `.env`, `config/.admin_pass`, `config/.htpasswd`,
`config/certs/`, `data/` ni `logs/`.
