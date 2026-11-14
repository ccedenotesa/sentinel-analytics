# Manual Visual — Sentinel Analytics EC

*Sistema de diseño del dashboard SOC de **Security Analytics as a Service (SAaaS)** para PYMES de e-commerce en Ecuador. Adaptación del manual visual de Toolnova AI Dashboard a la arquitectura y los datos reales de Sentinel Analytics EC v2.1.*

> **Cómo leer este manual:** los valores marcados como **(código)** provienen del código y de la documentación técnica (`index.css`, `tailwind.config.js`, `theme/chart.ts`, `App.tsx`, `useApi.ts`, modelos Go). Los marcados como **(Toolnova)** se heredan del manual visual de referencia. Los marcados como **(propuesta)** son decisiones aún no implementadas o pendientes de validación; el estado real está en `docs/ESTADO_PROYECTO.md`.

---

## 1. Identidad y Concepto

| **Aspecto** | **Descripción** |
|---|---|
| **Producto** | Sentinel Analytics EC — SOC Dashboard ligero para PYMES |
| **Modelo** | Security Analytics as a Service (SAaaS) |
| **Público** | Dueños y encargados de TI de PYMES de comercio electrónico en Ecuador, sin equipo de ciberseguridad dedicado |
| **Tipo de interfaz** | Dashboard SPA de monitoreo de seguridad en tiempo real (React 18 + Vite + Tailwind 3 + ECharts) |
| **Tema** | **Dark Mode** nativo (código) |
| **Tono visual** | Centro de control sobrio, técnico y comprensible; el lenguaje traduce datos técnicos a información accionable |
| **Principio rector** | El **color comunica severidad**, no decoración. Una alerta crítica debe leerse en menos de un segundo |
| **Idioma de UI** | Español (Ecuador) |
| **Logotipo** | Wordmark "SENTINEL" + "Analytics EC" y escudo lineal local (`public/sentinel.svg`); pendiente identidad definitiva |

### 1.1 Diferencia clave frente al manual de Toolnova

| **Toolnova (referencia)** | **Sentinel Analytics EC (este manual)** |
|---|---|
| Visualiza **agentes de IA** y su ejecución | Visualiza **eventos de seguridad** y amenazas |
| El rojo señala un proceso "crítico" puntual | El color se organiza en **4 niveles de severidad** estandarizados |
| Acento principal azul `#2F6BFF` | Acento principal alineado con `info` del proyecto: `#33B1E5` |
| Datos de ejecución y rendimiento | Datos de autenticación (SSH, sudo, su), geolocalización y alertas |

---

## 2. Paleta de Color

### 2.1 Colores de severidad **(código — `theme/chart.ts`)**

Son la base semántica de todo el sistema. No se deben alterar.

| **Token** | **Severidad** | **HEX** | **Uso** |
|---|---|---|---|
| `--sev-critical` | critical | `#FF4444` | Brute-force confirmado, alertas críticas, picos del gráfico |
| `--sev-high` | high | `#FF8C00` | Usuario inexistente, intentos sospechosos |
| `--sev-medium` | medium | `#F5C542` | Fallos normales, sudo/su, accesos fuera de horario |
| `--sev-low` | low | `#22C55E` | Logins exitosos normales |
| `--sev-info` | info | `#33B1E5` | Información neutra, acento de interfaz |

### 2.2 Fondos y superficies **(código)**

| **Token** | **Uso** | **HEX aprox.** |
|---|---|---|
| `--bg-app` | Fondo de la aplicación | `#050A18` |
| `--bg-panel` | Paneles y tarjetas | `#0B1224` |
| `--bg-panel-raised` | Tarjetas KPI, filas al pasar el cursor | `#0F1A33` |
| `--border-subtle` | Bordes de 1 px | `#1B2A4D` |

### 2.3 Texto **(código)**

| **Token** | **Uso** | **HEX aprox.** |
|---|---|---|
| `--text-primary` | Títulos, cifras KPI, IPs | `#FFFFFF` |
| `--text-secondary` | Etiquetas y subtítulos | `#9FB0D0` |
| `--text-muted` | Timestamps, ejes, microtexto | `#5F6F94` |

### 2.4 Acentos de interfaz **(código)**

