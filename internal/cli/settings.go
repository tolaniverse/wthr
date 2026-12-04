package cli

import (
	"fmt"
	"strconv"

	"github.com/tolaniverse/wthr/internal/config"
	"github.com/tolaniverse/wthr/internal/weather"
)

// Settings are the effective preferences for one run.
type Settings struct {
	City         string
	Unit         weather.Unit
	Experimental bool
}

// flagValues holds raw flag input. The *Set fields record whether a flag was passed.
type flagValues struct {
	city                          string
	unit                          string
	celsius, fahrenheit, kelvin   bool
	experimental, experimentalSet bool
}

// resolve merges preferences: flags > environment > config file > defaults.
func resolve(f flagValues, getenv func(string) string, cfg config.Config) (Settings, error) {
	s := Settings{Unit: weather.Celsius}

	// city
	s.City = firstNonEmpty(f.city, getenv("WTHR_CITY"), cfg.City)

	// unit
	switch {
	case f.celsius:
		s.Unit = weather.Celsius
	case f.fahrenheit:
		s.Unit = weather.Fahrenheit
	case f.kelvin:
		s.Unit = weather.Kelvin
	default:
		if raw := firstNonEmpty(f.unit, getenv("WTHR_UNIT"), cfg.Unit); raw != "" {
			u, err := weather.ParseUnit(raw)
			if err != nil {
				return Settings{}, err
			}
			s.Unit = u
		}
	}

	// experimental
	s.Experimental = cfg.Experimental
	if v := getenv("WTHR_EXPERIMENTAL"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Settings{}, fmt.Errorf("WTHR_EXPERIMENTAL must be true or false, got %q", v)
		}
		s.Experimental = b
	}
	if f.experimentalSet {
		s.Experimental = f.experimental
	}
	return s, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
