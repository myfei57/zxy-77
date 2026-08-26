package hoist

import (
	"github.com/myfei57/zxy-77/internal/slew"
	"github.com/myfei57/zxy-77/internal/store"
)

func ReleaseBrake(h *Hoist, fb *slew.SpeedFeedback) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !fb.IsConfirmed() {
		return ErrFeedbackNotConfirmed
	}
	h.BrakeEngaged = false
	h.Moving = true
	return nil
}

func EngageBrake(h *Hoist) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.BrakeEngaged = true
	h.Moving = false
}

func ResumeRelease(h *Hoist, fb *slew.SpeedFeedback, st store.Store) error {
	if err := slew.RestoreFeedback(fb, st); err != nil {
		return err
	}
	return ReleaseBrake(h, fb)
}
