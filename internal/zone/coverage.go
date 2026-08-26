package zone

import "github.com/myfei57/zxy-77/internal/ns"

type Coverage struct {
	Inside          []string `json:"inside"`
	Outside         []string `json:"outside"`
	InsideBounds    []string `json:"inside_bounds"`
	Area            float64  `json:"area"`
	BoundsWidth     float64  `json:"bounds_width"`
	BoundsHeight    float64  `json:"bounds_height"`
	Center          ns.Point `json:"center"`
	ExpandedArea    float64  `json:"expanded_area"`
	ExpandedOverlap bool     `json:"expanded_overlap"`
}

func CoverageCheck(z *State, positions map[string]ns.Point) Coverage {
	z.mu.Lock()
	defer z.mu.Unlock()
	polygon := ns.NewPolygon(z.Boundary)
	bounds := polygon.Bounds()
	expanded := polygon.Expand(2)
	coverage := Coverage{
		Area:            polygon.Area(),
		BoundsWidth:     bounds.Width(),
		BoundsHeight:    bounds.Height(),
		Center:          bounds.Center(),
		ExpandedArea:    expanded.Area(),
		ExpandedOverlap: expanded.Bounds().Overlaps(bounds),
	}
	for id, point := range positions {
		if polygon.Contains(point) {
			coverage.Inside = append(coverage.Inside, id)
		} else {
			coverage.Outside = append(coverage.Outside, id)
		}
		if bounds.Contains(point) {
			coverage.InsideBounds = append(coverage.InsideBounds, id)
		}
	}
	return coverage
}

func BoundaryArea(z *State) float64 {
	z.mu.Lock()
	defer z.mu.Unlock()
	return ns.NewPolygon(z.Boundary).Area()
}
