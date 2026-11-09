import type { ReactNode } from 'react';

interface PanelProps {
  title: string;
  subtitle?: string;
  actions?: ReactNode;
  children: ReactNode;
  className?: string;
  contentClassName?: string;
}

export function Panel({
  title,
  subtitle,
  actions,
  children,
  className = '',
  contentClassName = '',
}: PanelProps) {
  return (
    <section className={`panel ${className}`}>
      <div className="mb-4 flex items-start justify-between gap-3">
        <div className="min-w-0">
          <h2 className="panel__title">{title}</h2>
          {subtitle && <p className="mt-1.5 text-[11px] text-ink-muted">{subtitle}</p>}
        </div>
        {actions && <div className="shrink-0">{actions}</div>}
      </div>
      <div className={contentClassName}>{children}</div>
    </section>
  );
}
