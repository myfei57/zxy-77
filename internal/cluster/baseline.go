package cluster

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/myfei57/zxy-77/internal/ns"
	"github.com/myfei57/zxy-77/internal/store"
)

var ErrNoCranes = errors.New("cluster: no cranes surveyed")

type baselineSnapshot struct {
	Revision   uint64              `json:"revision"`
	Baseline   map[string]ns.Point `json:"baseline"`
	SurveyedAt string              `json:"surveyed_at"`
}

func baselineKey() string {
	return "cluster/baseline"
}

func (c *Cluster) RefreshBaseline(st store.Store) (uint64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.Cranes) == 0 {
		return c.Revision, ErrNoCranes
	}
	fresh := make(map[string]ns.Point, len(c.Cranes))
	for id, point := range c.Cranes {
		fresh[id] = point
	}
	c.Baseline = fresh
	c.Revision++
	payload, err := json.Marshal(baselineSnapshot{
		Revision:   c.Revision,
		Baseline:   c.Baseline,
		SurveyedAt: time.Now().UTC().Format(time.RFC3339),
	})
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
