package audit

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Entry struct {
	ID      string `json:"id"`
	At      string `json:"at"`
	CraneID string `json:"crane_id"`
	Action  string `json:"action"`
	Detail  string `json:"detail"`
}

type Audit struct {
	mu       sync.RWMutex
	entries  []Entry
	capacity int
}

func New(capacity int) *Audit {
	if capacity <= 0 {
		capacity = 500
	}
	return &Audit{capacity: capacity}
}

func (a *Audit) Record(craneID string, action string, detail string) Entry {
	a.mu.Lock()
	defer a.mu.Unlock()
	entry := Entry{
		ID:      uuid.NewString(),
		At:      time.Now().UTC().Format(time.RFC3339Nano),
		CraneID: craneID,
		Action:  action,
		Detail:  detail,
	}
	a.entries = append(a.entries, entry)
	if len(a.entries) > a.capacity {
		a.entries = append([]Entry(nil), a.entries[len(a.entries)-a.capacity:]...)
	}
	return entry
}
