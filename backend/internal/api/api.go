// Package api exposes the dashboard's JSON + Server-Sent Events HTTP API.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5"

	"enduranceos/internal/events"
	"enduranceos/internal/store/db"
)

// Trigger requests an immediate data refresh; returns false when throttled.
type Trigger interface{ TriggerNow() bool }

type Server struct {
	Q         *db.Queries
	Broker    *events.Broker
	Sync      Trigger // nil in demo mode
	Log       *slog.Logger
	TZ        *time.Location
	Mode      string // "garmin" | "demo"
	Origins   []string
	StaticDir string
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer)
	if len(s.Origins) > 0 {
		r.Use(cors.Handler(cors.Options{
			AllowedOrigins: s.Origins,
			AllowedMethods: []string{"GET", "POST", "PUT", "OPTIONS"},
			AllowedHeaders: []string{"Content-Type"},
		}))
	}

	r.Route("/api", func(r chi.Router) {
		r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, map[string]string{"status": "ok"}) })
		r.Get("/events", s.handleEvents) // long-lived; must not sit behind a timeout

		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(15 * time.Second))
			r.Get("/status", s.handleStatus)
			r.Get("/overview", s.handleOverview)
			r.Get("/daily", s.handleDaily)
			r.Get("/activities", s.handleActivities)
			r.Get("/training/load", s.handleTrainingLoad)
			r.Get("/training/volume", s.handleWeeklyVolume)
			r.Get("/trends", s.handleTrends)
			r.Get("/settings", s.handleGetSettings)
			r.Put("/settings", s.handlePutSettings)
			r.Post("/sync", s.handleSync)
		})
	})

	if s.StaticDir != "" {
		r.Handle("/*", spaHandler(s.StaticDir))
	}
	return r
}

// ---- helpers ----

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, status int, err error) {
	if status >= 500 {
		s.Log.Error("request failed", "path", r.URL.Path, "err", err)
		err = errors.New("internal error")
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// intParam reads a bounded positive integer query parameter.
func intParam(r *http.Request, name string, def, max int) (int, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > max {
		return 0, fmt.Errorf("%s must be an integer between 1 and %d", name, max)
	}
	return n, nil
}

// today returns the current local calendar date at midnight UTC, matching how
// calendar dates are stored.
func (s *Server) today() time.Time {
	n := time.Now().In(s.TZ)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// optional converts pgx.ErrNoRows into a nil result.
func optional[T any](v T, err error) (*T, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func spaHandler(dir string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if st, err := os.Stat(p); err != nil || st.IsDir() {
			if !strings.HasPrefix(r.URL.Path, "/assets/") {
				http.ServeFile(w, r, filepath.Join(dir, "index.html"))
				return
			}
		}
		fs.ServeHTTP(w, r)
	})
}
