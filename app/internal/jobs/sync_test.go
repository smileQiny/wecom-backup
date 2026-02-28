package jobs

import (
	"path/filepath"
	"testing"
	"time"

	"wecom-backup-service/internal/state"
	"wecom-backup-service/internal/wecom"
)

func TestRunWritesMissingCredentialsState(t *testing.T) {
	tmp := t.TempDir()
	store := state.NewStore(filepath.Join(tmp, "sync-state.json"))
	job := SyncJob{Client: wecom.Client{}, Store: store}

	res := job.Run()
	if res.OK {
		t.Fatalf("expected sync failure, got %+v", res)
	}

	st := store.Read()
	if st.LastResult != "missing_credentials" {
		t.Fatalf("expected LastResult=missing_credentials, got %+v", st)
	}
	if _, err := time.Parse(time.RFC3339, st.LastSyncAt); err != nil {
		t.Fatalf("expected RFC3339 LastSyncAt, got %+v", st)
	}
}

func TestRunWritesOKState(t *testing.T) {
	tmp := t.TempDir()
	store := state.NewStore(filepath.Join(tmp, "sync-state.json"))
	job := SyncJob{Client: wecom.Client{CorpID: "ww", AgentID: "1", Secret: "s"}, Store: store}

	res := job.Run()
	if !res.OK {
		t.Fatalf("expected sync success, got %+v", res)
	}

	st := store.Read()
	if st.LastResult != "ok" {
		t.Fatalf("expected LastResult=ok, got %+v", st)
	}
}
