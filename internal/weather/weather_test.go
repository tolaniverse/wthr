package weather

import "testing"

func TestTemperatureFormat(t *testing.T) {
	tests := []struct {
		c    float64
		u    Unit
		want string
	}{
		{30, Celsius, "30°C"},
		{30, Fahrenheit, "86°F"},
		{30, Kelvin, "303K"},
		{-40, Fahrenheit, "-40°F"},
		{-0.4, Celsius, "0°C"},
		{0, Kelvin, "273K"},
	}
	for _, tt := range tests {
		if got := FromCelsius(tt.c).Format(tt.u); got != tt.want {
			t.Errorf("FromCelsius(%v).Format(%v) = %q, want %q", tt.c, tt.u, got, tt.want)
		}
	}
}

func TestParseUnit(t *testing.T) {
	for in, want := range map[string]Unit{"c": Celsius, "F": Fahrenheit, " kelvin ": Kelvin, "Celsius": Celsius} {
		got, err := ParseUnit(in)
		if err != nil || got != want {
			t.Errorf("ParseUnit(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if _, err := ParseUnit("r"); err == nil {
		t.Error("ParseUnit(\"r\") should fail")
	}
}

func TestParseCoords(t *testing.T) {
	loc, ok := ParseCoords("6.45, 3.39")
	if !ok || loc.Lat != 6.45 || loc.Lon != 3.39 {
		t.Errorf("ParseCoords valid pair = %+v, %v", loc, ok)
	}
	for _, s := range []string{"Lagos", "Lagos, Nigeria", "91,0", "0,181", "1,2,3"} {
		if _, ok := ParseCoords(s); ok {
			t.Errorf("ParseCoords(%q) should not parse", s)
		}
	}
}

func TestLocationDisplay(t *testing.T) {
	got := Location{Name: "Lagos", Region: "Lagos", Country: "Nigeria"}.Display()
	if got != "Lagos, Nigeria" {
		t.Errorf("Display() = %q", got)
	}
}
