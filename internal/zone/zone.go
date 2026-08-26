package zone

import (
	"sync"

	"github.com/myfei57/zxy-77/internal/ns"
)

type State struct {
	mu              sync.Mutex
	ID              string
	Name            string
	Boundary        []ns.Point
	Revision        uint64
	Durable         bool
	Occupants       map[string]bool
	Registrations   []string
	Conflict        bool
	Latch           bool
	LatchGeneration uint64
	ConflictPairs   []string
	CachedPositions map[string]ns.Point
	RegistrationSeq uint64
	RegistrationSeqByCrane map[string]uint64
	ReleaseLedger  []ReleaseEntry
	OccupancyVersion uint64
}

type ReleaseEntry struct {
	CraneID    string `json:"crane_id"`
	Generation uint64 `json:"generation"`
}

func New(id string, name string, boundary []ns.Point) *State {
	return &State{
		ID:              id,
		Name:            name,
		Boundary:        append([]ns.Point(nil), boundary...),
		Occupants:       make(map[string]bool),
		CachedPositions: make(map[string]ns.Point),
		RegistrationSeqByCrane: make(map[string]uint64),
	}
}

func (z *State) OccupiedBy(craneID string) bool {
	z.mu.Lock()
	defer z.mu.Unlock()
	return z.Occupants[craneID]
}

func (z *State) OccupantCount() int {
	z.mu.Lock()
	defer z.mu.Unlock()
	return len(z.Occupants)
}

func (z *State) BoundaryCopy() []ns.Point {
	z.mu.Lock()
	defer z.mu.Unlock()
	return append([]ns.Point(nil), z.Boundary...)
}

func (z *State) DurableRevision() uint64 {
	z.mu.Lock()
	defer z.mu.Unlock()
	return z.Revision
}

func (z *State) IsDurable() bool {
	z.mu.Lock()
	defer z.mu.Unlock()
	return z.Durable
}

func (z *State) IsConflict() bool {
	z.mu.Lock()
	defer z.mu.Unlock()
	return z.Conflict
}