| **Token** | **Uso** | **HEX** |
|---|---|---|
| `--accent` | Pestaña activa, enlaces, series principales de gráficos | `#33B1E5` (= `info`) |
| `--accent-glow` | Halo de elementos activos | `rgba(51,177,229,0.45)` |
| `--state-connected` | WebSocket conectado | `#22C55E` (= `low`) |
| `--state-reconnecting` | WebSocket reconectando | `#F5C542` (= `medium`) |
| `--state-disconnected` | WebSocket caído | `#FF4444` (= `critical`) |

### 2.5 Reglas de uso

- **Rojo `critical`** solo para alertas críticas reales. Si todo es rojo, nada lo es.
- **Verde `low`** significa "normal / sin riesgo", nunca "éxito de negocio".
- **Nunca depender solo del color:** cada severidad lleva también **etiqueta de texto** y **icono** (ver §7).
- El acento `#33B1E5` coincide con `info`; en gráficos de una sola serie usarlo siempre como color base.

---

## 3. Tipografía

| **Rol** | **Especificación** | **Recomendación (propuesta)** |
|---|---|---|
| Familia UI | Sans-serif geométrica moderna | Inter (fallback: `system-ui, sans-serif`) |
| Familia técnica | Monoespaciada para IPs, timestamps, logs, `raw_line` | JetBrains Mono / IBM Plex Mono |
| Título de panel | MAYÚSCULAS, tracking amplio | 11–12 px · peso 600 · `letter-spacing: 0.08em` |
| Cifra KPI | Grande, blanca | 28–32 px · peso 700 · números tabulares |
| Etiqueta | Gris azulado | 10–11 px · peso 400–500 |
| Tabla de eventos | Densa y legible | 12 px · IP y hora en monoespaciada |

**Jerarquía:** cifra KPI → título de panel → etiqueta → microtexto. Las **IPs, usuarios y marcas de tiempo siempre en monoespaciada** para alinear y comparar a simple vista.

---

## 4. Estructura de Layout

### 4.1 Estructura de pantalla

La aplicación tiene **4 vistas** en `App.tsx` **(código)**: `dashboard`, `events`, `simulation` y `lopdp`. La navegación vive en un **sidebar colapsable** en escritorio y en un **drawer** en móvil; el topbar solo contiene contexto, estado y controles globales.

```
┌──────────────┬──────────────────────────────────────────────────────┐
│ SIDEBAR      │ TOPBAR: título · estado API · WS · rango · refrescar  │
│              ├──────────────────────────────────────────────────────┤
│ ▸ Dashboard  │ KPI · KPI · KPI · KPI · KPI                          │
│ ▸ Eventos    ├─────────────────────────────┬────────────────────────┤
│ ▸ Simulación │ EVENTOS EN EL TIEMPO (área) │ ALERTAS EN VIVO (WS)   │
│ ▸ LOPDP      ├──────────────┬──────────────┼────────────────────────┤
│              │ TOP IPs      │ DISTRIBUCIÓN │ HEATMAP HORA × DÍA     │
│              │ ATACANTES    │ POR TIPO     │                        │
│              ├──────────────┴──────────────┴────────────────────────┤
│ [Colapsar]   │ ÚLTIMOS EVENTOS (muestra) → “Ver todos”              │
└──────────────┴──────────────────────────────────────────────────────┘
```

La vista **Eventos** sustituye la tabla compacta por un registro paginado en servidor, con búsqueda, filtros y exportación.

### 4.2 Parámetros de espaciado **(Toolnova — sugeridos)**

| **Elemento** | **Valor** |
|---|---|
| Gap entre paneles | 12–16 px |
| Padding interno de panel | 16 px |
| Radio de panel | 12 px |
| Radio de chip / badge | 6 px |
| Borde | 1 px `--border-subtle` |

### 4.3 Responsive **(código)**

| **Ancho** | **Comportamiento** |
|---|---|
| ≥ 1280 px | Sidebar visible; dashboard completo de 3 columnas |
| 1024–1279 px | Sidebar visible; paneles inferiores pasan a 2 columnas |
| 768–1023 px | Sidebar oculta; drawer con overlay; alertas bajo el gráfico principal |
| < 768 px | 1 columna; KPIs apilados; tabla con scroll horizontal |

El sidebar recuerda su estado colapsado en `localStorage` (`sentinel-sidebar-collapsed`). El drawer móvil cierra con overlay, `Escape` o al elegir una vista, y mueve el foco al botón de cierre.

