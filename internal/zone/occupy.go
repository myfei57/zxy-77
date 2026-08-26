package zone

func Occupy(z *State, craneID string) uint64 {
	if !z.Occupants[craneID] {
		z.Occupants[craneID] = true
	}
	z.Registrations = append(z.Registrations, craneID)
	return 0
}

func Vacate(z *State, craneID string) {
	delete(z.Occupants, craneID)
}
