package cluster

import (
	"math"

	"github.com/myfei57/zxy-77/internal/ns"
)

type Pair struct {
	First    string    `json:"first"`
	Second   string    `json:"second"`
	Distance float64   `json:"distance"`
	Line     ns.Line   `json:"line"`
}

func (p Pair) Center() ns.Point {
	return p.Line.A.Midpoint(p.Line.B)
}

func (c *Cluster) NearestPair() (Pair, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	ids := make([]string, 0, len(c.Cranes))
	for id := range c.Cranes {
		ids = append(ids, id)
	}
	best := Pair{}
	found := false
	for i := 0; i < len(ids); i++ {
		for j := i + 1; j < len(ids); j++ {
			a := c.Cranes[ids[i]]
			b := c.Cranes[ids[j]]
			if a.Equal(b) {
				continue
			}
			distance := a.Distance(b)
			if !found || distance < best.Distance {
				best = Pair{First: ids[i], Second: ids[j], Distance: distance, Line: ns.Line{A: a, B: b}}
				found = true
			}
		}
	}
	return best, found
}

func (c *Cluster) FleetCenter() ns.Point {
	c.mu.RLock()
	defer c.mu.RUnlock()
	total := ns.Point{}
	count := 0
	for _, point := range c.Cranes {
		total = total.Add(point)
		count++
	}
	if count == 0 {
		return total
	}
	return total.Scale(1 / float64(count))
}

func (c *Cluster) Spread() float64 {
	center := c.FleetCenter()
	c.mu.RLock()
	defer c.mu.RUnlock()
	spread := 0.0
	for _, point := range c.Cranes {
		distance := center.Distance(point)
		spread = math.Max(spread, distance)
	}
	return spread
}
