import { Area, Bar, BarChart, CartesianGrid, ComposedChart, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import type { DailyPoint } from "../lib/api";
import { fmt, hoursMinutes, shortDate } from "../lib/format";
import { ChartCard, DataTable, Legend } from "../components/ui";
import { ChartTooltip, axisProps, gridProps } from "./ChartTooltip";

const margin = { top: 8, right: 8, left: -16, bottom: 0 };
const activeDot = { r: 4, stroke: "var(--surface)", strokeWidth: 2 };

/** Overnight HRV against Garmin's personal baseline band. */
export function HRVChart({ data }: { data: DailyPoint[] }) {
  const rows = data.map((d) => ({
    ...d,
    band: d.hrvBaselineLow != null && d.hrvBaselineHigh != null ? [d.hrvBaselineLow, d.hrvBaselineHigh] : null,
  }));
  return (
    <ChartCard
      title="Overnight HRV"
      subtitle="ms · shaded band is your balanced baseline"
      legend={
        <Legend
          items={[
            { label: "HRV", color: "var(--accent)", shape: "line" },
            { label: "Baseline range", color: "var(--band)", shape: "band" },
          ]}
        />
      }
      chart={
        <div className="h-48">
          <ResponsiveContainer width="100%" height="100%">
            <ComposedChart data={rows} margin={margin}>
              <CartesianGrid {...gridProps} />
              <XAxis dataKey="calendarDate" {...axisProps} tickFormatter={shortDate} minTickGap={32} />
              <YAxis {...axisProps} axisLine={false} width={48} domain={[(v: number) => Math.floor(v - 5), (v: number) => Math.ceil(v + 5)]} />
              <Tooltip
                content={
                  <ChartTooltip
                    format={(p) => {
                      const d = p as unknown as DailyPoint;
                      return [
                        { label: "HRV", color: "var(--accent)", value: d.hrv != null ? `${d.hrv} ms` : "–" },
                        {
                          label: "Baseline",
                          color: "var(--band)",
                          value: d.hrvBaselineLow != null ? `${d.hrvBaselineLow}–${d.hrvBaselineHigh} ms` : "–",
                        },
                      ];
                    }}
                  />
                }
              />
              <Area dataKey="band" stroke="none" fill="var(--band)" isAnimationActive={false} connectNulls activeDot={false} />
              <Line dataKey="hrv" stroke="var(--accent)" strokeWidth={2} dot={false} activeDot={activeDot} connectNulls isAnimationActive={false} />
            </ComposedChart>
          </ResponsiveContainer>
        </div>
      }
      table={
        <DataTable
          head={["Date", "HRV", "Baseline"]}
          rows={[...data].reverse().map((d) => [
            shortDate(d.calendarDate),
            fmt(d.hrv),
            d.hrvBaselineLow != null ? `${d.hrvBaselineLow}–${d.hrvBaselineHigh}` : "–",
          ])}
        />
      }
    />
  );
}

export function RestingHRChart({ data }: { data: DailyPoint[] }) {
  return (
    <ChartCard
      title="Resting heart rate"
      subtitle="bpm · rising trend can signal fatigue"
      chart={
        <div className="h-48">
          <ResponsiveContainer width="100%" height="100%">
            <LineChart data={data} margin={margin}>
              <CartesianGrid {...gridProps} />
              <XAxis dataKey="calendarDate" {...axisProps} tickFormatter={shortDate} minTickGap={32} />
              <YAxis {...axisProps} axisLine={false} width={48} domain={[(v: number) => Math.floor(v - 2), (v: number) => Math.ceil(v + 2)]} allowDecimals={false} />
              <Tooltip
                content={
                  <ChartTooltip
                    format={(p) => [
                      { label: "Resting HR", color: "var(--accent)", value: p.restingHr != null ? `${p.restingHr} bpm` : "–" },
                    ]}
                  />
                }
              />
              <Line dataKey="restingHr" stroke="var(--accent)" strokeWidth={2} dot={false} activeDot={activeDot} connectNulls isAnimationActive={false} />
            </LineChart>
          </ResponsiveContainer>
        </div>
      }
      table={
        <DataTable
          head={["Date", "Resting HR", "Avg stress"]}
          rows={[...data].reverse().map((d) => [shortDate(d.calendarDate), fmt(d.restingHr), fmt(d.avgStress)])}
        />
      }
    />
  );
}

export function SleepChart({ data }: { data: DailyPoint[] }) {
  const rows = data.map((d) => ({ ...d, hours: d.sleepSeconds != null ? d.sleepSeconds / 3600 : null }));
  return (
    <ChartCard
      title="Sleep"
      subtitle="Hours asleep per night · score in tooltip"
      chart={
        <div className="h-48">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={rows} margin={margin} barCategoryGap={data.length > 60 ? 1 : "20%"}>
              <CartesianGrid {...gridProps} />
              <XAxis dataKey="calendarDate" {...axisProps} tickFormatter={shortDate} minTickGap={32} />
              <YAxis {...axisProps} axisLine={false} width={48} unit="h" domain={[0, (v: number) => Math.max(9, Math.ceil(v))]} allowDecimals={false} />
              <Tooltip
                cursor={{ fill: "var(--surface-2)" }}
                content={
                  <ChartTooltip
                    format={(p) => {
                      const d = p as unknown as DailyPoint;
                      return [
                        { label: "Asleep", color: "var(--accent)", value: hoursMinutes(d.sleepSeconds) },
                        { label: "Deep", color: "transparent", value: hoursMinutes(d.sleepDeepSeconds) },
                        { label: "REM", color: "transparent", value: hoursMinutes(d.sleepRemSeconds) },
                        { label: "Score", color: "transparent", value: fmt(d.sleepScore) },
                      ];
                    }}
                  />
                }
              />
              <Bar dataKey="hours" fill="var(--accent)" radius={[4, 4, 0, 0]} isAnimationActive={false} />
            </BarChart>
          </ResponsiveContainer>
        </div>
      }
      table={
        <DataTable
          head={["Date", "Asleep", "Deep", "REM", "Score"]}
          rows={[...data].reverse().map((d) => [
            shortDate(d.calendarDate),
            hoursMinutes(d.sleepSeconds),
            hoursMinutes(d.sleepDeepSeconds),
            hoursMinutes(d.sleepRemSeconds),
            fmt(d.sleepScore),
          ])}
        />
      }
    />
  );
}
