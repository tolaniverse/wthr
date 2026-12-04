// Package render draws weather data as styled text for non-interactive output.
// Callers write through lipgloss.Fprint so colors are dropped when stdout isn't a terminal.
package render

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/tolaniverse/wthr/internal/weather"
)

var (
	titleStyle = lipgloss.NewStyle().Bold(true)
	tempStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F5A623"))
	dimStyle   = lipgloss.NewStyle().Faint(true)
	labelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D8FA9"))
	boxStyle   = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#4A5568")).
			Padding(0, 2)
)

// Current renders the current conditions for a report.
func Current(r weather.Report, u weather.Unit) string {
	c := r.Current
	lines := []string{
		titleStyle.Render(r.Location.Display()),
		"",
		Icon(c.Condition.Kind) + "  " + c.Condition.Description,
		tempStyle.Render(c.Temp.Format(u)) + "  " + dimStyle.Render("feels like "+c.FeelsLike.Format(u)),
		"",
		stat("Humidity", fmt.Sprintf("%d%%", c.HumidityPct)) + "   " +
			stat("Wind", fmt.Sprintf("%d km/h %s", c.WindKmph, c.WindDir)) + "   " +
			stat("UV", fmt.Sprint(c.UVIndex)),
		stat("Pressure", fmt.Sprintf("%d hPa", c.PressureHPa)) + "   " +
			stat("Visibility", fmt.Sprintf("%d km", c.VisibilityKm)) + "   " +
			stat("Precip", fmt.Sprintf("%.1f mm", c.PrecipMM)),
	}
	if len(r.Days) > 0 {
		a := r.Days[0].Astro
		lines = append(lines, stat("Sun", a.Sunrise+" → "+a.Sunset))
	}
	return boxStyle.Render(strings.Join(lines, "\n"))
}

func stat(label, value string) string {
	return labelStyle.Render(label) + " " + value
}

// Icon returns an emoji for a condition kind.
func Icon(k weather.Kind) string {
	switch k {
	case weather.Clear:
		return "☀️"
	case weather.PartlyCloudy:
		return "⛅"
	case weather.Cloudy:
		return "☁️"
	case weather.Fog:
		return "🌫️"
	case weather.Drizzle:
		return "🌦️"
	case weather.Rain:
		return "🌧️"
	case weather.Sleet:
		return "🌨️"
	case weather.Snow:
		return "❄️"
	case weather.Thunder:
		return "⛈️"
	}
	return "🌡️"
}
