package braille

import "testing"

func TestSetMapsDotsToBraille(t *testing.T) {
	c := New(1, 1)
	if c.Rune(0, 0) != 0 {
		t.Fatal("new canvas should be empty")
	}
	c.Set(0, 0)
	if r := c.Rune(0, 0); r != '⠁' {
		t.Errorf("top-left dot = %q, want ⠁", r)
	}
	for y := range 4 {
		for x := range 2 {
			c.Set(x, y)
		}
	}
	if r := c.Rune(0, 0); r != '⣿' {
		t.Errorf("all dots = %q, want ⣿", r)
	}
	c.Set(-1, 0) // ignored
	c.Set(2, 0)
}

func TestLines(t *testing.T) {
	c := New(3, 1) // 6×4 dots
	c.Line(0, 0, 5, 0)
	if got := c.String(); got != "⠉⠉⠉" {
		t.Errorf("horizontal = %q", got)
	}
	c = New(1, 2) // 2×8 dots
	c.Line(0, 0, 0, 7)
	if got := c.String(); got != "⡇\n⡇" {
		t.Errorf("vertical = %q", got)
	}
	c = New(2, 1) // diagonal from top-left to bottom-right
	c.Line(0, 0, 3, 3)
	if got := c.String(); got != "⠑⢄" {
		t.Errorf("diagonal = %q", got)
	}
}

func TestLineClipsOffscreen(t *testing.T) {
	c := New(2, 1)
	c.Line(-10, -10, -1, -5) // wholly off the left
	c.Line(-100, 1, 100, 1)  // crosses: only the visible part
	if got := c.String(); got != "⠒⠒" {
		t.Errorf("clipped = %q", got)
	}
	c.Line(-1e9, 0, 1e9, 3) // absurd lengths must not hang
}
