package verifycase

import (
	"testing"

	"github.com/myfei57/zxy-77/internal/audit"
	"github.com/myfei57/zxy-77/internal/hoist"
	"github.com/myfei57/zxy-77/internal/limit"
	"github.com/myfei57/zxy-77/internal/slew"
	"github.com/myfei57/zxy-77/internal/store"
	"github.com/myfei57/zxy-77/internal/wind"
	"github.com/myfei57/zxy-77/internal/zone"
)

func TestTcrWindLatchRelease(t *testing.T) {
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	z := zone.New("zone-1", "吊装作业区", nil)
	sl := slew.New("crane-1")
	h := hoist.New("crane-1")
	w := wind.New()
	lim := limit.New()
	a := audit.New(100)
	if err := slew.Start(sl, z, st, a); err != nil {
		t.Fatal(err)
	}
	if err := hoist.Raise(h, a); err != nil {
		t.Fatal(err)
	}
	wind.SetLevel(w, 12)
	wind.LatchLimits(w, lim)
	if !limit.IsLatched(lim) {
		t.Fatal("wind alarm must latch the machine limits")
	}
	if err := wind.Alarm(w, sl, h, a); err != nil {
		t.Fatal(err)
	}
	clearResult, err := wind.Clear(w, lim)
	if err != nil {
		t.Fatal(err)
	}
	if !clearResult.LatchReleased {
		t.Fatal("wind clear must release the limit latch")
	}
	if limit.IsLatched(lim) {
		t.Fatal("the limit latch must release once the wind drops")
	}
	if w.IsActive() {
		t.Fatal("the wind alarm must clear")
	}
}
