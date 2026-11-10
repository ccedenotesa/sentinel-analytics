import { useEffect, useMemo, useState } from 'react';
import { AlertTriangle } from 'lucide-react';
import type { Tab, TimeRange } from './types';
import {
  useAlertsWS,
  useDateRange,
  useEvents,
  useFailedByIP,
  useHealth,
  useHeatmap,
  usePortTraffic,
  useSummary,
} from './hooks/useApi';
import { formatDateTime } from './lib/format';
import { rangeLabels } from './lib/severity';
import { Sidebar } from './components/layout/Sidebar';
import { Header } from './components/Header';
import { KpiCards } from './components/KpiCards';
import { EventsTimeline } from './components/charts/EventsTimeline';
import { TopAttackers } from './components/charts/TopAttackers';
import { EventTypeDonut } from './components/charts/EventTypeDonut';
import { OffHoursHeatmap } from './components/charts/OffHoursHeatmap';
import { PortTraffic } from './components/charts/PortTraffic';
import { AlertsFeed } from './components/AlertsFeed';
import { EventsTable } from './components/EventsTable';
import { EventsView } from './components/EventsView';
import { SimulationTab } from './components/SimulationTab';
import { LopdpTab } from './components/LopdpTab';

export function App() {
  const [activeTab, setActiveTab] = useState<Tab>('dashboard');
  const [timeRange, setTimeRange] = useState<TimeRange>('24h');
  const [refreshing, setRefreshing] = useState(false);
  const [refreshToken, setRefreshToken] = useState(0);
  const [mobileOpen, setMobileOpen] = useState(false);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(
    () => window.localStorage.getItem('sentinel-sidebar-collapsed') === '1',
  );

  useEffect(() => {
    window.localStorage.setItem('sentinel-sidebar-collapsed', sidebarCollapsed ? '1' : '0');
  }, [sidebarCollapsed]);

  const { start, end } = useDateRange(timeRange);
  const eventsFilter = useMemo(() => ({ limit: 250, start, end }), [start, end]);

  const {
    events,
    loading: eventsLoading,
    error: eventsError,
    refetch: refetchEvents,
  } = useEvents(eventsFilter);
  const {
    summary,
    loading: summaryLoading,
    refetch: refetchSummary,
  } = useSummary(start, end);
  const { stats, loading: statsLoading, refetch: refetchStats } = useFailedByIP(start, end, 10);
  const { heatmap, loading: heatmapLoading, refetch: refetchHeatmap } = useHeatmap(start, end);
  const { ports, loading: portsLoading, refetch: refetchPorts } = usePortTraffic(start, end, 15);
  const { health, refetch: refetchHealth } = useHealth();
  const {
    alerts,
    status: wsStatus,
    attempts: wsAttempts,
    maxAttempts: wsMaxAttempts,
    reconnect: reconnectWs,
  } = useAlertsWS();

  const handleRefresh = async () => {
    setRefreshing(true);
    try {
      await Promise.all([
        refetchEvents(),
        refetchSummary(),
        refetchStats(),
        refetchHeatmap(),
        refetchPorts(),
        refetchHealth(),
      ]);
      setRefreshToken((current) => current + 1);
    } finally {
      setRefreshing(false);
    }
  };

  const handleTabChange = (tab: Tab) => {
    setActiveTab(tab);
    setMobileOpen(false);
  };

  const healthOk = health?.status === 'ok';
  const lastEvent = summary?.last_event_at ? formatDateTime(summary.last_event_at) : null;

  return (
    <div className="min-h-screen bg-app text-ink">
      <Sidebar
        activeTab={activeTab}
        onTabChange={handleTabChange}
        collapsed={sidebarCollapsed}
        onToggleCollapsed={() => setSidebarCollapsed((current) => !current)}
        mobileOpen={mobileOpen}
        onCloseMobile={() => setMobileOpen(false)}
      />

      <div
        className={`flex min-h-screen flex-col transition-[padding] duration-200 ${
          sidebarCollapsed ? 'lg:pl-[76px]' : 'lg:pl-[248px]'
        }`}
      >
        <Header
          activeTab={activeTab}
          onMenuClick={() => setMobileOpen(true)}
          timeRange={timeRange}
          onTimeRangeChange={setTimeRange}
          health={health}
          wsStatus={wsStatus}
          wsAttempts={wsAttempts}
          wsMaxAttempts={wsMaxAttempts}
          onReconnect={reconnectWs}
          onRefresh={handleRefresh}
          refreshing={refreshing}
        />

        <main className="mx-auto w-full max-w-[1600px] flex-1 space-y-4 px-4 py-4 sm:px-6">
          {eventsError && activeTab !== 'events' && (
            <div className="flex items-start gap-2.5 rounded-panel border border-sev-critical/40 bg-sev-critical/10 p-3 print:hidden">
              <AlertTriangle
                className="mt-0.5 h-4 w-4 shrink-0 text-sev-critical"
                aria-hidden="true"
              />
              <p className="text-xs leading-relaxed text-sev-critical">
                Error conectando al backend: {eventsError}. Verifica que el servicio Go esté
                disponible y que el proxy conserve las rutas <span className="font-mono">/api/*</span>.
              </p>
            </div>
          )}

          {activeTab === 'dashboard' && (
            <>
              <KpiCards summary={summary} health={health} loading={summaryLoading} />

              <p className="text-[10px] leading-relaxed text-ink-muted">
                KPIs y dona exactos desde <span className="font-mono">/api/stats/summary</span>. El
                timeline y la tabla de recientes usan una muestra de hasta 250 eventos para evitar
                cargar el rango completo en el navegador.
              </p>

              <div className="grid grid-cols-1 gap-4 xl:grid-cols-3">
                <div className="xl:col-span-2">
                  <EventsTimeline
                    events={events}
                    range={timeRange}
                    rangeLabel={rangeLabels[timeRange] ?? timeRange}
                    loading={eventsLoading}
                  />
                </div>
                <AlertsFeed
                  alerts={alerts}
                  status={wsStatus}
                  attempts={wsAttempts}
                  maxAttempts={wsMaxAttempts}
                  onReconnect={reconnectWs}
                />
              </div>

              <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
                <TopAttackers stats={stats} loading={statsLoading} />
                <EventTypeDonut
                  counts={summary?.by_type ?? []}
                  total={summary?.events_total ?? 0}
                  loading={summaryLoading}
                />
                <div className="md:col-span-2 xl:col-span-1">
                  <OffHoursHeatmap heatmap={heatmap} loading={heatmapLoading} />
                </div>
              </div>

              <PortTraffic ports={ports} loading={portsLoading} />

              <EventsTable
                events={events}
                loading={eventsLoading}
                total={summary?.events_total ?? events.length}
                compact
                title="Últimos eventos"
                subtitle="Muestra reciente · el detalle completo está en la vista Eventos"
                onViewAll={() => handleTabChange('events')}
              />
            </>
          )}

          {activeTab === 'events' && (
            <EventsView start={start} end={end} refreshToken={refreshToken} />
          )}
          {activeTab === 'simulation' && <SimulationTab />}
          {activeTab === 'lopdp' && <LopdpTab />}
        </main>

        <footer className="border-t border-subtle bg-panel">
          <div className="mx-auto flex w-full max-w-[1600px] flex-col gap-2 px-4 py-3 text-[10px] text-ink-muted sm:flex-row sm:items-center sm:justify-between sm:px-6">
            <div className="flex flex-wrap items-center gap-2">
              <span>Sentinel Analytics EC v2.1.0</span>
              <span aria-hidden="true">•</span>
              <span>TESA 2026</span>
              <span aria-hidden="true">•</span>
              <span
                className={
                  healthOk
                    ? 'text-sev-low'
                    : health
                      ? 'text-sev-critical'
                      : 'text-ink-muted'
                }
              >
                {healthOk
                  ? 'Backend conectado'
                  : health
                    ? 'Backend sin conexión'
                    : 'Verificando backend…'}
              </span>
            </div>
            <div className="flex flex-wrap items-center gap-3 font-mono">
              <span>
                {summary
                  ? `${summary.events_total.toLocaleString('es-EC')} eventos en rango`
                  : `${events.length} eventos cargados`}
              </span>
              <span>
                {summary
                  ? `${summary.unique_failed_ips.toLocaleString('es-EC')} IPs con fallos`
                  : `${stats.length} IPs analizadas`}
              </span>
              <span>{lastEvent ? `Último evento ${lastEvent}` : 'Sin eventos en el rango'}</span>
            </div>
          </div>
        </footer>
      </div>
    </div>
  );
}

export default App;
