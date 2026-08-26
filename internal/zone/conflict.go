package zone

import "github.com/myfei57/zxy-77/internal/ns"

type Conflict struct {
	ZoneID   string   `json:"zone_id"`
	CraneIDs []string `json:"crane_ids"`
}

func DetectConflicts(z *State, positions map[string]ns.Point, safe float64) []Conflict {
	z.mu.Lock()
	defer z.mu.Unlock()
	var conflicts []Conflict
	cranes := make([]string, 0, len(z.Occupants))
	for id := range z.Occupants {
		cranes = append(cranes, id)
	}
	for i := 0; i < len(cranes); i++ {
		for j := i + 1; j < len(cranes); j++ {
			a, okA := positions[cranes[i]]
			b, okB := positions[cranes[j]]
			if !okA || !okB {
				continue
			}
			if a.Distance(b) < safe {
				conflicts = append(conflicts, Conflict{
					ZoneID:   z.ID,
					CraneIDs: []string{cranes[i], cranes[j]},
				})
			}
		}
	}
	return conflicts
}

func RegisterConflict(z *State, ids []string) {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.Conflict = true
	z.Latch = true
	for _, id := range ids {
		if id != "" {
			z.Occupants[id] = true
			z.ConflictPairs = append(z.ConflictPairs, id)
		}
	}
}
