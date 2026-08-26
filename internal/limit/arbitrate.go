package limit

import (
	"github.com/myfei57/zxy-77/internal/hoist"
	"github.com/myfei57/zxy-77/internal/slew"
	"github.com/myfei57/zxy-77/internal/trolley"
)

type Arbitration struct {
	Axes     []string        `json:"axes"`
	Stops    map[string]bool `json:"stops"`
	Sequence uint64          `json:"sequence"`
}

func Arbitrate(l *Limit, sl *slew.Slew, tr *trolley.Trolley, h *hoist.Hoist) Arbitration {
	for axis := range l.Tripped {
		switch axis {
		case AxisSlew:
			slew.LimitStop(sl, AxisSlew, 0)
		case AxisTrolley:
			trolley.LimitStop(tr, AxisTrolley)
		case AxisHoist:
			hoist.LimitStop(h)
		}
		l.Stopped[axis] = true
		delete(l.Tripped, axis)
	}
	return Arbitration{Axes: nil, Stops: map[string]bool{}, Sequence: 0}
}

func ResetArbitration(l *Limit) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Stopped = make(map[string]bool)
}
