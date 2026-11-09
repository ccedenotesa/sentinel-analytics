import { Fragment, useState } from 'react';
import type { ReactNode } from 'react';
import {
  ArrowRight,
  ChevronDown,
  ChevronRight,
  Network,
} from 'lucide-react';
import type { SecurityEvent } from '../types';
import { formatDate, formatTime } from '../lib/format';
import { Panel } from './Panel';
import { ResultChip } from './ResultChip';
import { SeverityBadge } from './SeverityBadge';
import { TableRowSkeleton } from './Skeletons';
import { TypeChip } from './TypeChip';

interface EventsTableProps {
  events: SecurityEvent[];
  loading: boolean;
  total?: number;
  page?: number;
  pageSize?: number;
  onPageChange?: (page: number) => void;
  onPageSizeChange?: (pageSize: number) => void;
  compact?: boolean;
  title?: string;
  subtitle?: string;
  toolbar?: ReactNode;
  actions?: ReactNode;
  onViewAll?: () => void;
}

export function EventsTable({
  events,
  loading,
  total,
  page = 1,
  pageSize = 10,
  onPageChange,
  onPageSizeChange,
  compact = false,
  title = 'Eventos de seguridad',
  subtitle = 'Orden descendente por timestamp · click en una fila para ver el log original',
  toolbar,
  actions,
  onViewAll,
}: EventsTableProps) {
  const [expandedId, setExpandedId] = useState<number | null>(null);

  const resolvedTotal = total ?? events.length;
  const visible = compact ? events.slice(0, 8) : events;
  const totalPages = Math.max(1, Math.ceil(resolvedTotal / pageSize));
  const rangeStart = resolvedTotal === 0 ? 0 : (page - 1) * pageSize + 1;
  const rangeEnd = Math.min(page * pageSize, resolvedTotal);

  const toggleExpanded = (id: number) => {
    setExpandedId((current) => (current === id ? null : id));
  };

  return (
    <Panel
      title={title}
      subtitle={subtitle}
      actions={
        <div className="flex flex-wrap items-center justify-end gap-2">
          {actions}
          {onViewAll && (
            <button
              type="button"
              onClick={onViewAll}
              className="inline-flex items-center gap-1 rounded-chip border border-subtle px-2 py-1 text-[10px] text-ink-soft transition-colors hover:bg-raised hover:text-ink"
            >
              Ver todos
              <ArrowRight className="h-3 w-3" aria-hidden="true" />
            </button>
          )}
          <span className="font-mono text-[10px] text-ink-muted">
            {resolvedTotal.toLocaleString('es-EC')} eventos
          </span>
        </div>
      }
    >
      {toolbar}

      <div className="overflow-x-auto rounded-lg border border-subtle">
        <table className="w-full min-w-[880px] border-collapse text-left text-xs">
          <thead>
            <tr className="bg-raised text-[10px] uppercase tracking-wider text-ink-muted">
              <th scope="col" className="px-3 py-2.5 font-semibold">Hora</th>
              <th scope="col" className="px-3 py-2.5 font-semibold">IP</th>
              <th scope="col" className="px-3 py-2.5 font-semibold">País / ciudad</th>
              <th scope="col" className="px-3 py-2.5 font-semibold">Usuario</th>
              <th scope="col" className="px-3 py-2.5 font-semibold">Tipo</th>
              <th scope="col" className="px-3 py-2.5 font-semibold">Resultado</th>
              <th scope="col" className="px-3 py-2.5 font-semibold">Severidad</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-subtle font-mono">
            {loading && visible.length === 0 ? (
              Array.from({ length: 5 }).map((_, index) => (
                <TableRowSkeleton key={index} cols={7} />
              ))
            ) : visible.length === 0 ? (
              <tr>
                <td colSpan={7} className="px-4 py-10 text-center font-sans">
                  <p className="text-sm text-ink-soft">Sin eventos con los filtros actuales</p>
                  <p className="mt-1 text-xs text-ink-muted">
                    Ajusta la búsqueda o ejecuta <span className="font-mono">make simulate</span>{' '}
                    para generar tráfico de prueba.
                  </p>
                </td>
              </tr>
            ) : (
              visible.map((event) => {
                const expanded = expandedId === event.id;
                const country =
                  event.country === 'local'
                    ? 'Red local'
                    : [event.country, event.city].filter(Boolean).join(' · ') || '—';

                return (
                  <Fragment key={event.id}>
                    <tr
                      className="cursor-pointer transition-colors hover:bg-raised/70"
                      onClick={() => toggleExpanded(event.id)}
                    >
                      <td className="px-3 py-2.5">
                        <button
                          type="button"
                          onClick={(clickEvent) => {
                            clickEvent.stopPropagation();
                            toggleExpanded(event.id);
                          }}
                          className="flex items-center gap-2 text-left"
                          aria-expanded={expanded}
                          aria-controls={`event-detail-${event.id}`}
                          aria-label={`${expanded ? 'Ocultar' : 'Mostrar'} detalle del evento ${event.id}`}
                        >
                          {expanded ? (
                            <ChevronDown className="h-3.5 w-3.5 text-ink-muted" aria-hidden="true" />
                          ) : (
                            <ChevronRight className="h-3.5 w-3.5 text-ink-muted" aria-hidden="true" />
                          )}
                          <span>
                            <span className="block text-ink">{formatTime(event.timestamp)}</span>
                            <span className="block text-[10px] text-ink-muted">
                              {formatDate(event.timestamp)}
                            </span>
                          </span>
                        </button>
                      </td>
                      <td className="px-3 py-2.5 font-semibold text-ink">{event.ip_origin}</td>
                      <td className="px-3 py-2.5">
                        {event.country === 'local' ? (
                          <span className="inline-flex items-center gap-1 text-ink-soft">
                            <Network className="h-3 w-3" aria-hidden="true" />
                            {country}
                          </span>
                        ) : (
                          <span className="text-ink-soft">{country}</span>
                        )}
                      </td>
                      <td className="px-3 py-2.5 text-ink-soft">{event.username || '—'}</td>
                      <td className="px-3 py-2.5">
                        <TypeChip type={event.event_type} />
                      </td>
                      <td className="px-3 py-2.5">
                        <ResultChip result={event.result} />
                      </td>
                      <td className="px-3 py-2.5">
                        <SeverityBadge severity={event.severity} />
                      </td>
                    </tr>

                    {expanded && (
                      <tr id={`event-detail-${event.id}`} className="bg-app/60">
                        <td colSpan={7} className="px-4 py-3">
                          <div className="rounded-lg border border-subtle bg-app p-3">
                            <div className="mb-2 flex flex-wrap gap-x-4 gap-y-1 text-[10px] text-ink-muted">
                              <span>
                                source_file:{' '}
                                <span className="font-mono text-ink-soft">
                                  {event.source_file || '—'}
                                </span>
                              </span>
                              <span>
                                event_id: <span className="text-ink-soft">{event.id}</span>
                              </span>
                            </div>
                            <pre className="whitespace-pre-wrap break-all font-mono text-[11px] leading-relaxed text-ink-soft">
                              {event.raw_line || 'Sin raw_line disponible'}
                            </pre>
                          </div>
                        </td>
                      </tr>
                    )}
                  </Fragment>
                );
              })
            )}
          </tbody>
        </table>
      </div>

      <div className="mt-3 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <span className="font-mono text-[10px] text-ink-muted">
          {compact
            ? `Mostrando los últimos ${visible.length} de ${resolvedTotal.toLocaleString('es-EC')}`
            : resolvedTotal === 0
              ? '0 eventos'
              : `Mostrando ${rangeStart}–${rangeEnd} de ${resolvedTotal.toLocaleString('es-EC')}`}
        </span>

        {!compact && (
          <div className="flex flex-wrap items-center gap-2">
            {onPageSizeChange && (
              <label className="flex items-center gap-1.5 text-[10px] text-ink-muted">
                Filas
                <select
                  value={pageSize}
                  onChange={(event) => onPageSizeChange(Number(event.target.value))}
                  className="rounded-chip border border-subtle bg-raised px-1.5 py-1 font-mono text-[10px] text-ink focus:border-accent focus:outline-none"
                  aria-label="Filas por página"
                >
                  <option value={10}>10</option>
                  <option value={25}>25</option>
                  <option value={50}>50</option>
                  <option value={100}>100</option>
                </select>
              </label>
            )}

            {onPageChange && (
              <>
                <button
                  type="button"
                  onClick={() => onPageChange(Math.max(1, page - 1))}
                  disabled={page <= 1}
                  className="rounded-chip border border-subtle px-2 py-1 text-[10px] text-ink-soft transition-colors hover:bg-raised hover:text-ink disabled:cursor-not-allowed disabled:opacity-40"
                >
                  Anterior
                </button>

                <span className="font-mono text-[10px] text-ink-muted">
                  {page} / {totalPages}
                </span>

                <button
                  type="button"
                  onClick={() => onPageChange(Math.min(totalPages, page + 1))}
                  disabled={page >= totalPages}
                  className="rounded-chip border border-subtle px-2 py-1 text-[10px] text-ink-soft transition-colors hover:bg-raised hover:text-ink disabled:cursor-not-allowed disabled:opacity-40"
                >
                  Siguiente
                </button>
              </>
            )}
          </div>
        )}
      </div>
    </Panel>
  );
}
