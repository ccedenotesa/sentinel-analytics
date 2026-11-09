import { Menu, RefreshCw, Shield } from 'lucide-react';
import type { HealthResponse, Tab, TimeRange, WsStatus as WsStatusValue } from '../types';
import { WsStatus } from './WsStatus';

interface HeaderProps {
  activeTab: Tab;
  onMenuClick: () => void;
  timeRange: TimeRange;
  onTimeRangeChange: (range: TimeRange) => void;
  health: HealthResponse | null;
  wsStatus: WsStatusValue;
  wsAttempts: number;
  wsMaxAttempts: number;
  onReconnect: () => void;
  onRefresh: () => void;
  refreshing: boolean;
}

const pageMeta: Record<Tab, { title: string; subtitle: string }> = {
  dashboard: { title: 'Dashboard', subtitle: 'Resumen ejecutivo del rango activo' },
  events: { title: 'Eventos', subtitle: 'Auditoría y búsqueda forense' },
  simulation: { title: 'Simulación', subtitle: 'Tráfico sintético en entorno controlado' },
  lopdp: { title: 'LOPDP', subtitle: 'Datos personales, retención y RAT' },
};

const ranges: { value: TimeRange; label: string }[] = [
  { value: '1h', label: '1h' },
  { value: '6h', label: '6h' },
  { value: '24h', label: '24h' },
  { value: '7d', label: '7d' },
];

export function Header({
  activeTab,
  onMenuClick,
  timeRange,
  onTimeRangeChange,
  health,
  wsStatus,
  wsAttempts,
  wsMaxAttempts,
  onReconnect,
  onRefresh,
  refreshing,
}: HeaderProps) {
  const healthOk = health?.status === 'ok';
  const meta = pageMeta[activeTab];

  return (
    <header className="sticky top-0 z-30 border-b border-subtle bg-app/95 backdrop-blur">
      <div className="flex flex-col gap-3 px-4 py-3 sm:px-6 xl:flex-row xl:items-center xl:justify-between">
        <div className="flex min-w-0 items-center gap-3">
          <button
            type="button"
            onClick={onMenuClick}
            className="rounded-chip border border-subtle bg-panel p-1.5 text-ink-soft hover:bg-raised hover:text-ink lg:hidden"
            aria-label="Abrir navegación"
          >
            <Menu className="h-4 w-4" />
          </button>

          <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-panel border border-accent/30 bg-accent/10 lg:hidden">
            <Shield className="h-5 w-5 text-accent" aria-hidden="true" />
          </div>

          <div className="min-w-0">
            <h1 className="truncate text-base font-semibold text-ink">{meta.title}</h1>
            <p className="truncate text-[10px] text-ink-muted">
              {meta.subtitle} · <span className="font-mono">instancia local</span>
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="flex items-center gap-1.5 rounded-chip border border-subtle bg-panel px-2.5 py-1">
            <span
              className={`h-2 w-2 rounded-full ${
                health ? (healthOk ? 'bg-sev-low' : 'bg-sev-critical') : 'bg-ink-muted'
              }`}
              aria-hidden="true"
            />
            <span
              className={`text-[10px] font-semibold ${
                health ? (healthOk ? 'text-sev-low' : 'text-sev-critical') : 'text-ink-muted'
              }`}
            >
              {health ? (healthOk ? 'Operativo' : 'Sin conexión') : 'Verificando…'}
            </span>
            {health?.version && (
              <span className="font-mono text-[10px] text-ink-muted">v{health.version}</span>
            )}
          </div>

          <WsStatus
            status={wsStatus}
            attempts={wsAttempts}
            maxAttempts={wsMaxAttempts}
            onReconnect={onReconnect}
          />

          <div
            className="flex items-center gap-0.5 rounded-chip border border-subtle bg-panel p-0.5"
            role="group"
            aria-label="Rango de tiempo"
          >
            {ranges.map((range) => {
              const active = timeRange === range.value;
              return (
                <button
                  key={range.value}
                  type="button"
                  onClick={() => onTimeRangeChange(range.value)}
                  aria-pressed={active}
                  className={`rounded-[4px] px-2.5 py-1 font-mono text-[10px] transition-colors ${
                    active
                      ? 'bg-accent font-semibold text-app'
                      : 'text-ink-soft hover:bg-raised hover:text-ink'
                  }`}
                >
                  {range.label}
                </button>
              );
            })}
          </div>

          <button
            type="button"
            onClick={onRefresh}
            className="rounded-chip border border-subtle bg-panel p-1.5 text-ink-soft transition-colors hover:bg-raised hover:text-ink"
            title="Refrescar datos"
            aria-label="Refrescar datos"
          >
            <RefreshCw className={`h-4 w-4 ${refreshing ? 'animate-spin' : ''}`} />
          </button>
        </div>
      </div>
    </header>
  );
}
