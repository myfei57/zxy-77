package audit

func (a *Audit) Snapshot() []Entry {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]Entry, len(a.entries))
	copy(out, a.entries)
	return out
}

func (a *Audit) Count() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return len(a.entries)
}

func (a *Audit) Restore(entries []Entry) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.entries = append([]Entry(nil), entries...)
	if len(a.entries) > a.capacity {
		a.entries = a.entries[len(a.entries)-a.capacity:]
	}
}

func (a *Audit) Capacity() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.capacity
}
