// Package demo fills the database with a plausible Ironman training block and
// simulates live wellness updates, so the dashboard works without a Garmin
// account (useful for contributors and screenshots).
package demo

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"time"

	"enduranceos/internal/events"
	"enduranceos/internal/store/db"
	"enduranceos/internal/training"
)

const tickEvery = 15 * time.Second

type session struct {
	typeKey string
	name    string
	minutes float64
	ifactor float64 // intensity factor, drives TSS and HR
	hour    int     // local start hour
}

// weekPlan is a typical 70.3/140.6 build week. Index 0 = Monday.
var weekPlan = [7][]session{
	{{"lap_swimming", "Recovery Swim", 40, 0.65, 6}},
	{{"indoor_cycling", "Bike Intervals", 75, 0.85, 6}, {"running", "Easy Run", 35, 0.7, 18}},
	{{"lap_swimming", "Swim Threshold", 60, 0.8, 6}, {"running", "Tempo Run", 55, 0.85, 18}},
	{{"road_biking", "Endurance Ride", 90, 0.72, 6}, {"strength_training", "Strength", 40, 0.6, 19}},
	{{"open_water_swimming", "Open Water Swim", 50, 0.72, 7}},
	{{"road_biking", "Long Ride", 240, 0.7, 7}, {"running", "Brick Run", 30, 0.78, 11}},
	{{"running", "Long Run", 110, 0.72, 7}},
}

type Generator struct {
	q      *db.Queries
	broker *events.Broker
	log    *slog.Logger
	tz     *time.Location
	rng    *rand.Rand
}

func New(q *db.Queries, b *events.Broker, log *slog.Logger, tz *time.Location) *Generator {
	return &Generator{q: q, broker: b, log: log, tz: tz, rng: rand.New(rand.NewPCG(42, 2026))}
}

// Run seeds history (idempotently) and then ticks live updates until ctx ends.
func (g *Generator) Run(ctx context.Context, days int) {
	if err := g.seed(ctx, days); err != nil {
		g.log.Error("demo seed failed", "err", err)
		return
	}
	g.broker.Publish(events.Event{Type: "data", Topics: []string{"daily", "sleep", "hrv", "vo2max", "weight", "activities"}})

	t := time.NewTicker(tickEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := g.tick(ctx); err != nil {
				g.log.Warn("demo tick", "err", err)
				continue
			}
			g.broker.Publish(events.Event{Type: "data", Topics: []string{"daily"}})
		}
	}
}

func (g *Generator) seed(ctx context.Context, days int) error {
	g.log.Info("seeding demo data", "days", days)
	now := time.Now().In(g.tz)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, g.tz)
	start := today.AddDate(0, 0, -days)

	if s, err := g.q.GetSettings(ctx); err == nil && s.RaceName == nil {
		name := "Demo Ironman"
		race := dateOnly(today.AddDate(0, 0, 16*7))
		if _, err := g.q.UpdateSettings(ctx, db.UpdateSettingsParams{RaceName: &name, RaceDate: &race}); err != nil {
			return err
		}
	}

	var atl, ctl float64
	vo2Run, vo2Bike, weight := 50.0, 54.0, 78.5
	for i := 0; ; i++ {
		d := start.AddDate(0, 0, i)
		if d.After(today) {
			break
		}
		// Periodization: 3 build weeks then a recovery week, slowly progressing.
		week := i / 7
		progress := 0.75 + 0.35*float64(i)/float64(days)
		if week%4 == 3 {
			progress *= 0.6
		}

		dayLoad := 0.0
		weekday := (int(d.Weekday()) + 6) % 7
		for n, s := range weekPlan[weekday] {
			if d.Equal(today) && now.Hour() < s.hour+2 {
				continue // today's session hasn't happened yet
			}
			if g.rng.Float64() < 0.06 {
				continue // skipped session: life happens
			}
			load, err := g.activity(ctx, d, n, s, progress)
			if err != nil {
				return err
			}
			dayLoad += load
		}

		// Recovery markers respond to accumulated fatigue relative to fitness.
		strain := (atl - ctl) / 30 // >0 when overreaching
		rhr := 46 + 3*strain + g.norm(0, 1.2)
		hrv := 62 - 6*strain + g.norm(0, 4)
		sleepH := 7.4 + g.norm(0, 0.5) - 0.2*strain
		sleepScore := clamp(78+6*(sleepH-7.4)-4*strain+g.norm(0, 5), 35, 98)

		if err := g.daily(ctx, d, rhr, dayLoad, strain, d.Equal(today), now); err != nil {
			return err
		}
		if err := g.sleep(ctx, d, sleepH, sleepScore, rhr); err != nil {
			return err
		}
		if err := g.q.UpsertHRV(ctx, db.UpsertHRVParams{
			CalendarDate:    dateOnly(d),
			LastNightAvg:    ip(hrv),
			LastNight5mHigh: ip(hrv + 14),
			WeeklyAvg:       ip(62 - 4*strain),
			Status:          sp(hrvStatus(hrv)),
			BaselineLow:     ip(54),
			BaselineHigh:    ip(70),
		}); err != nil {
			return err
		}

		if weekday == 6 { // weekly VO2max + weigh-in
			vo2Run += 0.06 + g.norm(0, 0.15)
			vo2Bike += 0.07 + g.norm(0, 0.15)
			weight -= 0.06 + g.norm(0, 0.25)
			for sport, v := range map[string]float64{"running": vo2Run, "cycling": vo2Bike} {
				if err := g.q.UpsertVO2Max(ctx, db.UpsertVO2MaxParams{CalendarDate: dateOnly(d), Sport: sport, Value: math.Round(v*10) / 10}); err != nil {
					return err
				}
			}
		}
		if weekday == 0 || weekday == 3 {
			bf := 14.5 - 0.01*float64(i) + g.norm(0, 0.3)
			if err := g.q.UpsertWeight(ctx, db.UpsertWeightParams{
				MeasuredAt:   d.Add(6*time.Hour + 30*time.Minute),
				CalendarDate: dateOnly(d),
				WeightKg:     math.Round((weight+g.norm(0, 0.3))*10) / 10,
				BodyFatPct:   &bf,
			}); err != nil {
				return err
			}
		}

		ctl += (dayLoad - ctl) / 42
		atl += (dayLoad - atl) / 7
	}
	return nil
}

