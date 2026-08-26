package verifycase

import (
	"sync"
	"testing"

	"github.com/myfei57/zxy-77/internal/hoist"
	"github.com/myfei57/zxy-77/internal/limit"
	"github.com/myfei57/zxy-77/internal/slew"
	"github.com/myfei57/zxy-77/internal/store"
	"github.com/myfei57/zxy-77/internal/trolley"
	"github.com/myfei57/zxy-77/internal/zone"
)

func TestTcrConcurrentLimitArbitration(t *testing.T) {
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	z := zone.New("zone-1", "吊装作业区", nil)
	sl := slew.New("crane-1")
	if err := slew.Start(sl, z, st, nil); err != nil {
		t.Fatal(err)
	}
	h := hoist.New("crane-1")
	tr := trolley.New("crane-1")
	if err := hoist.Lower(h); err != nil {
		t.Fatal(err)
	}
	if err := trolley.Move(tr, h); err != nil {
		t.Fatal(err)
	}
	lim := limit.New()
	limit.Trip(lim, limit.AxisSlew)
	limit.Trip(lim, limit.AxisTrolley)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		_ = limit.Arbitrate(lim, sl, tr, h)
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		limit.Trip(lim, limit.AxisHoist)
	}()
	close(start)
	wg.Wait()
	if sl.IsMoving() {
		t.Fatal("slew must stop when its limit trips")
	}
	if tr.IsMoving() {
		t.Fatal("trolley must stop when its limit trips")
	}
	if !slew.IsAxisStopped(sl, limit.AxisSlew) {
		t.Fatal("slew axis must be recorded as stopped")
	}
}
