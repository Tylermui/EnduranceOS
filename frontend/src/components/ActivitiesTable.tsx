import type { Activity } from "../lib/api";
import { DISCIPLINES, disciplineColor, distance, fmt, hoursMinutes, pace } from "../lib/format";
import { Card, CardTitle } from "./ui";

export function ActivitiesTable({ data }: { data: Activity[] }) {
  return (
    <Card>
      <CardTitle title="Recent workouts" subtitle="Load = TSS when available, otherwise Garmin training load" />
      <div className="-mx-4 overflow-x-auto px-4 sm:-mx-5 sm:px-5">
        <table className="tabular w-full min-w-[640px] text-left text-sm">
          <thead className="text-xs text-ink-2">
            <tr>
              <th className="py-2 pr-3 font-medium">Workout</th>
              <th className="py-2 pr-3 font-medium">When</th>
              <th className="py-2 pr-3 text-right font-medium">Time</th>
              <th className="py-2 pr-3 text-right font-medium">Distance</th>
              <th className="py-2 pr-3 text-right font-medium">Pace / speed</th>
              <th className="py-2 pr-3 text-right font-medium">Avg HR</th>
              <th className="py-2 pr-3 text-right font-medium">NP</th>
              <th className="py-2 text-right font-medium">Load</th>
            </tr>
          </thead>
          <tbody>
            {data.map((a) => {
              const label = DISCIPLINES.find((d) => d.key === a.discipline)?.label ?? "Other";
              const load = a.tss ?? a.trainingLoad;
              return (
                <tr key={a.id} className="border-t border-line">
                  <td className="py-2 pr-3">
                    <div className="flex items-center gap-2">
                      <span className="h-2.5 w-2.5 shrink-0 rounded-sm" style={{ background: disciplineColor(a.discipline) }} />
                      <div className="min-w-0">
                        <div className="truncate font-medium text-ink">{a.name}</div>
                        <div className="text-xs text-ink-2">{label}</div>
                      </div>
                    </div>
                  </td>
                  <td className="py-2 pr-3 text-ink-2">
                    {new Date(a.startTime).toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" })}
                  </td>
                  <td className="py-2 pr-3 text-right text-ink">{hoursMinutes(a.durationS)}</td>
                  <td className="py-2 pr-3 text-right text-ink">{distance(a.distanceM, a.discipline)}</td>
                  <td className="py-2 pr-3 text-right text-ink">
                    {a.discipline === "strength" || a.discipline === "other" ? "–" : pace(a.avgSpeedMps, a.discipline)}
                  </td>
                  <td className="py-2 pr-3 text-right text-ink">{fmt(a.avgHr)}</td>
                  <td className="py-2 pr-3 text-right text-ink">{a.normPower ? `${fmt(a.normPower)} W` : "–"}</td>
                  <td className="py-2 text-right font-medium text-ink">{fmt(load)}</td>
                </tr>
              );
            })}
            {data.length === 0 && (
              <tr>
                <td colSpan={8} className="py-6 text-center text-ink-2">
                  No workouts synced yet
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </Card>
  );
}
