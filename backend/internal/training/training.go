// Package training holds the endurance-training math: discipline mapping and
// the Banister-style fitness (CTL) / fatigue (ATL) / form (TSB) model.
package training

import (
	"math"
	"strings"
	"time"
)

const (
	Swim     = "swim"
	Bike     = "bike"
	Run      = "run"
	Strength = "strength"
	Other    = "other"

	ctlDays = 42.0 // chronic training load time constant ("fitness")
	atlDays = 7.0  // acute training load time constant ("fatigue")

	// fallbackLoadPerHour is used when an activity has neither TSS nor a
	// Garmin training-load value: ~moderate endurance effort.
	fallbackLoadPerHour = 50.0
)

// Discipline maps a Garmin activity typeKey to a triathlon discipline.
func Discipline(typeKey string) string {
	k := strings.ToLower(typeKey)
	switch {
	case strings.Contains(k, "swim"):
		return Swim
	case strings.Contains(k, "cycling"), strings.Contains(k, "biking"),
		strings.Contains(k, "virtual_ride"), strings.Contains(k, "bmx"):
		return Bike
	case strings.Contains(k, "running"), k == "run", strings.Contains(k, "track_run"):
		return Run
	case strings.Contains(k, "strength"), strings.Contains(k, "fitness_equipment"),
		strings.Contains(k, "hiit"), strings.Contains(k, "yoga"), strings.Contains(k, "pilates"):
		return Strength
	default:
		return Other
	}
}

// ActivityLoad picks the best available load number for one activity:
// TSS (power-based, when Garmin computed it), else Garmin's EPOC training
// load, else a duration-based estimate.
func ActivityLoad(tss, trainingLoad *float64, durationS float64) float64 {
	if tss != nil && *tss > 0 {
		return *tss
	}
	if trainingLoad != nil && *trainingLoad > 0 {
		return *trainingLoad
	}
	return durationS / 3600 * fallbackLoadPerHour
}

type DayLoad struct {
	Date    string  `json:"date"` // YYYY-MM-DD, local
	Load    float64 `json:"load"`
	Fitness float64 `json:"fitness"` // CTL
	Fatigue float64 `json:"fatigue"` // ATL
	Form    float64 `json:"form"`    // TSB = yesterday's CTL - ATL
}

// Model runs the exponentially weighted fitness/fatigue model over daily
// loads keyed by local calendar day ("2006-01-02"), from start to end
// inclusive. Days without training count as zero load.
func Model(loads map[string]float64, start, end time.Time) []DayLoad {
	var out []DayLoad
	var ctl, atl float64
	for d := truncDay(start); !d.After(truncDay(end)); d = d.AddDate(0, 0, 1) {
		load := loads[d.Format("2006-01-02")]
		form := ctl - atl
		ctl += (load - ctl) / ctlDays
		atl += (load - atl) / atlDays
		out = append(out, DayLoad{
			Date: d.Format("2006-01-02"), Load: round1(load), Fitness: round1(ctl), Fatigue: round1(atl), Form: round1(form),
		})
	}
	return out
}

func truncDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }
