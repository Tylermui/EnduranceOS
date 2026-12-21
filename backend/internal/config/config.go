// Package config loads runtime settings from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr        string
	DatabaseURL string

	// Garmin Personal API. Either an API key (exchanged for short-lived
	// access tokens automatically) or a pre-generated access token.
	GarminAPIKey      string
	GarminAccessToken string
	GarminBaseURL     string

	// DemoMode seeds synthetic data and simulates live updates instead of
	// talking to Garmin. Enabled automatically when no credentials are set.
	DemoMode bool

	PollInterval time.Duration
	BackfillDays int
	CORSOrigins  []string
	StaticDir    string // optional: serve the built frontend from here
	UserTimezone *time.Location
}

func Load() (Config, error) {
	c := Config{
		Addr:              env("ADDR", ":8080"),
		DatabaseURL:       env("DATABASE_URL", "postgres://enduranceos:enduranceos@localhost:5432/enduranceos?sslmode=disable"),
		GarminAPIKey:      os.Getenv("GARMIN_API_KEY"),
		GarminAccessToken: os.Getenv("GARMIN_ACCESS_TOKEN"),
		GarminBaseURL:     env("GARMIN_BASE_URL", "https://personal.connectapi.garmin.com"),
		StaticDir:         os.Getenv("STATIC_DIR"),
	}

	var err error
	if c.PollInterval, err = time.ParseDuration(env("POLL_INTERVAL", "5m")); err != nil {
		return c, fmt.Errorf("POLL_INTERVAL: %w", err)
	}
	if c.PollInterval < time.Minute {
		return c, fmt.Errorf("POLL_INTERVAL must be at least 1m to stay friendly to Garmin's API")
	}
	if c.BackfillDays, err = strconv.Atoi(env("BACKFILL_DAYS", "180")); err != nil {
		return c, fmt.Errorf("BACKFILL_DAYS: %w", err)
	}
	if c.UserTimezone, err = time.LoadLocation(env("TZ_NAME", "Local")); err != nil {
		return c, fmt.Errorf("TZ_NAME: %w", err)
	}

	switch os.Getenv("DEMO_MODE") {
	case "true", "1":
		c.DemoMode = true
	case "false", "0":
		c.DemoMode = false
	default:
		c.DemoMode = c.GarminAPIKey == "" && c.GarminAccessToken == ""
	}
	if !c.DemoMode && c.GarminAPIKey == "" && c.GarminAccessToken == "" {
		return c, fmt.Errorf("set GARMIN_API_KEY (or GARMIN_ACCESS_TOKEN), or DEMO_MODE=true")
	}

	if o := os.Getenv("CORS_ORIGINS"); o != "" {
		c.CORSOrigins = splitComma(o)
	}
	return c, nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func splitComma(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
