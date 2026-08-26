package hoist

import (
	"encoding/json"

	"github.com/myfei57/zxy-77/internal/store"
)

type hoistSnapshot struct {
	Lowered      bool `json:"lowered"`
	Moving       bool `json:"moving"`
	BrakeEngaged bool `json:"brake_engaged"`
}

func hoistKey(id string) string {
	return "hoist/" + id
}

func Lower(h *Hoist) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Moving {
		return ErrHoistBusy
	}
	h.Lowered = true
	h.Moving = true
	return nil
}

func PersistHoist(h *Hoist, st store.Store) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	payload, err := json.Marshal(hoistSnapshot{
		Lowered:      h.Lowered,
		Moving:       h.Moving,
		BrakeEngaged: h.BrakeEngaged,
	})
	if err != nil {
		return err
	}
	return st.Save(hoistKey(h.ID), payload)
}

func ResumeLower(h *Hoist, st store.Store) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	payload, err := st.Load(hoistKey(h.ID))
	if err != nil {
		if err == store.ErrNotFound {
			h.Lowered = false
			return nil
		}
		return err
	}
	var saved hoistSnapshot
	if err := json.Unmarshal(payload, &saved); err != nil {
		return err
	}
	h.Lowered = saved.Lowered
	h.Moving = saved.Moving
	h.BrakeEngaged = saved.BrakeEngaged
	return nil
}
