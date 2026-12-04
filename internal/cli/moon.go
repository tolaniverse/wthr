package cli

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/tolaniverse/wthr/internal/moon"
	"github.com/tolaniverse/wthr/internal/render"
	"github.com/tolaniverse/wthr/internal/weather"
)

func (a *app) newMoonCmd() *cobra.Command {
	var (
		date string
		size int
	)
	cmd := &cobra.Command{
		Use:   "moon",
		Short: "Moon phase, drawn in pixels",
		Long: "Shows the moon phase, computed locally for any date.\n" +
			"With a city (-c or a saved default) it adds moonrise and moonset, and draws the\n" +
			"moon as seen from that hemisphere.",
		Example: `wthr moon
wthr moon -c Lagos
wthr moon --date 2027-01-01 --size 30`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			at, err := moonTime(a.now(), date)
			if err != nil {
				return err
			}
			if size < 8 || size > 60 {
				return fmt.Errorf("invalid --size: must be 8-60")
			}

			p := moon.At(at)
			info := render.MoonInfo{
				At:       at,
				Phase:    p,
				NextNew:  moon.Next(at, 0).In(at.Location()),
				NextFull: moon.Next(at, 0.5).In(at.Location()),
			}

			southern := false
			if a.settings.City != "" {
				loc, err := a.locate(cmd.Context())
				if err != nil {
					return err
				}
				info.Location = &loc
				southern = loc.Lat < 0
				info.Astro = a.moonTimes(cmd, loc, at)
			}

			_, err = lipgloss.Fprintln(cmd.OutOrStdout(), render.Moon(info, moon.DrawBraille(p, size, size/2, southern)))
			return err
		},
	}
	cmd.Flags().StringVar(&date, "date", "", "date to show, YYYY-MM-DD (default: now)")
	cmd.Flags().IntVar(&size, "size", render.MoonSize, "width of the drawing in cells (8-60)")
	return cmd
}

// moonTime returns now, or local noon on the given date.
func moonTime(now time.Time, date string) (time.Time, error) {
	if date == "" {
		return now, nil
	}
	d, err := time.ParseInLocation(time.DateOnly, date, now.Location())
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid --date %q: use YYYY-MM-DD", date)
	}
	return d.Add(12 * time.Hour), nil
}

// moonTimes fetches moonrise/moonset for at's date. wttr.in only covers the next
// three days, so other dates (or a failed request) yield nil and a note on stderr.
func (a *app) moonTimes(cmd *cobra.Command, loc weather.Location, at time.Time) *weather.Astronomy {
	rep, err := a.reporter.Report(cmd.Context(), loc)
	if err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), "moonrise/moonset unavailable:", err)
		return nil
	}
	day := at.Format(time.DateOnly)
	for _, d := range rep.Days {
		if d.Date.Format(time.DateOnly) == day {
			return &d.Astro
		}
	}
	return nil
}
