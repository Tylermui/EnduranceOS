-- +goose Up

-- One row per calendar day from /usersummary-service/usersummary/daily.
CREATE TABLE daily_summaries (
    calendar_date        DATE PRIMARY KEY,
    resting_hr           INTEGER,
    min_hr               INTEGER,
    max_hr               INTEGER,
    avg_stress           INTEGER,
    max_stress           INTEGER,
    steps                INTEGER,
    step_goal            INTEGER,
    total_kcal           DOUBLE PRECISION,
    active_kcal          DOUBLE PRECISION,
    body_battery_high    INTEGER,
    body_battery_low     INTEGER,
    body_battery_latest  INTEGER,
    body_battery_at_wake INTEGER,
    moderate_minutes     INTEGER,
    vigorous_minutes     INTEGER,
    avg_spo2             DOUBLE PRECISION,
    avg_respiration      DOUBLE PRECISION,
    last_synced_at       TIMESTAMPTZ,
    raw                  JSONB,
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- One row per night from /sleep-service/sleep/dailySleepSummariesByDate.
CREATE TABLE sleeps (
    calendar_date    DATE PRIMARY KEY,
    sleep_start      TIMESTAMPTZ,
    sleep_end        TIMESTAMPTZ,
    total_seconds    INTEGER,
    deep_seconds     INTEGER,
    light_seconds    INTEGER,
    rem_seconds      INTEGER,
    awake_seconds    INTEGER,
    score            INTEGER,
    score_qualifier  TEXT,
    avg_hr           DOUBLE PRECISION,
    avg_respiration  DOUBLE PRECISION,
    avg_stress       DOUBLE PRECISION,
    raw              JSONB,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Overnight HRV from /hrv-service/hrv/daily/{from}/{to}.
CREATE TABLE hrv (
    calendar_date      DATE PRIMARY KEY,
    last_night_avg     INTEGER,
    last_night_5m_high INTEGER,
    weekly_avg         INTEGER,
    status             TEXT,
    baseline_low       INTEGER,
    baseline_high      INTEGER,
    raw                JSONB,
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- VO2max estimates from /metrics-service/metrics/maxmet/daily/{from}/{to}.
CREATE TABLE vo2max (
    calendar_date DATE NOT NULL,
    sport         TEXT NOT NULL, -- 'running' | 'cycling'
    value         DOUBLE PRECISION NOT NULL,
    PRIMARY KEY (calendar_date, sport)
);

-- Weigh-ins from /weight-service/weight/all/{from}/{to}.
CREATE TABLE weights (
    measured_at   TIMESTAMPTZ PRIMARY KEY,
    calendar_date DATE NOT NULL,
    weight_kg     DOUBLE PRECISION NOT NULL,
    body_fat_pct  DOUBLE PRECISION,
    muscle_kg     DOUBLE PRECISION
);

-- Workouts from /activitylist-service/activities/search/activities.
CREATE TABLE activities (
    id               BIGINT PRIMARY KEY,
    name             TEXT NOT NULL,
    type_key         TEXT NOT NULL,
    discipline       TEXT NOT NULL, -- swim | bike | run | strength | other
    start_time       TIMESTAMPTZ NOT NULL,
    duration_s       DOUBLE PRECISION NOT NULL DEFAULT 0,
    moving_s         DOUBLE PRECISION,
    distance_m       DOUBLE PRECISION,
    elevation_gain_m DOUBLE PRECISION,
    avg_hr           DOUBLE PRECISION,
    max_hr           DOUBLE PRECISION,
    avg_power        DOUBLE PRECISION,
    norm_power       DOUBLE PRECISION,
    avg_speed_mps    DOUBLE PRECISION,
    calories         DOUBLE PRECISION,
    tss              DOUBLE PRECISION,
    training_load    DOUBLE PRECISION,
    aerobic_te       DOUBLE PRECISION,
    anaerobic_te     DOUBLE PRECISION,
    raw              JSONB,
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX activities_start_time_idx ON activities (start_time DESC);

-- Bookkeeping for the background poller.
CREATE TABLE sync_state (
    source          TEXT PRIMARY KEY,
    last_attempt_at TIMESTAMPTZ,
    last_success_at TIMESTAMPTZ,
    last_error      TEXT
);

-- Single-row user settings (race target, etc.).
CREATE TABLE settings (
    id         INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    race_name  TEXT,
    race_date  DATE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO settings (id) VALUES (1);

-- +goose Down
DROP TABLE settings;
DROP TABLE sync_state;
DROP TABLE activities;
DROP TABLE weights;
DROP TABLE vo2max;
DROP TABLE hrv;
DROP TABLE sleeps;
DROP TABLE daily_summaries;
