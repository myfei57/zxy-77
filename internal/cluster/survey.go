package cluster

import "github.com/myfei57/zxy-77/internal/ns"

func (c *Cluster) Survey(points map[string]ns.Point) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for id, point := range points {
		c.Cranes[id] = point
	}
	return nil
}
