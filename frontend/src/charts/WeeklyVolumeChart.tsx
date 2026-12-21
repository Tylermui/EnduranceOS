import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import type { WeekVolume } from "../lib/api";
import { DISCIPLINES, fmt, shortDate } from "../lib/format";
import { ChartCard, DataTable, Legend } from "../components/ui";
import { ChartTooltip, axisProps, gridProps } from "./ChartTooltip";

export function WeeklyVolumeChart({ data }: { data: WeekVolume[] }) {
  const rows = data.map((w) => ({
    weekStart: w.weekStart,
    total: w.totalHours,
    ...Object.fromEntries(DISCIPLINES.map((d) => [d.key, w.discipline[d.key]?.hours ?? 0])),
  }));
  // Only show disciplines that actually appear, but keep their fixed colors.
  const present = DISCIPLINES.filter((d) => data.some((w) => (w.discipline[d.key]?.hours ?? 0) > 0));

  return (
    <ChartCard
      title="Weekly volume"
      subtitle="Hours per week by discipline (weeks start Monday)"
      legend={<Legend items={present.map((d) => ({ label: d.label, color: d.color }))} />}
      chart={
        <div className="h-64">
          <ResponsiveContainer width="100%" height="100%">
            <BarChart data={rows} margin={{ top: 8, right: 8, left: -16, bottom: 0 }} barCategoryGap="22%">
              <CartesianGrid {...gridProps} />
              <XAxis dataKey="weekStart" {...axisProps} tickFormatter={shortDate} minTickGap={24} />
              <YAxis {...axisProps} axisLine={false} width={48} unit="h" />
              <Tooltip
                cursor={{ fill: "var(--surface-2)" }}
                content={
                  <ChartTooltip
                    title={(l) => `Week of ${shortDate(l)}`}
                    format={(p) => [
                      ...present.map((d) => {
                        const v = data.find((w) => w.weekStart === p.weekStart)?.discipline[d.key];
                        return {
                          label: d.label,
                          color: d.color,
                          value: v ? `${fmt(v.hours, 1)} h · ${fmt(v.km, d.key === "swim" ? 1 : 0)} km` : "–",
                        };
                      }),
                      { label: "Total", color: "transparent", value: `${fmt(p.total as number, 1)} h` },
                    ]}
                  />
                }
              />
              {present.map((d, i) => (
                <Bar
                  key={d.key}
                  dataKey={d.key}
                  name={d.label}
                  stackId="v"
                  fill={d.color}
                  stroke="var(--surface)"
                  strokeWidth={1}
                  radius={i === present.length - 1 ? [4, 4, 0, 0] : 0}
                  isAnimationActive={false}
                />
              ))}
            </BarChart>
          </ResponsiveContainer>
        </div>
      }
      table={
        <DataTable
          head={["Week", ...present.map((d) => `${d.label} h`), "Total h"]}
          rows={[...data].reverse().map((w) => [
            shortDate(w.weekStart),
            ...present.map((d) => fmt(w.discipline[d.key]?.hours ?? 0, 1)),
            fmt(w.totalHours, 1),
          ])}
        />
      }
    />
  );
}
