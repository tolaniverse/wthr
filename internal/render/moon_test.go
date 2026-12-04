package render

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/tolaniverse/wthr/internal/moon"
	"github.com/tolaniverse/wthr/internal/weather"
)

func TestMoonArt(t *testing.T) {
	out := MoonArt(moon.DrawBraille(moon.Phase{Fraction: 0.25, Illumination: 0.5}, 20, 10, false))
	plain := ansi.Strip(out)
	lines := strings.Split(plain, "\n")
	if len(lines) != 10 {
		t.Fatalf("got %d lines, want 10", len(lines))
	}
	braille := 0
	for _, r := range plain {
		if r >= 0x2800 && r <= 0x28FF {
			braille++
		}
	}
	if braille < 30 {
		t.Errorf("only %d braille cells:\n%s", braille, plain)
	}
	if out == plain {
		t.Error("the art should be colored")
	}
}

func TestMoon(t *testing.T) {
	at := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	info := MoonInfo{
		At:       at,
		Phase:    moon.Phase{Fraction: 0.85, Illumination: 0.227},
		NextNew:  time.Date(2026, 12, 9, 1, 10, 0, 0, time.UTC),
		NextFull: time.Date(2026, 12, 24, 1, 53, 0, 0, time.UTC),
		Location: &weather.Location{Name: "Lagos", Country: "Nigeria"},
		Astro:    &weather.Astronomy{Moonrise: "02:52 AM", Moonset: "03:03 PM"},
	}
	out := ansi.Strip(Moon(info, moon.DrawBraille(info.Phase, 8, 4, false)))
	for _, want := range []string{"Waning Crescent", "Lagos, Nigeria", "Fri 4 Dec 2026", "23%", "25.1 days", "Wed 9 Dec 01:10", "Thu 24 Dec 01:53", "02:52 AM", "03:03 PM"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}

	info.Location, info.Astro = nil, nil
	if out := ansi.Strip(Moon(info, moon.DrawBraille(info.Phase, 8, 4, false))); strings.Contains(out, "Moonrise") {
		t.Error("moonrise shown without astronomy data")
	}
}
