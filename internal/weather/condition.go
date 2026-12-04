package weather

// Kind is a provider-independent weather condition category.
// Providers map their own code sets (WWO for wttr.in, WMO for Open-Meteo) onto it.
type Kind int

const (
	Unknown Kind = iota
	Clear
	PartlyCloudy
	Cloudy
	Fog
	Drizzle
	Rain
	Sleet
	Snow
	Thunder
)

// Condition is a weather condition with a provider-supplied description.
type Condition struct {
	Kind        Kind
	Description string
}
