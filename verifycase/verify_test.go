package verifycase

import (
	"sync"
	"testing"

	"github.com/myfei57/zxy-77/internal/cluster"
	"github.com/myfei57/zxy-77/internal/ns"
	"github.com/myfei57/zxy-77/internal/zone"
)

func TestTcrConcurrentZoneOccupy(t *testing.T) {
	cl := cluster.New(map[string]ns.Point{
		"crane-1": {X: 0, Y: 0},
		"crane-2": {X: 5, Y: 0},
	})
	z := zone.New("zone-1", "吊装作业区", nil)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-start
			zone.Occupy(z, "crane-1")
		}()
		go func() {
			defer wg.Done()
			<-start
			zone.Occupy(z, "crane-2")
		}()
	}
	wg.Add(4)
	for i := 0; i < 4; i++ {
		go func() {
			defer wg.Done()
			<-start
			cl.CheckConflicts(z, 10)
		}()
	}
	close(start)
	wg.Wait()
	if got := zone.RegistrationCount(z); got != 16 {
		t.Fatalf("concurrent occupancy registrations were lost: got %d want 16", got)
	}
	conflicts, mismatches := cl.CheckConflicts(z, 10)
	if len(conflicts) != 1 {
		t.Fatalf("expected one conflict pair, got %d", len(conflicts))
	}
	if len(mismatches) != 0 {
		t.Fatalf("occupancy registrations must reconcile, mismatches=%v", mismatches)
	}
}
