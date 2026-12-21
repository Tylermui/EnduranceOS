-- ===== Writes (used by the syncer) =====

-- name: UpsertDailySummary :exec
INSERT INTO daily_summaries (
    calendar_date, resting_hr, min_hr, max_hr, avg_stress, max_stress, steps, step_goal,
    total_kcal, active_kcal, body_battery_high, body_battery_low, body_battery_latest,
    body_battery_at_wake, moderate_minutes, vigorous_minutes, avg_spo2, avg_respiration,
    last_synced_at, raw, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, now()
)
ON CONFLICT (calendar_date) DO UPDATE SET
    resting_hr = EXCLUDED.resting_hr,
    min_hr = EXCLUDED.min_hr,
    max_hr = EXCLUDED.max_hr,
    avg_stress = EXCLUDED.avg_stress,
    max_stress = EXCLUDED.max_stress,
    steps = EXCLUDED.steps,
    step_goal = EXCLUDED.step_goal,
    total_kcal = EXCLUDED.total_kcal,
    active_kcal = EXCLUDED.active_kcal,
    body_battery_high = EXCLUDED.body_battery_high,
    body_battery_low = EXCLUDED.body_battery_low,
    body_battery_latest = EXCLUDED.body_battery_latest,
    body_battery_at_wake = EXCLUDED.body_battery_at_wake,
    moderate_minutes = EXCLUDED.moderate_minutes,
    vigorous_minutes = EXCLUDED.vigorous_minutes,
    avg_spo2 = EXCLUDED.avg_spo2,
    avg_respiration = EXCLUDED.avg_respiration,
    last_synced_at = EXCLUDED.last_synced_at,
    raw = EXCLUDED.raw,
    updated_at = now();

-- name: UpsertSleep :exec
INSERT INTO sleeps (
    calendar_date, sleep_start, sleep_end, total_seconds, deep_seconds, light_seconds,
    rem_seconds, awake_seconds, score, score_qualifier, avg_hr, avg_respiration, avg_stress, raw, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, now()
)
ON CONFLICT (calendar_date) DO UPDATE SET
    sleep_start = EXCLUDED.sleep_start,
    sleep_end = EXCLUDED.sleep_end,
    total_seconds = EXCLUDED.total_seconds,
    deep_seconds = EXCLUDED.deep_seconds,
    light_seconds = EXCLUDED.light_seconds,
    rem_seconds = EXCLUDED.rem_seconds,
    awake_seconds = EXCLUDED.awake_seconds,
    score = EXCLUDED.score,
    score_qualifier = EXCLUDED.score_qualifier,
    avg_hr = EXCLUDED.avg_hr,
    avg_respiration = EXCLUDED.avg_respiration,
    avg_stress = EXCLUDED.avg_stress,
    raw = EXCLUDED.raw,
    updated_at = now();

-- name: UpsertHRV :exec
INSERT INTO hrv (
    calendar_date, last_night_avg, last_night_5m_high, weekly_avg, status, baseline_low, baseline_high, raw, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now())
ON CONFLICT (calendar_date) DO UPDATE SET
    last_night_avg = EXCLUDED.last_night_avg,
    last_night_5m_high = EXCLUDED.last_night_5m_high,
    weekly_avg = EXCLUDED.weekly_avg,
    status = EXCLUDED.status,
    baseline_low = EXCLUDED.baseline_low,
    baseline_high = EXCLUDED.baseline_high,
    raw = EXCLUDED.raw,
    updated_at = now();

-- name: UpsertVO2Max :exec
INSERT INTO vo2max (calendar_date, sport, value) VALUES ($1, $2, $3)
ON CONFLICT (calendar_date, sport) DO UPDATE SET value = EXCLUDED.value;

-- name: UpsertWeight :exec
INSERT INTO weights (measured_at, calendar_date, weight_kg, body_fat_pct, muscle_kg)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (measured_at) DO UPDATE SET
    weight_kg = EXCLUDED.weight_kg,
    body_fat_pct = EXCLUDED.body_fat_pct,
    muscle_kg = EXCLUDED.muscle_kg;

-- name: UpsertActivity :exec
INSERT INTO activities (
    id, name, type_key, discipline, start_time, duration_s, moving_s, distance_m, elevation_gain_m,
    avg_hr, max_hr, avg_power, norm_power, avg_speed_mps, calories, tss, training_load,
    aerobic_te, anaerobic_te, raw, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, now()
)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    type_key = EXCLUDED.type_key,
    discipline = EXCLUDED.discipline,
    start_time = EXCLUDED.start_time,
    duration_s = EXCLUDED.duration_s,
    moving_s = EXCLUDED.moving_s,
    distance_m = EXCLUDED.distance_m,
    elevation_gain_m = EXCLUDED.elevation_gain_m,
    avg_hr = EXCLUDED.avg_hr,
    max_hr = EXCLUDED.max_hr,
    avg_power = EXCLUDED.avg_power,
    norm_power = EXCLUDED.norm_power,
    avg_speed_mps = EXCLUDED.avg_speed_mps,
    calories = EXCLUDED.calories,
    tss = EXCLUDED.tss,
    training_load = EXCLUDED.training_load,
    aerobic_te = EXCLUDED.aerobic_te,
    anaerobic_te = EXCLUDED.anaerobic_te,
    raw = EXCLUDED.raw,
    updated_at = now();

