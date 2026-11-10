import { useState, useEffect, useCallback, useMemo } from 'react';
import { api } from '../api/client';
import type {
  SecurityEvent,
  Alert,
  StatsFailedByIP,
  StatsPortTraffic,
  StatsHeatmapCell,
  EventFilter,
  HealthResponse,
  StatsSummary,
  WsConnectionInfo,
} from '../types';

export function useHealth() {
  const [health, setHealth] = useState<HealthResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchHealth = useCallback(async () => {
    try {
      setLoading(true);
      const data = await api.health();
      setHealth(data);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchHealth();
    const interval = setInterval(fetchHealth, 30000);
    return () => clearInterval(interval);
  }, [fetchHealth]);

  return { health, loading, error, refetch: fetchHealth };
}

export function useEvents(filter: EventFilter = {}) {
  const [events, setEvents] = useState<SecurityEvent[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchEvents = useCallback(async () => {
    try {
      setLoading(true);
      const data = await api.getEvents(filter);
      setEvents(data);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }, [filter]);

  useEffect(() => {
    fetchEvents();
    const interval = setInterval(fetchEvents, 10000);
    return () => clearInterval(interval);
  }, [fetchEvents]);

  return { events, loading, error, refetch: fetchEvents };
}

export function useEventsPage(filter: EventFilter = {}) {
  const [events, setEvents] = useState<SecurityEvent[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchEvents = useCallback(async () => {
    try {
      setLoading(true);
      const page = await api.getEventsPage(filter);
      setEvents(page.events);
      setTotal(page.total);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }, [filter]);

  useEffect(() => {
    fetchEvents();
    const interval = setInterval(fetchEvents, 15000);
    return () => clearInterval(interval);
  }, [fetchEvents]);

  return { events, total, loading, error, refetch: fetchEvents };
}

export function useSummary(start: string, end: string) {
  const [summary, setSummary] = useState<StatsSummary | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchSummary = useCallback(async () => {
    try {
      setLoading(true);
      const data = await api.getSummary(start, end);
      setSummary(data);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }, [start, end]);

  useEffect(() => {
    fetchSummary();
    const interval = setInterval(fetchSummary, 15000);
    return () => clearInterval(interval);
  }, [fetchSummary]);

  return { summary, loading, error, refetch: fetchSummary };
}

export function useFailedByIP(start: string, end: string, limit = 10) {
  const [stats, setStats] = useState<StatsFailedByIP[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchStats = useCallback(async () => {
    try {
      setLoading(true);
      const data = await api.getFailedByIP(start, end, limit);
      setStats(data);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }, [start, end, limit]);

  useEffect(() => {
    fetchStats();
    const interval = setInterval(fetchStats, 30000);
    return () => clearInterval(interval);
  }, [fetchStats]);

  return { stats, loading, error, refetch: fetchStats };
}

export function usePortTraffic(start: string, end: string, limit = 15) {
  const [ports, setPorts] = useState<StatsPortTraffic[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchPorts = useCallback(async () => {
    try {
      setLoading(true);
      const data = await api.getPortTraffic(start, end, limit);
      setPorts(data);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }, [start, end, limit]);

  useEffect(() => {
    fetchPorts();
    const interval = setInterval(fetchPorts, 30000);
    return () => clearInterval(interval);
  }, [fetchPorts]);

  return { ports, loading, error, refetch: fetchPorts };
}

export function useHeatmap(start: string, end: string) {
  const [heatmap, setHeatmap] = useState<StatsHeatmapCell[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchHeatmap = useCallback(async () => {
    try {
      setLoading(true);
      const data = await api.getHeatmap(start, end);
      setHeatmap(data);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error');
    } finally {
      setLoading(false);
    }
  }, [start, end]);

  useEffect(() => {
    fetchHeatmap();
    const interval = setInterval(fetchHeatmap, 60000);
    return () => clearInterval(interval);
  }, [fetchHeatmap]);

  return { heatmap, loading, error, refetch: fetchHeatmap };
}

export function useAlertsWS() {
  const [alerts, setAlerts] = useState<Alert[]>([]);
  const [connection, setConnection] = useState<WsConnectionInfo>(() => api.getConnectionInfo());
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const unsubscribe = api.connectWebSocket((alert) => {
      setAlerts((prev) => [alert, ...prev.slice(0, 99)]);
      setError(null);
    });

    const updateConnection = () => {
      const next = api.getConnectionInfo();
      setConnection((prev) =>
        prev.status === next.status &&
        prev.attempts === next.attempts &&
        prev.maxAttempts === next.maxAttempts
          ? prev
          : next,
      );
      setError(next.status === 'offline' ? 'WebSocket disconnected' : null);
    };

    updateConnection();
    const wsCheck = setInterval(updateConnection, 1000);

    return () => {
      unsubscribe();
      clearInterval(wsCheck);
    };
  }, []);

  const clearAlerts = useCallback(() => setAlerts([]), []);
  const reconnect = useCallback(() => {
    api.reconnect();
    setConnection(api.getConnectionInfo());
  }, []);

  return {
    alerts,
    status: connection.status,
    attempts: connection.attempts,
    maxAttempts: connection.maxAttempts,
    connected: connection.status === 'online',
    error,
    clearAlerts,
    reconnect,
  };
}

export function useDateRange(range: string) {
  const [now, setNow] = useState(() => new Date());

  useEffect(() => {
    const interval = setInterval(() => setNow(new Date()), 60000);
    return () => clearInterval(interval);
  }, []);

  return useMemo(() => {
    const end = now;
    let start: Date;

    switch (range) {
      case '1h':
        start = new Date(end.getTime() - 60 * 60 * 1000);
        break;
      case '6h':
        start = new Date(end.getTime() - 6 * 60 * 60 * 1000);
        break;
      case '24h':
        start = new Date(end.getTime() - 24 * 60 * 60 * 1000);
        break;
      case '7d':
        start = new Date(end.getTime() - 7 * 24 * 60 * 60 * 1000);
        break;
      default:
        start = new Date(end.getTime() - 24 * 60 * 60 * 1000);
    }

    return {
      start: start.toISOString(),
      end: end.toISOString(),
    };
  }, [range, now]);
}