// Package wttr is a client for wttr.in's JSON (j1) API.
//
// It always queries by coordinates: wttr.in's own name lookup is unreliable
// (for example "Lagos" can resolve to a place in Laos), so names are
// geocoded elsewhere first.
package wttr

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tolaniverse/wthr/internal/provider"
	"github.com/tolaniverse/wthr/internal/weather"
)

// DefaultBaseURL is the public wttr.in endpoint.
const DefaultBaseURL = "https://wttr.in"

// Client fetches reports from wttr.in.
type Client struct {
	BaseURL   string
	HTTP      *http.Client
	UserAgent string
}

// New returns a Client for the public wttr.in API.
func New(userAgent string) *Client {
	return &Client{BaseURL: DefaultBaseURL, HTTP: provider.NewHTTPClient(), UserAgent: userAgent}
}

// Report fetches current conditions and up to 3 days of forecast for loc.
func (c *Client) Report(ctx context.Context, loc weather.Location) (weather.Report, error) {
	url := fmt.Sprintf("%s/%.4f,%.4f?format=j1", c.BaseURL, loc.Lat, loc.Lon)
	var resp j1Response
	if err := provider.GetJSON(ctx, c.HTTP, url, c.UserAgent, &resp); err != nil {
		return weather.Report{}, fmt.Errorf("wttr.in: %w", err)
	}
	rep, err := resp.toReport()
	if err != nil {
		return weather.Report{}, fmt.Errorf("wttr.in: %w", err)
	}
	rep.Location = loc
	if loc.Name == "" { // coordinates: name them after the nearest place
		rep.Location.Name, rep.Location.Region, rep.Location.Country =
			rep.Nearest.Name, rep.Nearest.Region, rep.Nearest.Country
	}
	return rep, nil
}

// j1 DTOs. wttr.in encodes every number as a string.
type j1Response struct {
	CurrentCondition []j1Current `json:"current_condition"`
	Weather          []j1Day     `json:"weather"`
	NearestArea      []j1Area    `json:"nearest_area"`
}

// j1Area is a named place. At sea wttr.in sends an empty object.
type j1Area struct {
	AreaName  j1Value `json:"areaName"`
	Region    j1Value `json:"region"`
	Country   j1Value `json:"country"`
	Latitude  string  `json:"latitude"`
	Longitude string  `json:"longitude"`
}

type j1Value []struct {
	Value string `json:"value"`
}

func (v j1Value) String() string {
	if len(v) == 0 {
		return ""
	}
	return strings.TrimSpace(v[0].Value)
}

type j1Current struct {
	TempC          string  `json:"temp_C"`
	FeelsLikeC     string  `json:"FeelsLikeC"`
	WeatherCode    string  `json:"weatherCode"`
	WeatherDesc    j1Value `json:"weatherDesc"`
	Humidity       string  `json:"humidity"`
	CloudCover     string  `json:"cloudcover"`
	PrecipMM       string  `json:"precipMM"`
	Pressure       string  `json:"pressure"`
	UVIndex        string  `json:"uvIndex"`
	Visibility     string  `json:"visibility"`
	WindspeedKmph  string  `json:"windspeedKmph"`
	Winddir16Point string  `json:"winddir16Point"`
}

type j1Day struct {
	Date      string `json:"date"`
	MinTempC  string `json:"mintempC"`
	MaxTempC  string `json:"maxtempC"`
	AvgTempC  string `json:"avgtempC"`
	Astronomy []struct {
		Sunrise          string `json:"sunrise"`
		Sunset           string `json:"sunset"`
		Moonrise         string `json:"moonrise"`
		Moonset          string `json:"moonset"`
		MoonPhase        string `json:"moon_phase"`
		MoonIllumination string `json:"moon_illumination"`
	} `json:"astronomy"`
}

// parser collects the first number-parsing error so mapping code stays flat.
type parser struct{ err error }

func (p *parser) int(field, s string) int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil && p.err == nil {
		p.err = fmt.Errorf("parse %s %q: %w", field, s, err)
	}
	return v
}

func (p *parser) float(field, s string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil && p.err == nil {
		p.err = fmt.Errorf("parse %s %q: %w", field, s, err)
	}
	return v
}

func (p *parser) temp(field, s string) weather.Temperature {
	return weather.FromCelsius(p.float(field, s))
}

func (r j1Response) toReport() (weather.Report, error) {
	if len(r.CurrentCondition) == 0 {
		return weather.Report{}, fmt.Errorf("response has no current conditions")
	}
	var p parser
	cc := r.CurrentCondition[0]
	rep := weather.Report{
		Current: weather.Current{
			Temp:         p.temp("temp_C", cc.TempC),
			FeelsLike:    p.temp("FeelsLikeC", cc.FeelsLikeC),
			Condition:    weather.Condition{Kind: kindOf(p.int("weatherCode", cc.WeatherCode)), Description: cc.WeatherDesc.String()},
			HumidityPct:  p.int("humidity", cc.Humidity),
			CloudPct:     p.int("cloudcover", cc.CloudCover),
			PrecipMM:     p.float("precipMM", cc.PrecipMM),
			PressureHPa:  p.int("pressure", cc.Pressure),
			UVIndex:      p.int("uvIndex", cc.UVIndex),
			VisibilityKm: p.int("visibility", cc.Visibility),
			WindKmph:     p.int("windspeedKmph", cc.WindspeedKmph),
			WindDir:      cc.Winddir16Point,
		},
	}

	if len(r.NearestArea) > 0 && r.NearestArea[0].AreaName.String() != "" {
		a := r.NearestArea[0]
		rep.Nearest = weather.Location{
			Name: a.AreaName.String(), Region: a.Region.String(), Country: a.Country.String(),
			Lat: p.float("nearest latitude", a.Latitude), Lon: p.float("nearest longitude", a.Longitude),
		}
	}

	for _, d := range r.Weather {
		date, err := time.Parse(time.DateOnly, d.Date)
		if err != nil {
			return weather.Report{}, fmt.Errorf("parse date %q: %w", d.Date, err)
		}
		day := weather.Day{
			Date: date,
			Min:  p.temp("mintempC", d.MinTempC),
			Max:  p.temp("maxtempC", d.MaxTempC),
			Avg:  p.temp("avgtempC", d.AvgTempC),
		}
		if len(d.Astronomy) > 0 {
			a := d.Astronomy[0]
			day.Astro = weather.Astronomy{
				Sunrise: a.Sunrise, Sunset: a.Sunset,
				Moonrise: a.Moonrise, Moonset: a.Moonset,
				MoonPhase:        a.MoonPhase,
				MoonIllumination: p.int("moon_illumination", a.MoonIllumination),
			}
		}
		rep.Days = append(rep.Days, day)
	}
	if p.err != nil {
		return weather.Report{}, p.err
	}
	return rep, nil
}
