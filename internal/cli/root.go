// Package cli wires the wthr commands together.
package cli

import (
	"context"
	"errors"
	"os"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/tolaniverse/wthr/internal/config"
	"github.com/tolaniverse/wthr/internal/provider/openmeteo"
	"github.com/tolaniverse/wthr/internal/provider/wttr"
	"github.com/tolaniverse/wthr/internal/render"
	"github.com/tolaniverse/wthr/internal/weather"
)

// Interfaces are declared here, where they're consumed; providers satisfy them implicitly.
type (
	geocoder interface {
		Lookup(ctx context.Context, query string) (weather.Location, error)
	}
	reporter interface {
		Report(ctx context.Context, loc weather.Location) (weather.Report, error)
	}
	forecaster interface {
		Forecast(ctx context.Context, loc weather.Location, days int) ([]weather.Day, error)
	}
	historian interface {
		History(ctx context.Context, loc weather.Location, from, to time.Time) ([]weather.Day, error)
	}
	gridder interface {
		Grid(ctx context.Context, pts []weather.Location) ([]weather.Sample, error)
	}
)

type app struct {
	flags    flagValues
	settings Settings

	geo        geocoder
	reporter   reporter   // wttr.in: current conditions, astronomy
	forecaster forecaster // Open-Meteo
	historian  historian  // Open-Meteo archive
	gridder    gridder    // Open-Meteo, many points at once (map overlays)
	now        func() time.Time
}

// NewRoot builds the wthr command tree.
func NewRoot(version string) *cobra.Command {
	ua := "wthr/" + version + " (+https://github.com/tolaniverse/wthr)"
	om := openmeteo.New(ua)
	a := &app{
		geo:        openmeteo.NewGeocoder(ua),
		reporter:   wttr.New(ua),
		forecaster: om,
		historian:  om,
		gridder:    om,
		now:        time.Now,
	}

	root := &cobra.Command{
		Use:   "wthr",
		Short: "Weather in your terminal",
		Long:  "wthr shows current weather and forecasts, powered by wttr.in and Open-Meteo.",
		Example: `# current weather
wthr -c Lagos

# in Fahrenheit
wthr -c Lagos -F

# forecast and history
wthr forecast -c Lagos --days 10
wthr history -c Lagos --days 30

# disambiguate a city, or pass coordinates
wthr -c "Lagos, Nigeria" --unit k
wthr -c 6.45,3.39

# remember a default city
wthr config set city "Lagos, Nigeria"`,
		Args:              cobra.NoArgs,
		PersistentPreRunE: a.loadSettings,
		RunE:              a.runCurrent,
	}

	f := root.PersistentFlags()
	f.StringVarP(&a.flags.city, "city", "c", "", `city ("Lagos", "Lagos, Nigeria") or "lat,lon"`)
	f.StringVarP(&a.flags.unit, "unit", "u", "", "temperature unit: c, f or k")
	f.BoolVarP(&a.flags.celsius, "celsius", "C", false, "show Celsius")
	f.BoolVarP(&a.flags.fahrenheit, "fahrenheit", "F", false, "show Fahrenheit")
	f.BoolVarP(&a.flags.kelvin, "kelvin", "K", false, "show Kelvin")
	f.BoolVar(&a.flags.experimental, "experimental", false, "enable experimental features for this run")
	root.MarkFlagsMutuallyExclusive("unit", "celsius", "fahrenheit", "kelvin")

	root.AddCommand(
		a.newForecastCmd(), a.newHistoryCmd(), a.newMoonCmd(), a.newViewCmd(),
		newConfigCmd(), newUpdateCmd(version, ua),
	)
	return root
}

func (a *app) loadSettings(cmd *cobra.Command, _ []string) error {
	path, err := config.Path(os.Getenv)
	if err != nil {
		return err
	}
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}
	a.flags.experimentalSet = cmd.Flags().Changed("experimental")
	a.settings, err = resolve(a.flags, os.Getenv, cfg)
	return err
}

var errNoCity = errors.New(`no city given: use -c <city>, or set a default with: wthr config set city "<city>"`)

// locate turns the city setting into coordinates.
func (a *app) locate(ctx context.Context) (weather.Location, error) {
	if a.settings.City == "" {
		return weather.Location{}, errNoCity
	}
	if loc, ok := weather.ParseCoords(a.settings.City); ok {
		return loc, nil
	}
	return a.geo.Lookup(ctx, a.settings.City)
}

func (a *app) runCurrent(cmd *cobra.Command, _ []string) error {
	loc, err := a.locate(cmd.Context())
	if err != nil {
		return err
	}
	rep, err := a.reporter.Report(cmd.Context(), loc)
	if err != nil {
		return err
	}
	_, err = lipgloss.Fprintln(cmd.OutOrStdout(), render.Current(rep, a.settings.Unit))
	return err
}
