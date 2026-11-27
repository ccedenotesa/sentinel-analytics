# Campaña de medición de KPIs (entorno A, WSL2 + Docker)

Scripts de la campaña del 2026-11-09 que alimenta las Tablas 16 a 19 del Capítulo IV de la tesis. Se copiaron el 2026-11-14 desde `Proyecto_titulacion/01_materiales/evidencia_kpi_2026-11-09/scripts/` (OneDrive) para que la medición se pueda reproducir desde el repositorio. El único cambio es la variable `K` de los `.sh`, que apuntaba a una carpeta temporal y ahora apunta a esta carpeta. Desde el 2026-11-26, `ws_client.py` y `load.py` toman la raíz del repositorio desde su propia ubicación (o desde `SENTINEL_ROOT`) en lugar de `~/Cibersecurity_Degree_Program/sentinel-analytics`; `scripts/kpi_v2/` los reutiliza. La campaña vigente es la de `scripts/kpi_v2/`.

| Script | Qué hace |
|---|---|
| `03_campaign.sh` | Orquesta las tres fases: episodios (detección, falsos positivos y latencia), 10 min de reposo y 10 min de carga a 100 eventos/s |
| `05_fase1_r2.sh` | Repite solo la fase 1 (segunda réplica) |
| `driver.py` | Escribe en `logs/auth.log` los 70 episodios en orden aleatorio y guarda la hoja de control (`ground_truth.csv`) |
| `ws_client.py` | Se conecta al WebSocket a través de nginx y guarda cada alerta con su hora de recepción |
| `load.py` | Genera la carga sostenida (70% fallos SSH, 20% accesos aceptados, 10% `sudo`) |
| `analyze.py` | Cruza hoja de control y alertas, y calcula KPIs, latencia y consumo (`resultados.json`) |

## Advertencias

- Escriben en `logs/auth.log` y en la base de datos: **respalda `data/` y `logs/` antes** y no los ejecutes contra una instancia con datos reales.
- La salida va a `~/kpi_campaign_20261109`, una ruta fija en los scripts. Cámbiala antes de otra campaña para no mezclar resultados.
- `ws_client.py` lee la contraseña de `config/.admin_pass` en tiempo de ejecución; no la imprime ni la guarda.
- `analyze.py` solo calcula una réplica (la de `ground_truth.csv`). El cálculo de las dos réplicas del 2026-11-09 está en `evidencia_kpi_2026-11-09/deteccion_replicas_recalculada.json` (OneDrive).
- La campaña se midió sobre la compilación del 2026-11-09, anterior a los offsets persistidos, la zona horaria, `port_scan` y `sshd-session`. No cubre la regla `port_scan`.
