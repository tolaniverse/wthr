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

func TestReportNamesCoordinates(t *testing.T) {
	fixture, err := os.ReadFile("testdata/lagos.json")
	if err != nil {
		t.Fatal(err)
	}
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(fixture) })

	rep, err := c.Report(context.Background(), weather.Location{Lat: 6.45, Lon: 3.39})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Nearest.Name != "Lagos" || rep.Nearest.Country != "Nigeria" || rep.Nearest.Lat != 6.453 {
		t.Errorf("Nearest = %+v", rep.Nearest)
	}
	if rep.Location.Display() != "Lagos, Nigeria" || rep.Location.Lat != 6.45 {
		t.Errorf("unnamed location should take the nearest name but keep its coordinates: %+v", rep.Location)
	}

	// A named location keeps its own name.
	rep, _ = c.Report(context.Background(), lagos)
	if rep.Location != lagos {
		t.Errorf("named location changed: %+v", rep.Location)
	}
}

func TestReportAtSea(t *testing.T) {
	// wttr.in sends an empty nearest_area over open water.
	body := `{"current_condition":[{"temp_C":"16","FeelsLikeC":"15","weatherCode":"266","weatherDesc":[{"value":"Light drizzle"}],
		"humidity":"90","cloudcover":"100","precipMM":"0.1","pressure":"1012","uvIndex":"0","visibility":"10","windspeedKmph":"30","winddir16Point":"W"}],
		"nearest_area":[{}],"weather":[]}`
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) })
	rep, err := c.Report(context.Background(), weather.Location{Lat: 51, Lon: -30})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Nearest != (weather.Location{}) || rep.Location.Name != "" {
		t.Errorf("at sea there is no nearest place: %+v / %+v", rep.Nearest, rep.Location)
	}
	if rep.Location.Display() != "51.00°N 30.00°W" || rep.Current.Condition.Kind != weather.Drizzle {
		t.Errorf("Display = %q, condition %+v", rep.Location.Display(), rep.Current.Condition)
	}
}
