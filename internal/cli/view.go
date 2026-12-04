package cli

import (
	"github.com/spf13/cobra"

	"github.com/tolaniverse/wthr/internal/tui"
)

func (a *app) newViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view",
		Short: "Interactive view: now, forecast and history charts, moon",
		Long: "Opens a full-screen view with tabs for current weather, a 16-day forecast chart,\n" +
			"the last 30 days of history, and an animated moon. Press / to change city.\n" +
			"With experimental features on, a Map tab shows the world: click anywhere for its weather.",
		Example: `wthr view
wthr view -c "Lagos, Nigeria" -F
wthr view -c Lagos --experimental`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return tui.Run(cmd.Context(), tui.Deps{
				Geo:        a.geo,
				Reporter:   a.reporter,
				Forecaster: a.forecaster,
				Historian:  a.historian,
				Gridder:    a.gridder,
				Now:        a.now,
			}, tui.Options{City: a.settings.City, Unit: a.settings.Unit, Experimental: a.settings.Experimental})
		},
	}
}
