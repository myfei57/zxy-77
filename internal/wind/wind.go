package wind

import "sync"

const AlarmThreshold = 10.0

type Wind struct {
	mu           sync.Mutex
	Level        float64
	Active       bool
	Latch        bool
	Sequence     uint64
	LevelHistory []float64
	Generation   uint64
}

func New() *Wind {
	return &Wind{}
}

func SetLevel(w *Wind, level float64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.Level = level
	if level >= AlarmThreshold {
		w.Active = true
	}
}

func (w *Wind) CurrentLevel() float64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Level
}

func (w *Wind) IsActive() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Active
}

func (w *Wind) IsLatched() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Latch
}

func (w *Wind) AlarmSequence() uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Sequence
}

func (w *Wind) History() []float64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]float64, len(w.LevelHistory))
	copy(out, w.LevelHistory)
	return out
}
