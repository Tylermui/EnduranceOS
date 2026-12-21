# EnduranceOS

A self-hosted, open-source dashboard for your Garmin health data and triathlon training. It brings recovery (HRV, resting HR, sleep, Body Battery, stress) and training load (fitness, fatigue, form, weekly swim/bike/run volume) into one live view. It was built for an Ironman build, but works for any endurance athlete.

- **Live updates.** A background worker polls Garmin, and the browser updates over Server-Sent Events as soon as new data lands.
- **Race countdown and form.** Set your A-race; the dashboard shows days to go and whether your current form (TSB) means you're building, overreaching, or race-ready.
- **Your data stays with you.** Everything is stored in your own Postgres. The full Garmin payload is kept in `raw` JSONB columns, so you can add new metrics later without re-syncing.
- **Demo mode.** Without Garmin credentials it generates a realistic 6-month Ironman block, so you can try it (or contribute) in one command.

| Layer | Tech |
| --- | --- |
| Frontend | React 19 + TypeScript, Vite, Tailwind CSS v4, Recharts, TanStack Query |
| Backend | Go, chi router, Server-Sent Events |
| Database | PostgreSQL 17, migrations with goose |
| Queries | SQLC (type-safe Go generated from SQL) |

## Quick start

Requirements: Docker, Go 1.27+, Node 22+.

```bash
git clone <your-fork-url> enduranceos && cd enduranceos
cp .env.example .env          # leave GARMIN_API_KEY empty for demo mode
make dev                      # Postgres in Docker + API on :8080 + web on :5173
```

Open http://localhost:5173.

To run everything in containers instead (the API serves the built frontend on :8080):

```bash
make docker
```

## Connecting your Garmin account

EnduranceOS uses Garmin's official **Connect Personal API**, a free, self-serve tier for accessing your own data. It needs no business application or approval.

1. Sign in at https://connect.garmin.com/app/settings/personalApiToken and create a personal API key.
2. Put it in `.env` as `GARMIN_API_KEY=...` and restart the API.

The server exchanges the key for short-lived access tokens and refreshes them automatically. On first start it imports `BACKFILL_DAYS` (default 180) of history, then polls every `POLL_INTERVAL` (default 5 min).

> **What "real-time" means here:** the Personal API is pull-only, and Garmin only has new data after your watch syncs to the Garmin Connect app. Expect updates within one poll interval of a watch sync. The **Sync now** button triggers an immediate poll.

Treat your API key like a password. It's read from the environment only, and `.env` is git-ignored.

## What's on the dashboard

| Section | Source (Personal API) |
| --- | --- |
| Resting HR, stress, steps, Body Battery | `/usersummary-service/usersummary/daily` |
| Sleep duration, stages, score | `/sleep-service/sleep/dailySleepSummariesByDate` |
| Overnight HRV and baseline band | `/hrv-service/hrv/daily/{from}/{to}` |
| VO₂max (run and bike) | `/metrics-service/metrics/maxmet/daily/{from}/{to}` |
| Weight and body fat | `/weight-service/weight/all/{from}/{to}` |
| Workouts, weekly volume, training load | `/activitylist-service/activities/search/activities` |

### Training load model

Fitness (CTL) and fatigue (ATL) are exponentially weighted averages of daily load, with 42- and 7-day time constants. Form (TSB) is yesterday's fitness minus fatigue. Each workout's load is, in order of preference:

1. **TSS**, when Garmin computed it (usually power-based rides).
2. Garmin's **training load** (EPOC-based), available for most sports on modern watches.
3. A duration-based estimate (50 per hour) as a last resort.

The logic is in [`backend/internal/training`](backend/internal/training/training.go) and is unit-tested.

## Project layout

```
backend/
  cmd/server/            entrypoint: config, DB, poller, HTTP server
  internal/garmin/       Personal API client (token exchange, endpoints, DTOs)
  internal/syncer/       backfill + polling, change detection → events
  internal/demo/         synthetic data generator for demo mode
  internal/training/     discipline mapping, CTL/ATL/TSB model
  internal/events/       SSE fan-out broker
  internal/api/          chi routes and handlers
  internal/store/
    migrations/          goose SQL migrations (also sqlc's schema)
    queries/             SQL queries → sqlc
    db/                  generated code (do not edit)
frontend/
  src/lib/               API client, SSE hook, formatters
  src/components/        layout, stat tiles, race card, tables
  src/charts/            Recharts visualizations
```

## API

| Method | Path | Description |
| --- | --- | --- |
| GET | `/api/overview` | Today's snapshot, latest sleep/HRV/VO₂max/weight, training status, race settings |
| GET | `/api/daily?days=90` | Daily health series |
| GET | `/api/training/load?days=120` | Daily load, fitness, fatigue, form |
| GET | `/api/training/volume?weeks=16` | Weekly hours/km/sessions per discipline |
| GET | `/api/activities?limit=20` | Recent workouts |
| GET | `/api/trends?days=365` | VO₂max and weight history |
| GET/PUT | `/api/settings` | Race name and date |
| POST | `/api/sync` | Trigger an immediate Garmin poll (rate-limited) |
| GET | `/api/events` | Server-Sent Events stream (`data` and `sync` events) |
| GET | `/api/status` | Per-dataset last sync time and errors |

## Development

```bash
make help     # list targets
make sqlc     # regenerate Go after editing SQL in backend/internal/store/queries
make test     # go vet + go test + TypeScript type-check
```

To add a metric:

1. Add a migration in `backend/internal/store/migrations`.
2. Add queries in `queries/` and run `make sqlc`.
3. Map the Garmin field in `internal/syncer/datasets.go`. The full Garmin schema is in the [Personal API Swagger docs](https://developer.garmin.com/gc-developer-program/personal/swagger-docs/).
4. Expose it from `internal/api`, and chart it in `frontend/src/charts`.

## Security notes

EnduranceOS is designed as a **single-user, self-hosted** app and has no login. By default Docker binds only to `127.0.0.1`. If you expose it beyond your machine, put it behind a reverse proxy with authentication (for example Caddy or nginx with basic auth, Tailscale, or Cloudflare Access).

## Disclaimer

Not affiliated with or endorsed by Garmin. Garmin, Garmin Connect, and Body Battery are trademarks of Garmin Ltd. This is not a medical device. Don't make health decisions based solely on it.

## License

[MIT](LICENSE)
