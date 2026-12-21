package garmin

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// The DTOs below model only the fields the dashboard uses. Field names come
// from Garmin's Personal API OpenAPI spec. Numbers are decoded as *float64 so
// that ints, floats and nulls all decode without errors.

type DailySummary struct {
	CalendarDate               string   `json:"calendarDate"`
	RestingHeartRate           *float64 `json:"restingHeartRate"`
	MinHeartRate               *float64 `json:"minHeartRate"`
	MaxHeartRate               *float64 `json:"maxHeartRate"`
	AverageStressLevel         *float64 `json:"averageStressLevel"`
	MaxStressLevel             *float64 `json:"maxStressLevel"`
	TotalSteps                 *float64 `json:"totalSteps"`
	DailyStepGoal              *float64 `json:"dailyStepGoal"`
	TotalKilocalories          *float64 `json:"totalKilocalories"`
	ActiveKilocalories         *float64 `json:"activeKilocalories"`
	BodyBatteryHighestValue    *float64 `json:"bodyBatteryHighestValue"`
	BodyBatteryLowestValue     *float64 `json:"bodyBatteryLowestValue"`
	BodyBatteryMostRecentValue *float64 `json:"bodyBatteryMostRecentValue"`
	BodyBatteryAtWakeTime      *float64 `json:"bodyBatteryAtWakeTime"`
	ModerateIntensityMinutes   *float64 `json:"moderateIntensityMinutes"`
	VigorousIntensityMinutes   *float64 `json:"vigorousIntensityMinutes"`
	AverageSpo2                *float64 `json:"averageSpo2"`
	AvgWakingRespirationValue  *float64 `json:"avgWakingRespirationValue"`
	LastSyncTimestampGMT       FlexTime `json:"lastSyncTimestampGMT"`
}

type SleepScore struct {
	Value        *float64 `json:"value"`
	QualifierKey string   `json:"qualifierKey"`
}

type Sleep struct {
	CalendarDate            string                `json:"calendarDate"`
	SleepTimeSeconds        *float64              `json:"sleepTimeSeconds"`
	DeepSleepSeconds        *float64              `json:"deepSleepSeconds"`
	LightSleepSeconds       *float64              `json:"lightSleepSeconds"`
	RemSleepSeconds         *float64              `json:"remSleepSeconds"`
	AwakeSleepSeconds       *float64              `json:"awakeSleepSeconds"`
	SleepStartTimestampGMT  FlexTime              `json:"sleepStartTimestampGMT"`
	SleepEndTimestampGMT    FlexTime              `json:"sleepEndTimestampGMT"`
	AvgHeartRate            *float64              `json:"avgHeartRate"`
	AverageRespirationValue *float64              `json:"averageRespirationValue"`
	AvgSleepStress          *float64              `json:"avgSleepStress"`
	SleepScores             map[string]SleepScore `json:"sleepScores"`
}

// OverallScore returns the "overall" sleep score if Garmin provided one.
func (s Sleep) OverallScore() (*float64, string) {
	if sc, ok := s.SleepScores["overall"]; ok {
		return sc.Value, sc.QualifierKey
	}
	return nil, ""
}

type HRVBaseline struct {
	LowUpper      *float64 `json:"lowUpper"`
	BalancedLow   *float64 `json:"balancedLow"`
	BalancedUpper *float64 `json:"balancedUpper"`
}

type HRVSummary struct {
	CalendarDate      string       `json:"calendarDate"`
	WeeklyAvg         *float64     `json:"weeklyAvg"`
	LastNightAvg      *float64     `json:"lastNightAvg"`
	LastNight5MinHigh *float64     `json:"lastNight5MinHigh"`
	Baseline          *HRVBaseline `json:"baseline"`
	Status            string       `json:"status"`
}

type VO2MaxValue struct {
	CalendarDate       string   `json:"calendarDate"`
	VO2MaxPreciseValue *float64 `json:"vo2MaxPreciseValue"`
	VO2MaxValue        *float64 `json:"vo2MaxValue"`
}

// Best returns the precise value when available.
func (v *VO2MaxValue) Best() *float64 {
	if v == nil {
		return nil
	}
	if v.VO2MaxPreciseValue != nil {
		return v.VO2MaxPreciseValue
	}
	return v.VO2MaxValue
}

type MaxMet struct {
	Generic *VO2MaxValue `json:"generic"` // running / general
	Cycling *VO2MaxValue `json:"cycling"`
}

type Weight struct {
	CalendarDate string   `json:"calendarDate"`
	Date         FlexTime `json:"date"`
	TimestampGMT FlexTime `json:"timestampGMT"`
	Weight       *float64 `json:"weight"`     // grams
	BodyFat      *float64 `json:"bodyFat"`    // percent
	MuscleMass   *float64 `json:"muscleMass"` // grams
}

type ActivityType struct {
	TypeKey      string `json:"typeKey"`
	ParentTypeID *int   `json:"parentTypeId"`
}

type Activity struct {
	ActivityID              int64        `json:"activityId"`
	ActivityName            string       `json:"activityName"`
	StartTimeGMT            FlexTime     `json:"startTimeGMT"`
	ActivityType            ActivityType `json:"activityType"`
	IsParent                bool         `json:"isParent"`
	Distance                *float64     `json:"distance"`
	Duration                *float64     `json:"duration"`
	MovingDuration          *float64     `json:"movingDuration"`
	ElevationGain           *float64     `json:"elevationGain"`
	AverageSpeed            *float64     `json:"averageSpeed"`
	AverageHR               *float64     `json:"averageHR"`
	MaxHR                   *float64     `json:"maxHR"`
	AvgPower                *float64     `json:"avgPower"`
	NormPower               *float64     `json:"normPower"`
	Calories                *float64     `json:"calories"`
	TrainingStressScore     *float64     `json:"trainingStressScore"`
	ActivityTrainingLoad    *float64     `json:"activityTrainingLoad"`
	AerobicTrainingEffect   *float64     `json:"aerobicTrainingEffect"`
	AnaerobicTrainingEffect *float64     `json:"anaerobicTrainingEffect"`
}

// FlexTime decodes Garmin timestamps, which show up as epoch milliseconds or
// as zone-less strings in several layouts. Zone-less values are GMT.
type FlexTime struct{ time.Time }

var flexLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.0",
	"2006-01-02T15:04:05.000",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

func (f *FlexTime) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	if b[0] != '"' {
		ms, err := strconv.ParseFloat(string(b), 64)
		if err != nil {
			return nil // unknown shape: leave zero rather than failing the whole payload
		}
		f.Time = time.UnixMilli(int64(ms)).UTC()
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return nil
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if ms, err := strconv.ParseInt(s, 10, 64); err == nil {
		f.Time = time.UnixMilli(ms).UTC()
		return nil
	}
	for _, l := range flexLayouts {
		if t, err := time.ParseInLocation(l, s, time.UTC); err == nil {
			f.Time = t.UTC()
			return nil
		}
	}
	return nil
}
