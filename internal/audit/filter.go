package audit

func (a *Audit) CountByAction(action string) int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	count := 0
	for _, entry := range a.entries {
		if entry.Action == action {
			count++
		}
	}
	return count
}

func (a *Audit) FilterByActions(actions ...string) []Entry {
	allowed := make(map[string]bool, len(actions))
	for _, action := range actions {
		allowed[action] = true
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]Entry, 0)
	for i := len(a.entries) - 1; i >= 0; i-- {
		if allowed[a.entries[i].Action] {
			out = append(out, a.entries[i])
		}
	}
	return out
}
