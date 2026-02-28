package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"wecom-backup-service/internal/config"
	"wecom-backup-service/internal/jobs"
	"wecom-backup-service/internal/state"
	"wecom-backup-service/internal/wecom"
)

func newTestServer(t *testing.T, client wecom.Client) (*Server, *state.Store) {
	t.Helper()
	tmp := t.TempDir()
	store := state.NewStore(filepath.Join(tmp, "sync-state.json"))
	cfg := config.Config{
		AppEnv:              "test",
		Port:                18080,
		DataDir:             tmp,
		SyncIntervalMinutes: 5,
		RetentionDays:       365,
		EnableFileBackup:    true,
	}
	syncJob := jobs.SyncJob{Client: client, Store: store}
	return New(cfg, store, client, syncJob), store
}

func decodeMap(t *testing.T, rr *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode response failed: %v, body=%s", err, rr.Body.String())
	}
	return m
}

func TestHealthz(t *testing.T) {
	s, _ := newTestServer(t, wecom.Client{})
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)

	s.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	m := decodeMap(t, rr)
	if m["ok"] != true {
		t.Fatalf("expected ok=true, got %v", m)
	}
}

func TestHealthzMethodNotAllowed(t *testing.T) {
	s, _ := newTestServer(t, wecom.Client{})
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)

	s.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rr.Code)
	}
}

func TestSyncTriggerBadRequestWhenMissingCredentials(t *testing.T) {
	s, _ := newTestServer(t, wecom.Client{})
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sync/trigger", nil)

	s.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rr.Code, rr.Body.String())
	}
	m := decodeMap(t, rr)
	if m["reason"] != "missing_credentials" {
		t.Fatalf("expected reason=missing_credentials, got %v", m)
	}
}

func TestSyncTriggerOKWhenConfigured(t *testing.T) {
	s, store := newTestServer(t, wecom.Client{CorpID: "ww", AgentID: "1", Secret: "s"})
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sync/trigger", nil)

	s.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
	st := store.Read()
	if st.LastResult != "ok" {
		t.Fatalf("expected state LastResult=ok, got %+v", st)
	}
}

func TestCallbackBodySize(t *testing.T) {
	s, _ := newTestServer(t, wecom.Client{})
	payload := []byte(`{"hello":"world"}`)
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wecom/callback", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")

	s.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
	m := decodeMap(t, rr)
	if int(m["bodySize"].(float64)) != len(payload) {
		t.Fatalf("expected bodySize=%d, got %v", len(payload), m["bodySize"])
	}
}

func TestSystemInfoContainsState(t *testing.T) {
	s, _ := newTestServer(t, wecom.Client{CorpID: "ww", AgentID: "1", Secret: "s"})

	// Trigger sync first to populate state.
	rr1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/sync/trigger", nil)
	s.Handler().ServeHTTP(rr1, req1)

	rr2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/system/info", nil)
	s.Handler().ServeHTTP(rr2, req2)

	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rr2.Code, rr2.Body.String())
	}
	m := decodeMap(t, rr2)
	if m["name"] != "wecom-backup" {
		t.Fatalf("unexpected name field: %v", m)
	}
	stateMap, ok := m["state"].(map[string]any)
	if !ok {
		t.Fatalf("expected state object, got %T (%v)", m["state"], m["state"])
	}
	if stateMap["lastResult"] != "ok" {
		t.Fatalf("expected state.lastResult=ok, got %v", stateMap)
	}
}
