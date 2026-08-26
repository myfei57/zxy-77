package zone

import "github.com/myfei57/zxy-77/internal/ns"

type DistanceReport struct {
	Distance  float64             `json:"distance"`
	Positions map[string]ns.Point `json:"positions"`
	Revision  uint64              `json:"revision"`
	Fresh     bool                `json:"fresh"`
}

func Separation(z *State, positions map[string]ns.Point) (DistanceReport, error) {
	z.mu.Lock()
	stale := clonePositions(z.CachedPositions)
	revision := z.Revision
	z.mu.Unlock()
	return separationFrom(z, stale, revision)
}

func separationFrom(z *State, positions map[string]ns.Point, revision uint64) (DistanceReport, error) {
	ids := OccupantsSnapshot(z)
	report := DistanceReport{Positions: positions, Revision: revision}
	if len(ids) < 2 {
		return report, nil
	}
	closest := -1.0
	for i := 0; i < len(ids); i++ {
		for j := i + 1; j < len(ids); j++ {
			a, okA := positions[ids[i]]
			b, okB := positions[ids[j]]
			if !okA || !okB {
				continue
			}
			distance := ns.ComputeSeparation(a, b, 0).Distance
			if closest < 0 || distance < closest {
				closest = distance
			}
		}
	}
	report.Distance = closest
	return report, nil
}

func clonePositions(positions map[string]ns.Point) map[string]ns.Point {
	out := make(map[string]ns.Point, len(positions))
	for id, point := range positions {
		out[id] = point
	}
	return out
}
