package syncer

import (
	"context"
	"fmt"
	"time"

	"enduranceos/internal/garmin"
	"enduranceos/internal/store/db"
	"enduranceos/internal/training"
)

func (s *Syncer) syncDaily(ctx context.Context, from, to time.Time) (any, error) {
	var payload []any
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		if err := pause(ctx); err != nil {
			return nil, err
		}
		raw, err := s.gc.DailySummary(ctx, d)
		if err != nil {
			return nil, err
		}
		v := raw.Value
		if v.CalendarDate == "" {
			continue // no data for this day
		}
		date, err := parseDate(v.CalendarDate)
		if err != nil {
			return nil, err
		}
		if err := s.q.UpsertDailySummary(ctx, db.UpsertDailySummaryParams{
			CalendarDate:      date,
			RestingHr:         i32(v.RestingHeartRate),
			MinHr:             i32(v.MinHeartRate),
			MaxHr:             i32(v.MaxHeartRate),
			AvgStress:         i32(nonNeg(v.AverageStressLevel)),
			MaxStress:         i32(nonNeg(v.MaxStressLevel)),
			Steps:             i32(v.TotalSteps),
			StepGoal:          i32(v.DailyStepGoal),
			TotalKcal:         v.TotalKilocalories,
			ActiveKcal:        v.ActiveKilocalories,
			BodyBatteryHigh:   i32(v.BodyBatteryHighestValue),
			BodyBatteryLow:    i32(v.BodyBatteryLowestValue),
			BodyBatteryLatest: i32(v.BodyBatteryMostRecentValue),
			BodyBatteryAtWake: i32(v.BodyBatteryAtWakeTime),
			ModerateMinutes:   i32(v.ModerateIntensityMinutes),
			VigorousMinutes:   i32(v.VigorousIntensityMinutes),
			AvgSpo2:           v.AverageSpo2,
			AvgRespiration:    v.AvgWakingRespirationValue,
			LastSyncedAt:      tptr(v.LastSyncTimestampGMT.Time),
			Raw:               raw.JSON,
		}); err != nil {
			return nil, fmt.Errorf("upsert daily %s: %w", v.CalendarDate, err)
		}
		payload = append(payload, raw.JSON)
	}
	return payload, nil
}

func (s *Syncer) syncSleep(ctx context.Context, from, to time.Time) (any, error) {
	var payload []any
	for _, w := range chunks(from, to, rangeChunk) {
		if err := pause(ctx); err != nil {
			return nil, err
		}
		rows, err := s.gc.Sleeps(ctx, w[0], w[1])
		if err != nil {
			return nil, err
		}
		for _, raw := range rows {
			v := raw.Value
			date, err := parseDate(v.CalendarDate)
			if err != nil {
				continue
			}
			score, qualifier := v.OverallScore()
			if err := s.q.UpsertSleep(ctx, db.UpsertSleepParams{
				CalendarDate:   date,
				SleepStart:     tptr(v.SleepStartTimestampGMT.Time),
				SleepEnd:       tptr(v.SleepEndTimestampGMT.Time),
				TotalSeconds:   i32(v.SleepTimeSeconds),
				DeepSeconds:    i32(v.DeepSleepSeconds),
				LightSeconds:   i32(v.LightSleepSeconds),
				RemSeconds:     i32(v.RemSleepSeconds),
				AwakeSeconds:   i32(v.AwakeSleepSeconds),
				Score:          i32(score),
				ScoreQualifier: sptr(qualifier),
				AvgHr:          v.AvgHeartRate,
				AvgRespiration: v.AverageRespirationValue,
				AvgStress:      v.AvgSleepStress,
				Raw:            raw.JSON,
			}); err != nil {
				return nil, fmt.Errorf("upsert sleep %s: %w", v.CalendarDate, err)
			}
			payload = append(payload, raw.JSON)
		}
	}
	return payload, nil
}

func (s *Syncer) syncHRV(ctx context.Context, from, to time.Time) (any, error) {
	var payload []any
	for _, w := range chunks(from, to, rangeChunk) {
		if err := pause(ctx); err != nil {
			return nil, err
		}
		rows, err := s.gc.HRV(ctx, w[0], w[1])
		if err != nil {
			return nil, err
		}
		for _, raw := range rows {
			v := raw.Value
			date, err := parseDate(v.CalendarDate)
			if err != nil {
				continue
			}
			p := db.UpsertHRVParams{
				CalendarDate:    date,
				LastNightAvg:    i32(v.LastNightAvg),
				LastNight5mHigh: i32(v.LastNight5MinHigh),
				WeeklyAvg:       i32(v.WeeklyAvg),
				Status:          sptr(v.Status),
				Raw:             raw.JSON,
			}
			if v.Baseline != nil {
				p.BaselineLow = i32(v.Baseline.BalancedLow)
				p.BaselineHigh = i32(v.Baseline.BalancedUpper)
			}
			if err := s.q.UpsertHRV(ctx, p); err != nil {
				return nil, fmt.Errorf("upsert hrv %s: %w", v.CalendarDate, err)
			}
			payload = append(payload, raw.JSON)
		}
	}
	return payload, nil
}

