// Package weather holds provider-independent weather types. It does no I/O.
package weather

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrUnknownLocation means a place name could not be resolved.
	ErrUnknownLocation = errors.New("location not found")
	// ErrRateLimited means an upstream API refused the request for too many calls.
	ErrRateLimited = errors.New("rate limited by weather service, try again in a minute")
)

// Location is a resolved place.
type Location struct {
	Name    string
	Region  string
	Country string
	Lat     float64
	Lon     float64
}

// Display returns "Name, Region, Country" without empty or repeated parts.
func (l Location) Display() string {
	parts := make([]string, 0, 3)
	for _, p := range []string{l.Name, l.Region, l.Country} {
		if p != "" && (len(parts) == 0 || parts[len(parts)-1] != p) {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, ", ")
}

// ParseCoords parses "lat,lon". ok is false if s isn't a valid coordinate pair.
func ParseCoords(s string) (loc Location, ok bool) {
	a, b, found := strings.Cut(s, ",")
	if !found {
		return Location{}, false
	}
	lat, err1 := strconv.ParseFloat(strings.TrimSpace(a), 64)
	lon, err2 := strconv.ParseFloat(strings.TrimSpace(b), 64)
	if err1 != nil || err2 != nil || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return Location{}, false
	}
	return Location{Name: fmt.Sprintf("%.4f, %.4f", lat, lon), Lat: lat, Lon: lon}, true
}

// Current is the current observation.
type Current struct {
	Temp         Temperature
	FeelsLike    Temperature
	Condition    Condition
	HumidityPct  int
	CloudPct     int
	PrecipMM     float64
	PressureHPa  int
	UVIndex      int
	VisibilityKm int
	WindKmph     int
	WindDir      string
}

// Astronomy is the sun and moon data for a day.
type Astronomy struct {
	Sunrise, Sunset   string
	Moonrise, Moonset string
	MoonPhase         string
	MoonIllumination  int
}

// Day is one day of forecast or history. Fields a provider doesn't
// supply are left zero.
type Day struct {
	Date            time.Time
	Condition       Condition
	Min, Max, Avg   Temperature
	PrecipMM        float64
	PrecipChancePct int // forecasts only
	WindMaxKmph     float64
	Astro           Astronomy
}

// Sample is the current temperature and cloud cover at one point, for maps.
type Sample struct {
	Lat, Lon float64
	Temp     Temperature
	CloudPct float64
	OK       bool // false when the provider had no data for the point
}

// Report is what a provider returns for a location.
type Report struct {
	Location Location
	Current  Current
	Days     []Day
}
