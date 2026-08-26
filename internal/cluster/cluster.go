package cluster

import (
	"sync"

	"github.com/myfei57/zxy-77/internal/ns"
)

type Cluster struct {
	mu       sync.RWMutex
	Cranes   map[string]ns.Point
	Baseline map[string]ns.Point
	Revision uint64
	Released map[string]bool
	ReleaseGeneration uint64
	ReleaseCounts     map[string]int
	ReleaseLedger     []ReleaseRecord
}

func New(cranes map[string]ns.Point) *Cluster {
	cl := &Cluster{
		Cranes:   make(map[string]ns.Point),
		Baseline: make(map[string]ns.Point),
		Released: make(map[string]bool),
		ReleaseCounts: make(map[string]int),
	}
	for id, point := range cranes {
		cl.Cranes[id] = point
		cl.Baseline[id] = point
	}
	return cl
}

func (c *Cluster) CurrentPosition(id string) (ns.Point, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	point, ok := c.Cranes[id]
	return point, ok
}

func (c *Cluster) CurrentPositions() map[string]ns.Point {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]ns.Point, len(c.Cranes))
	for id, point := range c.Cranes {
		out[id] = point
	}
	return out
}

func (c *Cluster) BaselinePositions() map[string]ns.Point {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]ns.Point, len(c.Baseline))
	for id, point := range c.Baseline {
		out[id] = point
	}
	return out
}

func (c *Cluster) RevisionNow() uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Revision
}
