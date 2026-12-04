package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/tolaniverse/wthr/internal/weather"
)

// Providers, declared where they're consumed. The CLI passes the real clients.
type (
	Geocoder interface {
		Lookup(ctx context.Context, query string) (weather.Location, error)
	}
	Reporter interface {
		Report(ctx context.Context, loc weather.Location) (weather.Report, error)
	}
	Forecaster interface {
		Forecast(ctx context.Context, loc weather.Location, days int) ([]weather.Day, error)
	}
	Historian interface {
		History(ctx context.Context, loc weather.Location, from, to time.Time) ([]weather.Day, error)
	}
	Gridder interface {
		Grid(ctx context.Context, pts []weather.Location) ([]weather.Sample, error)
	}
)

const (
	forecastDays = 16
	historyDays  = 30
)

// result is the state of one fetch: loading until done is set.
type result[T any] struct {
	val  T
	err  error
	done bool
}

// Replies carry the location sequence number they were requested for, so a
// reply for a city the user has since replaced is dropped.
type (
	locatedMsg struct {
		seq int
		loc weather.Location
		err error
	}
	reportMsg struct {
		seq int
		rep weather.Report
		err error
	}
	forecastMsg struct {
		seq  int
		days []weather.Day
		err  error
	}
	historyMsg struct {
		seq  int
		days []weather.Day
		err  error
	}
)

func (m *model) locateCmd(seq int, query string) tea.Cmd {
	if loc, ok := weather.ParseCoords(query); ok {
		return func() tea.Msg { return locatedMsg{seq: seq, loc: loc} }
	}
	ctx, geo := m.ctx, m.deps.Geo
	return func() tea.Msg {
		loc, err := geo.Lookup(ctx, query)
		return locatedMsg{seq: seq, loc: loc, err: err}
	}
}

// fetchAll requests every dataset for loc at once.
func (m *model) fetchAll(seq int, loc weather.Location) tea.Cmd {
	ctx, d := m.ctx, m.deps
	yesterday := truncateDay(d.Now()).AddDate(0, 0, -1)
	return tea.Batch(
		func() tea.Msg {
			rep, err := d.Reporter.Report(ctx, loc)
			return reportMsg{seq: seq, rep: rep, err: err}
		},
		func() tea.Msg {
			days, err := d.Forecaster.Forecast(ctx, loc, forecastDays)
			return forecastMsg{seq: seq, days: days, err: err}
		},
		func() tea.Msg {
			days, err := d.Historian.History(ctx, loc, yesterday.AddDate(0, 0, -(historyDays-1)), yesterday)
			return historyMsg{seq: seq, days: days, err: err}
		},
	)
}

func truncateDay(t time.Time) time.Time {
	y, mo, d := t.Date()
	return time.Date(y, mo, d, 0, 0, 0, 0, time.UTC)
}
