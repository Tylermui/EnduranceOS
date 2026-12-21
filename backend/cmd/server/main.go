// Command server runs the EnduranceOS API, Garmin poller and (optionally)
// serves the built frontend.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // TZ_NAME must work in minimal containers without zoneinfo

	"enduranceos/internal/api"
	"enduranceos/internal/config"
	"enduranceos/internal/demo"
	"enduranceos/internal/events"
	"enduranceos/internal/garmin"
	"enduranceos/internal/store"
	"enduranceos/internal/store/db"
	"enduranceos/internal/syncer"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	q := db.New(pool)
	broker := events.NewBroker()

	srv := &api.Server{
		Q: q, Broker: broker, Log: log, TZ: cfg.UserTimezone,
		Origins: cfg.CORSOrigins, StaticDir: cfg.StaticDir,
	}

	if cfg.DemoMode {
		srv.Mode = "demo"
		log.Info("running in DEMO mode (no Garmin credentials); set GARMIN_API_KEY to use real data")
		go demo.New(q, broker, log, cfg.UserTimezone).Run(ctx, cfg.BackfillDays)
	} else {
		srv.Mode = "garmin"
		gc := garmin.NewClient(cfg.GarminBaseURL, cfg.GarminAPIKey, cfg.GarminAccessToken)
		s := syncer.New(q, gc, broker, log, cfg.PollInterval, cfg.BackfillDays, cfg.UserTimezone)
		srv.Sync = s
		go s.Run(ctx)
	}

	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
		// No WriteTimeout: /api/events is a long-lived SSE stream.
		IdleTimeout: 120 * time.Second,
		// Cancel request contexts on shutdown so SSE streams close promptly.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "mode", srv.Mode)
		errCh <- httpSrv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return httpSrv.Shutdown(shutdownCtx)
}
