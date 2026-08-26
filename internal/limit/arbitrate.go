package limit

import (
	"github.com/myfei57/zxy-77/internal/hoist"
	"github.com/myfei57/zxy-77/internal/slew"
	"github.com/myfei57/zxy-77/internal/trolley"
)

type Arbitration struct {
	Axes     []string          `json:"axes"`
	Stops    map[string]bool   `json:"stops"`
	Sequence uint64            `json:"sequence"`
}

func Arbitrate(l *Limit, sl *slew.Slew, tr *trolley.Trolley, h *hoist.Hoist) Arbitration {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Sequence++
	sequence := l.Sequence
	axes := make([]string, 0, len(l.Tripped))
	for axis := range l.Tripped {
		axes = append(axes, axis)
	}
	stops := make(map[string]bool, len(axes))
	for _, axis := range axes {
		switch axis {
		case AxisSlew:
			slew.LimitStop(sl, AxisSlew, sequence)
			stops[axis] = true
		case AxisTrolley:
			trolley.LimitStop(tr, AxisTrolley)
			stops[axis] = true
		case AxisHoist:
			hoist.LimitStop(h)
			stops[axis] = true
		}
		l.Stopped[axis] = true
		delete(l.Tripped, axis)
	}
	return Arbitration{Axes: axes, Stops: stops, Sequence: sequence}
}

func ResetArbitration(l *Limit) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Stopped = make(map[string]bool)
}
