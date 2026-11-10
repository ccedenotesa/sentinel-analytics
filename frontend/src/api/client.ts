import type {
  Alert,
  EventFilter,
  EventsPage,
  ExportFormat,
  HealthResponse,
  SecurityEvent,
  StatsFailedByIP,
  StatsPortTraffic,
  StatsHeatmapCell,
  StatsSummary,
  WsConnectionInfo,
} from '../types';

const API_BASE = import.meta.env.VITE_API_URL || '';
const WS_BASE = (location.protocol === 'https:' ? 'wss://' : 'ws://') + location.host + '/api/alerts/ws';

class ApiClient {
  private ws: WebSocket | null = null;
  private wsCallbacks: Set<(alert: Alert) => void> = new Set();
  private reconnectAttempts = 0;
  private readonly maxReconnectAttempts = 10;
  private readonly reconnectDelay = 1000;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;

  async health(): Promise<HealthResponse> {
    const res = await fetch(`${API_BASE}/api/health`);
    if (!res.ok) throw new Error(`Health check failed: ${res.status}`);
    return res.json();
  }

  async getEvents(filter: EventFilter = {}): Promise<SecurityEvent[]> {
    const page = await this.getEventsPage(filter);
    return page.events;
  }

  async getEventsPage(filter: EventFilter = {}): Promise<EventsPage> {
    const params = buildEventParams(filter);
    const url = `${API_BASE}/api/events${params.toString() ? `?${params.toString()}` : ''}`;
    const res = await fetch(url);
    if (!res.ok) throw new Error(`Failed to fetch events: ${res.status}`);
    const data = await res.json();
    const events = Array.isArray(data) ? (data as SecurityEvent[]) : [];
    const rawTotal = res.headers.get('X-Total-Count');
    const headerTotal = rawTotal === null ? Number.NaN : Number(rawTotal);
    return {
      events,
      total: Number.isFinite(headerTotal) ? headerTotal : events.length,
    };
  }

  async getSummary(start: string, end: string): Promise<StatsSummary> {
    const params = new URLSearchParams({ start, end });
    const res = await fetch(`${API_BASE}/api/stats/summary?${params.toString()}`);
    if (!res.ok) throw new Error(`Failed to fetch summary: ${res.status}`);
    return res.json();
  }

