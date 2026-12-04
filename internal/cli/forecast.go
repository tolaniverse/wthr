package cli

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/tolaniverse/wthr/internal/provider/openmeteo"
	"github.com/tolaniverse/wthr/internal/render"
)

const defaultForecastDays = 7

func (a *app) newForecastCmd() *cobra.Command {
	var days, weeks int
	cmd := &cobra.Command{
		Use:   "forecast",
		Short: fmt.Sprintf("Daily forecast for up to %d days", openmeteo.MaxForecastDays),
		Example: `wthr forecast -c Lagos
wthr forecast -c Lagos --days 3
wthr forecast -c Lagos --weeks 2 -F`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n, err := forecastDays(days, weeks, cmd.Flags().Changed("weeks"))
			if err != nil {
				return err
			}
			loc, err := a.locate(cmd.Context())
			if err != nil {
				return err
			}
			list, err := a.forecaster.Forecast(cmd.Context(), loc, n)
			if err != nil {
				return err
			}
			_, err = lipgloss.Fprintln(cmd.OutOrStdout(), render.Forecast(loc, list, a.settings.Unit))
			return err
		},
	}
	cmd.Flags().IntVarP(&days, "days", "d", defaultForecastDays, fmt.Sprintf("number of days (1-%d)", openmeteo.MaxForecastDays))
	cmd.Flags().IntVarP(&weeks, "weeks", "w", 0, fmt.Sprintf("number of weeks (1-%d)", openmeteo.MaxForecastDays/7))
	cmd.MarkFlagsMutuallyExclusive("days", "weeks")
	return cmd
}

// forecastDays turns --days/--weeks into a validated day count.
func forecastDays(days, weeks int, weeksSet bool) (int, error) {
	if weeksSet {
		if maxW := openmeteo.MaxForecastDays / 7; weeks < 1 || weeks > maxW {
			return 0, fmt.Errorf("invalid --weeks: must be 1-%d (forecasts reach %d days)", maxW, openmeteo.MaxForecastDays)
		}
		return weeks * 7, nil
	}
	if days < 1 || days > openmeteo.MaxForecastDays {
		return 0, fmt.Errorf("invalid --days: must be 1-%d", openmeteo.MaxForecastDays)
	}
	return days, nil
}