### 4.4 Shell, sidebar y topbar **(código)**

- **Sidebar:** marca local, cuatro vistas con icono y descripción corta, indicador de instancia local y botón para colapsar. Ancho `248 px` expandido / `76 px` colapsado.
- **Topbar:** título contextual, subtítulo, estado de `/api/health`, indicador WebSocket, selector `1h / 6h / 24h / 7d` y botón de refresco. En móvil incluye el botón de menú.
- **Sin tenant ficticio:** la UI muestra “instancia local”; no inventa organizaciones, certificaciones ni métricas de sistema.
- **Sin React Router:** el estado de vista es local; no hay URLs profundas obligatorias.

---

## 5. Mapeo Toolnova → Sentinel Analytics EC

| **Componente Toolnova** | **Equivalente en Sentinel** | **Fuente de datos** | **Estado** |
|---|---|---|---|
| Lista de agentes (RUNNING) | Estado del servicio | `GET /api/health` (`useHealth`, 30 s) | Disponible |
| Tarjetas KPI | KPIs de seguridad | `GET /api/stats/summary` (`useSummary`, 15 s) | Disponible; agregados exactos |
| Real-Time Activity | Eventos en el tiempo | `GET /api/events` (`useEvents`, 10 s) | Disponible; muestra de hasta 250 |
| Medidores circulares (CPU, RAM…) | *No aplica* | El backend no expone métricas de sistema | **Requiere endpoint nuevo** |
| System Logs | Alertas en vivo | WebSocket `/api/alerts/ws` (`useAlertsWS`) | Disponible |
| Execution Queue | *No aplica* | — | Omitir |
| System Health | Salud del servicio y pipeline | `GET /api/health` solo devuelve `status`, `service`, `version` | Parcial |
| Workflow Execution Map | Mapa del pipeline (opcional) | Estático: watcher → parser → geo → severidad → store → alertas | Decorativo, sin datos vivos |
| — | **Top IPs atacantes** | `GET /api/stats/failed-by-ip` (`useFailedByIP`, 30 s) | Disponible |
| — | **Heatmap hora × día** | `GET /api/stats/heatmap` (`useHeatmap`, 60 s) | Disponible |
| — | **Tabla de eventos** | `GET /api/events` con filtros y `X-Total-Count` | Disponible; servidor |
| — | **Vista Eventos / auditoría** | `GET /api/events` + `GET /api/events/export` | Disponible |
| — | **RAT LOPDP imprimible** | Contenido estático + `window.print()` | Disponible |

---

## 6. Componentes

### 6.1 Topbar y navegación

- **Izquierda:** botón de menú en móvil, isotipo local y título de la vista activa (`Dashboard`, `Eventos`, `Simulación`, `LOPDP`) con subtítulo contextual.
- **Derecha:**
  - **Indicador de estado** del servicio (`/api/health`): punto verde + "Operativo" / punto rojo + "Sin conexión" + versión.
  - **Indicador de WebSocket** (ver §6.6).
  - **Selector de rango** `1h / 6h / 24h / 7d` **(código — `useDateRange`)**, como grupo de botones segmentados. Envía timestamps RFC3339, no fechas sin hora.
  - **Refrescar:** botón con icono; refresca dashboard y vista Eventos activa.
- **Navegación:** el sidebar contiene las 4 vistas. No se usan pestañas en el topbar ni React Router.
- **Marca:** wordmark “SENTINEL / Analytics EC” en el sidebar; isotipo de escudo local, sin hotlink.

### 6.2 Tarjetas KPI **(código — `/api/stats/summary`)**

Cinco tarjetas en fila. Estructura: etiqueta gris, cifra grande, texto de contexto. Todas usan agregados exactos del rango activo, no la muestra de la tabla.

| **KPI** | **Campo de `StatsSummary`** | **Color de cifra** |
|---|---|---|
| Eventos totales | `events_total` | Blanco |
| Intentos fallidos | `failed_total` + `failed_rate` en contexto | `--sev-medium` |
| Eventos críticos | `critical_events` (DB) | `--sev-critical` si > 0 |
| IPs únicas con fallos | `unique_failed_ips` | Blanco |
| Estado del servicio | `status` de `/api/health` + `version` | `--sev-low` si `ok` |

