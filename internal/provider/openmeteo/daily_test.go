package openmeteo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tolaniverse/wthr/internal/weather"
)

var lagos = weather.Location{Name: "Lagos", Lat: 6.45407, Lon: 3.39467}

// newTestClient serves fixture for every request and records the last request URL.
func newTestClient(t *testing.T, fixture string, lastURL *string) *Client {
	t.Helper()
	body, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*lastURL = r.URL.String()
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return &Client{ForecastURL: srv.URL, ArchiveURL: srv.URL, HTTP: srv.Client(), UserAgent: "wthr-test"}
}

func TestForecast(t *testing.T) {
	var got string
	c := newTestClient(t, "testdata/forecast_lagos.json", &got)

	days, err := c.Forecast(context.Background(), lagos, 5)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/v1/forecast?", "forecast_days=5", "latitude=6.4541", "precipitation_probability_max", "timezone=auto"} {
		if !strings.Contains(got, want) {
			t.Errorf("request %q missing %q", got, want)
		}
	}
	if len(days) != 5 {
		t.Fatalf("got %d days, want 5", len(days))
	}
	d := days[0]
	if d.Date.Format(time.DateOnly) != "2026-12-04" || d.Condition.Kind == weather.Unknown {
		t.Errorf("day 0 = %+v", d)
	}
	if d.Max.In(weather.Celsius) <= d.Min.In(weather.Celsius) || d.PrecipChancePct == 0 {
		t.Errorf("day 0 values look wrong: %+v", d)
	}
}

func TestForecastRejectsBadRange(t *testing.T) {
	c := New("wthr-test") // never reaches the network
	for _, n := range []int{0, 17} {
		if _, err := c.Forecast(context.Background(), lagos, n); err == nil {
			t.Errorf("Forecast(%d days) should fail", n)
		}
	}
}

func TestHistory(t *testing.T) {
	var got string
	c := newTestClient(t, "testdata/history_lagos.json", &got)

	from := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	days, err := c.History(context.Background(), lagos, from, to)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/v1/archive?", "start_date=2026-11-27", "end_date=2026-12-03"} {
		if !strings.Contains(got, want) {
			t.Errorf("request %q missing %q", got, want)
		}
	}
	if len(days) != 7 || !days[6].Date.Equal(to) {
		t.Errorf("got %d days ending %v", len(days), days[len(days)-1].Date)
	}

	if _, err := c.History(context.Background(), lagos, to, from); err == nil {
		t.Error("reversed range should fail")
	}
}

func TestToDaysSkipsNulls(t *testing.T) {
	var r dailyResponse
	hi, lo := 30.0, 25.0
	r.Daily.Time = []string{"2026-12-01", "2026-12-02"}
	r.Daily.TempMax = []*float64{&hi, nil}
	r.Daily.TempMin = []*float64{&lo, &lo}

	days, err := r.toDays()
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 1 || days[0].Avg.In(weather.Celsius) != 27.5 {
		t.Errorf("toDays = %+v, want one day with mean 27.5", days)
	}
}
