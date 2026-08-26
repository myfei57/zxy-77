package cluster

type ReleaseRecord struct {
	CraneID    string `json:"crane_id"`
	Generation uint64 `json:"generation"`
	Count      int    `json:"count"`
}

func (c *Cluster) OnConflictCleared(zoneID string, craneIDs []string, generation uint64, conflicts []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if generation < c.ReleaseGeneration {
		return
	}
	c.ReleaseGeneration = generation
	for _, id := range craneIDs {
		c.Released[id] = true
		c.ReleaseCounts[id] = c.ReleaseCounts[id] + 1
		c.ReleaseLedger = append(c.ReleaseLedger, ReleaseRecord{
			CraneID:    id,
			Generation: generation,
			Count:      c.ReleaseCounts[id],
		})
	}
}

func (c *Cluster) IsReleased(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Released[id]
}

func (c *Cluster) ReleasedSnapshot() map[string]bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]bool, len(c.Released))
	for id, value := range c.Released {
		out[id] = value
	}
	return out
}

func (c *Cluster) ReleaseGenerationNow() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ReleaseGeneration
}

func (c *Cluster) ReleaseCount(id string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ReleaseCounts[id]
}

func (c *Cluster) ReleaseLedgerNow() []ReleaseRecord {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]ReleaseRecord(nil), c.ReleaseLedger...)
}
