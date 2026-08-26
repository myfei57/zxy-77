package trolley

import (
	"github.com/myfei57/zxy-77/internal/hoist"
	"github.com/myfei57/zxy-77/internal/store"
)

func Move(t *Trolley, h *hoist.Hoist) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !h.HookLowered() {
		return ErrHookNotLowered
	}
	t.Moving = true
	return nil
}

func MoveResume(t *Trolley, h *hoist.Hoist, st store.Store) error {
	if err := hoist.ResumeLower(h, st); err != nil {
		return err
	}
	return Move(t, h)
}
