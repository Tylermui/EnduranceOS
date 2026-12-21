package training

import (
	"math"
	"testing"
	"time"
)

func TestDiscipline(t *testing.T) {
	cases := map[string]string{
		"lap_swimming":        Swim,
		"open_water_swimming": Swim,
		"road_biking":         Bike,
		"indoor_cycling":      Bike,
		"virtual_ride":        Bike,
		"running":             Run,
		"treadmill_running":   Run,
		"trail_running":       Run,
		"strength_training":   Strength,
		"walking":             Other,
		"multi_sport":         Other,
	}
	for in, want := range cases {
		if got := Discipline(in); got != want {
			t.Errorf("Discipline(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestActivityLoadPrecedence(t *testing.T) {
	tss, tl := 80.0, 120.0
	if got := ActivityLoad(&tss, &tl, 3600); got != 80 {
		t.Errorf("TSS should win, got %v", got)
	}
	if got := ActivityLoad(nil, &tl, 3600); got != 120 {
		t.Errorf("training load fallback, got %v", got)
	}
	if got := ActivityLoad(nil, nil, 7200); got != 100 {
		t.Errorf("duration estimate, got %v", got)
	}
}

func TestModelConvergesToConstantLoad(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 365)
	loads := map[string]float64{}
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		loads[d.Format("2006-01-02")] = 100
	}
	days := Model(loads, start, end)
	if len(days) != 366 {
		t.Fatalf("got %d days", len(days))
	}
	last := days[len(days)-1]
	if math.Abs(last.Fitness-100) > 0.5 || math.Abs(last.Fatigue-100) > 0.5 {
		t.Errorf("steady state not reached: %+v", last)
	}
	if math.Abs(last.Form) > 0.5 {
		t.Errorf("form should be ~0 at steady state: %+v", last)
	}
}

func TestModelTaperRaisesForm(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	loads := map[string]float64{}
	for i := 0; i < 90; i++ {
		loads[start.AddDate(0, 0, i).Format("2006-01-02")] = 100
	}
	days := Model(loads, start, start.AddDate(0, 0, 104)) // 14 rest days
	last := days[len(days)-1]
	if last.Form <= 0 {
		t.Errorf("form should be positive after a taper: %+v", last)
	}
	if last.Fatigue >= last.Fitness {
		t.Errorf("fatigue should drop below fitness after a taper: %+v", last)
	}
}