> **Separación semántica:** “Eventos críticos” cuenta filas de `security_events` con `severity = critical`. “Alertas críticas” son mensajes WebSocket de la sesión y se muestran en el feed; no se mezclan en el mismo KPI.

### 6.3 Eventos en el tiempo

- **Tipo:** gráfico de área con línea, degradado hacia transparente.
- **Serie base:** `--accent`. Los tramos con eventos `critical` se pintan con `--sev-critical`.
- **Eje X:** hora local (los timestamps llegan en RFC3339 con zona, ej. `-05:00`).
- **Cuadrícula:** líneas horizontales muy tenues; sin ejes pesados.

### 6.4 Top IPs atacantes

- **Tipo:** barras horizontales, ordenadas de mayor a menor (`limit` 10 por defecto).
- **Etiqueta:** IP en monoespaciada + país (`country`) como texto secundario.
- **Color de barra:** escala por conteo; la barra mayor en `--sev-critical`, el resto en `--sev-high` → `--sev-medium`.
- **IPs locales** (`country = "local"`) se muestran con icono de red interna y texto "Red local".

### 6.5 Distribución por tipo de evento

- **Tipo:** gráfico de dona con las categorías `ssh`, `sudo`, `su` **(código — enum `EventType`)**.
- **Datos:** `summary.by_type` (`StatsCount[]`) desde `/api/stats/summary`; no se recalcula desde la muestra.
- **Colores:** `ssh` = `--accent`, `sudo` = `--sev-medium`, `su` = `--sev-high`.
- **Centro de la dona:** `events_total` del rango.

### 6.6 Alertas en vivo (WebSocket)

Panel de feed cronológico descendente, **máximo 100 alertas** en memoria **(código — `useAlertsWS`)**.

**Cabecera del panel:** título + indicador de conexión.

| **Estado** | **Visual** | **Texto** |
|---|---|---|
| Conectado | Punto verde con pulso lento | "En vivo" |
| Reconectando | Punto ámbar | "Reconectando (intento N/10)" |
| Desconectado | Punto rojo | "Sin conexión" + botón reintentar |

El backoff sigue `delay × 2^intentos`, con delay inicial de 1000 ms y máximo 10 intentos **(código — `client.ts`)**.

**Tarjeta de alerta** (modelo `Alert`):

```
┌──────────────────────────────────────────────────────┐
│ ▌[icono] CRÍTICA · brute_force            14:22:01   │
│ ▌ALERTA: Posible brute-force detectado desde         │
│ ▌198.51.100.25 (6 intentos fallidos)                 │
│ ▌IP 198.51.100.25 · usuario root · ×6                │
└──────────────────────────────────────────────────────┘
```

- **Barra lateral izquierda de 3 px** con el color de severidad.
- **Entrada animada:** desplazamiento breve desde arriba (150–200 ms).
- **Alerta nueva crítica:** pulso de borde de 1 s, una sola vez.
- Los campos `source_ip` y `username` son opcionales; si faltan, se omiten.

**Reglas de alerta y su severidad visual** **(código — `rules.go`)**:

| **Regla** | **Severidad** | **Icono sugerido** | **Cooldown** |
|---|---|---|---|
| `brute_force` | critical | `ShieldAlert` | 5 min |
| `invalid_user` | high | `UserX` | 5 min |
| `off_hours_access` | medium | `Clock` | 15 min |
| `port_scan` | high | `Radar` | 5 min |

El panel incluye además el gráfico **Tráfico bloqueado por puerto** (`PortTraffic`, desde `/api/stats/port-traffic`), y la vista Eventos admite el tipo `firewall` y el resultado `blocked`.

> **Nota de diseño:** el backend **descarta** alertas si el canal está lleno (buffer de 32). El panel puede mostrar un aviso discreto "Es posible que se hayan omitido alertas por alto volumen" si detecta saltos de ritmo.

### 6.7 Heatmap hora × día de semana

- **Tipo:** `heatmap` de ECharts, eje X = hora (0–23), eje Y = día de semana.
- **Datos:** `StatsHeatmapCell { hour, weekday, count }`. `weekday` proviene de `strftime('%w')`, por lo que **0 = domingo**.
- **Escala:** de `--bg-panel-raised` (0 eventos) a `--sev-critical` (máximo), pasando por `--accent` y `--sev-medium`.
- **Franja fuera de horario:** sombrear con una capa sutil las horas fuera de **08:00–18:00** y los fines de semana, coherente con `SENTINEL_OFFHOURS_START/END`.
- **Tooltip:** "Martes 03:00 — 8 eventos".

