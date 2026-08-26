package slew

import (
	"strconv"

	"github.com/myfei57/zxy-77/internal/audit"
)

type StopStatus struct {
	AlreadyStopped bool
	StoppedNow     bool
	Sequence       uint64
}

func (s StopStatus) Acknowledged() bool {
	return s.AlreadyStopped || s.StoppedNow
}

func Stop(s *Slew, recorder *audit.Audit) error {
	s.mu.Lock()
	wasMoving := s.Moving
	s.Moving = false
	s.Stopped = true
	s.mu.Unlock()
	if recorder != nil {
		recorder.Record(s.ID, "slew-stop", "moving="+boolText(wasMoving))
	}
	return nil
}

func StopForWind(s *Slew, recorder *audit.Audit, sequence uint64) (StopStatus, error) {
	s.mu.Lock()
	wasMoving := s.Moving
	s.Moving = false
	s.WindHeld = true
	s.StopCount++
	s.LastStopSequence = sequence
	s.mu.Unlock()
	if recorder != nil {
		recorder.Record(s.ID, "wind-slew-stop", "seq="+strconv.FormatUint(sequence, 10)+" moving="+boolText(wasMoving))
	}
	return StopStatus{AlreadyStopped: !wasMoving, StoppedNow: wasMoving, Sequence: sequence}, nil
}

func (s *Slew) StopCountNow() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.StopCount
}

func (s *Slew) LastStopSequenceNow() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.LastStopSequence
}

func ReleaseWindHold(s *Slew) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.WindHeld = false
}

func ReleaseLatchHold(s *Slew) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LatchHeld = false
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}
