package trolley

import "github.com/myfei57/zxy-77/internal/audit"

func LimitStop(t *Trolley, axis string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Moving = false
}

func Stop(t *Trolley, recorder *audit.Audit) error {
	t.mu.Lock()
	t.Moving = false
	t.mu.Unlock()
	if recorder != nil {
		recorder.Record(t.ID, "trolley-stop", "stopped")
	}
	return nil
}
