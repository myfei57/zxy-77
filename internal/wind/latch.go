package wind

import "github.com/myfei57/zxy-77/internal/limit"

type ClearResult struct {
	LatchReleased bool
	Generation    uint64
}

func LatchLimits(w *Wind, lim *limit.Limit) {
	w.mu.Lock()
	w.Latch = true
	w.Generation++
	w.mu.Unlock()
	limit.Latch(lim)
}

func Clear(w *Wind, lim *limit.Limit) (ClearResult, error) {
	w.mu.Lock()
	w.Active = false
	w.Level = 0
	w.Latch = false
	w.Generation++
	generation := w.Generation
	w.mu.Unlock()
	if lim != nil {
		released, err := limit.Release(lim, generation)
		if err != nil {
			return ClearResult{Generation: generation}, err
		}
		return ClearResult{LatchReleased: released, Generation: generation}, nil
	}
	return ClearResult{Generation: generation}, nil
}

func (w *Wind) GenerationNow() uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.Generation
}
