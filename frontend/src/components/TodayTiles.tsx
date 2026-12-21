import type { DailyPoint, Overview } from "../lib/api";
import { fmt, hoursMinutes } from "../lib/format";
import { Meter, StatTile, StatusBadge, type Tone } from "./ui";

function hrvTone(status: string | null | undefined): { tone: Tone; label: string } | null {
  switch (status?.toUpperCase()) {
    case "BALANCED":
      return { tone: "good", label: "Balanced" };
    case "UNBALANCED":
      return { tone: "warning", label: "Unbalanced" };
    case "LOW":
    case "POOR":
      return { tone: "critical", label: status === "LOW" ? "Low" : "Poor" };
    default:
      return null;
  }
}

function sleepTone(score: number | null | undefined): { tone: Tone; label: string } | null {
  if (score == null) return null;
  if (score >= 80) return { tone: "good", label: score >= 90 ? "Excellent" : "Good" };
  if (score >= 60) return { tone: "warning", label: "Fair" };
  return { tone: "critical", label: "Poor" };
}

function stressLabel(v: number | null | undefined): string {
  if (v == null) return "";
  if (v <= 25) return "Rest";
  if (v <= 50) return "Low";
  if (v <= 75) return "Medium";
  return "High";
}

/** Delta vs the trailing average of the previous `n` days, excluding today. */
function vsAverage(series: DailyPoint[], pick: (d: DailyPoint) => number | null, n = 7) {
  const prior = series.slice(-1 - n, -1).map(pick).filter((v): v is number => v != null);
  if (!prior.length) return null;
  return prior.reduce((a, b) => a + b, 0) / prior.length;
}

export function TodayTiles({ overview, series }: { overview: Overview; series: DailyPoint[] }) {
  const { today, sleep, hrv } = overview;
  const rhrAvg = vsAverage(series, (d) => d.restingHr);
  const rhrDelta = today?.restingHr != null && rhrAvg != null ? today.restingHr - rhrAvg : null;
  const hrvS = hrvTone(hrv?.status);
  const sleepS = sleepTone(sleep?.score);
  const bb = today?.bodyBatteryLatest;

  return (
    <div className="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
      <StatTile
        label="Resting HR"
        value={fmt(today?.restingHr)}
        unit="bpm"
        detail={
          rhrDelta != null
            ? `${rhrDelta > 0 ? "+" : ""}${fmt(rhrDelta, 1)} vs 7-day avg`
            : "7-day average unavailable"
        }
      />
      <StatTile
        label="HRV"
        value={fmt(hrv?.lastNightAvg)}
        unit="ms"
        status={hrvS && <StatusBadge {...hrvS} />}
        detail={hrv?.baselineLow != null ? `Baseline ${hrv.baselineLow}–${hrv.baselineHigh} · 7d ${fmt(hrv.weeklyAvg)}` : undefined}
      />
      <StatTile
        label="Sleep"
        value={fmt(sleep?.score)}
        unit="score"
        status={sleepS && <StatusBadge {...sleepS} />}
        detail={sleep ? `${hoursMinutes(sleep.totalSeconds)} · deep ${hoursMinutes(sleep.deepSeconds)}` : undefined}
      />
      <StatTile
        label="Body Battery"
        value={fmt(bb)}
        detail={today?.bodyBatteryHigh != null ? `High ${today.bodyBatteryHigh} · low ${fmt(today.bodyBatteryLow)}` : undefined}
      >
        {bb != null && <Meter value={bb} max={100} label="Body Battery" />}
      </StatTile>
      <StatTile
        label="Stress"
        value={fmt(today?.avgStress)}
        unit="avg"
        detail={today?.avgStress != null ? `${stressLabel(today.avgStress)} · peak ${fmt(today.maxStress)}` : undefined}
      />
      <StatTile
        label="Steps"
        value={fmt(today?.steps)}
        detail={today?.stepGoal ? `Goal ${fmt(today.stepGoal)}` : undefined}
      >
        {today?.steps != null && today.stepGoal ? <Meter value={today.steps} max={today.stepGoal} label="Steps toward goal" /> : null}
      </StatTile>
    </div>
  );
}
