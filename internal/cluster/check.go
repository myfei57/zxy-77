package cluster

import (
	"github.com/myfei57/zxy-77/internal/ns"
	"github.com/myfei57/zxy-77/internal/zone"
)

func (c *Cluster) CheckConflicts(z *zone.State, safe float64) ([]zone.Conflict, []string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	positions := make(map[string]ns.Point, len(c.Cranes))
	for id, point := range c.Cranes {
		positions[id] = point
	}
	conflicts := zone.DetectConflicts(z, positions, safe)
	return conflicts, reconcileRegistrations(z)
}

func reconcileRegistrations(z *zone.State) []string {
	var mismatches []string
	registered := zone.RegistrationCount(z)
	latest := zone.LatestRegistrationSeq(z)
	if latest != uint64(registered) {
		mismatches = append(mismatches, "registration-sequence-gap")
	}
	for _, id := range zone.OccupantsSnapshot(z) {
		if zone.RegistrationSeq(z, id) == 0 {
			mismatches = append(mismatches, id)
		}
	}
	return mismatches
}
