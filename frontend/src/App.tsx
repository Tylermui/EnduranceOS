import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { api } from "./lib/api";
import { useLiveUpdates } from "./lib/live";
import { Header } from "./components/Header";
import { RaceCard } from "./components/RaceCard";
import { TodayTiles } from "./components/TodayTiles";
import { ActivitiesTable } from "./components/ActivitiesTable";
import { ErrorNote, Segmented, Skeleton } from "./components/ui";
import { TrainingLoadChart } from "./charts/TrainingLoadChart";
import { WeeklyVolumeChart } from "./charts/WeeklyVolumeChart";
import { HRVChart, RestingHRChart, SleepChart } from "./charts/RecoveryCharts";
import { VO2MaxChart, WeightChart } from "./charts/ProgressCharts";

const RANGES = [
  { value: 30, label: "30d" },
  { value: 90, label: "90d" },
  { value: 180, label: "180d" },
  { value: 365, label: "1y" },
];

export default function App() {
  const live = useLiveUpdates();
  const [range, setRange] = useState(90);

  const overview = useQuery({ queryKey: ["overview"], queryFn: api.overview });
  const daily = useQuery({ queryKey: ["daily", range], queryFn: () => api.daily(range) });
  const load = useQuery({ queryKey: ["trainingLoad", range], queryFn: () => api.trainingLoad(range) });
  const volume = useQuery({
    queryKey: ["weeklyVolume", range],
    queryFn: () => api.weeklyVolume(Math.max(4, Math.ceil(range / 7))),
  });
  const trends = useQuery({ queryKey: ["trends", range], queryFn: () => api.trends(Math.max(range, 90)) });
  const activities = useQuery({ queryKey: ["activities"], queryFn: () => api.activities(15) });

  return (
    <div className="mx-auto flex max-w-7xl flex-col gap-4 px-4 py-5 sm:px-6 lg:py-8">
      <Header live={live} mode={overview.data?.mode} lastSyncedAt={overview.data?.today?.lastSyncedAt} />

      {overview.error ? (
        <ErrorNote error={overview.error} />
      ) : overview.data ? (
        <>
          <RaceCard settings={overview.data.settings} training={overview.data.training} />
          <TodayTiles overview={overview.data} series={daily.data ?? []} />
        </>
      ) : (
        <>
          <Skeleton className="h-28" />
          <div className="grid grid-cols-2 gap-3 md:grid-cols-3 xl:grid-cols-6">
            {Array.from({ length: 6 }, (_, i) => (
              <Skeleton key={i} className="h-32" />
            ))}
          </div>
        </>
      )}

      <div className="mt-2 flex flex-wrap items-center justify-between gap-2">
        <h2 className="text-base font-semibold text-ink">Trends</h2>
        <Segmented label="Time range" value={range} onChange={setRange} options={RANGES} />
      </div>

      <div className="grid gap-4 lg:grid-cols-5">
        <div className="lg:col-span-3">
          {load.data ? <TrainingLoadChart data={load.data} /> : <Skeleton className="h-96" />}
        </div>
        <div className="lg:col-span-2">
          {volume.data ? <WeeklyVolumeChart data={volume.data} /> : <Skeleton className="h-96" />}
        </div>
      </div>

      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {daily.data ? (
          <>
            <HRVChart data={daily.data} />
            <RestingHRChart data={daily.data} />
            <SleepChart data={daily.data} />
          </>
        ) : (
          Array.from({ length: 3 }, (_, i) => <Skeleton key={i} className="h-64" />)
        )}
      </div>

      <div className="grid gap-4 md:grid-cols-2">
        {trends.data ? (
          <>
            <VO2MaxChart data={trends.data.vo2max} />
            <WeightChart data={trends.data.weights} />
          </>
        ) : (
          Array.from({ length: 2 }, (_, i) => <Skeleton key={i} className="h-64" />)
        )}
      </div>

      {activities.data ? <ActivitiesTable data={activities.data} /> : <Skeleton className="h-72" />}

      <footer className="py-4 text-center text-xs text-ink-2">
        EnduranceOS · open source · data from the Garmin Connect Personal API. Not affiliated with Garmin.
      </footer>
    </div>
  );
}
