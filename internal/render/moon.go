package render

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/tolaniverse/wthr/internal/moon"
	"github.com/tolaniverse/wthr/internal/weather"
)

// MoonSize is the default diameter of the moon drawing in pixels.
const MoonSize = 22

var pixelColors = map[moon.Pixel]string{
	moon.Dark: "#262A33",
	moon.Lit:  "#E9E5D8",
	moon.Mare: "#B5B0A1",
}

// MoonInfo is what the moon view shows beside the drawing.
type MoonInfo struct {
	At       time.Time
	Phase    moon.Phase
	NextNew  time.Time
	NextFull time.Time
	Location *weather.Location  // optional
	Astro    *weather.Astronomy // optional: moonrise/moonset for the day
}

// Moon renders the moon drawing with phase details beside it.
func Moon(info MoonInfo, grid moon.Grid) string {
	details := lipgloss.NewStyle().PaddingLeft(4).Render(MoonDetails(info))
	return lipgloss.JoinHorizontal(lipgloss.Center, Pixels(grid), details)
}

// MoonDetails renders the text that goes beside the moon drawing.
func MoonDetails(info MoonInfo) string {
	p := info.Phase
	title := p.Emoji() + "  " + p.Name()
	if info.Location != nil {
		title += dimStyle.Render("  ·  " + info.Location.Display())
	}

	lines := []string{
		titleStyle.Render(title),
		dimStyle.Render(info.At.Format("Mon 2 Jan 2006")),
		"",
		stat("Illumination", fmt.Sprintf("%.0f%%", p.Illumination*100)),
		stat("Age", fmt.Sprintf("%.1f days", p.AgeDays())),
		"",
		stat("Next new ", info.NextNew.Format("Mon 2 Jan 15:04")),
		stat("Next full", info.NextFull.Format("Mon 2 Jan 15:04")),
	}
	if a := info.Astro; a != nil {
		lines = append(lines, "", stat("Moonrise", a.Moonrise), stat("Moonset ", a.Moonset))
	}

	return strings.Join(lines, "\n")
}

// Pixels draws a grid with half-block characters: each terminal cell holds
// two vertically stacked pixels, which keeps pixels roughly square.
func Pixels(g moon.Grid) string {
	var b strings.Builder
	for row := 0; row < len(g); row += 2 {
		for col := range g[row] {
			top := g[row][col]
			bottom := moon.Empty
			if row+1 < len(g) {
				bottom = g[row+1][col]
			}
			b.WriteString(halfBlock(top, bottom))
		}
		if row+2 < len(g) {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func halfBlock(top, bottom moon.Pixel) string {
	switch {
	case top == moon.Empty && bottom == moon.Empty:
		return " "
	case bottom == moon.Empty:
		return lipgloss.NewStyle().Foreground(lipgloss.Color(pixelColors[top])).Render("▀")
	case top == moon.Empty:
		return lipgloss.NewStyle().Foreground(lipgloss.Color(pixelColors[bottom])).Render("▄")
	}
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(pixelColors[top])).
		Background(lipgloss.Color(pixelColors[bottom])).
		Render("▀")
}
