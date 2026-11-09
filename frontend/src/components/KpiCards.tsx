import type { LucideIcon } from 'lucide-react';
import { Activity, Globe, Server, ShieldAlert, XCircle } from 'lucide-react';
import type { HealthResponse, StatsSummary } from '../types';
import { KpiSkeletonLoader } from './Skeletons';

interface KpiCardsProps {
  summary: StatsSummary | null;
  health: HealthResponse | null;
  loading: boolean;
}

interface KpiCard {
  label: string;
  value: string;
  context: string;
  color: string;
  Icon: LucideIcon;
}

export function KpiCards({ summary, health, loading }: KpiCardsProps) {
  if (loading && summary === null) {
    return <KpiSkeletonLoader />;
  }

  const failedRate = summary ? Math.round(summary.failed_rate * 1000) / 10 : 0;
  const healthOk = health?.status === 'ok';

  const cards: KpiCard[] = [
    {
      label: 'Eventos totales',
      value: (summary?.events_total ?? 0).toLocaleString('es-EC'),
      context: 'Total del rango consultado',
      color: '#FFFFFF',
      Icon: Activity,
    },
    {
      label: 'Intentos fallidos',
      value: (summary?.failed_total ?? 0).toLocaleString('es-EC'),
      context: summary ? `${failedRate.toLocaleString('es-EC')}% del total` : 'Resultado = fallo',
      color: '#F5C542',
      Icon: XCircle,
    },
    {
      label: 'Eventos críticos',
      value: (summary?.critical_events ?? 0).toLocaleString('es-EC'),
      context: 'Severidad crítica en base de datos',
      color: (summary?.critical_events ?? 0) > 0 ? '#FF4444' : '#FFFFFF',
      Icon: ShieldAlert,
    },
    {
      label: 'IPs únicas con fallos',
      value: (summary?.unique_failed_ips ?? 0).toLocaleString('es-EC'),
      context: 'Orígenes distintos en el rango',
      color: '#FFFFFF',
      Icon: Globe,
    },
    {
      label: 'Estado del servicio',
      value: health ? (healthOk ? 'Operativo' : 'Sin conexión') : 'Verificando…',
      context: health?.version ? `API v${health.version}` : 'GET /api/health',
      color: health ? (healthOk ? '#22C55E' : '#FF4444') : '#5F6F94',
      Icon: Server,
    },
  ];

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-5">
      {cards.map((card) => {
        const Icon = card.Icon;
        return (
          <div key={card.label} className="panel flex min-h-[118px] flex-col justify-between">
            <div className="flex items-start justify-between gap-2">
              <span className="text-[10px] font-semibold uppercase tracking-[0.08em] text-ink-soft">
                {card.label}
              </span>
              <Icon className="h-4 w-4 shrink-0" style={{ color: card.color }} aria-hidden="true" />
            </div>

            <div
              className={`my-2 font-mono font-bold tabular-nums ${
                card.label === 'Estado del servicio' ? 'text-lg' : 'text-3xl'
              }`}
              style={{ color: card.color }}
            >
              {card.value}
            </div>

            <div className="text-[10px] text-ink-muted">{card.context}</div>
          </div>
        );
      })}
    </div>
  );
}
