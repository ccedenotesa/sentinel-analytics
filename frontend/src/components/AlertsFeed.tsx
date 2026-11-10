import type { LucideIcon } from 'lucide-react';
import { AlertTriangle, Clock, Radar, ShieldAlert, UserX } from 'lucide-react';
import type { Alert, WsStatus as WsStatusValue } from '../types';
import { formatTime } from '../lib/format';
import { getSeverityMeta, ruleLabels } from '../lib/severity';
import { Panel } from './Panel';
import { SeverityBadge } from './SeverityBadge';
import { WsStatus } from './WsStatus';

interface AlertsFeedProps {
  alerts: Alert[];
  status: WsStatusValue;
  attempts: number;
  maxAttempts: number;
  onReconnect: () => void;
}

const ruleIcons: Record<string, LucideIcon> = {
  brute_force: ShieldAlert,
  invalid_user: UserX,
  off_hours_access: Clock,
  port_scan: Radar,
};

export function AlertsFeed({
  alerts,
  status,
  attempts,
  maxAttempts,
  onReconnect,
}: AlertsFeedProps) {
  return (
    <Panel
      title="Alertas en vivo"
      subtitle="WebSocket · máximo 100 alertas en memoria"
      actions={
        <WsStatus
          status={status}
          attempts={attempts}
          maxAttempts={maxAttempts}
          onReconnect={onReconnect}
        />
      }
      className="flex flex-col"
      contentClassName="flex-1"
    >
      {alerts.length === 0 ? (
        <div className="flex h-[280px] flex-col items-center justify-center text-center">
          <ShieldAlert className="h-9 w-9 text-ink-muted" aria-hidden="true" />
          <p className="mt-3 text-sm text-ink-soft">Sin alertas en esta sesión</p>
          <p className="mt-1 max-w-[260px] text-xs text-ink-muted">
            Las alertas críticas aparecerán aquí en tiempo real cuando el motor detecte
            actividad sospechosa.
          </p>
        </div>
      ) : (
        <div
          className="max-h-[360px] space-y-2 overflow-y-auto pr-1"
          aria-live="polite"
          aria-label="Feed de alertas"
        >
          {alerts.map((alert) => {
            const meta = getSeverityMeta(alert.severity);
            const RuleIcon = ruleIcons[alert.rule_name] ?? AlertTriangle;
            const ruleLabel = ruleLabels[alert.rule_name] ?? alert.rule_name;

            return (
              <article
                key={alert.id}
                className={`alert-card relative overflow-hidden rounded-lg border border-subtle bg-raised/60 p-3 pl-4 ${
                  alert.severity === 'critical' ? 'critical-alert' : ''
                }`}
                style={{ borderLeft: `3px solid ${meta.color}` }}
              >
                <div className="flex items-start gap-2.5">
                  <span
                    className="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-md"
                    style={{ backgroundColor: `${meta.color}1F`, color: meta.color }}
                  >
                    <RuleIcon className="h-4 w-4" aria-hidden="true" />
                  </span>

                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-x-2 gap-y-1">
                      <SeverityBadge severity={alert.severity} />
                      <span className="text-[11px] font-semibold text-ink">{ruleLabel}</span>
                      <span className="font-mono text-[10px] text-ink-muted">
                        {alert.rule_name}
                      </span>
                      <span className="ml-auto font-mono text-[10px] text-ink-muted">
                        {formatTime(alert.timestamp)}
                      </span>
                    </div>

                    <p className="mt-1.5 text-xs leading-relaxed text-ink-soft">
                      {alert.message}
                    </p>

                    <div className="mt-1.5 flex flex-wrap gap-x-3 gap-y-1 font-mono text-[10px] text-ink-muted">
                      {alert.source_ip && <span>IP {alert.source_ip}</span>}
                      {alert.username && <span>usuario {alert.username}</span>}
                      <span>×{alert.count}</span>
                    </div>
                  </div>
                </div>
              </article>
            );
          })}
        </div>
      )}
    </Panel>
  );
}
