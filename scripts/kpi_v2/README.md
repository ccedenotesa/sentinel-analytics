# Campaña de medición de KPIs sobre la versión 2.1.0

Scripts de la campaña que alimenta las Tablas 16 a 32 del Capítulo IV de la tesis (documento v6). Hay dos partes:

- **Entorno A** (WSL2 + Docker, 2026-11-24): se ejecuta con `campana_v2.sh`.
- **P3 con actividad legítima real** (VMware, 2026-11-26): se ejecuta con `lab/kali/legit_real.sh`.

Se copiaron el 2026-11-26 desde `Proyecto_titulacion/01_materiales/campana_v2.1.0/scripts/` (OneDrive). El único cambio son las rutas. Antes apuntaban a `~/Cibersecurity_Degree_Program/sentinel-analytics`. Ahora se calculan desde la ubicación del script y se pueden cambiar con `SENTINEL_ROOT`. `lab/kali/legit_real.sh` ganó además `FIN_SEGURO` (ver más abajo).

## Qué cambia frente a la campaña del 2026-11-09

| | 2026-11-09 (en OneDrive, `evidencia_kpi_2026-11-09/`) | v2.1.0 (`scripts/kpi_v2/`) |
|---|---|---|
| Episodios por réplica | 70 | 130 |
| Maliciosos | 40 (fuerza bruta, fuera de horario, usuario inexistente) | 50 (se suman 10 de `port_scan`: 15 bloqueos UFW en el mismo minuto) |
| Legítimos | 30 | 75: 40 normales, 20 con error de clave y 15 con 1 a 5 bloqueos UFW (ruido de internet) |
| Nocturnos declarados | — | 5 por réplica; `off_hours_access` los alerta por diseño y se informan **aparte** |
| Formato SSH | `sshd[...]` | `sshd-session[...]` (OpenSSH 9.8+) |
| Cálculo | `analyze.py`, una réplica | `analyze_v2.py`, las dos réplicas, IC de Clopper-Pearson y controles de latencia negativa y alertas sin episodio |
| Recursos | `pidstat` del motor | `pidstat` del motor y `docker stats` de los tres contenedores, en reposo y bajo carga |

`ws_client.py` y `load.py` son los de la campaña del 9-nov, sin cambios de lógica (antes estaban en `scripts/kpi/`, retirado el 2026-11-27).

| Script | Qué hace |
|---|---|
| `ws_client.py` | Se conecta al WebSocket a través de nginx y guarda cada alerta con su hora de recepción |
| `load.py` | Genera la carga sostenida (70 % fallos SSH, 20 % accesos aceptados, 10 % `sudo`) |
| `campana_v2.sh` | Orquesta las tres fases (dos réplicas de episodios, 10 min de reposo y 10 min de carga a 100 eventos/s) y al final llama a `analyze_v2.py` |
| `driver_v2.py` | Escribe los 130 episodios en `logs/auth.log` en orden aleatorio y guarda la hoja de control. Variables: `SEED`, `GAP` (s entre episodios, def. 1,5) y `AUTH_LOG` |
| `analyze_v2.py` | Cruza las hojas de control con las alertas y escribe `resultados_v2.json`. La tasa de FP usa solo la clase `legitimo` |
| `../../lab/kali/legit_real.sh` | P3: sesiones SSH reales del usuario de laboratorio contra pyme-srv, desde Kali |

## Entorno A

Hazlo en un **día hábil**. Las líneas legítimas llevan la fecha de hoy, y en fin de semana la regla de horario las alertaría.

```bash
git checkout v2.1.0            # o una etiqueta posterior; queda anotada en version.txt
make down
cp data/sentinel.db logs/auth.log ~/respaldo/      # respaldo: la campaña escribe en ambos
rm -f data/sentinel.db* && : > logs/auth.log       # base y registro vacíos
make up && sleep 20 && docker compose ps           # tres contenedores healthy
bash scripts/kpi_v2/campana_v2.sh                  # unos 35 a 40 minutos
```

La salida queda en `~/kpi_campaign_v210_AAAAMMDD/` (se cambia con `OUT_DIR`). En `resultados_v2.json` revisa:
- `latencia_negativa` = 0 y `alertas_sin_episodio` vacío en cada réplica;
- `por_escenario.port_scan` con 20 episodios;
- los falsos positivos que aparezcan: **no se borran**, se informan.

Resultado del 2026-11-24: 100/100 detectados (IC 95 %: 96,4–100 %), 0/150 FP (IC 95 %: 0–2,43 %), latencia p95 de 1,41 ms, y servicio completo bajo carga con un máximo de 1,25 % de CPU y 71,3 MiB.

## P3: falsos positivos con actividad legítima real (entorno B)

Copia `lab/` a `~/lab` en Kali, igual que para `run-case.sh`. Condiciones:
- día hábil y dentro de la jornada configurada en Sentinel;
- ningún ataque ni otro acceso a pyme-srv durante la ventana;
- no reiniciar el backend hasta contar las alertas.

```bash
# SENTINEL
docker compose restart sentinel-backend && sleep 15 && date -Is | tee ~/inicio-legit.txt
# KALI
read -rs 'LAB_PASS?Contraseña de analista: '; echo; export LAB_PASS
bash kali/legit_real.sh 72 ~/lab/legit-real-$(date +%Y%m%d).csv
unset LAB_PASS
# SENTINEL, antes de cualquier recreación del contenedor
date -Is | tee ~/fin-legit.txt
docker compose logs --since "$(cat ~/inicio-legit.txt)" sentinel-backend | grep '\[alert\]' | grep -v subscriber | tee ~/alertas-legit.txt
```

`FIN_SEGURO` (def. 17) es la hora en que el script deja de abrir sesiones. Tiene que quedar al menos una hora antes de `SENTINEL_OFFHOURS_END`.

- Con 72 sesiones sin alertas, el IC 95 % de la tasa de FP queda en 0–4,99 %.
- Si la jornada se amplía para la prueba (`SENTINEL_OFFHOURS_END`), aplica el cambio con `docker compose up -d sentinel-backend`, no con `restart`. Anótalo en la bitácora y restáuralo al terminar.
- Antes de restaurarla, cuenta las alertas: `up -d` recrea el contenedor y borra sus logs.

El 2026-11-26 se hizo así, con `SENTINEL_OFFHOURS_END=20` y `FIN_SEGURO=19`: 72 sesiones, 0 alertas.

## Advertencias

- `campana_v2.sh` escribe en `logs/auth.log` y en la base del servicio que esté corriendo. No la ejecutes contra una instancia con datos reales.
- `ws_client.py` lee la contraseña de `config/.admin_pass` en tiempo de ejecución. No la imprime ni la guarda.
- `legit_real.sh` solo acepta la contraseña por `LAB_PASS` y no la escribe en el CSV.
- Las rutas de la tesis (análisis estadístico y figuras) están en OneDrive: `01_materiales/analisis_datos_26Nov26/`.
