package heatmap

import (
	"image/color"
	"math"
	"testing"
)

func TestGridPoints(t *testing.T) {
	pts := GridPoints(2, 2)
	want := [][2]float64{{0.25, 0.25}, {0.75, 0.25}, {0.25, 0.75}, {0.75, 0.75}}
	for i := range want {
		if pts[i] != want[i] {
			t.Fatalf("GridPoints(2,2) = %v", pts)
		}
	}
}

func TestFieldAt(t *testing.T) {
	f := Field{NX: 2, NY: 2, Values: []float64{0, 10, 20, 30}}
	tests := []struct {
		fx, fy, want float64
	}{
		{0.25, 0.25, 0},  // on a sample
		{0.75, 0.75, 30}, // on a sample
		{0.5, 0.25, 5},   // between two
		{0.5, 0.5, 15},   // centre of four
		{0, 0, 0},        // edges extend the outer samples
		{1, 1, 30},
	}
	for _, tt := range tests {
		if got := f.At(tt.fx, tt.fy); math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("At(%v, %v) = %v, want %v", tt.fx, tt.fy, got, tt.want)
		}
	}
}

func TestFieldSkipsMissing(t *testing.T) {
	f := Field{NX: 2, NY: 1, Values: []float64{math.NaN(), 10}}
	if got := f.At(0.5, 0.5); got != 10 {
		t.Errorf("At with one missing neighbour = %v, want 10", got)
	}
	f.Values = []float64{math.NaN(), math.NaN()}
	if !math.IsNaN(f.At(0.5, 0.5)) {
		t.Error("all missing should be NaN")
	}
	if !math.IsNaN((Field{}).At(0.5, 0.5)) {
		t.Error("empty field should be NaN")
	}
}

func TestRamp(t *testing.T) {
	r := Ramp{{0, 0, 0, 0}, {10, 100, 200, 50}}
	if got := r.At(5); got != (color.RGBA{50, 100, 25, 255}) {
		t.Errorf("midpoint = %v", got)
	}
	if r.At(-99) != r.At(0) || r.At(99) != r.At(10) {
		t.Error("values beyond the ends should clamp")
	}
	// The built-in ramps are ordered and cover their ranges.
	for name, ramp := range map[string]Ramp{"Temperature": Temperature, "Clouds": Clouds} {
		for i := 1; i < len(ramp); i++ {
			if ramp[i].Value <= ramp[i-1].Value {
				t.Errorf("%s ramp not ascending at %d", name, i)
			}
		}
	}
	if Temperature.At(-20) == Temperature.At(35) {
		t.Error("cold and hot should differ")
	}
}
