import type { Discipline } from "./api";

export const DISCIPLINES: { key: Discipline; label: string; color: string }[] = [
  { key: "swim", label: "Swim", color: "var(--swim)" },
  { key: "bike", label: "Bike", color: "var(--bike)" },
  { key: "run", label: "Run", color: "var(--run)" },
  { key: "strength", label: "Strength", color: "var(--strength)" },
  { key: "other", label: "Other", color: "var(--other)" },
];

export const disciplineColor = (d: string) =>
  DISCIPLINES.find((x) => x.key === d)?.color ?? "var(--other)";

/** "2026-12-21T00:00:00Z" or "2026-12-21" → local Date at midnight of that calendar day. */
export function calendarDate(s: string): Date {
  const [y, m, d] = s.slice(0, 10).split("-").map(Number);
  return new Date(y, m - 1, d);
}

export const shortDate = (s: string) =>
  calendarDate(s).toLocaleDateString(undefined, { month: "short", day: "numeric" });

export function hoursMinutes(seconds: number | null | undefined): string {
  if (seconds == null) return "–";
  const h = Math.floor(seconds / 3600);
  const m = Math.round((seconds % 3600) / 60);
  return h > 0 ? `${h}h ${m.toString().padStart(2, "0")}m` : `${m}m`;
}

export function relativeTime(iso: string | null | undefined, now = Date.now()): string {
  if (!iso) return "never";
  const s = Math.round((now - new Date(iso).getTime()) / 1000);
  if (s < 45) return "just now";
  if (s < 3600) return `${Math.round(s / 60)} min ago`;
  if (s < 86400) return `${Math.round(s / 3600)} h ago`;
  return `${Math.round(s / 86400)} d ago`;
}

export function distance(m: number | null, d: Discipline): string {
  if (m == null || m === 0) return "–";
  return d === "swim" ? `${Math.round(m).toLocaleString()} m` : `${(m / 1000).toFixed(1)} km`;
}

/** Pace or speed, in the unit each sport uses. */
export function pace(mps: number | null, d: Discipline): string {
  if (!mps) return "–";
  if (d === "bike") return `${(mps * 3.6).toFixed(1)} km/h`;
  const per = d === "swim" ? 100 : 1000;
  const sec = per / mps;
  const mm = Math.floor(sec / 60);
  const ss = Math.round(sec % 60).toString().padStart(2, "0");
  return `${mm}:${ss} /${d === "swim" ? "100m" : "km"}`;
}

export const fmt = (n: number | null | undefined, digits = 0) =>
  n == null ? "–" : n.toLocaleString(undefined, { maximumFractionDigits: digits, minimumFractionDigits: digits });
