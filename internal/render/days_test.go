package render

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/tolaniverse/wthr/internal/weather"
)

func testDays() []weather.Day {
	day := func(d int, lo, hi, rain float64) weather.Day {
		return weather.Day{
			Date:            time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC),
			Condition:       weather.Condition{Kind: weather.Rain, Description: "Showers"},
			Min:             weather.FromCelsius(lo),
			Max:             weather.FromCelsius(hi),
			PrecipMM:        rain,
			PrecipChancePct: 80,
			WindMaxKmph:     12,
		}
	}
	return []weather.Day{day(4, 26, 31, 1.5), day(5, 24, 29, 0.5)}
}

func TestForecast(t *testing.T) {
	out := ansi.Strip(Forecast(weather.Location{Name: "Lagos"}, testDays(), weather.Fahrenheit))
	for _, want := range []string{"Lagos · 2-day forecast", "Fri 04 Dec", "Showers", "79°F", "88°F", "1.5 mm", "80%", "12 km/h", "Chance"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestHistory(t *testing.T) {
	out := ansi.Strip(History(weather.Location{Name: "Lagos"}, testDays(), weather.Celsius))
	for _, want := range []string{"4 Dec 2026 to 5 Dec 2026", "Avg high 30°C", "Hottest 31°C", "Coldest 24°C", "Total precip 2.0 mm"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Chance") {
		t.Error("history should not show a rain chance column")
	}
	if got := ansi.Strip(History(weather.Location{Name: "Lagos"}, nil, weather.Celsius)); !strings.Contains(got, "No history") {
		t.Errorf("empty history = %q", got)
	}
}

func TestRangeBar(t *testing.T) {
	tests := []struct {
		dayLo, dayHi, lo, hi float64
		want                 string
	}{
		{20, 30, 20, 30, strings.Repeat("━", 16)},
		{20, 25, 20, 30, strings.Repeat("━", 8) + strings.Repeat("─", 8)},
		{25, 25, 20, 30, strings.Repeat("─", 8) + "━" + strings.Repeat("─", 7)},
		{30, 30, 20, 30, strings.Repeat("─", 15) + "━"},
		{5, 5, 5, 5, strings.Repeat("━", 16)},
	}
	for _, tt := range tests {
		if got := ansi.Strip(rangeBar(tt.dayLo, tt.dayHi, tt.lo, tt.hi)); got != tt.want {
			t.Errorf("rangeBar(%v,%v,%v,%v) = %q, want %q", tt.dayLo, tt.dayHi, tt.lo, tt.hi, got, tt.want)
		}
	}
}
