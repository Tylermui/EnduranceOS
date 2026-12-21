package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"enduranceos/internal/events"
	"enduranceos/internal/store/db"
	"enduranceos/internal/training"
)

// modelWarmup is how much history feeds the fitness model before the
// requested window. A fixed, long warmup (≫ the 42-day time constant) makes
// every view agree on today's numbers regardless of the range requested.
const modelWarmup = 365

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	st, err := s.Q.ListSyncState(r.Context())
	if err != nil {
		s.fail(w, r, 500, err)
		return
	}
	writeJSON(w, map[string]any{"mode": s.Mode, "sources": st})
}

type overview struct {
	Mode     string                       `json:"mode"`
	Today    *db.GetLatestDailySummaryRow `json:"today"`
	Sleep    *db.GetLatestSleepRow        `json:"sleep"`
	HRV      *db.GetLatestHRVRow          `json:"hrv"`
	VO2Max   []db.GetLatestVO2MaxRow      `json:"vo2max"`
	Weight   *db.Weight                   `json:"weight"`
	Training *training.DayLoad            `json:"training"`
	Settings *db.GetSettingsRow           `json:"settings"`
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var o overview
	var err error
	o.Mode = s.Mode
	if o.Today, err = optional(s.Q.GetLatestDailySummary(ctx)); err != nil {
		s.fail(w, r, 500, err)
		return
	}
	if o.Sleep, err = optional(s.Q.GetLatestSleep(ctx)); err != nil {
		s.fail(w, r, 500, err)
		return
	}
	if o.HRV, err = optional(s.Q.GetLatestHRV(ctx)); err != nil {
		s.fail(w, r, 500, err)
		return
	}
	if o.VO2Max, err = s.Q.GetLatestVO2Max(ctx); err != nil {
		s.fail(w, r, 500, err)
		return
	}
	if o.Weight, err = optional(s.Q.GetLatestWeight(ctx)); err != nil {
		s.fail(w, r, 500, err)
		return
	}
	if o.Settings, err = optional(s.Q.GetSettings(ctx)); err != nil {
		s.fail(w, r, 500, err)
		return
	}
	days, err := s.loadModel(r, 1)
	if err != nil {
		s.fail(w, r, 500, err)
		return
	}
	if len(days) > 0 {
		o.Training = &days[len(days)-1]
	}
	writeJSON(w, o)
}

func (s *Server) handleDaily(w http.ResponseWriter, r *http.Request) {
	n, err := intParam(r, "days", 90, 730)
	if err != nil {
		s.fail(w, r, 400, err)
		return
	}
	to := s.today()
	rows, err := s.Q.ListDailySeries(r.Context(), db.ListDailySeriesParams{FromDate: to.AddDate(0, 0, -(n - 1)), ToDate: to})
	if err != nil {
		s.fail(w, r, 500, err)
		return
	}
	writeJSON(w, rows)
}

func (s *Server) handleActivities(w http.ResponseWriter, r *http.Request) {
	n, err := intParam(r, "limit", 20, 200)
	if err != nil {
		s.fail(w, r, 400, err)
		return
	}
	rows, err := s.Q.ListActivities(r.Context(), int32(n))
	if err != nil {
		s.fail(w, r, 500, err)
		return
	}
	writeJSON(w, rows)
}

func (s *Server) handleTrainingLoad(w http.ResponseWriter, r *http.Request) {
	n, err := intParam(r, "days", 120, 730)
	if err != nil {
		s.fail(w, r, 400, err)
		return
	}
	days, err := s.loadModel(r, n)
	if err != nil {
		s.fail(w, r, 500, err)
		return
	}
	writeJSON(w, days)
}

// loadModel runs the fitness/fatigue model and returns the last n days.
func (s *Server) loadModel(r *http.Request, n int) ([]training.DayLoad, error) {
	end := time.Now().In(s.TZ)
	start := end.AddDate(0, 0, -(n - 1 + modelWarmup))
	rows, err := s.Q.ListActivityLoadSince(r.Context(), start)
	if err != nil {
		return nil, err
	}
	loads := map[string]float64{}
	for _, a := range rows {
		key := a.StartTime.In(s.TZ).Format("2006-01-02")
		loads[key] += training.ActivityLoad(a.Tss, a.TrainingLoad, a.DurationS)
	}
	all := training.Model(loads, start, end)
	if len(all) > n {
		all = all[len(all)-n:]
	}
	return all, nil
}

type weekVolume struct {
	WeekStart  time.Time                   `json:"weekStart"`
	Discipline map[string]disciplineVolume `json:"discipline"`
	TotalHours float64                     `json:"totalHours"`
}

