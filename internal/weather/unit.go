package weather

import (
	"fmt"
	"math"
	"strings"
)

// Unit is a temperature unit.
type Unit int

const (
	Celsius Unit = iota
	Fahrenheit
	Kelvin
)

// ParseUnit accepts c/f/k or their full names, case-insensitively.
func ParseUnit(s string) (Unit, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "c", "celsius":
		return Celsius, nil
	case "f", "fahrenheit":
		return Fahrenheit, nil
	case "k", "kelvin":
		return Kelvin, nil
	}
	return Celsius, fmt.Errorf("unknown unit %q: use c, f or k", s)
}

// String returns the short code used in flags and config ("c", "f", "k").
func (u Unit) String() string {
	switch u {
	case Fahrenheit:
		return "f"
	case Kelvin:
		return "k"
	}
	return "c"
}

// Symbol returns the display suffix for the unit.
func (u Unit) Symbol() string {
	switch u {
	case Fahrenheit:
		return "°F"
	case Kelvin:
		return "K"
	}
	return "°C"
}

// Temperature is stored in Celsius; convert with In or Format.
type Temperature struct{ c float64 }

// FromCelsius builds a Temperature from degrees Celsius.
func FromCelsius(c float64) Temperature { return Temperature{c: c} }

// In returns the temperature in the given unit.
func (t Temperature) In(u Unit) float64 {
	switch u {
	case Fahrenheit:
		return t.c*9/5 + 32
	case Kelvin:
		return t.c + 273.15
	}
	return t.c
}

// Format renders the temperature rounded to a whole number with its symbol.
func (t Temperature) Format(u Unit) string {
	v := math.Round(t.In(u))
	if v == 0 {
		v = 0 // avoid "-0"
	}
	return fmt.Sprintf("%.0f%s", v, u.Symbol())
}
