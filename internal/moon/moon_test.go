package moon

import (
	"math"
	"testing"
	"time"
)

func utc(s string) time.Time {
	t, err := time.Parse("2006-01-02 15:04", s)
	if err != nil {
		panic(err)
	}
	return t
}

// Reference instants from NASA/USNO phase tables.
func TestAtKnownPhases(t *testing.T) {
	tests := []struct {
		when     string
		name     string
		fraction float64
	}{
		{"2024-04-08 18:21", "New Moon", 0}, // total solar eclipse
		{"2024-04-15 19:13", "First Quarter", 0.25},
		{"2024-04-23 23:49", "Full Moon", 0.5},
		{"2024-05-01 11:27", "Last Quarter", 0.75},
		{"2000-01-21 04:40", "Full Moon", 0.5}, // total lunar eclipse
	}
	for _, tt := range tests {
		p := At(utc(tt.when))
		if p.Name() != tt.name {
			t.Errorf("%s: Name() = %q, want %q (fraction %.3f)", tt.when, p.Name(), tt.name, p.Fraction)
		}
		// Within ~2% of the cycle (~14h) of the true instant.
		if d := math.Abs(math.Remainder(p.Fraction-tt.fraction, 1)); d > 0.02 {
			t.Errorf("%s: fraction %.3f, want ≈%.2f", tt.when, p.Fraction, tt.fraction)
		}
	}
}

func TestIllumination(t *testing.T) {
	if got := At(utc("2024-04-23 23:49")).Illumination; got < 0.99 {
		t.Errorf("full moon illumination = %.3f", got)
	}
	if got := At(utc("2024-04-08 18:21")).Illumination; got > 0.01 {
		t.Errorf("new moon illumination = %.3f", got)
	}
	if got := At(utc("2024-04-15 19:13")).Illumination; math.Abs(got-0.5) > 0.03 {
		t.Errorf("first quarter illumination = %.3f", got)
	}
}

func TestFractionIsContinuous(t *testing.T) {
	at := utc("2026-01-01 00:00")
	prev := At(at).Fraction
	for range 24 * 60 {
		at = at.Add(time.Hour)
		cur := At(at).Fraction
		step := math.Mod(cur-prev+1, 1) // forward distance, handling the 1→0 wrap
		if step <= 0 || step > 0.003 {  // one hour ≈ 0.0014 of a cycle
			t.Fatalf("%s: fraction jumped %.4f → %.4f", at.Format(time.DateTime), prev, cur)
		}
		prev = cur
	}
}

func TestNext(t *testing.T) {
	start := utc("2024-04-01 00:00")
	tests := []struct {
		target float64
		want   string
	}{
		{0, "2024-04-08 18:21"},
		{0.5, "2024-04-23 23:49"},
	}
	for _, tt := range tests {
		got := Next(start, tt.target)
		if d := got.Sub(utc(tt.want)).Abs(); d > 3*time.Hour {
			t.Errorf("Next(%v) = %s, want ≈%s (off by %s)", tt.target, got.Format(time.DateTime), tt.want, d)
		}
	}
}

func count(g Grid, px Pixel) int {
	n := 0
	for _, row := range g {
		for _, p := range row {
			if p == px {
				n++
			}
		}
	}
	return n
}

func TestDraw(t *testing.T) {
	const size = 20
	full := Draw(Phase{Fraction: 0.5, Illumination: 1}, size, false)
	if count(full, Dark) != 0 || count(full, Lit)+count(full, Mare) == 0 {
		t.Error("full moon should be entirely lit")
	}
	if count(full, Mare) == 0 {
		t.Error("full moon should show maria")
	}
	newMoon := Draw(Phase{Fraction: 0}, size, false)
	if count(newMoon, Lit)+count(newMoon, Mare) != 0 {
		t.Error("new moon should be entirely dark")
	}

	// First quarter: right half lit in the north, left half in the south.
	litCol := func(g Grid, col int) bool { return g[size/2][col] == Lit || g[size/2][col] == Mare }
	north := Draw(Phase{Fraction: 0.25}, size, false)
	south := Draw(Phase{Fraction: 0.25}, size, true)
	if !litCol(north, size-2) || litCol(north, 1) {
		t.Error("northern first quarter should be lit on the right")
	}
	if !litCol(south, 1) || litCol(south, size-2) {
		t.Error("southern first quarter should be lit on the left")
	}

	if g := Draw(Phase{}, 1, false); len(g) != 4 {
		t.Errorf("size should clamp to 4, got %d", len(g))
	}
}
