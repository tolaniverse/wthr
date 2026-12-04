package render

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/tolaniverse/wthr/internal/braille"
	"github.com/tolaniverse/wthr/internal/moon"
	"github.com/tolaniverse/wthr/internal/weather"
)

// MoonSize is the default width of the moon drawing in cells; it is half as
// many rows tall.
const MoonSize = 22

// MoonPalette colors the layers of moon.Art, in the order of Art.Layers:
// terminator, lit limb, dark limb, highlands, maria, night side.
var MoonPalette = []color.Color{
	lipgloss.Color("#F5D58A"),
	lipgloss.Color("#F2EEE3"),
	lipgloss.Color("#4A5060"),
	lipgloss.Color("#D9D3C2"),
	lipgloss.Color("#9C9787"),
	lipgloss.Color("#3A404C"),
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
func Moon(info MoonInfo, art moon.Art) string {
	details := lipgloss.NewStyle().PaddingLeft(4).Render(MoonDetails(info))
	return lipgloss.JoinHorizontal(lipgloss.Center, MoonArt(art), details)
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

// MoonArt renders moon braille art, each cell in the color of its most
// prominent layer.
func MoonArt(a moon.Art) string {
	layers := a.Layers()
	cols, rows := layers[0].Size()
	styles := make([]lipgloss.Style, len(MoonPalette))
	for i, c := range MoonPalette {
		styles[i] = lipgloss.NewStyle().Foreground(c)
	}
	var b strings.Builder
	for row := range rows {
		for col := range cols {
			var bits uint8
			first := -1
			for i, l := range layers {
				if lb := l.Bits(col, row); lb != 0 {
					bits |= lb
					if first < 0 {
						first = i
					}
				}
			}
			if first < 0 {
				b.WriteByte(' ')
				continue
			}
			b.WriteString(styles[first].Render(string(braille.RuneOf(bits))))
		}
		if row < rows-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}
