package chart

import (
	"math"
	"testing"

	"github.com/tolaniverse/wthr/internal/braille"
)

// dotAt reports whether dot (x, y) is set on c.
func dotAt(c *braille.Canvas, x, y int) bool {
	bit := [4][2]uint8{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}[y%4][x%2]
	return c.Bits(x/2, y/4)&bit != 0
}

// column returns the topmost dot row set in column x of c, or -1.
func column(c *braille.Canvas, x int) int {
	_, h := c.Dots()
	for y := range h {
		if dotAt(c, x, y) {
			return y
		}
	}
	return -1
}

func count(c *braille.Canvas) int {
	w, h := c.Dots()
	n := 0
	for y := range h {
		for x := range w {
			if dotAt(c, x, y) {
				n++
			}
		}
	}
	return n
}

func TestDrawLinesAreContinuousAndOrdered(t *testing.T) {
	lo := []float64{20, 18, 15, 17}
	hi := []float64{30, 27, 24, 26}
	p := Draw(lo, hi, []float64{0, 0, 0, 0}, 40, 12) // 80×48 dots

	if len(p.DayX) != 4 || p.DayX[0] != 10 || p.DayX[3] != 70 {
		t.Fatalf("DayX = %v, want days centred at 10, 30, 50, 70", p.DayX)
	}
	for x := p.DayX[0]; x <= p.DayX[3]; x++ {
		yh, yl := column(p.High, x), column(p.Low, x)
		if yh < 0 || yl < 0 {
			t.Fatalf("column %d: a line has a gap (high %d, low %d)", x, yh, yl)
		}
		if yh >= yl {
			t.Errorf("column %d: high (row %d) should be above low (row %d)", x, yh, yl)
		}
	}
	// Day 1 is warmer than day 3, so its high sits higher.
	if column(p.High, p.DayX[0]) >= column(p.High, p.DayX[2]) {
		t.Error("highs should fall from day 1 to day 3")
	}
	if count(p.Band) == 0 {
		t.Error("the band between the lines should have dots")
	}
	if count(p.Precip) != 0 || p.MaxPrecip != 0 {
		t.Error("no precipitation, no bars")
	}
}

func TestTicksAreRoundAndCoverTheData(t *testing.T) {
	p := Draw([]float64{13.2, 11}, []float64{27.9, 24}, []float64{0, 0}, 40, 12)
	if len(p.Ticks) < 3 {
		t.Fatalf("ticks = %v", p.Ticks)
	}
	top, bottom := p.Ticks[0], p.Ticks[len(p.Ticks)-1]
	if top.Value < 27.9 || bottom.Value > 11 {
		t.Errorf("ticks %v..%v should cover 11..27.9", bottom.Value, top.Value)
	}
	step := p.Ticks[0].Value - p.Ticks[1].Value
	if step != 1 && step != 2 && step != 2.5 && step != 5 && step != 10 {
		t.Errorf("tick step %v is not round", step)
	}
	for i := 1; i < len(p.Ticks); i++ {
		if p.Ticks[i].Row <= p.Ticks[i-1].Row {
			t.Errorf("ticks should go down the chart: %v", p.Ticks)
		}
	}
	if count(p.Grid) == 0 {
		t.Error("gridlines should be drawn")
	}
}

func TestPrecipBars(t *testing.T) {
	p := Draw([]float64{20, 20}, []float64{25, 25}, []float64{10, 5}, 20, 10) // 40×40 dots
	if p.MaxPrecip != 10 {
		t.Errorf("MaxPrecip = %v", p.MaxPrecip)
	}
	_, h := p.Precip.Dots()
	height := func(x int) int {
		top := column(p.Precip, x)
		if top < 0 {
			return 0
		}
		return h - top
	}
	b1, b2 := height(p.DayX[0]), height(p.DayX[1])
	if b1 != 10 || b2 != 5 {
		t.Errorf("bars = %d and %d dots, want 10 (max, 25%% of 40) and 5 (half)", b1, b2)
	}
	if height(0) != 0 || height(20) != 0 {
		t.Error("bars should only sit under their days")
	}
	// Temperatures stay above the bars.
	for x := p.DayX[0]; x <= p.DayX[1]; x++ {
		if column(p.Low, x) >= h-10 {
			t.Errorf("column %d: the low line runs into the precipitation area", x)
		}
	}
}

func TestDrawDegenerate(t *testing.T) {
	if p := Draw(nil, nil, nil, 20, 10); len(p.DayX) != 0 || count(p.High) != 0 {
		t.Error("no data should draw nothing")
	}
	if p := Draw([]float64{1}, []float64{1, 2}, []float64{0}, 20, 10); count(p.High) != 0 {
		t.Error("mismatched series should draw nothing")
	}
	if p := Draw([]float64{1, 2}, []float64{3, 4}, []float64{0, 0}, 2, 2); count(p.High) != 0 {
		t.Error("an area too small to read should draw nothing")
	}
	p := Draw([]float64{15, 15}, []float64{15, 15}, []float64{0, 0}, 20, 10) // flat
	if count(p.High) == 0 || len(p.Ticks) < 2 {
		t.Error("flat temperatures should still draw a line between two ticks")
	}
	if p := Draw([]float64{20}, []float64{25}, []float64{1}, 20, 10); len(p.DayX) != 1 || count(p.High) == 0 {
		t.Error("a single day should draw its markers")
	}
}

func TestDayAt(t *testing.T) {
	p := Draw([]float64{1, 2, 3, 4}, []float64{5, 6, 7, 8}, []float64{0, 0, 0, 0}, 40, 12)
	for x, want := range map[int]int{0: 0, 10: 0, 19: 0, 21: 1, 49: 2, 79: 3} {
		if got := p.DayAt(x); got != want {
			t.Errorf("DayAt(%d) = %d, want %d", x, got, want)
		}
	}
}

func TestNiceStep(t *testing.T) {
	for _, tt := range []struct {
		span float64
		max  int
		want float64
	}{
		{17, 4, 5}, {17, 10, 2}, {3, 6, 0.5}, {120, 5, 25}, {0, 5, 1},
	} {
		if got := niceStep(tt.span, tt.max); math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("niceStep(%v, %d) = %v, want %v", tt.span, tt.max, got, tt.want)
		}
	}
}

func TestLabelPositions(t *testing.T) {
	got := LabelPositions(3, 30, 2)
	want := []int{4, 14, 24}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("LabelPositions(3, 30, 2) = %v, want %v", got, want)
		}
	}
	got = LabelPositions(4, 8, 2)
	if got[0] != 0 || got[1] != -1 || got[2] != 4 || got[3] != -1 {
		t.Errorf("LabelPositions(4, 8, 2) = %v", got)
	}
}
