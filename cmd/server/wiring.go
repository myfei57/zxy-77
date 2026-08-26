package main

import (
	"log"
	"path/filepath"

	"github.com/myfei57/zxy-77/internal/audit"
	"github.com/myfei57/zxy-77/internal/cluster"
	"github.com/myfei57/zxy-77/internal/console"
	"github.com/myfei57/zxy-77/internal/crane"
	"github.com/myfei57/zxy-77/internal/hoist"
	"github.com/myfei57/zxy-77/internal/limit"
	"github.com/myfei57/zxy-77/internal/ns"
	"github.com/myfei57/zxy-77/internal/slew"
	"github.com/myfei57/zxy-77/internal/store"
	"github.com/myfei57/zxy-77/internal/trolley"
	"github.com/myfei57/zxy-77/internal/wind"
	"github.com/myfei57/zxy-77/internal/zone"
)

func buildApp(dataDir string, webRoot string) *console.Console {
	st, err := store.NewFile(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	snapshotPath := filepath.Join(dataDir, "snapshot.json")
	restoreBoot(st, snapshotPath)
	cl := cluster.New(defaultPositions())
	z := zone.New("zone-1", "吊装作业区", defaultBoundary())
	_ = zone.Restore(z, st)
	_ = cl.RestoreBaseline(st)
	sl := slew.New("crane-1")
	tr := trolley.New("crane-1")
	h := hoist.New("crane-1")
	w := wind.New()
	lim := limit.New()
	a := audit.New(1000)
	restoreAudit(st, a)
	fb := slew.NewFeedback("crane-1")
	_ = slew.RestoreFeedback(fb, st)
	c := crane.New("crane-1")
	cranes := map[string]*crane.Crane{"crane-1": c}
	cs := console.New(st, cl, z, sl, tr, h, w, lim, a, cranes, fb, webRoot)
	a.Record("system", "boot", "control service started")
	return cs
}

func defaultPositions() map[string]ns.Point {
	return map[string]ns.Point{
		"crane-1": {X: 0, Y: 0},
		"crane-2": {X: 80, Y: 0},
	}
}

func defaultBoundary() []ns.Point {
	return []ns.Point{
		{X: -10, Y: -10},
		{X: 110, Y: -10},
		{X: 110, Y: 110},
		{X: -10, Y: 110},
	}
}
