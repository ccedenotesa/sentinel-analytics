import { useEffect, useRef } from 'react';
import {
  Activity,
  ChevronLeft,
  ChevronRight,
  FlaskConical,
  LayoutDashboard,
  Scale,
  Shield,
  X,
} from 'lucide-react';
import type { Tab } from '../../types';

interface SidebarProps {
  activeTab: Tab;
  onTabChange: (tab: Tab) => void;
  collapsed: boolean;
  onToggleCollapsed: () => void;
  mobileOpen: boolean;
  onCloseMobile: () => void;
}

const navItems: { value: Tab; label: string; hint: string; Icon: typeof Activity }[] = [
  { value: 'dashboard', label: 'Dashboard', hint: 'Resumen ejecutivo', Icon: LayoutDashboard },
  { value: 'events', label: 'Eventos', hint: 'Auditoría forense', Icon: Activity },
  { value: 'simulation', label: 'Simulación', hint: 'Tráfico controlado', Icon: FlaskConical },
  { value: 'lopdp', label: 'LOPDP', hint: 'Datos y cumplimiento', Icon: Scale },
];

function NavContent({
  activeTab,
  onTabChange,
  collapsed,
  onCloseMobile,
}: Pick<SidebarProps, 'activeTab' | 'onTabChange' | 'collapsed'> & { onCloseMobile?: () => void }) {
  return (
    <nav className="space-y-1" aria-label="Secciones principales">
      {navItems.map(({ value, label, hint, Icon }) => {
        const active = activeTab === value;
        return (
          <button
            key={value}
            type="button"
            onClick={() => {
              onTabChange(value);
              onCloseMobile?.();
            }}
            aria-current={active ? 'page' : undefined}
            title={collapsed ? label : undefined}
            className={`group flex w-full items-center gap-3 rounded-chip border px-3 py-2.5 text-left transition-colors ${
              active
                ? 'border-accent/40 bg-accent/10 text-ink'
                : 'border-transparent text-ink-soft hover:bg-raised hover:text-ink'
            } ${collapsed ? 'justify-center px-2' : ''}`}
          >
            <Icon
              className={`h-4 w-4 shrink-0 ${active ? 'text-accent' : 'text-ink-muted group-hover:text-ink-soft'}`}
              aria-hidden="true"
            />
            {!collapsed && (
              <span className="min-w-0">
                <span className="block text-xs font-semibold">{label}</span>
                <span className="block text-[10px] text-ink-muted">{hint}</span>
              </span>
            )}
          </button>
        );
      })}
    </nav>
  );
}

