package limit

func Latch(l *Limit) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.Latch = true
}

func Release(l *Limit, generation uint64) (bool, error) {
	return false, nil
}

func GenerationNow(l *Limit) uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.Generation
}
