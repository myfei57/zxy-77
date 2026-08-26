package slew

import (
	"errors"
	"strconv"
	"sync"

	"github.com/myfei57/zxy-77/internal/audit"
)

var (
	ErrSlewBlocked        = errors.New("slew: blocked by interlock")
	ErrSlewBusy           = errors.New("slew: already moving")
	ErrSlewIdle           = errors.New("slew: not moving")
	ErrSlewAlreadyStopped = errors.New("slew: already stopped")
	ErrZoneNotDurable     = errors.New("slew: collision-zone state is not durable")
)

type Slew struct {
	mu               sync.Mutex
	ID               string
	Angle            float64
	Moving           bool
	Stopped          bool
	WindHeld         bool
	LatchHeld        bool
	AxisStopped      map[string]bool
	StopReasons      map[string]string
	StopSequences    map[string]uint64
	StopCount        uint64
	LastStopSequence uint64
}

func New(id string) *Slew {
	return &Slew{
		ID:            id,
		AxisStopped:   make(map[string]bool),
		StopReasons:   make(map[string]string),
		StopSequences: make(map[string]uint64),
	}
}

func (s *Slew) AngleNow() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Angle
}

func (s *Slew) IsMoving() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Moving
}

func (s *Slew) IsStopped() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Stopped
}

func (s *Slew) HeldByWind() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.WindHeld
}

func (s *Slew) HeldByLatch() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.LatchHeld
}

func Swing(s *Slew, angle float64, recorder *audit.Audit) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.Moving {
		return ErrSlewIdle
	}
	s.Angle += angle
	if recorder != nil {
		recorder.Record(s.ID, "slew-swing", "angle="+formatAngle(s.Angle))
	}
	return nil
}

func formatAngle(angle float64) string {
	return strconv.FormatFloat(angle, 'f', 2, 64)
}
