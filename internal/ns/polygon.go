package ns

type Polygon struct {
	Points []Point
}

func NewPolygon(points []Point) Polygon {
	return Polygon{Points: append([]Point(nil), points...)}
}

func (p Polygon) Bounds() Bounds {
	return BoundsOf(p.Points)
}

func (p Polygon) Contains(point Point) bool {
	if len(p.Points) < 3 {
		return false
	}
	inside := false
	count := len(p.Points)
	for i, j := 0, count-1; i < count; j, i = i, i+1 {
		a := p.Points[i]
		b := p.Points[j]
		if (a.Y > point.Y) != (b.Y > point.Y) {
			cross := (b.X-a.X)*(point.Y-a.Y)/(b.Y-a.Y) + a.X
			if point.X < cross {
				inside = !inside
			}
		}
	}
	return inside
}

func (p Polygon) Area() float64 {
	sum := 0.0
	count := len(p.Points)
	for i := 0; i < count; i++ {
		a := p.Points[i]
		b := p.Points[(i+1)%count]
		sum += a.X*b.Y - b.X*a.Y
	}
	if sum < 0 {
		sum = -sum
	}
	return sum / 2
}

func (p Polygon) Centroid() Point {
	sum := Point{}
	count := len(p.Points)
	if count == 0 {
		return sum
	}
	for _, point := range p.Points {
		sum = sum.Add(point)
	}
	return sum.Scale(1 / float64(count))
}

func (p Polygon) Expand(delta float64) Polygon {
	center := p.Centroid()
	points := make([]Point, 0, len(p.Points))
	for _, point := range p.Points {
		direction := point.Add(center.Scale(-1))
		length := direction.Distance(Point{})
		if length == 0 {
			points = append(points, point)
			continue
		}
		unit := direction.Scale(1 / length)
		points = append(points, point.Add(unit.Scale(delta)))
	}
	return Polygon{Points: points}
}
