package cluster

import (
	"encoding/json"

	"github.com/myfei57/zxy-77/internal/ns"
	"github.com/myfei57/zxy-77/internal/store"
)

type baselineSnapshot struct {
	Revision uint64              `json:"revision"`
	Baseline map[string]ns.Point `json:"baseline"`
}

func baselineKey() string {
	return "cluster/baseline"
}

func (c *Cluster) RefreshBaseline(st store.Store) (uint64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Revision++
	payload, err := json.Marshal(baselineSnapshot{Revision: c.Revision, Baseline: c.Baseline})
	if err != nil {
		return c.Revision, err
	}
	if err := st.Save(baselineKey(), payload); err != nil {
		return c.Revision, err
	}
	return c.Revision, nil
}

func (c *Cluster) RestoreBaseline(st store.Store) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	payload, err := st.Load(baselineKey())
	if err != nil {
		if err == store.ErrNotFound {
			return nil
		}
		return err
	}
	var saved baselineSnapshot
	if err := json.Unmarshal(payload, &saved); err != nil {
		return err
	}
	c.Revision = saved.Revision
	c.Baseline = saved.Baseline
	return nil
}

func (c *Cluster) BaselineRevision() uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Revision
}
