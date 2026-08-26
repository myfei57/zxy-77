package limit

import "errors"

var ErrStaleRelease = errors.New("limit: stale release generation")

func Latch(l *Limit) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Latch = true
	l.Generation++
}

func Release(l *Limit, generation uint64) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if generation < l.Generation {
		return false, ErrStaleRelease
	}
	l.Latch = false
	l.Generation = generation
	return true, nil
}

func GenerationNow(l *Limit) uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Generation
}
