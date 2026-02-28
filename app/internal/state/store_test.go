package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadMissingReturnsEmpty(t *testing.T) {
	tmp := t.TempDir()
	file := filepath.Join(tmp, "state", "sync-state.json")

	st := NewStore(file).Read()
	if st.LastSyncAt != "" || st.LastResult != "" {
		t.Fatalf("expected empty state, got %+v", st)
	}
}

func TestWriteAndRead(t *testing.T) {
	tmp := t.TempDir()
	file := filepath.Join(tmp, "state", "sync-state.json")
	s := NewStore(file)

	want := SyncState{LastSyncAt: "2026-02-27T00:00:00Z", LastResult: "ok"}
	s.Write(want)
	got := s.Read()

	if got != want {
		t.Fatalf("state mismatch: want %+v, got %+v", want, got)
	}
}

func TestReadCorruptedReturnsFlag(t *testing.T) {
	tmp := t.TempDir()
	file := filepath.Join(tmp, "state", "sync-state.json")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("{bad-json"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := NewStore(file).Read()
	if got.LastResult != "corrupted_state" {
		t.Fatalf("expected LastResult=corrupted_state, got %+v", got)
	}
}
