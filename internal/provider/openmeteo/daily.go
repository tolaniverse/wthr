package openmeteo

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tolaniverse/wthr/internal/provider"
	"github.com/tolaniverse/wthr/internal/weather"
)

const (
	DefaultForecastURL = "https://api.open-meteo.com"
	DefaultArchiveURL  = "https://archive-api.open-meteo.com"

	// MaxForecastDays is the furthest Open-Meteo forecasts.
	MaxForecastDays = 16
)

// ArchiveStart is the earliest date the archive covers.
var ArchiveStart = time.Date(1940, 1, 1, 0, 0, 0, 0, time.UTC)

// Client fetches daily forecasts and history.
type Client struct {
	ForecastURL string
	ArchiveURL  string
	HTTP        *http.Client
	UserAgent   string
}

// New returns a Client for the public Open-Meteo APIs.
func New(userAgent string) *Client {
	return &Client{
		ForecastURL: DefaultForecastURL,
		ArchiveURL:  DefaultArchiveURL,
		HTTP:        provider.NewHTTPClient(),
		UserAgent:   userAgent,
	}
}

var (
	historyVars  = []string{"weather_code", "temperature_2m_max", "temperature_2m_min", "temperature_2m_mean", "precipitation_sum", "wind_speed_10m_max"}
	forecastVars = append(historyVars[:len(historyVars):len(historyVars)], "precipitation_probability_max")
)

// Forecast returns daily forecasts starting today (in the location's time zone).
func (c *Client) Forecast(ctx context.Context, loc weather.Location, days int) ([]weather.Day, error) {
	if days < 1 || days > MaxForecastDays {
		return nil, fmt.Errorf("forecast days must be 1-%d, got %d", MaxForecastDays, days)
	}
	q := baseQuery(loc, forecastVars)
	q.Set("forecast_days", fmt.Sprint(days))
	return c.daily(ctx, c.ForecastURL+"/v1/forecast?"+q.Encode())
}

// History returns observed daily weather for the inclusive date range.
func (c *Client) History(ctx context.Context, loc weather.Location, from, to time.Time) ([]weather.Day, error) {
	if to.Before(from) {
		return nil, fmt.Errorf("history range ends (%s) before it starts (%s)", to.Format(time.DateOnly), from.Format(time.DateOnly))
	}
	q := baseQuery(loc, historyVars)
	q.Set("start_date", from.Format(time.DateOnly))
	q.Set("end_date", to.Format(time.DateOnly))
	return c.daily(ctx, c.ArchiveURL+"/v1/archive?"+q.Encode())
}

func baseQuery(loc weather.Location, vars []string) url.Values {
	return url.Values{
		"latitude":  {fmt.Sprintf("%.4f", loc.Lat)},
		"longitude": {fmt.Sprintf("%.4f", loc.Lon)},
		"daily":     {strings.Join(vars, ",")},
		"timezone":  {"auto"},
	}
}

// dailyResponse has one slice per variable, indexed like Time.
// Values are pointers because the API returns null where data is missing.
type dailyResponse struct {
	Daily struct {
		Time         []string   `json:"time"`
		WeatherCode  []*int     `json:"weather_code"`
		TempMax      []*float64 `json:"temperature_2m_max"`
		TempMin      []*float64 `json:"temperature_2m_min"`
		TempMean     []*float64 `json:"temperature_2m_mean"`
		PrecipSum    []*float64 `json:"precipitation_sum"`
		PrecipChance []*int     `json:"precipitation_probability_max"`
		WindMax      []*float64 `json:"wind_speed_10m_max"`
	} `json:"daily"`
}

func (c *Client) daily(ctx context.Context, url string) ([]weather.Day, error) {
	var resp dailyResponse
	if err := provider.GetJSON(ctx, c.HTTP, url, c.UserAgent, &resp); err != nil {
		return nil, fmt.Errorf("open-meteo: %w", err)
	}
	return resp.toDays()
}

// toDays converts the response. Days without both a min and max temperature
// are dropped: they carry no useful data.
func (r dailyResponse) toDays() ([]weather.Day, error) {
	d := r.Daily
	days := make([]weather.Day, 0, len(d.Time))
	for i, ts := range d.Time {
		date, err := time.Parse(time.DateOnly, ts)
		if err != nil {
			return nil, fmt.Errorf("open-meteo: parse date %q: %w", ts, err)
		}
		lo, okLo := at(d.TempMin, i)
		hi, okHi := at(d.TempMax, i)
		if !okLo || !okHi {
			continue
		}
		mean, ok := at(d.TempMean, i)
		if !ok {
			mean = (lo + hi) / 2
		}
		code, _ := at(d.WeatherCode, i)
		precip, _ := at(d.PrecipSum, i)
		chance, _ := at(d.PrecipChance, i)
		wind, _ := at(d.WindMax, i)

		days = append(days, weather.Day{
			Date:            date,
			Condition:       conditionOf(code),
			Min:             weather.FromCelsius(lo),
			Max:             weather.FromCelsius(hi),
			Avg:             weather.FromCelsius(mean),
			PrecipMM:        precip,
			PrecipChancePct: chance,
			WindMaxKmph:     wind,
		})
	}
	return days, nil
}

// at returns s[i] if present and non-null.
func at[T any](s []*T, i int) (T, bool) {
	var zero T
	if i >= len(s) || s[i] == nil {
		return zero, false
	}
	return *s[i], true
}
