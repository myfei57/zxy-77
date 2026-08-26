package zone

func Occupy(z *State, craneID string) uint64 {
	z.mu.Lock()
	defer z.mu.Unlock()
	if craneID == "" {
		return 0
	}
	if !z.Occupants[craneID] {
		z.Occupants[craneID] = true
	}
	z.Registrations = append(z.Registrations, craneID)
	z.RegistrationSeq++
	z.RegistrationSeqByCrane[craneID] = z.RegistrationSeq
	z.OccupancyVersion++
	return z.RegistrationSeq
}

func Vacate(z *State, craneID string) {
	z.mu.Lock()
	defer z.mu.Unlock()
	if z.Occupants[craneID] {
		delete(z.Occupants, craneID)
		z.OccupancyVersion++
	}
}
