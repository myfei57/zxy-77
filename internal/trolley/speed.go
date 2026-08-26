package trolley

import "sync"

type Speedometer struct {
	mu       sync.Mutex
	last     float64
	lastTime float64
}

func NewSpeedometer() *Speedometer {
	return &Speedometer{}
}

func (s *Speedometer) Sample(position float64, seconds float64) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if seconds <= 0 {
		return 0
	}
	speed := (position - s.last) / seconds
	s.last = position
	s.lastTime = seconds
	return speed
}

func (s *Speedometer) LastSpeed() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last
}
