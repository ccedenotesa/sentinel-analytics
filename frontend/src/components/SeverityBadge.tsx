import type { LucideIcon } from 'lucide-react';
import { AlertCircle, AlertTriangle, Info, ShieldAlert, ShieldCheck } from 'lucide-react';
import { getSeverityMeta, type SeverityKey } from '../lib/severity';

const severityIcons: Record<SeverityKey, LucideIcon> = {
  critical: ShieldAlert,
  high: AlertTriangle,
  medium: AlertCircle,
  low: ShieldCheck,
  info: Info,
};

interface SeverityBadgeProps {
  severity: string;
  className?: string;
}

export function SeverityBadge({ severity, className = '' }: SeverityBadgeProps) {
  const meta = getSeverityMeta(severity);
  const Icon = severityIcons[meta.key];

  return (
    <span
      className={`inline-flex items-center gap-1 rounded-chip border px-2 py-0.5 text-[10px] font-semibold uppercase tracking-wide ${className}`}
      style={{
        color: meta.color,
        borderColor: `${meta.color}66`,
        backgroundColor: `${meta.color}1F`,
      }}
    >
      <Icon className="h-3 w-3" aria-hidden="true" />
      {meta.label}
    </span>
  );
}