func (g *Generator) activity(ctx context.Context, d time.Time, n int, s session, progress float64) (float64, error) {
	mins := s.minutes * progress * (0.9 + 0.2*g.rng.Float64())
	hours := mins / 60
	tss := hours * s.ifactor * s.ifactor * 100
	disc := training.Discipline(s.typeKey)

	var speed, dist float64 // m/s, m
	switch disc {
	case training.Swim:
		speed = 1.25 * (0.8 + 0.3*s.ifactor)
	case training.Bike:
		speed = 8.0 * (0.85 + 0.25*s.ifactor)
	case training.Run:
		speed = 3.1 * (0.8 + 0.3*s.ifactor)
	}
	dist = speed * mins * 60

	avgHR := 85 + 80*s.ifactor + g.norm(0, 3)
	maxHR := avgHR + 15 + g.norm(0, 3)
	te := clamp(1.5+3*s.ifactor*hours/1.2, 1, 5)
	start := time.Date(d.Year(), d.Month(), d.Day(), s.hour, g.rng.IntN(45), 0, 0, d.Location())
	id := int64(d.Year())*1_000_000 + int64(d.YearDay())*10 + int64(n)

	p := db.UpsertActivityParams{
		ID: id, Name: s.name, TypeKey: s.typeKey, Discipline: disc,
		StartTime: start.UTC(), DurationS: mins * 60, MovingS: fp(mins * 60 * 0.97),
		AvgHr: fp(round(avgHR)), MaxHr: fp(round(maxHR)),
		Calories:     fp(round(mins * (6 + 8*s.ifactor))),
		Tss:          nil,
		TrainingLoad: fp(round(tss * 1.15)),
		AerobicTe:    fp(math.Round(te*10) / 10),
		AnaerobicTe:  fp(math.Round(clamp((s.ifactor-0.7)*8, 0, 4)*10) / 10),
		Raw:          json.RawMessage(`{"demo":true}`),
	}
	if dist > 0 {
		p.DistanceM, p.AvgSpeedMps = fp(round(dist)), fp(speed)
	}
	if disc == training.Bike {
		np := 245 * s.ifactor
		p.AvgPower, p.NormPower, p.Tss = fp(round(np*0.93)), fp(round(np)), fp(round(tss))
		p.ElevationGainM = fp(round(mins * 6))
	}
	if disc == training.Run {
		p.ElevationGainM = fp(round(mins * 1.5))
	}
	if err := g.q.UpsertActivity(ctx, p); err != nil {
		return 0, fmt.Errorf("demo activity: %w", err)
	}
	return training.ActivityLoad(p.Tss, p.TrainingLoad, p.DurationS), nil
}

