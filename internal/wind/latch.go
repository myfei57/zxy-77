package wind

import "github.com/myfei57/zxy-77/internal/limit"

type ClearResult struct {
	LatchReleased bool
	Generation    uint64
}

func LatchLimits(w *Wind, lim *limit.Limit) {
	w.mu.Lock()
	w.Latch = true
	w.mu.Unlock()
	limit.Latch(lim)
}

func Clear(w *Wind, lim *limit.Limit) (ClearResult, error) {
	w.mu.Lock()
	w.Active = false
	w.Level = 0
	w.Latch = false
	w.mu.Unlock()
	return ClearResult{LatchReleased: false}, nil
}

func (w *Wind) GenerationNow() uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Generation
}
