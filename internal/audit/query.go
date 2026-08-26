package audit

func (a *Audit) Query(craneID string, limit int) []Entry {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if limit <= 0 || limit > len(a.entries) {
		limit = len(a.entries)
	}
	out := make([]Entry, 0, limit)
	for i := len(a.entries) - 1; i >= 0 && len(out) < limit; i-- {
		entry := a.entries[i]
		if craneID != "" && entry.CraneID != craneID {
			continue
		}
		out = append(out, entry)
	}
	return out
}

func (a *Audit) Latest(action string) *Entry {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for i := len(a.entries) - 1; i >= 0; i-- {
		if a.entries[i].Action == action {
			copy := a.entries[i]
			return &copy
		}
	}
	return nil
}
