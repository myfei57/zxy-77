package ns

type Line struct {
	A Point
	B Point
}

func (l Line) Length() float64 {
	return l.A.Distance(l.B)
}

func (l Line) Project(p Point) Point {
	abx := l.B.X - l.A.X
	aby := l.B.Y - l.A.Y
	length2 := abx*abx + aby*aby
	if length2 == 0 {
		return l.A
	}
	t := ((p.X-l.A.X)*abx + (p.Y-l.A.Y)*aby) / length2
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return Point{X: l.A.X + t*abx, Y: l.A.Y + t*aby}
}

func (l Line) DistanceTo(p Point) float64 {
	return p.Distance(l.Project(p))
}
