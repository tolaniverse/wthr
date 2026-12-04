package wttr

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/tolaniverse/wthr/internal/weather"
)

var lagos = weather.Location{Name: "Lagos", Country: "Nigeria", Lat: 6.45407, Lon: 3.39467}

func newTestClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL, HTTP: srv.Client(), UserAgent: "wthr-test"}
}

func TestReport(t *testing.T) {
	fixture, err := os.ReadFile("testdata/lagos.json")
	if err != nil {
		t.Fatal(err)
	}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/6.4541,3.3947" || r.URL.Query().Get("format") != "j1" {
			t.Errorf("unexpected request %s", r.URL)
		}
		if ua := r.Header.Get("User-Agent"); ua != "wthr-test" {
			t.Errorf("User-Agent = %q", ua)
		}
		_, _ = w.Write(fixture)
	})

	rep, err := c.Report(context.Background(), lagos)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Location != lagos {
		t.Errorf("Location = %+v, want the geocoded location", rep.Location)
	}
	if got := rep.Current.Temp.Format(weather.Celsius); got != "30°C" {
		t.Errorf("current temp = %s, want 30°C", got)
	}
	if rep.Current.Condition.Description == "" || rep.Current.WindDir == "" {
		t.Errorf("current conditions incomplete: %+v", rep.Current)
	}
	if len(rep.Days) != 3 {
		t.Fatalf("got %d days, want 3", len(rep.Days))
	}
	d := rep.Days[0]
	if d.Date.Format("2006-01-02") != "2026-12-04" || d.Max.Format(weather.Celsius) != "32°C" {
		t.Errorf("day 0 = %+v", d)
	}
	if d.Astro.MoonPhase != "Waning Crescent" || d.Astro.MoonIllumination != 23 {
		t.Errorf("astronomy = %+v", d.Astro)
	}
}

func TestReportErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"rate limited", http.StatusTooManyRequests, "", weather.ErrRateLimited},
		{"server error", http.StatusInternalServerError, "boom", nil},
		{"bad number", http.StatusOK, `{"current_condition":[{"temp_C":"hot"}]}`, nil},
		{"empty", http.StatusOK, `{}`, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			})
			_, err := c.Report(context.Background(), lagos)
			if err == nil {
				t.Fatal("want error, got nil")
			}
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}