-- name: RecordSyncAttempt :exec
INSERT INTO sync_state (source, last_attempt_at, last_success_at, last_error)
VALUES (@source, now(), CASE WHEN @succeeded::boolean THEN now() END, @last_error)
ON CONFLICT (source) DO UPDATE SET
    last_attempt_at = now(),
    last_success_at = CASE WHEN @succeeded::boolean THEN now() ELSE sync_state.last_success_at END,
    last_error = EXCLUDED.last_error;

-- name: CountActivities :one
SELECT count(*) FROM activities;

-- ===== Reads (used by the API) =====

-- name: GetLatestDailySummary :one
SELECT calendar_date, resting_hr, min_hr, max_hr, avg_stress, max_stress, steps, step_goal,
       total_kcal, active_kcal, body_battery_high, body_battery_low, body_battery_latest,
       body_battery_at_wake, moderate_minutes, vigorous_minutes, avg_spo2, avg_respiration,
       last_synced_at, updated_at
FROM daily_summaries
ORDER BY calendar_date DESC
LIMIT 1;

-- name: GetLatestSleep :one
SELECT calendar_date, sleep_start, sleep_end, total_seconds, deep_seconds, light_seconds,
       rem_seconds, awake_seconds, score, score_qualifier, avg_hr, avg_respiration, avg_stress
FROM sleeps
WHERE total_seconds IS NOT NULL AND total_seconds > 0
ORDER BY calendar_date DESC
LIMIT 1;

-- name: GetLatestHRV :one
SELECT calendar_date, last_night_avg, last_night_5m_high, weekly_avg, status, baseline_low, baseline_high
FROM hrv
WHERE last_night_avg IS NOT NULL
ORDER BY calendar_date DESC
LIMIT 1;

-- name: GetLatestVO2Max :many
SELECT DISTINCT ON (sport) sport, calendar_date, value
FROM vo2max
ORDER BY sport, calendar_date DESC;

-- name: GetLatestWeight :one
SELECT measured_at, calendar_date, weight_kg, body_fat_pct, muscle_kg
FROM weights
ORDER BY measured_at DESC
LIMIT 1;

-- name: ListDailySeries :many
-- One row per day in [from, to], joining the per-day health tables.
SELECT d::date AS calendar_date,
       ds.resting_hr,
       ds.avg_stress,
       ds.steps,
       ds.body_battery_high,
       ds.body_battery_low,
       s.score AS sleep_score,
       s.total_seconds AS sleep_seconds,
       s.deep_seconds AS sleep_deep_seconds,
       s.rem_seconds AS sleep_rem_seconds,
       h.last_night_avg AS hrv,
       h.baseline_low AS hrv_baseline_low,
       h.baseline_high AS hrv_baseline_high
FROM generate_series(@from_date::date, @to_date::date, interval '1 day') AS d
LEFT JOIN daily_summaries ds ON ds.calendar_date = d::date
LEFT JOIN sleeps s ON s.calendar_date = d::date
LEFT JOIN hrv h ON h.calendar_date = d::date
ORDER BY d;

-- name: ListActivities :many
SELECT id, name, type_key, discipline, start_time, duration_s, moving_s, distance_m, elevation_gain_m,
       avg_hr, max_hr, avg_power, norm_power, avg_speed_mps, calories, tss, training_load,
       aerobic_te, anaerobic_te
FROM activities
ORDER BY start_time DESC
LIMIT $1;

-- name: ListActivityLoadSince :many
-- Per-activity inputs for the fitness/fatigue model; aggregated per day in Go
-- so the load estimate logic lives in one place.
SELECT start_time, discipline, duration_s, avg_hr, tss, training_load
FROM activities
WHERE start_time >= $1
ORDER BY start_time;

-- name: ListWeeklyVolume :many
SELECT date_trunc('week', start_time)::date AS week_start,
       discipline,
       sum(duration_s)::double precision AS duration_s,
       coalesce(sum(distance_m), 0)::double precision AS distance_m,
       count(*)::integer AS sessions
FROM activities
WHERE start_time >= $1
GROUP BY week_start, discipline
ORDER BY week_start, discipline;

-- name: ListVO2Max :many
SELECT calendar_date, sport, value
FROM vo2max
WHERE calendar_date >= $1
ORDER BY calendar_date;

-- name: ListWeights :many
SELECT measured_at, calendar_date, weight_kg, body_fat_pct, muscle_kg
FROM weights
WHERE calendar_date >= $1
ORDER BY measured_at;

-- name: ListSyncState :many
SELECT source, last_attempt_at, last_success_at, last_error
FROM sync_state
ORDER BY source;

-- name: GetSettings :one
SELECT race_name, race_date, updated_at FROM settings WHERE id = 1;

-- name: UpdateSettings :one
UPDATE settings SET race_name = $1, race_date = $2, updated_at = now()
WHERE id = 1
RETURNING race_name, race_date, updated_at;
