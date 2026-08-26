package trolley

import (
	"errors"
	"sync"
)

var ErrHookNotLowered = errors.New("trolley: hook is not lowered")

type Trolley struct {
	mu       sync.Mutex
	ID       string
	Position float64
	Moving   bool
}

func New(id string) *Trolley {
	return &Trolley{ID: id}
}

func (t *Trolley) IsMoving() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.Moving
}

func (t *Trolley) PositionNow() float64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.Position
}
