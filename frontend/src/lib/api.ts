// Typed client for the Go API. Shapes mirror the sqlc-generated rows
// (camelCase JSON tags) and the handler DTOs in backend/internal/api.

export type Discipline = "swim" | "bike" | "run" | "strength" | "other";

export interface DailySummary {
  calendarDate: string;
  restingHr: number | null;
  minHr: number | null;
  maxHr: number | null;
  avgStress: number | null;
  maxStress: number | null;
  steps: number | null;
  stepGoal: number | null;
  totalKcal: number | null;
  activeKcal: number | null;
  bodyBatteryHigh: number | null;
  bodyBatteryLow: number | null;
  bodyBatteryLatest: number | null;
  bodyBatteryAtWake: number | null;
  moderateMinutes: number | null;
  vigorousMinutes: number | null;
  avgSpo2: number | null;
  avgRespiration: number | null;
  lastSyncedAt: string | null;
  updatedAt: string;
}

export interface Sleep {
  calendarDate: string;
  sleepStart: string | null;
  sleepEnd: string | null;
  totalSeconds: number | null;
  deepSeconds: number | null;
  lightSeconds: number | null;
  remSeconds: number | null;
  awakeSeconds: number | null;
  score: number | null;
  scoreQualifier: string | null;
  avgHr: number | null;
}

export interface HRV {
  calendarDate: string;
  lastNightAvg: number | null;
  lastNight5mHigh: number | null;
  weeklyAvg: number | null;
  status: string | null;
  baselineLow: number | null;
  baselineHigh: number | null;
}

export interface VO2Max {
  sport: "running" | "cycling";
  calendarDate: string;
  value: number;
}

export interface Weight {
  measuredAt: string;
  calendarDate: string;
  weightKg: number;
  bodyFatPct: number | null;
}

export interface DayLoad {
  date: string;
  load: number;
  fitness: number;
  fatigue: number;
  form: number;
}

export interface Settings {
  raceName: string | null;
  raceDate: string | null;
}

export interface Overview {
  mode: "garmin" | "demo";
  today: DailySummary | null;
  sleep: Sleep | null;
  hrv: HRV | null;
  vo2max: VO2Max[];
  weight: Weight | null;
  training: DayLoad | null;
  settings: Settings | null;
}

export interface DailyPoint {
  calendarDate: string;
  restingHr: number | null;
  avgStress: number | null;
  steps: number | null;
  bodyBatteryHigh: number | null;
  bodyBatteryLow: number | null;
  sleepScore: number | null;
  sleepSeconds: number | null;
  sleepDeepSeconds: number | null;
  sleepRemSeconds: number | null;
  hrv: number | null;
  hrvBaselineLow: number | null;
  hrvBaselineHigh: number | null;
}

export interface Activity {
  id: number;
  name: string;
  typeKey: string;
  discipline: Discipline;
  startTime: string;
  durationS: number;
  distanceM: number | null;
  elevationGainM: number | null;
  avgHr: number | null;
  avgPower: number | null;
  normPower: number | null;
  avgSpeedMps: number | null;
  tss: number | null;
  trainingLoad: number | null;
  aerobicTe: number | null;
}

export interface WeekVolume {
  weekStart: string;
  totalHours: number;
  discipline: Partial<Record<Discipline, { hours: number; km: number; sessions: number }>>;
}

export interface SyncSource {
  source: string;
  lastAttemptAt: string | null;
  lastSuccessAt: string | null;
  lastError: string | null;
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`/api${path}`, {
    ...init,
    headers: { "Content-Type": "application/json", ...init?.headers },
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(body.error ?? `Request failed (${res.status})`);
  return body as T;
}

export const api = {
  overview: () => request<Overview>("/overview"),
  daily: (days: number) => request<DailyPoint[]>(`/daily?days=${days}`),
  activities: (limit: number) => request<Activity[]>(`/activities?limit=${limit}`),
  trainingLoad: (days: number) => request<DayLoad[]>(`/training/load?days=${days}`),
  weeklyVolume: (weeks: number) => request<WeekVolume[]>(`/training/volume?weeks=${weeks}`),
  trends: (days: number) => request<{ vo2max: VO2Max[]; weights: Weight[] }>(`/trends?days=${days}`),
  status: () => request<{ mode: string; sources: SyncSource[] }>("/status"),
  sync: () => request<{ queued: boolean; reason?: string }>("/sync", { method: "POST" }),
  saveSettings: (s: { raceName: string; raceDate: string }) =>
    request<Settings>("/settings", { method: "PUT", body: JSON.stringify(s) }),
};

// Which react-query keys each server-side topic invalidates.
export const topicKeys: Record<string, string[][]> = {
  daily: [["overview"], ["daily"]],
  sleep: [["overview"], ["daily"]],
  hrv: [["overview"], ["daily"]],
  vo2max: [["overview"], ["trends"]],
  weight: [["overview"], ["trends"]],
  activities: [["overview"], ["activities"], ["trainingLoad"], ["weeklyVolume"]],
  settings: [["overview"]],
};
