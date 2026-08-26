package crane

import "sync"

type Load struct {
	mu         sync.Mutex
	Mass       float64
	Angle      float64
	Horizontal float64
	Vertical   float64
}

func NewLoad(mass float64) *Load {
	return &Load{Mass: mass}
}

func (l *Load) Update(acceleration float64, seconds float64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Horizontal += acceleration * seconds
	l.Angle = l.Horizontal / (l.Mass + 1)
}

func (l *Load) SwayAngle() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Angle
}

func (l *Load) Momentum() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Mass * l.Horizontal
}

func (l *Load) SetVertical(height float64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Vertical = height
}

func (l *Load) Height() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Vertical
}
