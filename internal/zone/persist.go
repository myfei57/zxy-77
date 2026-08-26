package zone

import (
	"encoding/json"

	"github.com/myfei57/zxy-77/internal/ns"
	"github.com/myfei57/zxy-77/internal/store"
)

type zoneSnapshot struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Boundary    []ns.Point `json:"boundary"`
	Revision    uint64     `json:"revision"`
	Occupants   []string   `json:"occupants"`
	Registrations []string `json:"registrations"`
	Conflict    bool       `json:"conflict"`
	Latch       bool       `json:"latch"`
}

func key(id string) string {
	return "zone/" + id
}

func Persist(z *State, st store.Store) error {
	z.mu.Lock()
	defer z.mu.Unlock()
	payload, err := json.Marshal(zoneSnapshot{
		ID:            z.ID,
		Name:          z.Name,
		Boundary:      z.Boundary,
		Revision:      z.Revision,
		Occupants:     OccupantIDs(z),
		Registrations: append([]string(nil), z.Registrations...),
		Conflict:      z.Conflict,
		Latch:         z.Latch,
	})
	if err != nil {
		return err
	}
	if err := st.Save(key(z.ID), payload); err != nil {
		return err
	}
	z.Revision++
	z.Durable = true
	return nil
}

func OccupantIDs(z *State) []string {
	ids := make([]string, 0, len(z.Occupants))
	for id := range z.Occupants {
		ids = append(ids, id)
	}
	return ids
}

func Restore(z *State, st store.Store) error {
	z.mu.Lock()
	defer z.mu.Unlock()
	payload, err := st.Load(key(z.ID))
	if err != nil {
		if err == store.ErrNotFound {
			z.Durable = false
			return nil
		}
		return err
	}
	var saved zoneSnapshot
	if err := json.Unmarshal(payload, &saved); err != nil {
		return err
	}
	z.Name = saved.Name
	z.Boundary = append([]ns.Point(nil), saved.Boundary...)
	z.Revision = saved.Revision
	z.Occupants = make(map[string]bool, len(saved.Occupants))
	for _, id := range saved.Occupants {
		z.Occupants[id] = true
	}
	z.Registrations = append([]string(nil), saved.Registrations...)
	z.Conflict = saved.Conflict
	z.Latch = saved.Latch
	z.Durable = true
	return nil
}
