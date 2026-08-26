package zone

type Notifier interface {
	OnConflictCleared(zoneID string, craneIDs []string, generation uint64, conflicts []string)
}

func Lock(z *State) {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.Latch = true
	z.LatchGeneration++
}

func ClearConflict(z *State, notifier Notifier) {
	z.mu.Lock()
	z.Conflict = false
	z.Latch = false
	z.LatchGeneration++
	generation := z.LatchGeneration
	craneIDs := make([]string, 0, len(z.Occupants))
	for id := range z.Occupants {
		craneIDs = append(craneIDs, id)
	}
	conflicts := append([]string(nil), z.ConflictPairs...)
	z.ConflictPairs = nil
	for _, id := range craneIDs {
		z.ReleaseLedger = append(z.ReleaseLedger, ReleaseEntry{
			CraneID:    id,
			Generation: generation,
		})
	}
	z.mu.Unlock()
	if notifier != nil {
		notifier.OnConflictCleared(z.ID, craneIDs, generation, conflicts)
	}
}
