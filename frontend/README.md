# Sentinel Analytics EC — Frontend

Dashboard React 18 + TypeScript + Vite + Tailwind + ECharts para Sentinel Analytics EC.

## Estado actual

El frontend de producción se sirve como SPA estática desde nginx dentro de
`sentinel-frontend`, detrás de `https://<host>:8443`. nginx aplica Basic Auth,
TLS, rate limiting y proxy same-origin hacia `sentinel-backend:8080`, inyectando
el Bearer token para `/api/*` y `/api/alerts/ws`.

Componentes principales:

- `src/App.tsx` — shell y cuatro vistas: `dashboard`, `events`, `simulation`, `lopdp`.
- `src/components/layout/Sidebar.tsx` — sidebar colapsable y drawer móvil.
- `src/components/Header.tsx` — topbar, estado API/WebSocket y rango global.
- `src/components/EventsView.tsx` — auditoría con filtros, paginación server-side y export.
- `src/components/LopdpTab.tsx` — datos LOPDP y RAT imprimible con `window.print()`.
- `src/hooks/useApi.ts` — polling REST (`summary`, `events`, stats) y WebSocket.
- `src/api/client.ts` — cliente same-origin, export y backoff del WebSocket.
- `src/types/index.ts` — tipos espejo de la API Go.

Los KPIs usan `GET /api/stats/summary`. Las visualizaciones del dashboard usan
una muestra de hasta 250 eventos; la vista Eventos pagina en el servidor y lee
`X-Total-Count`. El CSV/JSON se limita a 10.000 filas en backend.

## Navegación

No se usa React Router. La vista activa es estado local y el sidebar recuerda si
está colapsado en `localStorage`. En móvil se abre como drawer con overlay y
cierre por `Escape` o selección de vista.

## Desarrollo

Requisitos: Node.js 22 (la versión del Dockerfile y de CI), npm.

```bash
npm ci
npm run dev      # Vite en http://localhost:5173
npm run build    # typecheck + build de producción
npm run lint
```

El camino soportado para probar UI + API + WebSocket es Docker Compose desde la
raíz del repositorio:

```bash
make secrets
make up
make smoke
```

Vite no incluye proxy `/api` en este repositorio. Por eso, `npm run dev` sirve
solo para trabajo visual aislado; para datos reales usa el contenedor nginx o
configura tu propio reverse proxy same-origin. El favicon local es
`public/sentinel.svg`.

## Variables

El build de Docker no recibe tokens. El único valor de frontend previsto es
`VITE_API_URL` (opcional, por defecto vacío = same-origin). No expongas el token en variables `VITE_*`; el token lo inyecta nginx en el servidor.

## Verificación

```bash
make verify      # Go + frontend + compose + docs + secretos
make verify-full # verify + smoke E2E
```
