export type SeverityKey = 'critical' | 'high' | 'medium' | 'low' | 'info';

export const severityMeta: Record<SeverityKey, { label: string; color: string }> = {
  critical: { label: 'Crítica', color: '#FF4444' },
  high: { label: 'Alta', color: '#FF8C00' },
  medium: { label: 'Media', color: '#F5C542' },
  low: { label: 'Baja', color: '#22C55E' },
  info: { label: 'Info', color: '#33B1E5' },
};

export function getSeverityMeta(severity: string): { key: SeverityKey; label: string; color: string } {
  const key = (severity in severityMeta ? severity : 'info') as SeverityKey;
  return { key, ...severityMeta[key] };
}

export const ruleLabels: Record<string, string> = {
  brute_force: 'Fuerza bruta',
  invalid_user: 'Usuario inexistente',
  off_hours_access: 'Fuera de horario',
  port_scan: 'Escaneo de puertos',
};

export const rangeLabels: Record<string, string> = {
  '1h': 'Última 1h',
  '6h': 'Últimas 6h',
  '24h': 'Últimas 24h',
  '7d': 'Últimos 7 días',
};
