package ns

import "math"

type Bounds struct {
	MinX float64
	MinY float64
	MaxX float64
	MaxY float64
}

func BoundsOf(points []Point) Bounds {
	bounds := Bounds{MinX: math.Inf(1), MinY: math.Inf(1), MaxX: math.Inf(-1), MaxY: math.Inf(-1)}
	for _, point := range points {
		if point.X < bounds.MinX {
			bounds.MinX = point.X
		}
		if point.X > bounds.MaxX {
			bounds.MaxX = point.X
		}
		if point.Y < bounds.MinY {
			bounds.MinY = point.Y
		}
		if point.Y > bounds.MaxY {
			bounds.MaxY = point.Y
		}
	}
	return bounds
}

func (b Bounds) Contains(p Point) bool {
	return p.X >= b.MinX && p.X <= b.MaxX && p.Y >= b.MinY && p.Y <= b.MaxY
}

func (b Bounds) Overlaps(o Bounds) bool {
	return b.MinX <= o.MaxX && b.MaxX >= o.MinX && b.MinY <= o.MaxY && b.MaxY >= o.MinY
}

func (b Bounds) Width() float64 {
	return b.MaxX - b.MinX
}

func (b Bounds) Height() float64 {
	return b.MaxY - b.MinY
}

func (b Bounds) Center() Point {
	return Point{X: (b.MinX + b.MaxX) / 2, Y: (b.MinY + b.MaxY) / 2}
}
