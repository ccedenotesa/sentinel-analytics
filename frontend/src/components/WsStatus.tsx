import type { LucideIcon } from 'lucide-react';
import { RefreshCw, Wifi, WifiOff } from 'lucide-react';
import type { WsStatus as WsStatusValue } from '../types';

interface WsStatusProps {
  status: WsStatusValue;
  attempts: number;
  maxAttempts: number;
  onReconnect: () => void;
  compact?: boolean;
}

const statusStyles: Record<
  WsStatusValue,
  { color: string; label: string; Icon: LucideIcon }
> = {
  online: { color: '#22C55E', label: 'En vivo', Icon: Wifi },
  reconnecting: { color: '#F5C542', label: 'Reconectando', Icon: Wifi },
  offline: { color: '#FF4444', label: 'Sin conexión', Icon: WifiOff },
};

export function WsStatus({
  status,
  attempts,
  maxAttempts,
  onReconnect,
  compact = false,
}: WsStatusProps) {
  const style = statusStyles[status];
  const Icon = style.Icon;
  const label =
    status === 'reconnecting' && attempts > 0
      ? `${style.label} (${attempts}/${maxAttempts})`
      : style.label;

  return (
    <div
      className={`flex items-center gap-1.5 rounded-chip border border-subtle bg-panel py-1 ${
        compact ? 'px-2' : 'px-2.5'
      }`}
      aria-live="polite"
    >
      <span
        className={`h-2 w-2 shrink-0 rounded-full ${
          status === 'online' ? 'pulse-ring-live' : ''
        } ${status === 'reconnecting' ? 'animate-pulse' : ''}`}
        style={{ backgroundColor: style.color }}
        aria-hidden="true"
      />
      {!compact && <Icon className="h-3.5 w-3.5" style={{ color: style.color }} aria-hidden="true" />}
      <span className="font-mono text-[10px] font-medium" style={{ color: style.color }}>
        {label}
      </span>
      {status !== 'online' && (
        <button
          type="button"
          onClick={onReconnect}
          className="ml-0.5 rounded p-0.5 text-ink-muted transition-colors hover:text-ink"
          aria-label="Reintentar conexión WebSocket"
          title="Reintentar conexión"
        >
          <RefreshCw className="h-3 w-3" />
        </button>
      )}
    </div>
  );
}
