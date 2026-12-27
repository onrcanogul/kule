import type { ButtonHTMLAttributes, CSSProperties, ReactNode } from 'react';
import { t } from '../i18n/tr';
import { look, statusLabel, type StatusLike } from '../lib/status';

export function Pane({ title, side, level = 2, className = '', children, ...rest }: {
  title: ReactNode;
  side?: ReactNode;
  level?: 1 | 2;
  className?: string;
  children: ReactNode;
  'aria-label'?: string;
}) {
  const Heading = level === 1 ? 'h1' : 'h2';
  return (
    <section className={`pane ${className}`} {...rest}>
      <div className="pane-head">
        <Heading className="pane-title">{title}</Heading>
        {side && <span className="pane-side">{side}</span>}
      </div>
      {children}
    </section>
  );
}

export function Marker({ task }: { task: StatusLike }) {
  const { shape, color } = look(task);
  return <span className="marker" data-shape={shape} style={{ '--mark': color } as CSSProperties} aria-hidden="true" />;
}

export function StatusText({ task, now, className = '' }: { task: StatusLike; now: Date; className?: string }) {
  return <span className={className} style={{ color: look(task).text }}>{statusLabel(task, now)}</span>;
}

export type ButtonVariant = 'primary' | 'plain' | 'outline' | 'quiet';

export function Button({ variant = 'plain', hint, block = false, children, ...rest }: {
  variant?: ButtonVariant;
  hint?: string;
  block?: boolean;
} & ButtonHTMLAttributes<HTMLButtonElement>) {
  return (
    <button type="button" className="btn" data-variant={variant} data-block={block} {...rest}>
      {children}
      {hint && <span className="btn-hint" aria-hidden="true">{hint}</span>}
    </button>
  );
}

export function Kbd({ children }: { children: ReactNode }) {
  return <kbd className="kbd">{children}</kbd>;
}

export function Switch({ on, onChange, children, disabled }: {
  on: boolean;
  onChange: (on: boolean) => void;
  children: ReactNode;
  disabled?: boolean;
}) {
  return (
    <button type="button" role="switch" aria-checked={on} className="switch" disabled={disabled} onClick={() => onChange(!on)}>
      <span className="switch-rail" aria-hidden="true"><span className="switch-knob" /></span>
      {children}
    </button>
  );
}

export function Stepper({ value, min, max, onChange }: {
  value: number;
  min: number;
  max: number;
  onChange: (value: number) => void;
}) {
  return (
    <span className="stepper">
      {t('stepper.before')}
      <button type="button" aria-label={t('stepper.less')} disabled={value <= min} onClick={() => onChange(value - 1)}>-</button>
      <span className="stepper-value" aria-live="polite">{value}</span>
      <button type="button" aria-label={t('stepper.more')} disabled={value >= max} onClick={() => onChange(value + 1)}>+</button>
      {t('stepper.after')}
    </span>
  );
}

export function ProgressBar({ done, total }: { done: number; total: number }) {
  return (
    <span className="progress" aria-hidden="true">
      <span style={{ width: total ? `${(done / total) * 100}%` : 0 }} />
    </span>
  );
}

export function Segments({ done }: { done: boolean[] }) {
  return (
    <span className="segments" aria-hidden="true">
      {done.map((d, i) => <span key={i} data-done={d} />)}
    </span>
  );
}

export function Dot({ color, children }: { color: string; children: ReactNode }) {
  return <span className="with-dot" style={{ color }}><span className="dot" aria-hidden="true" />{children}</span>;
}

export function Field({ name, children }: { name: string; children: ReactNode }) {
  return <><dt className="dim">{name}</dt><dd>{children}</dd></>;
}
