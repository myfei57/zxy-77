package slew

func LimitStop(s *Slew, axis string, sequence uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.AxisStopped[axis] = true
	s.Moving = false
	s.StopReasons[axis] = "limit"
	s.StopSequences[axis] = sequence
}

func IsAxisStopped(s *Slew, axis string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.AxisStopped[axis]
}

func StopReason(s *Slew, axis string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.StopReasons[axis]
}

func StopSequence(s *Slew, axis string) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.StopSequences[axis]
}
