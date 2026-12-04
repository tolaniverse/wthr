package chart

import "testing"

func column(g Grid, x int) []Pixel {
	col := make([]Pixel, len(g))
	for y := range g {
		col[y] = g[y][x]
	}
	return col
}

func find(col []Pixel, p Pixel) int {
	for y, v := range col {
		if v == p {
			return y
		}
	}
	return -1
}

func TestTempsBandAndLines(t *testing.T) {
	lo := []float64{20, 10}
	hi := []float64{30, 20}
	g := Temps(lo, hi, []float64{0, 0}, 10, 12)

	// No precipitation: temperatures use the full height.
	first, last := column(g, 0), column(g, 9)
	if y := find(first, High); y != 0 {
		t.Errorf("hottest high should be on the top row, got row %d", y)
	}
	if y := find(last, Low); y != 11 {
		t.Errorf("coldest low should be on the bottom row, got row %d", y)
	}
	for x := range 10 {
		col := column(g, x)
		hiY, loY := find(col, High), find(col, Low)
		if hiY < 0 || loY < 0 || hiY >= loY {
			t.Fatalf("column %d: high row %d, low row %d", x, hiY, loY)
		}
		for y := hiY + 1; y < loY; y++ {
			if col[y] != Band {
				t.Errorf("column %d row %d = %v, want Band", x, y, col[y])
			}
		}
	}
	// The second day is colder, so its line sits lower.
	if find(last, High) <= find(first, High) {
		t.Error("highs should fall from day 1 to day 2")
	}
}

func TestTempsPrecip(t *testing.T) {
	g := Temps([]float64{20, 20}, []float64{25, 25}, []float64{10, 5}, 10, 20)
	bar := func(x int) int {
		n := 0
		for _, p := range column(g, x) {
			if p == Precip {
				n++
			}
		}
		return n
	}
	if bar(0) != 0 || bar(5) != 0 {
		t.Error("each day's bar should leave its first column empty as a gap")
	}
	if b1, b2 := bar(2), bar(7); b1 != 6 || b2 != 3 {
		t.Errorf("bars = %d and %d, want 6 (max) and 3 (half)", b1, b2)
	}
	for x := range 10 {
		if find(column(g, x), Low) >= 20-6-1 {
			t.Errorf("column %d: temperature line overlaps the precipitation area", x)
		}
	}
}

func TestTempsDegenerate(t *testing.T) {
	if g := Temps(nil, nil, nil, 5, 5); len(g) != 5 || find(column(g, 0), High) != -1 {
		t.Error("no data should give an empty grid of the requested size")
	}
	if g := Temps([]float64{1}, []float64{1, 2}, []float64{0}, 5, 5); find(column(g, 0), High) != -1 {
		t.Error("mismatched series should draw nothing")
	}
	g := Temps([]float64{15, 15}, []float64{15, 15}, []float64{0, 0}, 4, 4) // flat line
	if find(column(g, 0), High) < 0 {
		t.Error("flat temperatures should still draw a line")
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
	// Too narrow: every other label is dropped instead of overlapping.
	got = LabelPositions(4, 8, 2)
	if got[0] != 0 || got[1] != -1 || got[2] != 4 || got[3] != -1 {
		t.Errorf("LabelPositions(4, 8, 2) = %v", got)
	}
}
