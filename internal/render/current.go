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
		Icon(c.Condition.Code) + "  " + c.Condition.Description,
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

// Icon maps a WorldWeatherOnline condition code to an emoji.
func Icon(code int) string {
	switch code {
	case 113:
		return "☀️"
	case 116:
		return "⛅"
	case 119, 122:
		return "☁️"
	case 143, 248, 260:
		return "🌫️"
	case 200, 386, 389, 392, 395:
		return "⛈️"
	case 179, 227, 230, 323, 326, 329, 332, 335, 338, 368, 371:
		return "❄️"
	case 182, 185, 281, 284, 311, 314, 317, 320, 350, 362, 365, 374, 377:
		return "🌨️"
	case 176, 263, 266, 293, 296, 299, 302, 305, 308, 353, 356, 359:
		return "🌧️"
	}
	return "🌡️"
}
