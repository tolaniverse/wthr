// Package moon computes lunar phases and draws the moon as a pixel grid.
// It is pure: no I/O, and time is always passed in.
package moon

import (
	"math"
	"time"
)

// SynodicMonth is the mean length of a lunar cycle in days.
const SynodicMonth = 29.530588853

// Phase describes the moon at one instant.
type Phase struct {
	// Fraction is the position in the cycle: 0 new, 0.25 first quarter,
	// 0.5 full, 0.75 last quarter.
	Fraction float64
	// Illumination is the lit fraction of the disc, 0 to 1.
	Illumination float64
}

// Waxing reports whether the lit part is growing.
func (p Phase) Waxing() bool { return p.Fraction < 0.5 }

// AgeDays is the approximate time since the last new moon.
func (p Phase) AgeDays() float64 { return p.Fraction * SynodicMonth }

// Name returns the conventional phase name. Principal phases
// (new, quarters, full) cover about one day either side.
func (p Phase) Name() string {
	const day = 1 / SynodicMonth
	switch f := p.Fraction; {
	case f < day || f >= 1-day:
		return "New Moon"
	case f < 0.25-day:
		return "Waxing Crescent"
	case f < 0.25+day:
		return "First Quarter"
	case f < 0.5-day:
		return "Waxing Gibbous"
	case f < 0.5+day:
		return "Full Moon"
	case f < 0.75-day:
		return "Waning Gibbous"
	case f < 0.75+day:
		return "Last Quarter"
	}
	return "Waning Crescent"
}

// Emoji returns the moon emoji for the phase (northern hemisphere view).
func (p Phase) Emoji() string {
	icons := []string{"🌑", "🌒", "🌓", "🌔", "🌕", "🌖", "🌗", "🌘"}
	return icons[int(math.Round(p.Fraction*8))%8]
}

// At computes the phase at t, using the low-precision formulas from
// Meeus, "Astronomical Algorithms", ch. 48–49 (illumination good to ~1%).
func At(t time.Time) Phase {
	jd := julianDay(t)
	T := (jd - 2451545.0) / 36525 // Julian centuries since J2000

	D := deg(297.8501921 + 445267.1114034*T - 0.0018819*T*T)  // mean elongation
	M := deg(357.5291092 + 35999.0502909*T - 0.0001536*T*T)   // sun's mean anomaly
	Mp := deg(134.9633964 + 477198.8675055*T + 0.0087414*T*T) // moon's mean anomaly

	// True elongation of the moon from the sun over the full 0–360° cycle.
	// This is 180° minus the phase angle i of eq. 48.4; keeping it unfolded
	// makes the cycle position continuous through new and full moon.
	elongation := deg(D +
		6.289*sin(Mp) -
		2.100*sin(M) +
		1.274*sin(2*D-Mp) +
		0.658*sin(2*D) +
		0.214*sin(2*Mp) +
		0.110*sin(D))

	return Phase{
		Fraction:     elongation / 360,
		Illumination: (1 - math.Cos(elongation*math.Pi/180)) / 2, // eq. 48.1 with i = 180° − elongation
	}
}

// Next returns the first time after t when the cycle reaches target
// (0 for new moon, 0.5 for full), to within a minute.
func Next(t time.Time, target float64) time.Time {
	// Distance still to travel through the cycle, in (0, 1].
	dist := func(at time.Time) float64 {
		d := math.Mod(target-At(at).Fraction+1, 1)
		if d == 0 {
			d = 1
		}
		return d
	}
	// Step forward until the distance wraps (we passed the target), then bisect.
	lo, prev := t, dist(t)
	for step := 0; step < 24*31; step++ {
		hi := lo.Add(time.Hour)
		cur := dist(hi)
		if cur > prev { // wrapped from ~0 to ~1
			for hi.Sub(lo) > time.Minute {
				mid := lo.Add(hi.Sub(lo) / 2)
				if dist(mid) > dist(lo) {
					hi = mid
				} else {
					lo = mid
				}
			}
			return hi.Truncate(time.Minute)
		}
		lo, prev = hi, cur
	}
	return t.Add(time.Duration(SynodicMonth * 24 * float64(time.Hour))) // unreachable in practice
}

func julianDay(t time.Time) float64 {
	return float64(t.UTC().UnixNano())/float64(24*time.Hour) + 2440587.5
}

// deg normalizes an angle to [0, 360).
func deg(a float64) float64 {
	a = math.Mod(a, 360)
	if a < 0 {
		a += 360
	}
	return a
}

func sin(degrees float64) float64 { return math.Sin(degrees * math.Pi / 180) }
