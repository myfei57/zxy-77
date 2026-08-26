package zone

func OccupantsSnapshot(z *State) []string {
	z.mu.Lock()
	defer z.mu.Unlock()
	out := make([]string, 0, len(z.Occupants))
	for id := range z.Occupants {
		out = append(out, id)
	}
	return out
}

func RegistrationCount(z *State) int {
	z.mu.Lock()
	defer z.mu.Unlock()
	return len(z.Registrations)
}

func RegistrationSeq(z *State, craneID string) uint64 {
	z.mu.Lock()
	defer z.mu.Unlock()
	return z.RegistrationSeqByCrane[craneID]
}

func LatestRegistrationSeq(z *State) uint64 {
	z.mu.Lock()
	defer z.mu.Unlock()
	return z.RegistrationSeq
}

func IsLatched(z *State) bool {
	z.mu.Lock()
	defer z.mu.Unlock()
	return z.Latch
}

func LatchGeneration(z *State) uint64 {
	z.mu.Lock()
	defer z.mu.Unlock()
	return z.LatchGeneration
}

func PendingReleases(z *State) []ReleaseEntry {
	z.mu.Lock()
	defer z.mu.Unlock()
	return append([]ReleaseEntry(nil), z.ReleaseLedger...)
}

func OccupancyVersion(z *State) uint64 {
	z.mu.Lock()
	defer z.mu.Unlock()
	return z.OccupancyVersion
}
