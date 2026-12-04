package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/tolaniverse/wthr/internal/weather"
)

func TestCurrent(t *testing.T) {
	r := weather.Report{
		Location: weather.Location{Name: "Lagos", Region: "Lagos", Country: "Nigeria"},
		Current: weather.Current{
			Temp:      weather.FromCelsius(30),
			FeelsLike: weather.FromCelsius(34),
			Condition: weather.Condition{Kind: weather.PartlyCloudy, Description: "Partly cloudy"},
			WindKmph:  12, WindDir: "SW", HumidityPct: 70,
		},
		Days: []weather.Day{{Astro: weather.Astronomy{Sunrise: "06:43 AM", Sunset: "06:29 PM"}}},
	}

	tests := map[weather.Unit][]string{
		weather.Celsius:    {"30°C", "feels like 34°C"},
		weather.Fahrenheit: {"86°F", "feels like 93°F"},
		weather.Kelvin:     {"303K", "feels like 307K"},
	}
	for u, wants := range tests {
		out := ansi.Strip(Current(r, u))
		for _, w := range append(wants, "Lagos, Nigeria", "Partly cloudy", "12 km/h SW", "70%", "06:43 AM → 06:29 PM") {
			if !strings.Contains(out, w) {
				t.Errorf("unit %v: output missing %q:\n%s", u, w, out)
			}
		}
	}
}
