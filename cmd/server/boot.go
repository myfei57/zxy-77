package main

import (
	"encoding/json"
	"os"

	"github.com/myfei57/zxy-77/internal/audit"
	"github.com/myfei57/zxy-77/internal/store"
)

func restoreBoot(st store.Store, snapshotPath string) {
	payload, err := os.ReadFile(snapshotPath)
	if err != nil {
		return
	}
	data, err := store.DecodeSnapshot(payload)
	if err != nil {
		return
	}
	_ = st.Restore(data)
}

func saveBoot(st store.Store, snapshotPath string) {
	data, err := st.Snapshot()
	if err != nil {
		return
	}
	payload, err := store.EncodeSnapshot(data)
	if err != nil {
		return
	}
	_ = os.WriteFile(snapshotPath, payload, 0o644)
}

func restoreAudit(st store.Store, a *audit.Audit) {
	payload, err := st.Load("audit/entries")
	if err != nil {
		return
	}
	var entries []audit.Entry
	if err := json.Unmarshal(payload, &entries); err != nil {
		return
	}
	a.Restore(entries)
}

func flushAudit(st store.Store, a *audit.Audit) {
	payload, err := json.Marshal(a.Snapshot())
	if err != nil {
		return
	}
	_ = st.Save("audit/entries", payload)
}
