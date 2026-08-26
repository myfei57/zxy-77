package store

import "testing"

func TestFileRoundTrip(t *testing.T) {
	st, err := NewFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Save("zone/z1", []byte("payload")); err != nil {
		t.Fatal(err)
	}
	value, err := st.Load("zone/z1")
	if err != nil {
		t.Fatal(err)
	}
	if string(value) != "payload" {
		t.Fatalf("value = %q", value)
	}
	if _, err := st.Load("missing"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestFileDeleteAndKeys(t *testing.T) {
	st, err := NewFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_ = st.Save("a", []byte("1"))
	_ = st.Save("b/c", []byte("2"))
	keys, err := st.Keys()
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Fatalf("keys = %v", keys)
	}
	if err := st.Delete("a"); err != nil {
		t.Fatal(err)
	}
	keys, _ = st.Keys()
	if len(keys) != 1 || keys[0] != "b/c" {
		t.Fatalf("keys after delete = %v", keys)
	}
}

func TestFileSnapshotRestore(t *testing.T) {
	st, err := NewFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_ = st.Save("one", []byte("1"))
	_ = st.Save("two", []byte("2"))
	snapshot, err := st.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := EncodeSnapshot(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeSnapshot(encoded)
	if err != nil {
		t.Fatal(err)
	}
	other, err := NewFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Restore(decoded); err != nil {
		t.Fatal(err)
	}
	value, err := other.Load("two")
	if err != nil {
		t.Fatal(err)
	}
	if string(value) != "2" {
		t.Fatalf("restored value = %q", value)
	}
}