  async exportEvents(filter: EventFilter, format: ExportFormat): Promise<string> {
    const params = buildEventParams(filter);
    params.set('format', format);
    const res = await fetch(`${API_BASE}/api/events/export?${params.toString()}`);
    if (!res.ok) throw new Error(`Failed to export events: ${res.status}`);

    const blob = await res.blob();
    const disposition = res.headers.get('Content-Disposition') ?? '';
    const match = disposition.match(/filename="?([^";]+)"?/i);
    const filename = match?.[1] ?? `sentinel-eventos.${format}`;
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
    return filename;
  }

  async getFailedByIP(start: string, end: string, limit = 10): Promise<StatsFailedByIP[]> {
    const params = new URLSearchParams({ start, end, limit: String(limit) });
    const res = await fetch(`${API_BASE}/api/stats/failed-by-ip?${params.toString()}`);
    if (!res.ok) throw new Error(`Failed to fetch stats: ${res.status}`);
    const data = await res.json();
    return Array.isArray(data) ? data : [];
  }

  async getPortTraffic(start: string, end: string, limit = 15): Promise<StatsPortTraffic[]> {
    const params = new URLSearchParams({ start, end, limit: String(limit) });
    const res = await fetch(`${API_BASE}/api/stats/port-traffic?${params.toString()}`);
    if (!res.ok) throw new Error(`Failed to fetch port traffic: ${res.status}`);
    const data = await res.json();
    return Array.isArray(data) ? data : [];
  }

  async getHeatmap(start: string, end: string): Promise<StatsHeatmapCell[]> {
    const params = new URLSearchParams({ start, end });
    const res = await fetch(`${API_BASE}/api/stats/heatmap?${params.toString()}`);
    if (!res.ok) throw new Error(`Failed to fetch heatmap: ${res.status}`);
    const data = await res.json();
    return Array.isArray(data) ? data : [];
  }

  connectWebSocket(onAlert: (alert: Alert) => void): () => void {
    this.wsCallbacks.add(onAlert);

    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      return () => {
        this.wsCallbacks.delete(onAlert);
      };
    }

    this.clearReconnectTimer();
    this.initWebSocket();

    return () => {
      this.wsCallbacks.delete(onAlert);
      if (this.wsCallbacks.size === 0) this.disconnect();
    };
  }

  isConnected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN;
  }

  getConnectionInfo(): WsConnectionInfo {
    const state = this.ws?.readyState;
    const isOpen = state === WebSocket.OPEN;
    const isConnecting = state === WebSocket.CONNECTING;
    const exhausted = this.reconnectAttempts >= this.maxReconnectAttempts;

    let status: WsConnectionInfo['status'] = 'offline';
    if (isOpen) {
      status = 'online';
    } else if (isConnecting || (this.reconnectAttempts > 0 && !exhausted)) {
      status = 'reconnecting';
    }

    return {
      status,
      attempts: this.reconnectAttempts,
      maxAttempts: this.maxReconnectAttempts,
    };
  }

  reconnect() {
    this.clearReconnectTimer();
    this.reconnectAttempts = 0;

    const socket = this.ws;
    this.ws = null;
    if (socket) {
      socket.onopen = null;
      socket.onmessage = null;
      socket.onclose = null;
      socket.onerror = null;
      socket.close();
    }

    if (this.wsCallbacks.size > 0) this.initWebSocket();
  }

  disconnect() {
    this.clearReconnectTimer();
    this.reconnectAttempts = 0;

    const socket = this.ws;
    this.ws = null;
    if (socket) {
      socket.onopen = null;
      socket.onmessage = null;
      socket.onclose = null;
      socket.onerror = null;
      socket.close();
    }

    this.wsCallbacks.clear();
  }

  private initWebSocket() {
    if (this.ws?.readyState === WebSocket.OPEN || this.ws?.readyState === WebSocket.CONNECTING) {
      return;
    }

    this.clearReconnectTimer();

    let socket: WebSocket;
    try {
      socket = new WebSocket(WS_BASE);
    } catch (error) {
      console.error('[WS] Failed to create connection:', error);
      this.scheduleReconnect();
      return;
    }

    this.ws = socket;

    socket.onopen = () => {
      if (this.ws !== socket) return;
      console.log('[WS] Connected to alert stream');
      this.reconnectAttempts = 0;
    };

    socket.onmessage = (event) => {
      if (this.ws !== socket) return;
      try {
        const alert: Alert = JSON.parse(event.data);
        this.wsCallbacks.forEach((callback) => callback(alert));
      } catch (error) {
        console.error('[WS] Failed to parse alert:', error);
      }
    };

    socket.onclose = () => {
      if (this.ws !== socket) return;
      this.ws = null;
      if (this.wsCallbacks.size > 0) {
        console.log('[WS] Disconnected, scheduling reconnect...');
        this.scheduleReconnect();
      }
    };

    socket.onerror = (error) => {
      console.error('[WS] Error:', error);
    };
  }

  private scheduleReconnect() {
    if (this.wsCallbacks.size === 0) return;
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.error('[WS] Max reconnect attempts reached');
      return;
    }

    this.reconnectAttempts += 1;
    const delay = this.reconnectDelay * Math.pow(2, this.reconnectAttempts - 1);

    this.clearReconnectTimer();
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      if (this.wsCallbacks.size > 0) {
        console.log(`[WS] Reconnecting... (attempt ${this.reconnectAttempts})`);
        this.initWebSocket();
      }
    }, delay);
  }

  private clearReconnectTimer() {
    if (this.reconnectTimer !== null) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
  }
}

function buildEventParams(filter: EventFilter): URLSearchParams {
  const params = new URLSearchParams();
  Object.entries(filter).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== '') {
      params.append(key, String(value));
    }
  });
  return params;
}

export const api = new ApiClient();
