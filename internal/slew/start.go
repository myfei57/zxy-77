package slew

import (
	"github.com/myfei57/zxy-77/internal/audit"
	"github.com/myfei57/zxy-77/internal/store"
	"github.com/myfei57/zxy-77/internal/zone"
)

func Start(s *Slew, z *zone.State, st store.Store, recorder *audit.Audit) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Stopped || s.WindHeld || s.LatchHeld {
		return ErrSlewBlocked
	}
	if !z.IsDurable() {
		if err := zone.Persist(z, st); err != nil {
			return err
		}
		if !z.IsDurable() {
			return ErrZoneNotDurable
		}
	}
	if s.Moving {
		return ErrSlewBusy
	}
	s.Moving = true
	if recorder != nil {
		recorder.Record(s.ID, "slew-start", "swing allowed")
	}
	return nil
}
