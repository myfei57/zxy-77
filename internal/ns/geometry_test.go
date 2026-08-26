package ns

import (
	"math"
	"testing"
)

func TestPointDistance(t *testing.T) {
	a := Point{X: 0, Y: 0}
	b := Point{X: 3, Y: 4}
	if got := a.Distance(b); math.Abs(got-5) > 1e-9 {
		t.Fatalf("distance = %v, want 5", got)
	}
}

func TestPointMidpoint(t *testing.T) {
	a := Point{X: 0, Y: 0}
	b := Point{X: 10, Y: 6}
	mid := a.Midpoint(b)
	if !mid.Equal(Point{X: 5, Y: 3}) {
		t.Fatalf("midpoint = %+v", mid)
	}
}

func TestLineProjection(t *testing.T) {
	line := Line{A: Point{X: 0, Y: 0}, B: Point{X: 10, Y: 0}}
	projected := line.Project(Point{X: 5, Y: 8})
	if !projected.Equal(Point{X: 5, Y: 0}) {
		t.Fatalf("projection = %+v", projected)
	}
	if got := line.DistanceTo(Point{X: 5, Y: 8}); math.Abs(got-8) > 1e-9 {
		t.Fatalf("distance = %v, want 8", got)
	}
}

func TestBoundsOf(t *testing.T) {
	bounds := BoundsOf([]Point{{X: 1, Y: 2}, {X: 5, Y: 8}, {X: -3, Y: 4}})
	if !bounds.Contains(Point{X: 0, Y: 3}) {
		t.Fatal("bounds should contain point")
	}
	if bounds.Contains(Point{X: 9, Y: 3}) {
		t.Fatal("bounds should not contain point")
	}
	if !bounds.Overlaps(Bounds{MinX: 4, MinY: 3, MaxX: 6, MaxY: 5}) {
		t.Fatal("bounds should overlap")
	}
}

func TestComputeSeparation(t *testing.T) {
	sep := ComputeSeparation(Point{X: 0, Y: 0}, Point{X: 5, Y: 0}, 10)
	if !sep.BelowSafe {
		t.Fatal("separation should be below safe")
	}
	if sep.Margin != -5 {
		t.Fatalf("margin = %v, want -5", sep.Margin)
	}
}