func (g *Generator) daily(ctx context.Context, d time.Time, rhr, load, strain float64, isToday bool, now time.Time) error {
	frac := 1.0
	if isToday {
		frac = clamp(float64(now.Hour()*60+now.Minute())/(24*60), 0.05, 1)
	}
	steps := (9000 + load*25 + g.norm(0, 1500)) * frac
	bbHigh := clamp(85-12*strain+g.norm(0, 6), 30, 100)
	bbLow := clamp(bbHigh-35-load/6+g.norm(0, 5), 5, bbHigh-5)
	latest := bbHigh - (bbHigh-bbLow)*frac
	synced := now.UTC()
	if !isToday {
		synced = d.Add(23 * time.Hour).UTC()
	}
	return g.q.UpsertDailySummary(ctx, db.UpsertDailySummaryParams{
		CalendarDate:      dateOnly(d),
		RestingHr:         ip(rhr),
		MinHr:             ip(rhr - 3),
		MaxHr:             ip(150 + load/8),
		AvgStress:         ip(clamp(26+8*strain+g.norm(0, 5), 5, 80)),
		MaxStress:         ip(clamp(85+g.norm(0, 8), 40, 99)),
		Steps:             ip(steps),
		StepGoal:          ip(10000),
		TotalKcal:         fp(round((2100 + load*9) * math.Max(frac, 0.4))),
		ActiveKcal:        fp(round(load * 9 * frac)),
		BodyBatteryHigh:   ip(bbHigh),
		BodyBatteryLow:    ip(bbLow),
		BodyBatteryLatest: ip(latest),
		BodyBatteryAtWake: ip(bbHigh - 2),
		ModerateMinutes:   ip(load * 0.4 * frac),
		VigorousMinutes:   ip(load * 0.25 * frac),
		AvgSpo2:           fp(96 + g.norm(0, 0.8)),
		AvgRespiration:    fp(14 + g.norm(0, 0.6)),
		LastSyncedAt:      &synced,
		Raw:               json.RawMessage(`{"demo":true}`),
	})
}

func (g *Generator) sleep(ctx context.Context, d time.Time, hours, score, rhr float64) error {
	total := hours * 3600
	end := time.Date(d.Year(), d.Month(), d.Day(), 5, 15+g.rng.IntN(40), 0, 0, d.Location())
	start := end.Add(-time.Duration(total+900) * time.Second)
	deep := total * (0.18 + g.norm(0, 0.03))
	rem := total * (0.22 + g.norm(0, 0.03))
	q := "FAIR"
	switch {
	case score >= 90:
		q = "EXCELLENT"
	case score >= 80:
		q = "GOOD"
	case score < 60:
		q = "POOR"
	}
	startUTC, endUTC := start.UTC(), end.UTC()
	return g.q.UpsertSleep(ctx, db.UpsertSleepParams{
		CalendarDate: dateOnly(d), SleepStart: &startUTC, SleepEnd: &endUTC,
		TotalSeconds: ip(total), DeepSeconds: ip(deep), RemSeconds: ip(rem),
		LightSeconds: ip(total - deep - rem), AwakeSeconds: ip(900),
		Score: ip(score), ScoreQualifier: &q,
		AvgHr: fp(round(rhr + 4)), AvgRespiration: fp(13.5), AvgStress: fp(18),
		Raw: json.RawMessage(`{"demo":true}`),
	})
}

// tick nudges today's numbers forward so the dashboard visibly updates live.
func (g *Generator) tick(ctx context.Context) error {
	cur, err := g.q.GetLatestDailySummary(ctx)
	if err != nil {
		return err
	}
	now := time.Now()
	p := db.UpsertDailySummaryParams{
		CalendarDate: cur.CalendarDate, RestingHr: cur.RestingHr, MinHr: cur.MinHr, MaxHr: cur.MaxHr,
		AvgStress: cur.AvgStress, MaxStress: cur.MaxStress, Steps: cur.Steps, StepGoal: cur.StepGoal,
		TotalKcal: cur.TotalKcal, ActiveKcal: cur.ActiveKcal, BodyBatteryHigh: cur.BodyBatteryHigh,
		BodyBatteryLow: cur.BodyBatteryLow, BodyBatteryLatest: cur.BodyBatteryLatest,
		BodyBatteryAtWake: cur.BodyBatteryAtWake, ModerateMinutes: cur.ModerateMinutes,
		VigorousMinutes: cur.VigorousMinutes, AvgSpo2: cur.AvgSpo2, AvgRespiration: cur.AvgRespiration,
		LastSyncedAt: &now, Raw: json.RawMessage(`{"demo":true}`),
	}
	if p.Steps != nil {
		p.Steps = ip(float64(*p.Steps) + float64(g.rng.IntN(120)))
	}
	if p.BodyBatteryLatest != nil && g.rng.Float64() < 0.3 {
		p.BodyBatteryLatest = ip(clamp(float64(*p.BodyBatteryLatest)-1, 5, 100))
	}
	if p.AvgStress != nil {
		p.AvgStress = ip(clamp(float64(*p.AvgStress)+g.norm(0, 1), 5, 80))
	}
	if p.ActiveKcal != nil {
		p.ActiveKcal = fp(*p.ActiveKcal + float64(g.rng.IntN(6)))
	}
	return g.q.UpsertDailySummary(ctx, p)
}

func hrvStatus(v float64) string {
	switch {
	case v >= 54:
		return "BALANCED"
	case v >= 48:
		return "UNBALANCED"
	default:
		return "LOW"
	}
}

func (g *Generator) norm(mean, sd float64) float64 { return mean + g.rng.NormFloat64()*sd }

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func round(v float64) float64         { return math.Round(v) }
func fp(v float64) *float64           { return &v }
func sp(s string) *string             { return &s }
func ip(v float64) *int32 {
	i := int32(math.Round(v))
	return &i
}
