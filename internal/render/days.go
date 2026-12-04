package render

import (
	"fmt"
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"

	"github.com/tolaniverse/wthr/internal/weather"
)

// rangeBarWidth is the width of the min–max temperature bar.
const rangeBarWidth = 16

var (
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D8FA9")).Padding(0, 1)
	cellStyle   = lipgloss.NewStyle().Padding(0, 1)
	barOnStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#F5A623"))
	barOffStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#3A4250"))
)

// Forecast renders a daily forecast table.
func Forecast(loc weather.Location, days []weather.Day, u weather.Unit) string {
	title := fmt.Sprintf("%s · %d-day forecast", loc.Display(), len(days))
	return dayTable(title, days, u, true)
}

// History renders observed days plus a summary line.
func History(loc weather.Location, days []weather.Day, u weather.Unit) string {
	if len(days) == 0 {
		return titleStyle.Render(loc.Display()) + "\nNo history available for that range."
	}
	title := fmt.Sprintf("%s · %s to %s",
		loc.Display(), days[0].Date.Format("2 Jan 2006"), days[len(days)-1].Date.Format("2 Jan 2006"))
	return dayTable(title, days, u, false) + "\n" + HistorySummary(days, u)
}

func dayTable(title string, days []weather.Day, u weather.Unit, withChance bool) string {
	lo, hi := tempBounds(days)

	headers := []string{"Day", "", "Conditions", "Low", "High", "", "Precip"}
	if withChance {
		headers = append(headers, "Chance")
	}
	headers = append(headers, "Wind")

	t := table.New().
		Headers(headers...).
		Border(lipgloss.HiddenBorder()).
		BorderHeader(false).
		BorderTop(false).
		BorderBottom(false).
		StyleFunc(func(row, _ int) lipgloss.Style {
			if row == table.HeaderRow {
				return headerStyle
			}
			return cellStyle
		})

	for _, d := range days {
		row := []string{
			d.Date.Format("Mon 02 Jan"),
			Icon(d.Condition.Kind),
			d.Condition.Description,
			d.Min.Format(u),
			d.Max.Format(u),
			rangeBar(d.Min.In(weather.Celsius), d.Max.In(weather.Celsius), lo, hi),
			fmt.Sprintf("%.1f mm", d.PrecipMM),
		}
		if withChance {
			row = append(row, fmt.Sprintf("%d%%", d.PrecipChancePct))
		}
		row = append(row, fmt.Sprintf("%.0f km/h", d.WindMaxKmph))
		t.Row(row...)
	}
	return titleStyle.Render(title) + "\n" + t.Render()
}

// tempBounds returns the lowest min and highest max (°C) across days.
func tempBounds(days []weather.Day) (lo, hi float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	for _, d := range days {
		lo = math.Min(lo, d.Min.In(weather.Celsius))
		hi = math.Max(hi, d.Max.In(weather.Celsius))
	}
	return lo, hi
}

// rangeBar draws [dayLo, dayHi] as a highlighted segment within [lo, hi].
func rangeBar(dayLo, dayHi, lo, hi float64) string {
	span := hi - lo
	if span <= 0 {
		return barOnStyle.Render(strings.Repeat("━", rangeBarWidth))
	}
	start := int(math.Round((dayLo - lo) / span * rangeBarWidth))
	end := int(math.Round((dayHi - lo) / span * rangeBarWidth))
	if end <= start { // always show at least one cell
		end = min(start+1, rangeBarWidth)
		start = end - 1
	}
	return barOffStyle.Render(strings.Repeat("─", start)) +
		barOnStyle.Render(strings.Repeat("━", end-start)) +
		barOffStyle.Render(strings.Repeat("─", rangeBarWidth-end))
}

// HistorySummary is a one-line summary of observed days: averages, extremes and total precipitation.
func HistorySummary(days []weather.Day, u weather.Unit) string {
	if len(days) == 0 {
		return ""
	}
	var sumHi, sumLo, rain float64
	hottest, coldest := days[0], days[0]
	for _, d := range days {
		sumHi += d.Max.In(weather.Celsius)
		sumLo += d.Min.In(weather.Celsius)
		rain += d.PrecipMM
		if d.Max.In(weather.Celsius) > hottest.Max.In(weather.Celsius) {
			hottest = d
		}
		if d.Min.In(weather.Celsius) < coldest.Min.In(weather.Celsius) {
			coldest = d
		}
	}
	n := float64(len(days))
	return strings.Join([]string{
		stat("Avg high", weather.FromCelsius(sumHi/n).Format(u)),
		stat("Avg low", weather.FromCelsius(sumLo/n).Format(u)),
		stat("Hottest", hottest.Max.Format(u)+" "+dimStyle.Render(hottest.Date.Format("2 Jan"))),
		stat("Coldest", coldest.Min.Format(u)+" "+dimStyle.Render(coldest.Date.Format("2 Jan"))),
		stat("Total precip", fmt.Sprintf("%.1f mm", rain)),
	}, "   ")
}
