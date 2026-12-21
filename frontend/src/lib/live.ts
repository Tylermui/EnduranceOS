import { useEffect, useState } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { topicKeys } from "./api";

export type LiveState = {
  connected: boolean;
  syncing: boolean;
  lastEventAt: Date | null;
  lastError: string | null;
};

/**
 * Subscribes to the backend's Server-Sent Events stream and invalidates the
 * affected queries whenever new Garmin data lands. EventSource reconnects on
 * its own (the server sends `retry: 5000`).
 */
export function useLiveUpdates(): LiveState {
  const qc = useQueryClient();
  const [state, setState] = useState<LiveState>({
    connected: false,
    syncing: false,
    lastEventAt: null,
    lastError: null,
  });

  useEffect(() => {
    const es = new EventSource("/api/events");
    let opened = false;

    es.onopen = () => {
      setState((s) => ({ ...s, connected: true }));
      // On a reconnect we may have missed events. Skip the first open so we
      // don't cancel the page's initial fetches.
      if (opened) qc.invalidateQueries(undefined, { cancelRefetch: false });
      opened = true;
    };
    es.onerror = () => setState((s) => ({ ...s, connected: false }));

    es.addEventListener("data", (e) => {
      const { topics } = JSON.parse((e as MessageEvent).data) as { topics: string[] };
      const keys = new Set<string>();
      for (const t of topics) for (const k of topicKeys[t] ?? []) keys.add(JSON.stringify(k));
      for (const k of keys) qc.invalidateQueries({ queryKey: JSON.parse(k) }, { cancelRefetch: false });
      setState((s) => ({ ...s, lastEventAt: new Date() }));
    });

    es.addEventListener("sync", (e) => {
      const ev = JSON.parse((e as MessageEvent).data) as { topics: string[]; error?: string };
      const started = ev.topics.includes("started");
      setState((s) => ({
        ...s,
        syncing: started,
        lastError: started ? s.lastError : (ev.error ?? null),
      }));
      if (!started) qc.invalidateQueries({ queryKey: ["status"] });
    });

    return () => es.close();
  }, [qc]);

  return state;
}

/** Re-renders every `ms` so relative timestamps ("2 min ago") stay fresh. */
export function useNow(ms = 30_000): number {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    const id = setInterval(() => setNow(Date.now()), ms);
    return () => clearInterval(id);
  }, [ms]);
  return now;
}
