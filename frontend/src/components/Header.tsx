import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { api } from "../lib/api";
import { relativeTime } from "../lib/format";
import { useNow, type LiveState } from "../lib/live";

export function Header({
  live,
  mode,
  lastSyncedAt,
}: {
  live: LiveState;
  mode: "garmin" | "demo" | undefined;
  lastSyncedAt: string | null | undefined;
}) {
  const now = useNow();
  const [msg, setMsg] = useState<string | null>(null);
  const sync = useMutation({
    mutationFn: api.sync,
    onSuccess: (r) => setMsg(r.queued ? "Sync requested" : (r.reason ?? null)),
    onError: (e) => setMsg(e instanceof Error ? e.message : "Sync failed"),
    onSettled: () => setTimeout(() => setMsg(null), 4000),
  });

  return (
    <header className="flex flex-wrap items-center justify-between gap-3">
      <div className="flex items-center gap-3">
        <img src="/favicon.svg" alt="" className="h-8 w-8" />
        <div>
          <h1 className="text-lg font-semibold tracking-tight text-ink">EnduranceOS</h1>
          <p className="text-xs text-ink-2">Health & Ironman training dashboard</p>
        </div>
        {mode === "demo" && (
          <span className="rounded-full border border-line bg-surface-2 px-2 py-0.5 text-xs font-medium text-ink-2">
            Demo data
          </span>
        )}
      </div>

      <div className="flex items-center gap-3 text-xs text-ink-2">
        <span className="flex items-center gap-1.5" aria-live="polite">
          <span
            aria-hidden
            className={`h-2 w-2 rounded-full ${live.connected ? "live-dot" : ""}`}
            style={{ background: live.connected ? "var(--good)" : "var(--critical)" }}
          />
          {live.connected ? (live.syncing ? "Syncing…" : "Live") : "Reconnecting…"}
        </span>
        <span title={lastSyncedAt ?? undefined}>Watch synced {relativeTime(lastSyncedAt, now)}</span>
        <button
          onClick={() => sync.mutate()}
          disabled={sync.isPending || live.syncing}
          className="rounded-lg border border-line bg-surface px-3 py-1.5 font-medium text-ink hover:bg-surface-2 disabled:opacity-50"
        >
          Sync now
        </button>
        {msg && <span className="text-ink">{msg}</span>}
      </div>
      {live.lastError && (
        <p role="alert" className="w-full rounded-lg border border-line bg-surface px-3 py-2 text-xs text-critical">
          Last Garmin sync failed: {live.lastError}
        </p>
      )}
    </header>
  );
}
