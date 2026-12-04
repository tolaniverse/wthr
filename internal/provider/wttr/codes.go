package wttr

import "github.com/tolaniverse/wthr/internal/weather"

// kindOf maps a WorldWeatherOnline condition code (used by wttr.in) to a weather.Kind.
// Codes: https://www.worldweatheronline.com/weather-api/api/docs/weather-icons.aspx
func kindOf(code int) weather.Kind {
	switch code {
	case 113:
		return weather.Clear
	case 116:
		return weather.PartlyCloudy
	case 119, 122:
		return weather.Cloudy
	case 143, 248, 260:
		return weather.Fog
	case 263, 266, 281, 284:
		return weather.Drizzle
	case 176, 293, 296, 299, 302, 305, 308, 353, 356, 359:
		return weather.Rain
	case 182, 185, 311, 314, 317, 320, 350, 362, 365, 374, 377:
		return weather.Sleet
	case 179, 227, 230, 323, 326, 329, 332, 335, 338, 368, 371:
		return weather.Snow
	case 200, 386, 389, 392, 395:
		return weather.Thunder
	}
	return weather.Unknown
}
