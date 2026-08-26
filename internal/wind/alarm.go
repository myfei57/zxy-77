package wind

import (
	"errors"

	"github.com/myfei57/zxy-77/internal/audit"
	"github.com/myfei57/zxy-77/internal/hoist"
	"github.com/myfei57/zxy-77/internal/slew"
)

var ErrSlewStopNotAcknowledged = errors.New("wind: slew stop was not acknowledged")

func Alarm(w *Wind, sl *slew.Slew, h *hoist.Hoist, recorder *audit.Audit) error {
	w.mu.Lock()
	w.Active = true
	w.Sequence++
	sequence := w.Sequence
	w.LevelHistory = append(w.LevelHistory, w.Level)
	w.mu.Unlock()
	status, err := slew.StopForWind(sl, recorder, sequence)
	if err != nil {
		return err
	}
	if !status.Acknowledged() {
		return ErrSlewStopNotAcknowledged
	}
	if status.AlreadyStopped && recorder != nil {
		recorder.Record(sl.ID, "wind-slew-replay", "sequence replay after clear")
	}
	if err := hoist.Stop(h, recorder); err != nil {
		return err
	}
	return nil
}