type disciplineVolume struct {
	Hours    float64 `json:"hours"`
	Km       float64 `json:"km"`
	Sessions int32   `json:"sessions"`
}

func (s *Server) handleWeeklyVolume(w http.ResponseWriter, r *http.Request) {
	n, err := intParam(r, "weeks", 16, 104)
	if err != nil {
		s.fail(w, r, 400, err)
		return
	}
	// Start at the Monday n-1 weeks ago so every returned week is complete-aligned.
	today := s.today()
	monday := today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
	from := monday.AddDate(0, 0, -7*(n-1))
	rows, err := s.Q.ListWeeklyVolume(r.Context(), from)
	if err != nil {
		s.fail(w, r, 500, err)
		return
	}

	weeks := make([]weekVolume, n)
	idx := map[string]int{}
	for i := range weeks {
		ws := from.AddDate(0, 0, 7*i)
		weeks[i] = weekVolume{WeekStart: ws, Discipline: map[string]disciplineVolume{}}
		idx[ws.Format("2006-01-02")] = i
	}
	for _, row := range rows {
		i, ok := idx[row.WeekStart.Format("2006-01-02")]
		if !ok {
			continue
		}
		h := row.DurationS / 3600
		weeks[i].Discipline[row.Discipline] = disciplineVolume{
			Hours: round2(h), Km: round2(row.DistanceM / 1000), Sessions: row.Sessions,
		}
		weeks[i].TotalHours = round2(weeks[i].TotalHours + h)
	}
	writeJSON(w, weeks)
}

func (s *Server) handleTrends(w http.ResponseWriter, r *http.Request) {
	n, err := intParam(r, "days", 365, 1825)
	if err != nil {
		s.fail(w, r, 400, err)
		return
	}
	from := s.today().AddDate(0, 0, -n)
	vo2, err := s.Q.ListVO2Max(r.Context(), from)
	if err != nil {
		s.fail(w, r, 500, err)
		return
	}
	weights, err := s.Q.ListWeights(r.Context(), from)
	if err != nil {
		s.fail(w, r, 500, err)
		return
	}
	writeJSON(w, map[string]any{"vo2max": vo2, "weights": weights})
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	st, err := s.Q.GetSettings(r.Context())
	if err != nil {
		s.fail(w, r, 500, err)
		return
	}
	writeJSON(w, st)
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RaceName *string `json:"raceName"`
		RaceDate *string `json:"raceDate"` // YYYY-MM-DD
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<14)).Decode(&body); err != nil {
		s.fail(w, r, 400, errors.New("invalid JSON body"))
		return
	}
	p := db.UpdateSettingsParams{}
	if body.RaceName != nil {
		name := strings.TrimSpace(*body.RaceName)
		if len(name) > 120 {
			s.fail(w, r, 400, errors.New("raceName is too long"))
			return
		}
		if name != "" {
			p.RaceName = &name
		}
	}
	if body.RaceDate != nil && *body.RaceDate != "" {
		d, err := time.Parse("2006-01-02", *body.RaceDate)
		if err != nil {
			s.fail(w, r, 400, errors.New("raceDate must be YYYY-MM-DD"))
			return
		}
		p.RaceDate = &d
	}
	st, err := s.Q.UpdateSettings(r.Context(), p)
	if err != nil {
		s.fail(w, r, 500, err)
		return
	}
	s.Broker.Publish(events.Event{Type: "data", Topics: []string{"settings"}})
	writeJSON(w, st)
}

func (s *Server) handleSync(w http.ResponseWriter, r *http.Request) {
	if s.Sync == nil {
		writeJSON(w, map[string]any{"queued": false, "reason": "demo mode updates automatically"})
		return
	}
	if !s.Sync.TriggerNow() {
		s.fail(w, r, http.StatusTooManyRequests, errors.New("a sync was requested moments ago; try again shortly"))
		return
	}
	w.WriteHeader(http.StatusAccepted)
	writeJSON(w, map[string]any{"queued": true})
}

// handleEvents streams change notifications as Server-Sent Events.
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		s.fail(w, r, 500, errors.New("streaming unsupported"))
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no") // disable proxy buffering (nginx)

	ch, cancel := s.Broker.Subscribe()
	defer cancel()

	fmt.Fprint(w, "retry: 5000\n\n")
	flusher.Flush()

	heartbeat := time.NewTicker(25 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-heartbeat.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		case ev, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Type, ev.JSON())
			flusher.Flush()
		}
	}
}

func round2(f float64) float64 { return float64(int64(f*100+0.5)) / 100 }
