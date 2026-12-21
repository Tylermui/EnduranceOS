// Package syncer pulls data from the Garmin Personal API into Postgres on a
// schedule and publishes change events for live dashboard updates.
package syncer

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"enduranceos/internal/events"
	"enduranceos/internal/garmin"
	"enduranceos/internal/store/db"
)

// Topics name the datasets the frontend can refresh independently.
const (
	TopicDaily      = "daily"
	TopicSleep      = "sleep"
	TopicHRV        = "hrv"
	TopicVO2Max     = "vo2max"
	TopicWeight     = "weight"
	TopicActivities = "activities"
)

// Garmin's Personal API rate limits are undocumented, so stay polite.
const (
	requestGap     = 300 * time.Millisecond
	rangeChunk     = 28 // days per range request during backfill
	manualCooldown = 30 * time.Second
)

type Syncer struct {
	q        *db.Queries
	gc       *garmin.Client
	broker   *events.Broker
	log      *slog.Logger
	interval time.Duration
	backfill int
	tz       *time.Location

	trigger chan struct{}

	mu         sync.Mutex
	hashes     map[string][32]byte
	lastManual time.Time
}

func New(q *db.Queries, gc *garmin.Client, b *events.Broker, log *slog.Logger, interval time.Duration, backfillDays int, tz *time.Location) *Syncer {
	return &Syncer{
		q: q, gc: gc, broker: b, log: log, interval: interval, backfill: backfillDays, tz: tz,
		trigger: make(chan struct{}, 1),
		hashes:  map[string][32]byte{},
	}
}

// TriggerNow requests an immediate sync. It returns false if one was
// requested too recently.
func (s *Syncer) TriggerNow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.lastManual) < manualCooldown {
		return false
	}
	s.lastManual = time.Now()
	select {
	case s.trigger <- struct{}{}:
	default:
	}
	return true
}

// Run backfills history on first start, then polls until ctx ends.
func (s *Syncer) Run(ctx context.Context) {
	// First run (no sync history yet): pull the backfill window.
	if st, err := s.q.ListSyncState(ctx); err == nil && len(st) == 0 && s.backfill > 0 {
		s.log.Info("empty database, backfilling", "days", s.backfill)
		s.syncRange(ctx, s.backfill, true)
	}
	s.syncRange(ctx, 2, false)

	t := time.NewTicker(s.interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-s.trigger:
		}
		s.syncRange(ctx, 2, false)
	}
}

// syncRange fetches every dataset for the last `days` days.
func (s *Syncer) syncRange(ctx context.Context, days int, backfill bool) {
	s.broker.Publish(events.Event{Type: "sync", Topics: []string{"started"}})
	today := time.Now().In(s.tz)
	from := today.AddDate(0, 0, -days)

	// Range endpoints look back a little further than daily ones because
	// Garmin revises sleep/HRV after the watch syncs overnight data.
	rangeFrom := from
	if !backfill {
		rangeFrom = today.AddDate(0, 0, -7)
	}

	jobs := []struct {
		topic string
		fn    func(context.Context) (any, error)
	}{
		{TopicDaily, func(ctx context.Context) (any, error) { return s.syncDaily(ctx, from, today) }},
		{TopicSleep, func(ctx context.Context) (any, error) { return s.syncSleep(ctx, rangeFrom, today) }},
		{TopicHRV, func(ctx context.Context) (any, error) { return s.syncHRV(ctx, rangeFrom, today) }},
		{TopicVO2Max, func(ctx context.Context) (any, error) { return s.syncVO2Max(ctx, rangeFrom, today) }},
		{TopicWeight, func(ctx context.Context) (any, error) { return s.syncWeights(ctx, rangeFrom, today) }},
		{TopicActivities, func(ctx context.Context) (any, error) { return s.syncActivities(ctx, rangeFrom, backfill) }},
	}

	var changed []string
	var lastErr error
	for _, j := range jobs {
		if ctx.Err() != nil {
			return
		}
		payload, err := j.fn(ctx)
		s.record(ctx, j.topic, err)
		if err != nil {
			lastErr = err
			s.log.Warn("sync failed", "topic", j.topic, "err", err)
			if errors.Is(err, garmin.ErrUnauthorized) {
				break // no point hammering the API with bad credentials
			}
			continue
		}
		if s.changed(j.topic, payload) || backfill {
			changed = append(changed, j.topic)
		}
	}

	ev := events.Event{Type: "sync", Topics: []string{"finished"}}
	if lastErr != nil {
		ev.Error = lastErr.Error()
	}
	s.broker.Publish(ev)
	if len(changed) > 0 {
		s.log.Info("new garmin data", "topics", changed)
		s.broker.Publish(events.Event{Type: "data", Topics: changed})
	}
}

func (s *Syncer) record(ctx context.Context, topic string, err error) {
	var msg *string
	if err != nil {
		m := err.Error()
		msg = &m
	}
	if rerr := s.q.RecordSyncAttempt(ctx, db.RecordSyncAttemptParams{
		Source: topic, Succeeded: err == nil, LastError: msg,
	}); rerr != nil {
		s.log.Error("record sync state", "err", rerr)
	}
}

// changed reports whether payload differs from what we saw last time for topic.
func (s *Syncer) changed(topic string, payload any) bool {
	b, _ := json.Marshal(payload)
	h := sha256.Sum256(b)
	s.mu.Lock()
	defer s.mu.Unlock()
	prev, seen := s.hashes[topic]
	s.hashes[topic] = h
	return !seen || prev != h
}

func pause(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(requestGap):
		return nil
	}
}

// chunks splits [from, to] into windows of at most n days.
func chunks(from, to time.Time, n int) [][2]time.Time {
	var out [][2]time.Time
	for start := from; !start.After(to); start = start.AddDate(0, 0, n) {
		end := start.AddDate(0, 0, n-1)
		if end.After(to) {
			end = to
		}
		out = append(out, [2]time.Time{start, end})
	}
	return out
}