### 6.8 Tabla de eventos de seguridad

Columnas basadas en `SecurityEvent`:

| **Columna** | **Campo** | **Formato** |
|---|---|---|
| Hora | `timestamp` | Monoespaciada, `HH:MM:SS` + fecha secundaria |
| IP | `ip_origin` | Monoespaciada, blanca |
| País | `country` / `city` | Texto + bandera opcional; "Red local" si `local` |
| Usuario | `username` | Monoespaciada |
| Tipo | `event_type` | Chip `ssh` / `sudo` / `su` |
| Resultado | `result` | Chip (ver abajo) |
| Severidad | `severity` | Badge con icono y texto |

**Chips de resultado:**

| **Valor** | **Estilo** |
|---|---|
| `success` | Texto `--sev-low` sobre fondo `rgba(34,197,94,0.12)` |
| `fail` | Texto `--sev-critical` sobre fondo `rgba(255,68,68,0.12)` |
| `unknown` | Texto `--text-secondary` sobre fondo neutro |

**Filtros** (parámetros reales de `GET /api/events`): `q`, `event_type`, `result`, `severity`, `start`, `end`, `limit` y `offset`. La barra superior tiene búsqueda con debounce de 300 ms, selects de severidad/resultado/tipo y botón "Limpiar filtros".

**Paginación:** **server-side** con `limit`/`offset`; el total exacto llega en `X-Total-Count`. Controles "Anterior / Siguiente" y selector de filas (`10/25/50/100`).

**Fila expandible:** al hacer clic se muestra `raw_line` en bloque monoespaciado con fondo `--bg-app` y el `source_file`, útil para análisis forense.

**Exportación:** botones CSV y JSON que llaman a `GET /api/events/export` con los filtros activos. Límite de 10.000 filas; CSV con BOM UTF-8 y escape de fórmulas. No modifica datos.

**Orden:** `timestamp` descendente (impuesto por el backend).

**Estados:** carga con skeletons, error con banner, vacío con sugerencia de `make simulate`, y aviso de exportación iniciada.

### 6.9 Estados de carga **(código — `Skeletons.tsx`)**

| **Componente existente** | **Reemplaza a** |
|---|---|
| `KpiSkeletonLoader` | Tarjetas KPI |
| `ChartSkeletonLoader` | Gráficos |
| `TableRowSkeleton` | Filas de la tabla |

**Estilo:** bloques `--bg-panel-raised` con shimmer horizontal tenue (1.5 s). Mantener las **mismas dimensiones** que el contenido final para evitar saltos de layout.

### 6.10 Pestaña Simulación **(código)**

Interfaz para generar tráfico sintético, espejo de `scripts/simulate_attacks.py`.

| **Control** | **Campo** | **Valores** |
|---|---|---|
| Selector de escenario (tarjetas) | `--scenario` | `normal`, `brute_force`, `off_hours`, `all` |
| Control numérico | `--count` | Default 15; rango 1–500 |
| Control numérico | `--delay` | Default 0.1 s |
| Acción primaria | Copiar comando | `--accent` |

- Cada escenario es una **tarjeta seleccionable** con icono, nombre y breve descripción (p. ej. "Intentos rápidos desde una IP pública").
- Insertar un **aviso permanente** en ámbar: "Solo para pruebas en entorno controlado".
- Mostrar vista previa de las líneas generadas en bloque monoespaciado.
- **La UI no ejecuta el script:** genera y copia `python3 scripts/simulate_attacks.py ...`; el operador lo ejecuta en el host. Esto evita un panel de ejecución arbitraria.

### 6.11 Pestaña LOPDP y RAT imprimible **(código)**

Pestaña informativa de cumplimiento, con estética de documento sobrio.

