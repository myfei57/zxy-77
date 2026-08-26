package hoist

import "github.com/myfei57/zxy-77/internal/audit"

func Stop(h *Hoist, recorder *audit.Audit) error {
	h.mu.Lock()
	h.Moving = false
	h.mu.Unlock()
	if recorder != nil {
		recorder.Record(h.ID, "hoist-stop", "hoist stopped")
	}
	return nil
}

func Raise(h *Hoist, recorder *audit.Audit) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Moving {
		return ErrHoistBusy
	}
	h.Moving = true
	h.BrakeEngaged = false
	if recorder != nil {
		recorder.Record(h.ID, "hoist-raise", "raising")
	}
	return nil
}

func LimitStop(h *Hoist) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.Moving = false
}
