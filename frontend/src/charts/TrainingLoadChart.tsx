import { Bar, BarChart, CartesianGrid, Cell, Line, LineChart, ReferenceLine, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import type { DayLoad } from "../lib/api";
import { fmt, shortDate } from "../lib/format";
import { ChartCard, DataTable, Legend } from "../components/ui";
import { ChartTooltip, axisProps, gridProps } from "./ChartTooltip";

/**
 * Fitness (CTL) and fatigue (ATL) share a unit (load/day), so they share one
 * axis. Form (TSB) is plotted in its own panel below, synced on hover, rather
 * than on a second y-scale.
 */
export function TrainingLoadChart({ data }: { data: DayLoad[] }) {
  const last = data[data.length - 1];
  const tooltip = (
    <Tooltip
      content={
        <ChartTooltip
          format={(p) => {
            const d = p as unknown as DayLoad;
            return [
              { label: "Fitness", color: "var(--fitness)", value: fmt(d.fitness, 1) },
              { label: "Fatigue", color: "var(--fatigue)", value: fmt(d.fatigue, 1) },
              { label: "Form", color: d.form >= 0 ? "var(--diverge-pos)" : "var(--diverge-neg)", value: fmt(d.form, 1) },
              { label: "Day load", color: "var(--other)", value: fmt(d.load) },
            ];
          }}
        />
      }
    />
  );

  return (
    <ChartCard
      title="Fitness, fatigue & form"
      subtitle="42-day fitness vs 7-day fatigue from daily training load. Form = yesterday's fitness − fatigue."
      legend={
        <Legend
          items={[
            { label: "Fitness (CTL)", color: "var(--fitness)", shape: "line" },
            { label: "Fatigue (ATL)", color: "var(--fatigue)", shape: "line" },
          ]}
        />
      }
      chart={
        <div>
          <div className="h-56">
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={data} syncId="load" margin={{ top: 8, right: 92, left: -16, bottom: 0 }}>
                <CartesianGrid {...gridProps} />
                <XAxis dataKey="date" hide />
                <YAxis {...axisProps} axisLine={false} width={48} />
                {tooltip}
                <Line
                  dataKey="fitness"
                  name="Fitness"
                  stroke="var(--fitness)"
                  strokeWidth={2}
                  dot={false}
                  activeDot={{ r: 4, stroke: "var(--surface)", strokeWidth: 2 }}
                  isAnimationActive={false}
                  label={endLabel(data.length, "Fitness")}
                />
                <Line
                  dataKey="fatigue"
                  name="Fatigue"
                  stroke="var(--fatigue)"
                  strokeWidth={2}
                  dot={false}
                  activeDot={{ r: 4, stroke: "var(--surface)", strokeWidth: 2 }}
                  isAnimationActive={false}
                  label={endLabel(data.length, "Fatigue")}
                />
              </LineChart>
            </ResponsiveContainer>
          </div>
          <div className="mt-1 text-xs text-ink-2">Form</div>
          <div className="h-24">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={data} syncId="load" margin={{ top: 4, right: 92, left: -16, bottom: 0 }}>
                <CartesianGrid {...gridProps} />
                <XAxis dataKey="date" {...axisProps} tickFormatter={shortDate} minTickGap={40} />
                <YAxis {...axisProps} axisLine={false} width={48} />
                <ReferenceLine y={0} stroke="var(--axis)" />
                {tooltip}
                <Bar dataKey="form" isAnimationActive={false} radius={[2, 2, 2, 2]}>
                  {data.map((d) => (
                    <Cell key={d.date} fill={d.form >= 0 ? "var(--diverge-pos)" : "var(--diverge-neg)"} />
                  ))}
                </Bar>
              </BarChart>
            </ResponsiveContainer>
          </div>
          {last && (
            <p className="mt-2 text-xs text-ink-2">
              Blue bars: fresher than your fitness baseline. Red bars: carrying fatigue. Today:{" "}
              <span className="tabular font-medium text-ink">{fmt(last.form, 1)}</span>
            </p>
          )}
        </div>
      }
      table={
        <DataTable
          head={["Date", "Load", "Fitness", "Fatigue", "Form"]}
          rows={[...data].reverse().map((d) => [shortDate(d.date), fmt(d.load), fmt(d.fitness, 1), fmt(d.fatigue, 1), fmt(d.form, 1)])}
        />
      }
    />
  );
}

/** Direct label on the final point only (selective labeling). */
function endLabel(n: number, name: string) {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  return (props: any) => {
    if (props.index !== n - 1) return <g />;
    return (
      <text x={props.x + 8} y={props.y} dy={4} fontSize={11} fill="var(--text-1)" className="tabular">
        {name} {Math.round(props.value)}
      </text>
    );
  };
}