- **Insignia de rol:** "Encargado del Tratamiento · Arts. 4 y 47 LOPDP".
- **RAT (Registro de Actividades de Tratamiento):** tabla de 11 campos (actividad, finalidad, categorías, base legal, titulares, destinatarios, transferencias, plazo, medidas, responsables y derechos). Es un instrumento interno; no sustituye el Registro Nacional del Art. 51.
- **Impresión:** botón “Imprimir RAT” que llama a `window.print()`. El CSS `@media print` oculta shell, topbar, footer y el resto de paneles; solo queda el RAT en A4, con texto negro y bordes.
- **Sin dependencia PDF:** no se añade `jsPDF` ni servicios externos; el navegador genera PDF si el usuario lo elige.
- **Tabla de datos personales procesados y base legal:** IP de origen, usuario, timestamp, país/ciudad (Art. 9).
- **Medidas técnicas:** lista con iconos de verificación (aislamiento por instancia, IPs privadas sin geolocalizar, sin almacenar contraseñas, TLS, límites).
- **Callout de advertencia** en ámbar (`--sev-medium`):
  - "Política configurada: 90 días. No existe borrado automático (TTL). La purga se ejecuta con el backend detenido y backup previo; la interfaz no borra datos."
- **Callout informativo** en `--accent`:
  - "Este RAT es un borrador técnico. Se recomienda validación con un oficial de protección de datos antes del primer cliente de producción."

> **Importante:** la advertencia sobre la retención refleja una limitación real documentada. El diseño debe mostrarla sin suavizarla. El RAT no certifica cumplimiento por sí mismo.

### 6.12 Vista Eventos / auditoría **(código)**

- **Propósito:** investigación forense y exportación; no es un historial de alertas.
- **Contenido:** encabezado, banner de error, filtros, tabla server-side, exportación y total exacto.
- **Eventos vs alertas:** la tabla consulta `security_events`; el feed WebSocket muestra alertas de la sesión. Una regla puede generar varias alertas y un evento crítico puede no generar alerta si el cooldown está activo.
- **Rango:** comparte el selector global `1h / 6h / 24h / 7d`; el backend limita ventanas mayores a 365 días.

---

## 7. Iconografía

| **Característica** | **Especificación** |
|---|---|
| Librería | `lucide-react` **(código)** |
| Estilo | Lineal, trazo 1.5 px, sin rellenos |
| Tamaño | 14 px en tablas y chips · 16–20 px en cabeceras · 24 px en KPIs |
| Color | Hereda el color semántico del contexto |

**Iconos sugeridos por significado (propuesta):**

| **Concepto** | **Icono** |
|---|---|
| Alerta crítica | `ShieldAlert` |
| Severidad alta | `AlertTriangle` |
| Severidad media | `AlertCircle` |
| Severidad baja | `ShieldCheck` |
| Información | `Info` |
| IP / red | `Globe`, `Network` |
| Usuario | `User` |
| Fuera de horario | `Clock` |
| WebSocket conectado | `Wifi` |
| WebSocket caído | `WifiOff` |
| Simulación | `FlaskConical` |
| Cumplimiento legal | `Scale` |

---

## 8. Efectos y Movimiento

| **Efecto** | **Aplicación** |
|---|---|
| **Glow** | Solo en elementos de estado y alertas críticas nuevas |
| **Degradado de área** | Gráfico de eventos en el tiempo |
| **Pulso** | Indicador "En vivo" y alerta crítica entrante (una vez) |
| **Shimmer** | Skeletons de carga |
| **Transición de datos** | 300 ms ease-out en gráficos al actualizar polling |

**Reglas:**

- Respetar `prefers-reduced-motion`: desactivar pulsos y shimmer.
- El polling (10–60 s) actualiza los gráficos con transición suave, **sin parpadeos**.
- Sin animaciones decorativas continuas; la interfaz es una herramienta de vigilancia, no un espectáculo.

---

## 9. Tabla Semántica de Estados

| **Estado** | **Color** | **Dónde aparece** | **Etiqueta** |
|---|---|---|---|
| Severidad crítica | `#FF4444` | Alertas, tabla, gráficos | "Crítica" |
| Severidad alta | `#FF8C00` | Alertas, tabla | "Alta" |
| Severidad media | `#F5C542` | Alertas, tabla | "Media" |
| Severidad baja | `#22C55E` | Tabla | "Baja" |
| Información | `#33B1E5` | Acentos, chips neutros | "Info" |
| Servicio operativo | `#22C55E` | Header | "Operativo" |
| Servicio caído | `#FF4444` | Header | "Sin conexión" |
| WebSocket reconectando | `#F5C542` | Panel de alertas | "Reconectando" |

