export interface SecurityEvent {
  id: number;
  timestamp: string;
  ip_origin: string;
  username: string;
  result: 'success' | 'fail' | 'blocked' | 'unknown';
  event_type: 'ssh' | 'sudo' | 'su' | 'firewall';
  severity: 'low' | 'medium' | 'high' | 'critical';
  country: string;
  city: string;
  latitude: number;
  longitude: number;
  raw_line: string;
  source_file: string;
  dst_port?: number;
  protocol?: string;
}

export interface Alert {
  id: string;
  rule_name: string;
  severity: 'low' | 'medium' | 'high' | 'critical';
  message: string;
  source_ip?: string;
  username?: string;
  count: number;
  timestamp: string;
}

export interface StatsFailedByIP {
  ip_origin: string;
  country: string;
  count: number;
}

export interface StatsPortTraffic {
  port: number;
  protocol: string;
  severity: 'low' | 'medium' | 'high' | 'critical';
  count: number;
  source_ips: number;
}

export interface StatsHeatmapCell {
  hour: number;
  weekday: number;
  count: number;
}

export interface EventFilter {
  start?: string;
  end?: string;
  ip?: string;
  username?: string;
  result?: string;
  severity?: string;
  event_type?: string;
  q?: string;
  limit?: number;
  offset?: number;
}

export interface EventsPage {
  events: SecurityEvent[];
  total: number;
}

export interface StatsCount {
  key: string;
  count: number;
}

export interface StatsSummary {
  range: {
    start: string;
    end: string;
  };
  events_total: number;
  failed_total: number;
  failed_rate: number;
  critical_events: number;
  unique_failed_ips: number;
  last_event_at?: string;
  by_type: StatsCount[];
  by_severity: StatsCount[];
}

export type ExportFormat = 'csv' | 'json';

export interface HealthResponse {
  status: string;
  service?: string;
  version?: string;
}

export type Tab = 'dashboard' | 'events' | 'simulation' | 'lopdp';

export type TimeRange = '1h' | '6h' | '24h' | '7d';

export type WsStatus = 'online' | 'reconnecting' | 'offline';

export interface WsConnectionInfo {
  status: WsStatus;
  attempts: number;
  maxAttempts: number;
}