package garmin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestFlexTime(t *testing.T) {
	want := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	for _, in := range []string{
		`1772600767000`,
		`"2026-03-04T05:06:07.0"`,
		`"2026-03-04 05:06:07"`,
		`"2026-03-04T05:06:07Z"`,
	} {
		var f FlexTime
		if err := json.Unmarshal([]byte(in), &f); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		if !f.Equal(want) {
			t.Errorf("%s: got %v want %v", in, f.Time, want)
		}
	}
	var f FlexTime
	if err := json.Unmarshal([]byte(`null`), &f); err != nil || !f.IsZero() {
		t.Errorf("null should decode to zero time")
	}
}

func TestParseTokenResponse(t *testing.T) {
	cases := []struct {
		body string
		tok  string
		ttl  time.Duration
	}{
		{`{"access_token":"a","expires_in":600}`, "a", 10 * time.Minute},
		{`{"accessToken":"b"}`, "b", 30 * time.Minute},
		{`"c"`, "c", 30 * time.Minute},
		{"d\n", "d", 30 * time.Minute},
	}
	for _, c := range cases {
		tok, ttl := parseTokenResponse([]byte(c.body))
		if tok != c.tok || ttl != c.ttl {
			t.Errorf("%q: got (%q,%v) want (%q,%v)", c.body, tok, ttl, c.tok, c.ttl)
		}
	}
}

// A fake Garmin that issues tokens and expires the first one early, to check
// that the client exchanges the API key, sends Bearer auth and retries on 401.
func TestClientExchangesKeyAndRefreshesOn401(t *testing.T) {
	var issued atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+tokenPath, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "ApiKey secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		n := issued.Add(1)
		json.NewEncoder(w).Encode(map[string]any{"access_token": "tok" + string(rune('0'+n)), "expires_in": 3600})
	})
	mux.HandleFunc("GET /usersummary-service/usersummary/daily", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok2" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"calendarDate":"2026-12-21","restingHeartRate":44,"averageStressLevel":-1}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := NewClient(srv.URL, "secret", "")
	got, err := c.DailySummary(context.Background(), time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if got.Value.RestingHeartRate == nil || *got.Value.RestingHeartRate != 44 {
		t.Errorf("bad decode: %+v", got.Value)
	}
	if len(got.JSON) == 0 {
		t.Error("raw JSON not captured")
	}
	if issued.Load() != 2 {
		t.Errorf("expected a refresh after 401, tokens issued = %d", issued.Load())
	}
}

func TestClientBadKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	_, err := NewClient(srv.URL, "wrong", "").DailySummary(context.Background(), time.Now())
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("want ErrUnauthorized, got %v", err)
	}
}
