package audit

import "testing"

func TestRecordAndQuery(t *testing.T) {
	a := New(100)
	a.Record("crane-1", "slew-start", "allowed")
	a.Record("crane-2", "hoist-stop", "stopped")
	a.Record("crane-1", "wind-alarm", "active")
	entries := a.Query("crane-1", 10)
	if len(entries) != 2 {
		t.Fatalf("query returned %d entries", len(entries))
	}
	if entries[0].Action != "wind-alarm" {
		t.Fatalf("latest entry = %+v", entries[0])
	}
}

func TestRingCapacity(t *testing.T) {
	a := New(3)
	for i := 0; i < 10; i++ {
		a.Record("crane-1", "tick", "x")
	}
	if got := a.Count(); got != 3 {
		t.Fatalf("count = %d, want 3", got)
	}
	if got := a.Capacity(); got != 3 {
		t.Fatalf("capacity = %d", got)
	}
}

func TestSnapshotRestoreAndLatest(t *testing.T) {
	a := New(20)
	a.Record("crane-1", "start", "one")
	a.Record("crane-1", "stop", "two")
	snapshot := a.Snapshot()
	b := New(20)
	b.Restore(snapshot)
	latest := b.Latest("stop")
	if latest == nil || latest.Detail != "two" {
		t.Fatalf("latest = %+v", latest)
	}
}
