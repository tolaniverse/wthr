package cli

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/tolaniverse/wthr/internal/provider/openmeteo"
	"github.com/tolaniverse/wthr/internal/render"
)

const (
	defaultHistoryDays = 7
	maxHistoryDays     = 366
)

func (a *app) newHistoryCmd() *cobra.Command {
	var (
		days     int
		from, to string
	)
	cmd := &cobra.Command{
		Use:   "history",
		Short: "Observed daily weather, back to 1940",
		Long: fmt.Sprintf("Shows observed daily weather from the Open-Meteo archive.\n"+
			"Use --days for the most recent days, or --from/--to for a date range (up to %d days).", maxHistoryDays),
		Example: `wthr history -c Lagos
wthr history -c Lagos --days 30
wthr history -c Lagos --from 2025-12-01 --to 2025-12-31 -F`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			start, end, err := historyRange(a.now(), days, from, to)
			if err != nil {
				return err
			}
			loc, err := a.locate(cmd.Context())
			if err != nil {
				return err
			}
			list, err := a.historian.History(cmd.Context(), loc, start, end)
			if err != nil {
				return err
			}
			_, err = lipgloss.Fprintln(cmd.OutOrStdout(), render.History(loc, list, a.settings.Unit))
			return err
		},
	}
	cmd.Flags().IntVarP(&days, "days", "d", defaultHistoryDays, fmt.Sprintf("number of past days, ending yesterday (1-%d)", maxHistoryDays))
	cmd.Flags().StringVar(&from, "from", "", "start date, YYYY-MM-DD")
	cmd.Flags().StringVar(&to, "to", "", "end date, YYYY-MM-DD (default: yesterday)")
	cmd.MarkFlagsMutuallyExclusive("days", "from")
	cmd.MarkFlagsMutuallyExclusive("days", "to")
	return cmd
}

// historyRange resolves flags into an inclusive date range ending no later than yesterday.
// With from/to empty it covers the last `days` days.
func historyRange(now time.Time, days int, from, to string) (start, end time.Time, err error) {
	y, m, d := now.Date()
	yesterday := time.Date(y, m, d-1, 0, 0, 0, 0, time.UTC)

	end = yesterday
	if to != "" {
		if end, err = time.Parse(time.DateOnly, to); err != nil {
			return start, end, fmt.Errorf("invalid --to %q: use YYYY-MM-DD", to)
		}
		if end.After(yesterday) {
			return start, end, fmt.Errorf("invalid --to: the latest date is yesterday (%s); use `wthr forecast` for upcoming days", yesterday.Format(time.DateOnly))
		}
	}

	switch {
	case from != "":
		if start, err = time.Parse(time.DateOnly, from); err != nil {
			return start, end, fmt.Errorf("invalid --from %q: use YYYY-MM-DD", from)
		}
	case to != "":
		return start, end, fmt.Errorf("missing --from: --to needs a start date")
	default:
		if days < 1 || days > maxHistoryDays {
			return start, end, fmt.Errorf("invalid --days: must be 1-%d", maxHistoryDays)
		}
		start = end.AddDate(0, 0, -(days - 1))
	}

	switch {
	case start.Before(openmeteo.ArchiveStart):
		return start, end, fmt.Errorf("history starts on %s", openmeteo.ArchiveStart.Format(time.DateOnly))
	case end.Before(start):
		return start, end, fmt.Errorf("invalid range: --to (%s) is before --from (%s)", end.Format(time.DateOnly), start.Format(time.DateOnly))
	case int(end.Sub(start).Hours()/24)+1 > maxHistoryDays:
		return start, end, fmt.Errorf("range is longer than %d days; split it into smaller ranges", maxHistoryDays)
	}
	return start, end, nil
}
