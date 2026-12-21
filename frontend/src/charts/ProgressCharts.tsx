import { CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import type { VO2Max, Weight } from "../lib/api";
import { fmt, shortDate } from "../lib/format";
import { ChartCard, DataTable, Legend } from "../components/ui";
import { ChartTooltip, axisProps, gridProps } from "./ChartTooltip";

const margin = { top: 8, right: 8, left: -16, bottom: 0 };
const activeDot = { r: 4, stroke: "var(--surface)", strokeWidth: 2 };

/** Running and cycling VO2max wear the run/bike discipline colors. */
export function VO2MaxChart({ data }: { data: VO2Max[] }) {
  const byDate = new Map<string, { calendarDate: string; running?: number; cycling?: number }>();
  for (const v of data) {
    const row = byDate.get(v.calendarDate) ?? { calendarDate: v.calendarDate };
    row[v.sport] = v.value;
    byDate.set(v.calendarDate, row);
  }
  const rows = [...byDate.values()].sort((a, b) => a.calendarDate.localeCompare(b.calendarDate));
  const hasRun = rows.some((r) => r.running != null);
  const hasBike = rows.some((r) => r.cycling != null);

  return (
    <ChartCard
      title="VO₂max"
      subtitle="ml/kg/min · Garmin estimate"
      legend={
        <Legend
          items={[
            ...(hasRun ? [{ label: "Running", color: "var(--run)", shape: "line" as const }] : []),
            ...(hasBike ? [{ label: "Cycling", color: "var(--bike)", shape: "line" as const }] : []),
          ]}
        />
      }
      chart={
        <div className="h-48">
          {rows.length === 0 ? (
            <Empty />
          ) : (
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={rows} margin={margin}>
                <CartesianGrid {...gridProps} />
                <XAxis dataKey="calendarDate" {...axisProps} tickFormatter={shortDate} minTickGap={32} />
                <YAxis {...axisProps} axisLine={false} width={48} domain={[(v: number) => Math.floor(v - 1), (v: number) => Math.ceil(v + 1)]} allowDecimals={false} />
                <Tooltip
                  content={
                    <ChartTooltip
                      format={(p) => [
                        ...(hasRun ? [{ label: "Running", color: "var(--run)", value: fmt(p.running as number, 1) }] : []),
                        ...(hasBike ? [{ label: "Cycling", color: "var(--bike)", value: fmt(p.cycling as number, 1) }] : []),
                      ]}
                    />
                  }
                />
                {hasRun && <Line dataKey="running" stroke="var(--run)" strokeWidth={2} dot={false} activeDot={activeDot} connectNulls isAnimationActive={false} />}
                {hasBike && <Line dataKey="cycling" stroke="var(--bike)" strokeWidth={2} dot={false} activeDot={activeDot} connectNulls isAnimationActive={false} />}
              </LineChart>
            </ResponsiveContainer>
          )}
        </div>
      }
      table={
        <DataTable
          head={["Date", "Running", "Cycling"]}
          rows={[...rows].reverse().map((r) => [shortDate(r.calendarDate), fmt(r.running, 1), fmt(r.cycling, 1)])}
        />
      }
    />
  );
}

export function WeightChart({ data }: { data: Weight[] }) {
  return (
    <ChartCard
      title="Body weight"
      subtitle="kg · from Garmin Index or manual entries"
      chart={
        <div className="h-48">
          {data.length === 0 ? (
            <Empty />
          ) : (
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={data} margin={margin}>
                <CartesianGrid {...gridProps} />
                <XAxis dataKey="calendarDate" {...axisProps} tickFormatter={shortDate} minTickGap={32} />
                <YAxis {...axisProps} axisLine={false} width={48} domain={[(v: number) => Math.floor(v - 1), (v: number) => Math.ceil(v + 1)]} allowDecimals={false} />
                <Tooltip
                  content={
                    <ChartTooltip
                      format={(p) => [
                        { label: "Weight", color: "var(--accent)", value: `${fmt(p.weightKg as number, 1)} kg` },
                        ...(p.bodyFatPct != null ? [{ label: "Body fat", color: "transparent", value: `${fmt(p.bodyFatPct as number, 1)}%` }] : []),
                      ]}
                    />
                  }
                />
                <Line dataKey="weightKg" stroke="var(--accent)" strokeWidth={2} dot={false} activeDot={activeDot} isAnimationActive={false} />
              </LineChart>
            </ResponsiveContainer>
          )}
        </div>
      }
      table={
        <DataTable
          head={["Date", "Weight (kg)", "Body fat"]}
          rows={[...data].reverse().map((w) => [shortDate(w.calendarDate), fmt(w.weightKg, 1), w.bodyFatPct != null ? `${fmt(w.bodyFatPct, 1)}%` : "–"])}
        />
      }
    />
  );
}

function Empty() {
  return <div className="grid h-full place-items-center text-sm text-ink-2">No data yet</div>;
}
