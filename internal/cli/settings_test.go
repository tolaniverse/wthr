package cli

import (
	"testing"

	"github.com/tolaniverse/wthr/internal/config"
	"github.com/tolaniverse/wthr/internal/weather"
)

func TestResolvePrecedence(t *testing.T) {
	saved := config.Config{City: "Abuja", Unit: "k", Experimental: true}
	env := map[string]string{"WTHR_CITY": "Accra", "WTHR_UNIT": "f", "WTHR_EXPERIMENTAL": "false"}

	tests := []struct {
		name  string
		flags flagValues
		env   map[string]string
		cfg   config.Config
		want  Settings
	}{
		{"defaults", flagValues{}, nil, config.Config{}, Settings{Unit: weather.Celsius}},
		{"config only", flagValues{}, nil, saved, Settings{City: "Abuja", Unit: weather.Kelvin, Experimental: true}},
		{"env beats config", flagValues{}, env, saved, Settings{City: "Accra", Unit: weather.Fahrenheit}},
		{"flags beat env",
			flagValues{city: "Lagos", unit: "c", experimental: true, experimentalSet: true}, env, saved,
			Settings{City: "Lagos", Unit: weather.Celsius, Experimental: true}},
		{"shorthand beats saved unit", flagValues{fahrenheit: true}, nil, saved,
			Settings{City: "Abuja", Unit: weather.Fahrenheit, Experimental: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolve(tt.flags, func(k string) string { return tt.env[k] }, tt.cfg)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestResolveRejectsBadInput(t *testing.T) {
	none := func(string) string { return "" }
	if _, err := resolve(flagValues{unit: "x"}, none, config.Config{}); err == nil {
		t.Error("bad --unit should fail")
	}
	bad := func(k string) string {
		if k == "WTHR_EXPERIMENTAL" {
			return "yes please"
		}
		return ""
	}
	if _, err := resolve(flagValues{}, bad, config.Config{}); err == nil {
		t.Error("bad WTHR_EXPERIMENTAL should fail")
	}
}