---

## 10. Tokens de Implementación

### 10.1 Variables CSS (`index.css`)

```css
:root {
  /* Fondos */
  --bg-app: #050A18;
  --bg-panel: #0B1224;
  --bg-panel-raised: #0F1A33;
  --border-subtle: #1B2A4D;

  /* Severidad (theme/chart.ts) */
  --sev-critical: #FF4444;
  --sev-high: #FF8C00;
  --sev-medium: #F5C542;
  --sev-low: #22C55E;
  --sev-info: #33B1E5;

  /* Acento */
  --accent: #33B1E5;
  --accent-glow: rgba(51, 177, 229, 0.45);

  /* Texto */
  --text-primary: #FFFFFF;
  --text-secondary: #9FB0D0;
  --text-muted: #5F6F94;

  /* Forma */
  --radius-panel: 12px;
  --radius-chip: 6px;
  --gap: 14px;

  /* Tipografía */
  --font-ui: "Inter", system-ui, sans-serif;
  --font-mono: "JetBrains Mono", "IBM Plex Mono", monospace;
}

body {
  background: var(--bg-app);
  color: var(--text-primary);
  font-family: var(--font-ui);
}

.panel {
  background: var(--bg-panel);
  border: 1px solid var(--border-subtle);
  border-radius: var(--radius-panel);
  padding: 16px;
}

.panel__title {
  font: 600 11px/1 var(--font-ui);
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--text-secondary);
}

.mono { font-family: var(--font-mono); font-variant-numeric: tabular-nums; }

@keyframes alert-in {
  from { opacity: 0; transform: translateY(-6px); }
  to   { opacity: 1; transform: translateY(0); }
}
.alert-card { animation: alert-in 180ms ease-out; }

@media (prefers-reduced-motion: reduce) {
  .alert-card, .skeleton, .pulse { animation: none; }
}
```

### 10.2 Extensión de Tailwind (`tailwind.config.js`) **(código)**

```js
export default {
  content: ["./index.html", "./src/**/*.{js,ts,jsx,tsx}"],
  theme: {
    extend: {
      colors: {
        app: "#050A18",
        panel: "#0B1224",
        raised: "#0F1A33",
        subtle: "#1B2A4D",
        accent: "#33B1E5",
        ink: { DEFAULT: "#FFFFFF", soft: "#9FB0D0", muted: "#5F6F94" },
        sev: {
          critical: "#FF4444",
          high: "#FF8C00",
          medium: "#F5C542",
          low: "#22C55E",
          info: "#33B1E5",
        },
      },
      fontFamily: {
        sans: ["Inter", "system-ui", "sans-serif"],
        mono: ["JetBrains Mono", "IBM Plex Mono", "monospace"],
      },
      borderRadius: { panel: "12px", chip: "6px" },
    },
  },
};
```

Las clases reales son `bg-raised`, `border-subtle`, `text-ink-soft` y `text-ink-muted`; no `panel-raised` ni `border`.

### 10.3 Tema base de ECharts (`theme/chart.ts`)

```ts
export const severityColors = {
  critical: "#FF4444",
  high: "#FF8C00",
  medium: "#F5C542",
  low: "#22C55E",
  info: "#33B1E5",
} as const;

export const darkChartTheme = {
  backgroundColor: "transparent",
  textStyle: { color: "#9FB0D0", fontFamily: "Inter, system-ui, sans-serif" },
  color: ["#33B1E5", "#F5C542", "#FF8C00", "#FF4444", "#22C55E"],
  grid: { left: 40, right: 16, top: 24, bottom: 28 },
  categoryAxis: {
    axisLine: { lineStyle: { color: "#1B2A4D" } },
    axisLabel: { color: "#5F6F94" },
    splitLine: { show: false },
  },
  valueAxis: {
    axisLine: { show: false },
    axisLabel: { color: "#5F6F94" },
    splitLine: { lineStyle: { color: "#1B2A4D", opacity: 0.6 } },
  },
  tooltip: {
    backgroundColor: "#0B1224",
    borderColor: "#1B2A4D",
    textStyle: { color: "#FFFFFF" },
  },
};
```

### 10.4 Impresión del RAT

