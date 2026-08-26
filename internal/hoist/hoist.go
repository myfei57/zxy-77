package hoist

import (
	"errors"
	"sync"
)

var (
	ErrHoistBusy             = errors.New("hoist: drum is busy")
	ErrFeedbackNotConfirmed  = errors.New("hoist: speed feedback not confirmed")
)

type Hoist struct {
	mu          sync.Mutex
	ID          string
	Lowered     bool
	BrakeEngaged bool
	Moving      bool
}

func New(id string) *Hoist {
	return &Hoist{ID: id, BrakeEngaged: true}
}

func (h *Hoist) HookLowered() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.Lowered
}

func (h *Hoist) IsMoving() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.Moving
}

func (h *Hoist) BrakeOn() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.BrakeEngaged
}
