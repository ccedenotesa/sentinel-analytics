import { useEffect, useMemo, useRef, useState } from 'react';
import { AlertTriangle, FileJson, FileSpreadsheet, Filter, Search } from 'lucide-react';
import { api } from '../api/client';
import { useEventsPage } from '../hooks/useApi';
import type { EventFilter, ExportFormat } from '../types';
import { EventsTable } from './EventsTable';

interface EventsViewProps {
  start: string;
  end: string;
  refreshToken?: number;
}

export function EventsView({ start, end, refreshToken = 0 }: EventsViewProps) {
  const [queryInput, setQueryInput] = useState('');
  const [query, setQuery] = useState('');
  const [severity, setSeverity] = useState('all');
  const [result, setResult] = useState('all');
  const [eventType, setEventType] = useState('all');
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(25);
  const [exporting, setExporting] = useState<ExportFormat | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [exportError, setExportError] = useState<string | null>(null);

  useEffect(() => {
    const timeout = setTimeout(() => setQuery(queryInput.trim()), 300);
    return () => clearTimeout(timeout);
  }, [queryInput]);

  useEffect(() => {
    setPage(1);
  }, [query, severity, result, eventType, pageSize]);

  const filter = useMemo<EventFilter>(
    () => ({
      start,
      end,
      limit: pageSize,
      offset: (page - 1) * pageSize,
      ...(query ? { q: query } : {}),
      ...(severity !== 'all' ? { severity } : {}),
      ...(result !== 'all' ? { result } : {}),
      ...(eventType !== 'all' ? { event_type: eventType } : {}),
    }),
    [start, end, pageSize, page, query, severity, result, eventType],
  );

  const { events, total, loading, error, refetch } = useEventsPage(filter);
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const lastRefreshToken = useRef(refreshToken);

  useEffect(() => {
    if (refreshToken === lastRefreshToken.current) return;
    lastRefreshToken.current = refreshToken;
    refetch();
  }, [refreshToken, refetch]);

  useEffect(() => {
    if (page > totalPages) setPage(totalPages);
  }, [page, totalPages]);

  const filtersActive = query !== '' || severity !== 'all' || result !== 'all' || eventType !== 'all';

  const clearFilters = () => {
    setQueryInput('');
    setQuery('');
    setSeverity('all');
    setResult('all');
    setEventType('all');
  };

  const handleExport = async (format: ExportFormat) => {
    setExporting(format);
    setExportError(null);
    setNotice(null);
    try {
      const exportFilter: EventFilter = {
        start,
        end,
        ...(query ? { q: query } : {}),
        ...(severity !== 'all' ? { severity } : {}),
        ...(result !== 'all' ? { result } : {}),
        ...(eventType !== 'all' ? { event_type: eventType } : {}),
      };
      await api.exportEvents(exportFilter, format);
      setNotice(
        `Exportación ${format.toUpperCase()} iniciada con los filtros activos (máximo 10.000 eventos).`,
      );
    } catch (e) {
      setExportError(e instanceof Error ? e.message : 'No se pudo exportar el archivo');
    } finally {
      setExporting(null);
    }
  };

  const toolbar = (
    <div className="mb-4 space-y-3">
      <div className="flex flex-col gap-2 xl:flex-row xl:items-center">
        <label className="relative flex-1">
          <span className="sr-only">Buscar eventos</span>
          <Search
            className="pointer-events-none absolute left-2.5 top-2.5 h-4 w-4 text-ink-muted"
            aria-hidden="true"
          />
          <input
            type="text"
            value={queryInput}
            onChange={(event) => setQueryInput(event.target.value)}
            placeholder="Buscar IP, usuario, país o ciudad..."
            className="w-full rounded-chip border border-subtle bg-raised py-1.5 pl-8 pr-3 text-xs text-ink placeholder:text-ink-muted focus:border-accent focus:outline-none"
          />
        </label>

        <label className="relative">
          <span className="sr-only">Filtrar por severidad</span>
          <Filter
            className="pointer-events-none absolute left-2.5 top-2.5 h-3.5 w-3.5 text-ink-muted"
            aria-hidden="true"
          />
          <select
            value={severity}
            onChange={(event) => setSeverity(event.target.value)}
            className="w-full appearance-none rounded-chip border border-subtle bg-raised py-1.5 pl-8 pr-7 text-xs text-ink focus:border-accent focus:outline-none sm:w-auto"
          >
            <option value="all">Todas las severidades</option>
            <option value="critical">Crítica</option>
            <option value="high">Alta</option>
            <option value="medium">Media</option>
            <option value="low">Baja</option>
          </select>
        </label>

        <label>
          <span className="sr-only">Filtrar por resultado</span>
          <select
            value={result}
            onChange={(event) => setResult(event.target.value)}
            className="w-full rounded-chip border border-subtle bg-raised px-2.5 py-1.5 text-xs text-ink focus:border-accent focus:outline-none sm:w-auto"
          >
            <option value="all">Todos los resultados</option>
            <option value="success">Éxito</option>
            <option value="fail">Fallo</option>
            <option value="blocked">Bloqueado</option>
            <option value="unknown">Desconocido</option>
          </select>
        </label>

        <label>
          <span className="sr-only">Filtrar por tipo de evento</span>
          <select
            value={eventType}
            onChange={(event) => setEventType(event.target.value)}
            className="w-full rounded-chip border border-subtle bg-raised px-2.5 py-1.5 text-xs text-ink focus:border-accent focus:outline-none sm:w-auto"
          >
            <option value="all">Todos los tipos</option>
            <option value="ssh">SSH</option>
            <option value="sudo">sudo</option>
            <option value="su">su</option>
            <option value="firewall">Firewall</option>
          </select>
        </label>

        {filtersActive && (
          <button
            type="button"
            onClick={clearFilters}
            className="rounded-chip border border-subtle px-2.5 py-1.5 text-xs text-ink-soft transition-colors hover:bg-raised hover:text-ink"
          >
            Limpiar filtros
          </button>
        )}
      </div>

      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="font-mono text-[10px] text-ink-muted">
          Filtros y paginación procesados por la API · {total.toLocaleString('es-EC')} coincidencias
        </span>
        <span className="text-[10px] text-ink-muted">
          El detalle conserva el <span className="font-mono">raw_line</span> original.
        </span>
      </div>

      {notice && (
        <p
          role="status"
          className="rounded-chip border border-accent/30 bg-accent/10 px-2.5 py-1.5 text-[10px] text-accent"
        >
          {notice}
        </p>
      )}

      {exportError && (
        <p
          role="alert"
          className="rounded-chip border border-sev-critical/40 bg-sev-critical/10 px-2.5 py-1.5 text-[10px] text-sev-critical"
        >
          {exportError}
        </p>
      )}
    </div>
  );

  const exportActions = (
    <>
      <button
        type="button"
        onClick={() => handleExport('csv')}
        disabled={total === 0 || exporting !== null}
        className="inline-flex items-center gap-1 rounded-chip border border-subtle px-2 py-1 text-[10px] text-ink-soft transition-colors hover:bg-raised hover:text-ink disabled:cursor-not-allowed disabled:opacity-40"
      >
        <FileSpreadsheet className="h-3 w-3" aria-hidden="true" />
        {exporting === 'csv' ? 'Exportando…' : 'CSV'}
      </button>
      <button
        type="button"
        onClick={() => handleExport('json')}
        disabled={total === 0 || exporting !== null}
        className="inline-flex items-center gap-1 rounded-chip border border-subtle px-2 py-1 text-[10px] text-ink-soft transition-colors hover:bg-raised hover:text-ink disabled:cursor-not-allowed disabled:opacity-40"
      >
        <FileJson className="h-3 w-3" aria-hidden="true" />
        {exporting === 'json' ? 'Exportando…' : 'JSON'}
      </button>
    </>
  );

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-1">
        <h2 className="text-lg font-semibold text-ink">Eventos y auditoría</h2>
        <p className="text-xs text-ink-muted">
          Consulta forense sobre la base SQLite. La exportación refleja exactamente los filtros
          activos y no modifica la retención.
        </p>
      </div>

      {error && (
        <div className="flex items-start gap-2.5 rounded-panel border border-sev-critical/40 bg-sev-critical/10 p-3">
          <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-sev-critical" aria-hidden="true" />
          <p className="text-xs leading-relaxed text-sev-critical">
            No se pudo consultar el registro: {error}.
          </p>
        </div>
      )}

      <EventsTable
        events={events}
        loading={loading}
        total={total}
        page={page}
        pageSize={pageSize}
        onPageChange={setPage}
        onPageSizeChange={setPageSize}
        title="Registro de eventos"
        subtitle="Orden descendente por timestamp · búsqueda, filtros y paginación en servidor"
        toolbar={toolbar}
        actions={exportActions}
      />
    </div>
  );
}
