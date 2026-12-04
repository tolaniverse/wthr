package cli

import (
	"testing"
	"time"
)

func TestForecastDays(t *testing.T) {
	tests := []struct {
		days, weeks int
		weeksSet    bool
		want        int
		wantErr     bool
	}{
		{7, 0, false, 7, false},
		{16, 0, false, 16, false},
		{0, 0, false, 0, true},
		{17, 0, false, 0, true},
		{7, 2, true, 14, false},
		{7, 3, true, 0, true},
		{7, 0, true, 0, true},
	}
	for _, tt := range tests {
		got, err := forecastDays(tt.days, tt.weeks, tt.weeksSet)
		if (err != nil) != tt.wantErr || got != tt.want {
			t.Errorf("forecastDays(%d, %d, %v) = %d, %v", tt.days, tt.weeks, tt.weeksSet, got, err)
		}
	}
}

func TestHistoryRange(t *testing.T) {
	now := time.Date(2026, 12, 4, 15, 30, 0, 0, time.Local)
	tests := []struct {
		name     string
		days     int
		from, to string
		want     string // "start..end", or "" for an error
	}{
		{"default week", 7, "", "", "2026-11-27..2026-12-03"},
		{"one day", 1, "", "", "2026-12-03..2026-12-03"},
		{"from only", 7, "2026-11-01", "", "2026-11-01..2026-12-03"},
		{"from and to", 7, "1999-12-25", "2000-01-02", "1999-12-25..2000-01-02"},
		{"days too many", 367, "", "", ""},
		{"days zero", 0, "", "", ""},
		{"to without from", 7, "", "2026-11-30", ""},
		{"to is today", 7, "2026-11-30", "2026-12-04", ""},
		{"reversed", 7, "2026-11-30", "2026-11-01", ""},
		{"before archive", 7, "1939-12-31", "1940-01-05", ""},
		{"too long", 7, "2020-01-01", "2021-12-31", ""},
		{"bad date", 7, "2026/11/01", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end, err := historyRange(now, tt.days, tt.from, tt.to)
			if tt.want == "" {
				if err == nil {
					t.Errorf("want error, got %s..%s", start.Format(time.DateOnly), end.Format(time.DateOnly))
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := start.Format(time.DateOnly) + ".." + end.Format(time.DateOnly); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
