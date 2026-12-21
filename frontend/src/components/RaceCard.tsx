import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { api, type DayLoad, type Settings } from "../lib/api";
import { calendarDate, fmt } from "../lib/format";
import { Card, StatusBadge, type Tone } from "./ui";

/** Interprets training form (TSB) in the context of the race countdown. */
export function formStatus(form: number): { tone: Tone; label: string; hint: string } {
  if (form > 25) return { tone: "warning", label: "Very fresh", hint: "Fitness may start to fade without load" };
  if (form >= 5) return { tone: "good", label: "Race ready", hint: "Fresh and fit — ideal on race week" };
  if (form >= -10) return { tone: "neutral", label: "Neutral", hint: "Maintaining" };
  if (form >= -30) return { tone: "good", label: "Productive", hint: "Building fitness" };
  return { tone: "critical", label: "Overreaching", hint: "High fatigue — prioritise recovery" };
}

export function RaceCard({ settings, training }: { settings: Settings | null; training: DayLoad | null }) {
  const [editing, setEditing] = useState(false);
  const qc = useQueryClient();
  const [name, setName] = useState(settings?.raceName ?? "");
  const [date, setDate] = useState(settings?.raceDate?.slice(0, 10) ?? "");
  const save = useMutation({
    mutationFn: api.saveSettings,
    onSuccess: () => {
      setEditing(false);
      qc.invalidateQueries({ queryKey: ["overview"] });
    },
  });

  const raceDay = settings?.raceDate ? calendarDate(settings.raceDate) : null;
  const today = new Date();
  today.setHours(0, 0, 0, 0);
  const daysOut = raceDay ? Math.round((raceDay.getTime() - today.getTime()) / 86_400_000) : null;
  const status = training ? formStatus(training.form) : null;

  return (
    <Card className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
      {editing ? (
        <form
          className="flex flex-wrap items-end gap-3"
          onSubmit={(e) => {
            e.preventDefault();
            save.mutate({ raceName: name, raceDate: date });
          }}
        >
          <label className="flex flex-col gap-1 text-xs text-ink-2">
            Race name
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              maxLength={120}
              placeholder="Ironman Lake Placid"
              className="rounded-lg border border-line bg-surface-2 px-3 py-1.5 text-sm text-ink"
            />
          </label>
          <label className="flex flex-col gap-1 text-xs text-ink-2">
            Race date
            <input
              type="date"
              value={date}
              onChange={(e) => setDate(e.target.value)}
              className="rounded-lg border border-line bg-surface-2 px-3 py-1.5 text-sm text-ink"
            />
          </label>
          <button className="rounded-lg bg-accent px-3 py-1.5 text-sm font-medium text-white" disabled={save.isPending}>
            Save
          </button>
          <button type="button" onClick={() => setEditing(false)} className="px-2 py-1.5 text-sm text-ink-2">
            Cancel
          </button>
          {save.error && <span className="text-xs text-critical">{(save.error as Error).message}</span>}
        </form>
      ) : (
        <div className="flex items-center gap-5">
          <div>
            <div className="text-xs font-medium tracking-wide text-ink-2 uppercase">A-race</div>
            <div className="text-xl font-semibold text-ink">{settings?.raceName ?? "No race set"}</div>
            {raceDay && (
              <div className="text-xs text-ink-2">
                {raceDay.toLocaleDateString(undefined, { weekday: "short", month: "long", day: "numeric", year: "numeric" })}
              </div>
            )}
            <button
              onClick={() => {
                setName(settings?.raceName ?? "");
                setDate(settings?.raceDate?.slice(0, 10) ?? "");
                setEditing(true);
              }}
className="mt-1 text-xs font-medium text-accent hover:underline">
              {settings?.raceName ? "Edit race" : "Set your race"}
            </button>
          </div>
          {daysOut != null && (
            <div className="border-l border-line pl-5">
              <div className="text-4xl font-semibold tracking-tight text-ink">{daysOut >= 0 ? daysOut : "—"}</div>
              <div className="text-xs text-ink-2">
                {daysOut > 0 ? `days to go · ${Math.floor(daysOut / 7)} weeks` : daysOut === 0 ? "Race day!" : "race complete"}
              </div>
            </div>
          )}
        </div>
      )}

      {training && status && (
        <div className="grid grid-cols-3 gap-4 sm:gap-8">
          <Metric label="Fitness" value={fmt(training.fitness)} swatch="var(--fitness)" />
          <Metric label="Fatigue" value={fmt(training.fatigue)} swatch="var(--fatigue)" />
          <div>
            <div className="text-xs text-ink-2">Form</div>
            <div className="text-2xl font-semibold text-ink">
              {training.form > 0 ? "+" : ""}
              {fmt(training.form)}
            </div>
            <StatusBadge tone={status.tone} label={status.label} />
            <div className="mt-0.5 text-xs text-ink-2">{status.hint}</div>
          </div>
        </div>
      )}
    </Card>
  );
}

function Metric({ label, value, swatch }: { label: string; value: string; swatch: string }) {
  return (
    <div>
      <div className="flex items-center gap-1.5 text-xs text-ink-2">
        <span className="h-0.5 w-3 rounded" style={{ background: swatch }} />
        {label}
      </div>
      <div className="text-2xl font-semibold text-ink">{value}</div>
    </div>
  );
}
