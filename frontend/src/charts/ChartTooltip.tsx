import type { TooltipProps } from "recharts";
import { shortDate } from "../lib/format";

type Row = { label: string; color: string; value: string };

/**
 * Shared tooltip body. Values wear text ink; the colored swatch carries
 * identity. `format` turns the raw payload into display rows.
 */
export function ChartTooltip({
  active,
  payload,
  label,
  format,
  title,
}: TooltipProps<number, string> & {
  format?: (p: Record<string, unknown>) => Row[];
  title?: (label: string) => string;
}) {
  if (!active || !payload?.length) return null;
  const rows: Row[] = format
    ? format(payload[0].payload as Record<string, unknown>)
    : payload.map((p) => ({
        label: String(p.name ?? ""),
        color: String(p.color ?? "var(--text-2)"),
        value: p.value == null ? "–" : String(p.value),
      }));
  return (
    <div className="rounded-lg border border-line bg-surface px-3 py-2 text-xs shadow-lg">
      <div className="mb-1 font-medium text-ink">{title ? title(String(label)) : shortDate(String(label))}</div>
      {rows.map((r) => (
        <div key={r.label} className="flex items-center justify-between gap-4">
          <span className="flex items-center gap-1.5 text-ink-2">
            <span className="h-2 w-2 rounded-sm" style={{ background: r.color }} />
            {r.label}
          </span>
          <span className="tabular font-medium text-ink">{r.value}</span>
        </div>
      ))}
    </div>
  );
}

export const axisProps = {
  tickLine: false,
  axisLine: { stroke: "var(--axis)" },
  tick: { fontSize: 11 },
} as const;

export const gridProps = {
  stroke: "var(--grid)",
  vertical: false,
} as const;
