import { useState, type ReactNode } from "react";

export function Card({ children, className = "" }: { children: ReactNode; className?: string }) {
  return (
    <section className={`rounded-2xl border border-line bg-surface p-4 sm:p-5 ${className}`}>{children}</section>
  );
}

export function CardTitle({ title, subtitle, right }: { title: string; subtitle?: string; right?: ReactNode }) {
  return (
    <header className="mb-3 flex flex-wrap items-start justify-between gap-2">
      <div>
        <h2 className="text-sm font-semibold text-ink">{title}</h2>
        {subtitle && <p className="mt-0.5 text-xs text-ink-2">{subtitle}</p>}
      </div>
      {right}
    </header>
  );
}

/** A chart card with a Chart/Table switch so data is never color-only. */
export function ChartCard({
  title,
  subtitle,
  legend,
  chart,
  table,
  className = "",
}: {
  title: string;
  subtitle?: string;
  legend?: ReactNode;
  chart: ReactNode;
  table: ReactNode;
  className?: string;
}) {
  const [view, setView] = useState<"chart" | "table">("chart");
  return (
    <Card className={className}>
      <CardTitle
        title={title}
        subtitle={subtitle}
        right={
          <Segmented
            value={view}
            onChange={setView}
            options={[
              { value: "chart", label: "Chart" },
              { value: "table", label: "Table" },
            ]}
            size="sm"
          />
        }
      />
      {view === "chart" ? (
        <>
          {legend}
          {chart}
        </>
      ) : (
        <div className="max-h-72 overflow-auto">{table}</div>
      )}
    </Card>
  );
}

export function Legend({ items }: { items: { label: string; color: string; shape?: "line" | "box" | "band" }[] }) {
  return (
    <ul className="mb-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-ink-2">
      {items.map((i) => (
        <li key={i.label} className="flex items-center gap-1.5">
          {i.shape === "line" ? (
            <span className="h-0.5 w-3.5 rounded" style={{ background: i.color }} />
          ) : (
            <span
              className="h-2.5 w-2.5 rounded-sm"
              style={{ background: i.color, opacity: i.shape === "band" ? 1 : undefined }}
            />
          )}
          {i.label}
        </li>
      ))}
    </ul>
  );
}

export function Segmented<T extends string | number>({
  value,
  onChange,
  options,
  size = "md",
  label,
}: {
  value: T;
  onChange: (v: T) => void;
  options: { value: T; label: string }[];
  size?: "sm" | "md";
  label?: string;
}) {
  const pad = size === "sm" ? "px-2 py-0.5 text-xs" : "px-3 py-1 text-sm";
  return (
    <div role="radiogroup" aria-label={label} className="inline-flex rounded-lg bg-surface-2 p-0.5">
      {options.map((o) => (
        <button
          key={String(o.value)}
          role="radio"
          aria-checked={o.value === value}
          onClick={() => onChange(o.value)}
          className={`${pad} rounded-md font-medium transition-colors ${
            o.value === value ? "bg-surface text-ink shadow-sm" : "text-ink-2 hover:text-ink"
          }`}
        >
          {o.label}
        </button>
      ))}
    </div>
  );
}

export type Tone = "good" | "warning" | "serious" | "critical" | "neutral";

const toneIcon: Record<Tone, string> = {
  good: "✓",
  warning: "!",
  serious: "!",
  critical: "✕",
  neutral: "•",
};

/** Status always ships as icon + label, never color alone. */
export function StatusBadge({ tone, label }: { tone: Tone; label: string }) {
  const color = tone === "neutral" ? "var(--text-2)" : `var(--${tone})`;
  return (
    <span className="inline-flex items-center gap-1.5 text-xs font-medium text-ink">
      <span
        aria-hidden
        className="grid h-4 w-4 place-items-center rounded-full text-[10px] font-bold"
        style={{ background: color, color: tone === "warning" ? "#0b0b0b" : "#fff" }}
      >
        {toneIcon[tone]}
      </span>
      {label}
    </span>
  );
}

export function StatTile({
  label,
  value,
  unit,
  detail,
  status,
  children,
}: {
  label: string;
  value: ReactNode;
  unit?: string;
  detail?: ReactNode;
  status?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <Card className="flex min-w-0 flex-col gap-1.5">
      <div className="text-xs font-medium tracking-wide text-ink-2 uppercase">{label}</div>
      <div className="flex items-baseline gap-1">
        <span className="text-3xl font-semibold tracking-tight text-ink">{value}</span>
        {unit && <span className="text-sm text-ink-2">{unit}</span>}
      </div>
      {status}
      {detail && <div className="text-xs text-ink-2">{detail}</div>}
      {children}
    </Card>
  );
}

export function Meter({ value, max, color = "var(--accent)", label }: { value: number; max: number; color?: string; label: string }) {
  const pct = Math.max(0, Math.min(100, (value / max) * 100));
  return (
    <div
      role="meter"
      aria-label={label}
      aria-valuenow={value}
      aria-valuemin={0}
      aria-valuemax={max}
      className="h-1.5 w-full overflow-hidden rounded-full bg-surface-2"
    >
      <div className="h-full rounded-full" style={{ width: `${pct}%`, background: color }} />
    </div>
  );
}

export function DataTable({ head, rows }: { head: string[]; rows: (string | number)[][] }) {
  return (
    <table className="tabular w-full text-left text-xs">
      <thead className="sticky top-0 bg-surface text-ink-2">
        <tr>
          {head.map((h) => (
            <th key={h} className="py-1.5 pr-3 font-medium">
              {h}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((r, i) => (
          <tr key={i} className="border-t border-line">
            {r.map((c, j) => (
              <td key={j} className="py-1.5 pr-3 text-ink">
                {c}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

export function Skeleton({ className = "" }: { className?: string }) {
  return <div className={`animate-pulse rounded-lg bg-surface-2 ${className}`} />;
}

export function ErrorNote({ error }: { error: unknown }) {
  return (
    <p role="alert" className="text-sm text-critical">
      {error instanceof Error ? error.message : "Something went wrong"}
    </p>
  );
}