export function Sidebar({
  activeTab,
  onTabChange,
  collapsed,
  onToggleCollapsed,
  mobileOpen,
  onCloseMobile,
}: SidebarProps) {
  const drawerRef = useRef<HTMLDivElement>(null);
  const closeButtonRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!mobileOpen) return;
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    closeButtonRef.current?.focus();
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') onCloseMobile();
      if (event.key !== 'Tab' || !drawerRef.current) return;
      const focusable = drawerRef.current.querySelectorAll<HTMLElement>(
        'button:not([disabled]), [href], input, select, textarea, [tabindex]:not([tabindex="-1"])',
      );
      if (focusable.length === 0) return;
      const first = focusable[0];
      const last = focusable[focusable.length - 1];
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    };
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('keydown', onKeyDown);
      document.body.style.overflow = previousOverflow;
    };
  }, [mobileOpen, onCloseMobile]);

  return (
    <>
      <aside
        className={`fixed inset-y-0 left-0 z-40 hidden flex-col border-r border-subtle bg-panel transition-[width] duration-200 lg:flex ${
          collapsed ? 'w-[76px]' : 'w-[248px]'
        }`}
      >
        <div className={`flex h-16 items-center border-b border-subtle ${collapsed ? 'justify-center px-2' : 'gap-3 px-4'}`}>
          <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-panel border border-accent/30 bg-accent/10">
            <Shield className="h-5 w-5 text-accent" aria-hidden="true" />
          </span>
          {!collapsed && (
            <div className="min-w-0 leading-tight">
              <div className="flex items-baseline gap-1.5">
                <span className="text-sm font-bold tracking-[0.16em] text-ink">SENTINEL</span>
                <span className="text-[10px] font-medium text-accent">Analytics EC</span>
              </div>
              <div className="font-mono text-[9px] text-ink-muted">SOC · v2.1</div>
            </div>
          )}
        </div>

        <div className="flex-1 overflow-y-auto px-2 py-4">
          {!collapsed && (
            <p className="mb-2 px-3 font-mono text-[9px] uppercase tracking-[0.16em] text-ink-muted">
              Operación
            </p>
          )}
          <NavContent activeTab={activeTab} onTabChange={onTabChange} collapsed={collapsed} />
        </div>

        <div className="border-t border-subtle p-2">
          {!collapsed && (
            <div className="mb-2 rounded-chip border border-subtle bg-raised/60 px-2.5 py-2">
              <div className="flex items-center justify-between">
                <span className="text-[10px] text-ink-muted">Instancia</span>
                <span className="font-mono text-[10px] text-sev-low">local</span>
              </div>
              <p className="mt-1 text-[9px] leading-relaxed text-ink-muted">
                Sin tenant ficticio · datos de tu despliegue
              </p>
            </div>
          )}
          <button
            type="button"
            onClick={onToggleCollapsed}
            className="flex w-full items-center justify-center gap-2 rounded-chip border border-subtle px-2 py-2 text-[10px] text-ink-muted transition-colors hover:bg-raised hover:text-ink"
            aria-label={collapsed ? 'Expandir navegación' : 'Colapsar navegación'}
            title={collapsed ? 'Expandir navegación' : 'Colapsar navegación'}
          >
            {collapsed ? <ChevronRight className="h-4 w-4" /> : <ChevronLeft className="h-4 w-4" />}
            {!collapsed && <span>Colapsar</span>}
          </button>
        </div>
      </aside>

      {mobileOpen && (
        <div className="fixed inset-0 z-50 lg:hidden">
          <button
            type="button"
            className="absolute inset-0 bg-app/80 backdrop-blur-sm"
            onClick={onCloseMobile}
            aria-label="Cerrar navegación"
          />
          <div
            ref={drawerRef}
            role="dialog"
            aria-modal="true"
            aria-label="Navegación principal"
            className="relative flex h-full w-[286px] flex-col border-r border-subtle bg-panel shadow-2xl"
          >
            <div className="flex h-16 items-center gap-3 border-b border-subtle px-4">
              <span className="flex h-9 w-9 items-center justify-center rounded-panel border border-accent/30 bg-accent/10">
                <Shield className="h-5 w-5 text-accent" aria-hidden="true" />
              </span>
              <div className="min-w-0 leading-tight">
                <div className="flex items-baseline gap-1.5">
                  <span className="text-sm font-bold tracking-[0.16em] text-ink">SENTINEL</span>
                  <span className="text-[10px] font-medium text-accent">Analytics EC</span>
                </div>
                <div className="font-mono text-[9px] text-ink-muted">SOC · v2.1</div>
              </div>
              <button
                ref={closeButtonRef}
                type="button"
                onClick={onCloseMobile}
                className="ml-auto rounded-chip border border-subtle p-1.5 text-ink-soft hover:bg-raised hover:text-ink"
                aria-label="Cerrar navegación"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="flex-1 overflow-y-auto px-3 py-4">
              <p className="mb-2 px-3 font-mono text-[9px] uppercase tracking-[0.16em] text-ink-muted">
                Operación
              </p>
              <NavContent
                activeTab={activeTab}
                onTabChange={onTabChange}
                collapsed={false}
                onCloseMobile={onCloseMobile}
              />
            </div>
            <div className="border-t border-subtle p-3">
              <div className="rounded-chip border border-subtle bg-raised/60 px-3 py-2">
                <div className="flex items-center justify-between">
                  <span className="text-[10px] text-ink-muted">Instancia</span>
                  <span className="font-mono text-[10px] text-sev-low">local</span>
                </div>
                <p className="mt-1 text-[9px] leading-relaxed text-ink-muted">
                  Cada despliegue usa su propia base SQLite.
                </p>
              </div>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
