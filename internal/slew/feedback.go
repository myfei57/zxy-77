package slew

import (
	"encoding/json"
	"sync"

	"github.com/myfei57/zxy-77/internal/store"
)

type feedbackState struct {
	Confirmed bool    `json:"confirmed"`
	Speed     float64 `json:"speed"`
}

type SpeedFeedback struct {
	mu        sync.Mutex
	CraneID   string
	Confirmed bool
	Speed     float64
}

func NewFeedback(craneID string) *SpeedFeedback {
	return &SpeedFeedback{CraneID: craneID}
}

func (f *SpeedFeedback) Confirm(speed float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Confirmed = true
	f.Speed = speed
}

func (f *SpeedFeedback) IsConfirmed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Confirmed
}

func (f *SpeedFeedback) SpeedNow() float64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Speed
}

func feedbackKey(craneID string) string {
	return "feedback/" + craneID
}

func PersistFeedback(f *SpeedFeedback, st store.Store) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	payload, err := json.Marshal(feedbackState{Confirmed: f.Confirmed, Speed: f.Speed})
	if err != nil {
		return err
	}
	return st.Save(feedbackKey(f.CraneID), payload)
}

func RestoreFeedback(f *SpeedFeedback, st store.Store) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	payload, err := st.Load(feedbackKey(f.CraneID))
	if err != nil {
		if err == store.ErrNotFound {
			f.Confirmed = false
			return nil
		}
		return err
	}
	var saved feedbackState
	if err := json.Unmarshal(payload, &saved); err != nil {
		return err
	}
	f.Confirmed = saved.Confirmed
	f.Speed = saved.Speed
	return nil
}
