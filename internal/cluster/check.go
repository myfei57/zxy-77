package cluster

import (
	"github.com/myfei57/zxy-77/internal/ns"
	"github.com/myfei57/zxy-77/internal/zone"
)

func (c *Cluster) CheckConflicts(z *zone.State, safe float64) ([]zone.Conflict, []string) {
	positions := make(map[string]ns.Point, len(c.Cranes))
	for id, point := range c.Cranes {
		positions[id] = point
	}
	conflicts := zone.DetectConflicts(z, positions, safe)
	return conflicts, nil
}
