package garmin

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"time"
)

// Raw pairs a decoded DTO with its original JSON so the syncer can store
// the full payload for fields we don't model yet.
type Raw[T any] struct {
	Value T
	JSON  json.RawMessage
}

func (r *Raw[T]) UnmarshalJSON(b []byte) error {
	r.JSON = append(r.JSON[:0], b...)
	return json.Unmarshal(b, &r.Value)
}

// DailySummary returns the wellness summary for one calendar day.
func (c *Client) DailySummary(ctx context.Context, date time.Time) (Raw[DailySummary], error) {
	var out Raw[DailySummary]
	err := c.get(ctx, "/usersummary-service/usersummary/daily", url.Values{"calendarDate": {day(date)}}, &out)
	return out, err
}

// Sleeps returns nightly sleep summaries in [from, to].
func (c *Client) Sleeps(ctx context.Context, from, to time.Time) ([]Raw[Sleep], error) {
	var out []Raw[Sleep]
	err := c.get(ctx, "/sleep-service/sleep/dailySleepSummariesByDate",
		url.Values{"startDate": {day(from)}, "endDate": {day(to)}}, &out)
	return out, err
}

// HRV returns overnight HRV summaries in [from, to].
func (c *Client) HRV(ctx context.Context, from, to time.Time) ([]Raw[HRVSummary], error) {
	var out struct {
		HRVSummaries []Raw[HRVSummary] `json:"hrvSummaries"`
	}
	err := c.get(ctx, "/hrv-service/hrv/daily/"+day(from)+"/"+day(to), nil, &out)
	return out.HRVSummaries, err
}

// VO2Max returns VO2max estimates in [from, to].
func (c *Client) VO2Max(ctx context.Context, from, to time.Time) ([]MaxMet, error) {
	var out []MaxMet
	err := c.get(ctx, "/metrics-service/metrics/maxmet/daily/"+day(from)+"/"+day(to), nil, &out)
	return out, err
}

// Weights returns weigh-ins in [from, to].
func (c *Client) Weights(ctx context.Context, from, to time.Time) ([]Weight, error) {
	var out []Weight
	err := c.get(ctx, "/weight-service/weight/all/"+day(from)+"/"+day(to), nil, &out)
	return out, err
}

// Activities returns one page of activities, newest first, optionally
// limited to a date range.
func (c *Client) Activities(ctx context.Context, start, limit int, from, to time.Time) ([]Raw[Activity], error) {
	q := url.Values{
		"start":     {strconv.Itoa(start)},
		"limit":     {strconv.Itoa(limit)},
		"sortOrder": {"desc"},
	}
	if !from.IsZero() {
		q.Set("startDate", day(from))
	}
	if !to.IsZero() {
		q.Set("endDate", day(to))
	}
	var out []Raw[Activity]
	err := c.get(ctx, "/activitylist-service/activities/search/activities", q, &out)
	return out, err
}
