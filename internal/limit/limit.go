package limit

import "sync"

const (
	AxisSlew    = "slew"
	AxisTrolley = "trolley"
	AxisHoist   = "hoist"
)

type Limit struct {
	mu      sync.Mutex
	Tripped map[string]bool
	Stopped map[string]bool
	Latch   bool
	Generation uint64
	Sequence   uint64
}

func New() *Limit {
	return &Limit{
		Tripped: make(map[string]bool),
		Stopped: make(map[string]bool),
	}
}

func Trip(l *Limit, axis string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Tripped[axis] = true
}

func IsTripped(l *Limit, axis string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Tripped[axis]
}

func IsStopped(l *Limit, axis string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Stopped[axis]
}

func IsLatched(l *Limit) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Latch
}
