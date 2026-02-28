package wecom

import (
	"testing"
	"time"
)

func TestIsConfigured(t *testing.T) {
	if (Client{}).IsConfigured() {
		t.Fatal("expected empty client as not configured")
	}
	if !(Client{CorpID: "ww", AgentID: "1", Secret: "x"}).IsConfigured() {
		t.Fatal("expected client with credentials as configured")
	}
}

func TestSyncOnceMissingCredentials(t *testing.T) {
	res := (Client{}).SyncOnce()
	if res.OK {
		t.Fatalf("expected sync failure without credentials, got %+v", res)
	}
	if res.Reason != "missing_credentials" {
		t.Fatalf("expected reason=missing_credentials, got %+v", res)
	}
}

func TestSyncOnceSuccess(t *testing.T) {
	res := (Client{CorpID: "ww", AgentID: "1", Secret: "x"}).SyncOnce()
	if !res.OK {
		t.Fatalf("expected sync success, got %+v", res)
	}
	if _, err := time.Parse(time.RFC3339, res.SyncedAt); err != nil {
		t.Fatalf("expected RFC3339 SyncedAt, got %q", res.SyncedAt)
	}
}
