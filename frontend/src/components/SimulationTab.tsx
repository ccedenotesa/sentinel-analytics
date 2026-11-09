import { useMemo, useState } from 'react';
import type { LucideIcon } from 'lucide-react';
import { Activity, AlertTriangle, Check, Clock, Copy, FlaskConical, ShieldAlert, Terminal } from 'lucide-react';
import { Panel } from './Panel';

type Scenario = 'normal' | 'brute_force' | 'off_hours' | 'all';

interface ScenarioOption {
  value: Scenario;
  label: string;
  description: string;
  color: string;
  Icon: LucideIcon;
}

const scenarios: ScenarioOption[] = [
  {
    value: 'brute_force',
    label: 'Fuerza bruta',
    description: 'Intentos rápidos desde una IP pública',
    color: '#FF4444',
    Icon: ShieldAlert,
  },
  {
    value: 'normal',
    label: 'Tráfico normal',
    description: 'Accesos legítimos y comandos sudo',
    color: '#22C55E',
    Icon: Activity,
  },
  {
    value: 'off_hours',
    label: 'Fuera de horario',
    description: 'Accesos a las 03:15 UTC',
    color: '#F5C542',
    Icon: Clock,
  },
  {
    value: 'all',
    label: 'Escenario completo',
    description: 'Mezcla de tráfico normal y ataques',
    color: '#33B1E5',
    Icon: FlaskConical,
  },
];

const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const publicIps = ['198.51.100.25', '203.0.113.88', '185.220.101.5', '45.33.32.156', '104.244.72.115', '194.26.29.112'];
const privateIps = ['192.168.1.105', '192.168.1.50', '10.0.0.15', '172.16.0.4'];
const users = ['admin', 'root', 'ubuntu', 'ztarboy', 'deploy', 'guest', 'oracle', 'testuser'];

function pad(value: number): string {
  return String(value).padStart(2, '0');
}

function syslogTimestamp(date: Date): string {
  const day = String(date.getUTCDate()).padStart(2, ' ');
  return `${months[date.getUTCMonth()]} ${day} ${pad(date.getUTCHours())}:${pad(date.getUTCMinutes())}:${pad(date.getUTCSeconds())}`;
}

function randomItem<T>(items: T[]): T {
  return items[Math.floor(Math.random() * items.length)];
}

function buildLine(scenario: Scenario, index: number): string {
  const now = new Date();
  const eventDate =
    scenario === 'off_hours' || (scenario === 'all' && index % 3 === 2)
      ? new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate(), 3, 15, index * 10))
      : new Date(now.getTime() + index * 500);

  const timestamp = syslogTimestamp(eventDate);
  const pid = 2000 + index;
  const port = 40000 + ((index * 7919) % 25000);
  const user = randomItem(users);

  const isNormal =
    scenario === 'normal' || (scenario === 'all' && index % 3 === 0);
  const isOffHours =
    scenario === 'off_hours' || (scenario === 'all' && index % 3 === 2);
  const ip = isNormal || isOffHours ? randomItem(privateIps) : randomItem(publicIps);

  if (isNormal) {
    if (index % 5 === 0) {
      return `${timestamp} ubuntu-server sudo: ${user} : TTY=pts/0 ; PWD=/home/${user} ; USER=root ; COMMAND=/bin/systemctl status nginx`;
    }
    return `${timestamp} ubuntu-server sshd[${pid}]: Accepted password for ${user} from ${ip} port ${port} ssh2`;
  }

  if (isOffHours) {
    return `${timestamp} ubuntu-server sshd[${pid}]: Accepted password for ${user} from ${ip} port ${port} ssh2`;
  }

  return `${timestamp} ubuntu-server sshd[${pid}]: Failed password for invalid user ${user} from ${ip} port ${port} ssh2`;
}

function buildPreview(scenario: Scenario, count: number): string[] {
  const visibleCount = Math.min(Math.max(count, 1), 12);
  const lines = Array.from({ length: visibleCount }, (_, index) => buildLine(scenario, index));

  if (count > visibleCount) {
    lines.push(`... ${count - visibleCount} líneas más`);
  }

  return lines;
}

