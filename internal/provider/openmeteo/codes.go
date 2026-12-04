package openmeteo

import "github.com/tolaniverse/wthr/internal/weather"

// wmo maps WMO weather interpretation codes (used by Open-Meteo) to a kind and description.
// Codes: https://open-meteo.com/en/docs#weather_variable_documentation
var wmo = map[int]weather.Condition{
	0:  {Kind: weather.Clear, Description: "Clear sky"},
	1:  {Kind: weather.Clear, Description: "Mainly clear"},
	2:  {Kind: weather.PartlyCloudy, Description: "Partly cloudy"},
	3:  {Kind: weather.Cloudy, Description: "Overcast"},
	45: {Kind: weather.Fog, Description: "Fog"},
	48: {Kind: weather.Fog, Description: "Freezing fog"},
	51: {Kind: weather.Drizzle, Description: "Light drizzle"},
	53: {Kind: weather.Drizzle, Description: "Drizzle"},
	55: {Kind: weather.Drizzle, Description: "Heavy drizzle"},
	56: {Kind: weather.Sleet, Description: "Light freezing drizzle"},
	57: {Kind: weather.Sleet, Description: "Freezing drizzle"},
	61: {Kind: weather.Rain, Description: "Light rain"},
	63: {Kind: weather.Rain, Description: "Rain"},
	65: {Kind: weather.Rain, Description: "Heavy rain"},
	66: {Kind: weather.Sleet, Description: "Light freezing rain"},
	67: {Kind: weather.Sleet, Description: "Freezing rain"},
	71: {Kind: weather.Snow, Description: "Light snow"},
	73: {Kind: weather.Snow, Description: "Snow"},
	75: {Kind: weather.Snow, Description: "Heavy snow"},
	77: {Kind: weather.Snow, Description: "Snow grains"},
	80: {Kind: weather.Rain, Description: "Light showers"},
	81: {Kind: weather.Rain, Description: "Showers"},
	82: {Kind: weather.Rain, Description: "Violent showers"},
	85: {Kind: weather.Snow, Description: "Snow showers"},
	86: {Kind: weather.Snow, Description: "Heavy snow showers"},
	95: {Kind: weather.Thunder, Description: "Thunderstorm"},
	96: {Kind: weather.Thunder, Description: "Thunderstorm, hail"},
	99: {Kind: weather.Thunder, Description: "Thunderstorm, heavy hail"},
}

func conditionOf(code int) weather.Condition {
	if c, ok := wmo[code]; ok {
		return c
	}
	return weather.Condition{Kind: weather.Unknown, Description: "Unknown"}
}
