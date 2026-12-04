// Package weather holds provider-independent weather types. It does no I/O.
package weather

import (
	"errors"
	"fmt"
	"math"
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

// Display returns "Name, Region, Country" without empty or repeated parts,
// or the coordinates when the place has no name.
func (l Location) Display() string {
	parts := make([]string, 0, 3)
	for _, p := range []string{l.Name, l.Region, l.Country} {
		if p != "" && (len(parts) == 0 || parts[len(parts)-1] != p) {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		return FormatCoords(l.Lat, l.Lon)
	}
	return strings.Join(parts, ", ")
}

// FormatCoords returns coordinates as "6.45°N 3.39°E".
func FormatCoords(lat, lon float64) string {
	ns, ew := "N", "E"
	if lat < 0 {
		lat, ns = -lat, "S"
	}
	if lon < 0 {
		lon, ew = -lon, "W"
	}
	return fmt.Sprintf("%.2f°%s %.2f°%s", lat, ns, lon, ew)
}

// DistanceKm is the great-circle distance between two places.
func DistanceKm(a, b Location) float64 {
	const earthRadiusKm = 6371.0
	rad := func(d float64) float64 { return d * math.Pi / 180 }
	dLat, dLon := rad(b.Lat-a.Lat), rad(b.Lon-a.Lon)
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(rad(a.Lat))*math.Cos(rad(b.Lat))*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadiusKm * math.Asin(math.Min(1, math.Sqrt(h)))
}

// ParseCoords parses "lat,lon" into an unnamed location (providers may name
// it later). ok is false if s isn't a valid coordinate pair.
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
	return Location{Lat: lat, Lon: lon}, true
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
	// Nearest is the closest named place the provider knows, with its own
	// coordinates; zero when there is none, such as at sea.
	Nearest Location
	Current Current
	Days    []Day
}