export function SimulationTab() {
  const [scenario, setScenario] = useState<Scenario>('brute_force');
  const [count, setCount] = useState(15);
  const [delay, setDelay] = useState('0.1');
  const [copied, setCopied] = useState(false);

  const safeDelay = delay.trim() === '' ? '0.1' : delay;
  const command = `python3 scripts/simulate_attacks.py --scenario ${scenario} --count ${count} --delay ${safeDelay}`;
  const preview = useMemo(() => buildPreview(scenario, count), [scenario, count]);

  const copyCommand = async () => {
    try {
      await navigator.clipboard.writeText(command);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(false);
    }
  };

  return (
    <div className="space-y-4">
      <Panel
        title="Simulador de ataques"
        subtitle="Genera tráfico sintético para validar el pipeline sin depender de Hydra"
        actions={<span className="font-mono text-[10px] text-ink-muted">scripts/simulate_attacks.py</span>}
      >
        <div className="flex items-start gap-2.5 rounded-lg border border-sev-medium/40 bg-sev-medium/10 p-3">
          <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-sev-medium" aria-hidden="true" />
          <p className="text-xs leading-relaxed text-sev-medium">
            Solo para pruebas en entorno controlado. No ejecutes este escenario contra redes
            externas ni sistemas de terceros.
          </p>
        </div>

        <div className="mt-4 grid grid-cols-1 gap-2 sm:grid-cols-2 xl:grid-cols-4">
          {scenarios.map((option) => {
            const Icon = option.Icon;
            const selected = scenario === option.value;
            return (
              <button
                key={option.value}
                type="button"
                onClick={() => setScenario(option.value)}
                aria-pressed={selected}
                className="rounded-lg border p-3 text-left transition-colors"
                style={{
                  borderColor: selected ? `${option.color}99` : '#1B2A4D',
                  backgroundColor: selected ? `${option.color}14` : '#0F1A33',
                }}
              >
                <div className="flex items-center gap-2">
                  <Icon className="h-4 w-4" style={{ color: option.color }} aria-hidden="true" />
                  <span className="text-xs font-semibold text-ink">{option.label}</span>
                  {selected && <Check className="ml-auto h-3.5 w-3.5" style={{ color: option.color }} aria-hidden="true" />}
                </div>
                <p className="mt-1.5 text-[10px] leading-relaxed text-ink-muted">
                  {option.description}
                </p>
                <p className="mt-1 font-mono text-[10px] text-ink-muted">{option.value}</p>
              </button>
            );
          })}
        </div>

        <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          <label className="block">
            <span className="text-[10px] font-semibold uppercase tracking-[0.08em] text-ink-soft">
              Cantidad
            </span>
            <input
              type="number"
              min={1}
              max={500}
              value={count}
              onChange={(event) => setCount(Math.max(1, Math.min(500, Number(event.target.value) || 1)))}
              className="mt-1 w-full rounded-chip border border-subtle bg-raised px-2.5 py-2 font-mono text-xs text-ink focus:border-accent focus:outline-none"
            />
            <span className="mt-1 block text-[10px] text-ink-muted">Default: 15 eventos</span>
          </label>

          <label className="block">
            <span className="text-[10px] font-semibold uppercase tracking-[0.08em] text-ink-soft">
              Retardo (s)
            </span>
            <input
              type="number"
              min={0}
              step={0.05}
              value={delay}
              onChange={(event) => setDelay(event.target.value)}
              className="mt-1 w-full rounded-chip border border-subtle bg-raised px-2.5 py-2 font-mono text-xs text-ink focus:border-accent focus:outline-none"
            />
            <span className="mt-1 block text-[10px] text-ink-muted">Default: 0.1 s</span>
          </label>

          <div className="sm:col-span-2 lg:col-span-2">
            <span className="text-[10px] font-semibold uppercase tracking-[0.08em] text-ink-soft">
              Comando generado
            </span>
            <div className="mt-1 flex items-stretch gap-2">
              <code className="min-w-0 flex-1 overflow-x-auto rounded-chip border border-subtle bg-app px-2.5 py-2 font-mono text-[11px] text-ink-soft">
                {command}
              </code>
              <button
                type="button"
                onClick={copyCommand}
                className="inline-flex shrink-0 items-center gap-1.5 rounded-chip bg-accent px-3 py-2 text-[11px] font-semibold text-app transition-opacity hover:opacity-90"
              >
                {copied ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
                {copied ? 'Copiado' : 'Copiar'}
              </button>
            </div>
          </div>
        </div>
      </Panel>

      <Panel
        title="Vista previa del tráfico"
        subtitle="Las líneas se muestran en UTC, igual que el parser del backend"
        actions={<span className="font-mono text-[10px] text-ink-muted">{preview.length} líneas</span>}
      >
        <div className="rounded-lg border border-subtle bg-app">
          <div className="flex items-center gap-2 border-b border-subtle px-3 py-2">
            <Terminal className="h-3.5 w-3.5 text-accent" aria-hidden="true" />
            <span className="font-mono text-[10px] text-ink-muted">auth.log (preview)</span>
          </div>
          <pre className="max-h-[300px] overflow-auto p-3 font-mono text-[11px] leading-relaxed text-ink-soft">
            {preview.join('\n')}
          </pre>
        </div>

        <p className="mt-3 text-[10px] leading-relaxed text-ink-muted">
          El dashboard no ejecuta scripts por seguridad. Copia el comando y ejecútalo en la
          terminal del host donde corre el stack; el watcher del backend procesará las líneas
          automáticamente.
        </p>
      </Panel>
    </div>
  );
}