func (s *Syncer) syncVO2Max(ctx context.Context, from, to time.Time) (any, error) {
	var payload []any
	for _, w := range chunks(from, to, rangeChunk) {
		if err := pause(ctx); err != nil {
			return nil, err
		}
		rows, err := s.gc.VO2Max(ctx, w[0], w[1])
		if err != nil {
			return nil, err
		}
		for _, m := range rows {
			for sport, v := range map[string]*garmin.VO2MaxValue{"running": m.Generic, "cycling": m.Cycling} {
				val := v.Best()
				if val == nil || *val <= 0 {
					continue
				}
				date, err := parseDate(v.CalendarDate)
				if err != nil {
					continue
				}
				if err := s.q.UpsertVO2Max(ctx, db.UpsertVO2MaxParams{CalendarDate: date, Sport: sport, Value: *val}); err != nil {
					return nil, fmt.Errorf("upsert vo2max: %w", err)
				}
			}
		}
		payload = append(payload, rows)
	}
	return payload, nil
}

func (s *Syncer) syncWeights(ctx context.Context, from, to time.Time) (any, error) {
	var payload []any
	for _, w := range chunks(from, to, rangeChunk) {
		if err := pause(ctx); err != nil {
			return nil, err
		}
		rows, err := s.gc.Weights(ctx, w[0], w[1])
		if err != nil {
			return nil, err
		}
		for _, v := range rows {
			if v.Weight == nil || *v.Weight <= 0 {
				continue
			}
			at := v.TimestampGMT.Time
			if at.IsZero() {
				at = v.Date.Time
			}
			date, err := parseDate(v.CalendarDate)
			if err != nil {
				if at.IsZero() {
					continue
				}
				date = truncDate(at.In(s.tz))
			}
			if at.IsZero() {
				at = date
			}
			if err := s.q.UpsertWeight(ctx, db.UpsertWeightParams{
				MeasuredAt:   at,
				CalendarDate: date,
				WeightKg:     *v.Weight / 1000,
				BodyFatPct:   v.BodyFat,
				MuscleKg:     div(v.MuscleMass, 1000),
			}); err != nil {
				return nil, fmt.Errorf("upsert weight: %w", err)
			}
		}
		payload = append(payload, rows)
	}
	return payload, nil
}

func (s *Syncer) syncActivities(ctx context.Context, from time.Time, backfill bool) (any, error) {
	const pageSize = 100
	var payload []any
	for start := 0; ; start += pageSize {
		if err := pause(ctx); err != nil {
			return nil, err
		}
		page, err := s.gc.Activities(ctx, start, pageSize, from, time.Time{})
		if err != nil {
			return nil, err
		}
		for _, raw := range page {
			a := raw.Value
			// Multisport parents duplicate their child legs' volume.
			if a.IsParent || a.ActivityID == 0 || a.StartTimeGMT.IsZero() {
				continue
			}
			duration := 0.0
			if a.Duration != nil {
				duration = *a.Duration
			}
			if err := s.q.UpsertActivity(ctx, db.UpsertActivityParams{
				ID:             a.ActivityID,
				Name:           a.ActivityName,
				TypeKey:        a.ActivityType.TypeKey,
				Discipline:     training.Discipline(a.ActivityType.TypeKey),
				StartTime:      a.StartTimeGMT.Time,
				DurationS:      duration,
				MovingS:        a.MovingDuration,
				DistanceM:      a.Distance,
				ElevationGainM: a.ElevationGain,
				AvgHr:          a.AverageHR,
				MaxHr:          a.MaxHR,
				AvgPower:       a.AvgPower,
				NormPower:      a.NormPower,
				AvgSpeedMps:    a.AverageSpeed,
				Calories:       a.Calories,
				Tss:            a.TrainingStressScore,
				TrainingLoad:   a.ActivityTrainingLoad,
				AerobicTe:      a.AerobicTrainingEffect,
				AnaerobicTe:    a.AnaerobicTrainingEffect,
				Raw:            raw.JSON,
			}); err != nil {
				return nil, fmt.Errorf("upsert activity %d: %w", a.ActivityID, err)
			}
			payload = append(payload, raw.JSON)
		}
		if len(page) < pageSize || !backfill {
			return payload, nil
		}
	}
}

// ---- conversion helpers ----

func parseDate(s string) (time.Time, error) {
	if len(s) > 10 {
		s = s[:10]
	}
	return time.Parse("2006-01-02", s)
}

func truncDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func i32(f *float64) *int32 {
	if f == nil {
		return nil
	}
	v := int32(*f + 0.5)
	return &v
}

// nonNeg drops Garmin's negative sentinel values (e.g. stress -1/-2 = "not enough data").
func nonNeg(f *float64) *float64 {
	if f == nil || *f < 0 {
		return nil
	}
	return f
}

func div(f *float64, by float64) *float64 {
	if f == nil {
		return nil
	}
	v := *f / by
	return &v
}

func sptr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func tptr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}
