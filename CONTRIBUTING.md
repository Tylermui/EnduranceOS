# Contributing

Thanks for helping out! The fastest way to get going is demo mode, which needs no Garmin account:

```bash
cp .env.example .env
make dev
```

## Ground rules

- **SQL first.** Change queries in `backend/internal/store/queries/*.sql` and schema via a new migration, then run `make sqlc`. Never edit `backend/internal/store/db/` by hand. CI fails if it's out of date.
- **Run `make test`** before opening a PR (gofmt, vet, Go tests, TypeScript type-check).
- **Never commit credentials** or real personal health data. Use demo mode for screenshots and fixtures.
- **Charts:** disciplines keep fixed colors (`--swim`, `--bike`, `--run`, …) everywhere; don't add dual-axis charts; every chart needs a Table view.
- Keep Garmin field mapping in `internal/syncer` and Garmin HTTP details in `internal/garmin`.

Bug reports are most useful with the output of `GET /api/status` and the server log, with any tokens removed.
