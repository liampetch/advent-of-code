package aoc

import (
	"slices"
	"testing"
)

func TestInts(t *testing.T) {
	got := Ints("move 3 from -12 to 7x")
	want := []int{3, -12, 7}
	if !slices.Equal(got, want) {
		t.Errorf("Ints = %v, want %v", got, want)
	}
}

func TestBlocks(t *testing.T) {
	got := Blocks("a\nb\n\nc\n")
	want := []string{"a\nb", "c"}
	if !slices.Equal(got, want) {
		t.Errorf("Blocks = %q, want %q", got, want)
	}
}

func TestGrid(t *testing.T) {
	g := ParseGrid("..#\n.S.\n")
	if g.Width != 3 || g.Height != 2 {
		t.Fatalf("size = %dx%d, want 3x2", g.Width, g.Height)
	}
	p, ok := g.Find('S')
	if !ok || p != (Point{1, 1}) {
		t.Errorf("Find(S) = %v, %v", p, ok)
	}
	if g.InBounds(Point{3, 0}) {
		t.Error("InBounds(3,0) should be false")
	}
}
