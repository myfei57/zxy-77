package verifycase

import (
	"testing"

	"github.com/myfei57/zxy-77/internal/cluster"
	"github.com/myfei57/zxy-77/internal/ns"
	"github.com/myfei57/zxy-77/internal/store"
	"github.com/myfei57/zxy-77/internal/zone"
)

func TestTcrClusterBaselineFresh(t *testing.T) {
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cl := cluster.New(map[string]ns.Point{
		"crane-1": {X: 0, Y: 0},
		"crane-2": {X: 100, Y: 0},
	})
	z := zone.New("zone-1", "吊装作业区", nil)
	zone.Occupy(z, "crane-1")
	zone.Occupy(z, "crane-2")
	if _, err := cl.RefreshBaseline(st); err != nil {
		t.Fatal(err)
	}
	firstReport, err := zone.Separation(z, cl.BaselinePositions())
	if err != nil {
		t.Fatal(err)
	}
	if firstReport.Distance != 100 {
		t.Fatalf("initial separation = %v, want 100", firstReport.Distance)
	}
	if err := cl.Survey(map[string]ns.Point{
		"crane-1": {X: 0, Y: 0},
		"crane-2": {X: 106, Y: 0},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := cl.RefreshBaseline(st); err != nil {
		t.Fatal(err)
	}
	freshReport, err := zone.Separation(z, cl.BaselinePositions())
	if err != nil {
		t.Fatal(err)
	}
	if freshReport.Distance != 106 {
		t.Fatalf("separation must follow the re-surveyed baseline, got %v want 106", freshReport.Distance)
	}
	if !freshReport.Fresh {
		t.Fatal("separation report must use the fresh survey coordinates")
	}
	reloaded := cluster.New(nil)
	if err := reloaded.RestoreBaseline(st); err != nil {
		t.Fatal(err)
	}
	baseline := reloaded.BaselinePositions()
	position, ok := baseline["crane-2"]
	if !ok || position.X != 106 {
		t.Fatalf("persisted baseline must be refreshed, got %+v ok=%v", position, ok)
	}
}