`index.css` incluye un bloque `@media print` que:

- fija `@page { size: A4; margin: 12mm; }`;
- oculta sidebar, topbar, footer y todos los paneles salvo `.rat-print`;
- fuerza fondo blanco, texto negro y bordes negros;
- evita cortar filas con `break-inside: avoid`;
- no descarga fuentes ni recursos externos.

El objetivo es un documento legible en papel o PDF del navegador, sin añadir una librería de PDF.

---

## 11. Lenguaje y Microcopy

El público no es técnico; traducir sin perder precisión.

| **Término técnico** | **Texto en UI (propuesta)** |
|---|---|
| brute-force | "Posible ataque de fuerza bruta" |
| invalid user | "Intento con usuario inexistente" |
| off-hours access | "Acceso fuera de horario" |
| failed password | "Contraseña incorrecta" |
| severity: critical | "Crítica — requiere acción inmediata" |
| severity: low | "Baja — actividad normal" |

**Reglas:** frases cortas, verbo de acción en alertas, sin jerga innecesaria, sin mayúsculas sostenidas salvo títulos de panel y badges. Mantener el formato oficial de alertas del backend: `ALERTA: Posible brute-force detectado desde <IP> (<count> intentos fallidos)`.

---

## 12. Buenas Prácticas

### Hacer

- Mantener el fondo oscuro y superficies azul-marino.
- Usar **siempre** los 5 colores de severidad del código; no inventar tonos.
- Acompañar color con **icono + texto** (accesibilidad).
- Mostrar IPs, usuarios y horas en **monoespaciada**.
- Rotular el rango de tiempo activo en cada gráfico.
- Mostrar estados vacíos con mensaje claro: "Sin eventos en el rango seleccionado".

### Evitar

- Usar rojo para algo que no sea severidad crítica o error.
- Más de un color de acento por componente.
- Mostrar más de 5 KPIs en una fila.
- Reproducir los medidores de CPU/RAM de Toolnova sin un endpoint que los alimente.
- Animaciones continuas o glow en texto corrido.
- Ocultar la advertencia de retención de datos en la pestaña LOPDP.

---

## 13. Checklist de Fidelidad Visual

- [x] Tema Dark Mode con `--bg-app`, paneles `--bg-panel` y borde de 1 px
- [x] Cinco colores de severidad idénticos a `theme/chart.ts`
- [x] Cuatro vistas: Dashboard, Eventos, Simulación, LOPDP
- [x] Sidebar colapsable y drawer móvil con foco/Escape
- [x] Selector de rango `1h / 6h / 24h / 7d` con RFC3339
- [x] KPIs exactos desde `/api/stats/summary`
- [x] Gráfico de eventos en el tiempo con tramos críticos en rojo
- [x] Top IPs con IP monoespaciada y país
- [x] Heatmap con franja fuera de horario (08:00–18:00 y fines de semana)
- [x] Feed de alertas con barra lateral de severidad, máximo 100
- [x] Indicador de WebSocket con 3 estados
- [x] Tabla server-side con chips, badges, filtros y paginación
- [x] Exportación CSV/JSON con límite y escape de fórmulas
- [x] RAT LOPDP imprimible en A4 y callouts de retención/validación
- [x] Skeletons con las mismas dimensiones que el contenido final

---

## 14. Supuestos y Pendientes

**Supuestos de esta adaptación:**

- El sistema de diseño parte del dashboard Toolnova y se implementó sobre los datos reales de Sentinel Analytics EC.
- Los fondos, texto, espaciados y tokens están tomados del código actual (`index.css`, `tailwind.config.js`, `theme/chart.ts`).
- Los KPIs, la vista Eventos, la Simulación y LOPDP ya están implementados; lo que sigue son mejoras y validaciones externas.

**Pendientes de validar o decidir:**

- [ ] Logotipo e isotipo definitivos (hoy hay wordmark + escudo local).
- [ ] Contraste AA de `--text-muted` sobre `--bg-panel` (verificar con herramienta).
- [ ] Umbrales visuales de severidad en el heatmap.
- [ ] Métricas de pipeline (eventos/s, latencia) si se desea reintroducir medidores.
- [ ] Validación legal del RAT con un oficial de protección de datos.
- [ ] Prueba visual en navegadores/dispositivos reales y ajuste fino.
