package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"wecom-backup-service/internal/config"
	"wecom-backup-service/internal/jobs"
	"wecom-backup-service/internal/state"
	"wecom-backup-service/internal/wecom"
)

type Server struct {
	cfg    config.Config
	store  *state.Store
	client wecom.Client
	sync   jobs.SyncJob
	mux    *http.ServeMux
}

func New(cfg config.Config, store *state.Store, client wecom.Client, syncJob jobs.SyncJob) *Server {
	s := &Server{
		cfg:    cfg,
		store:  store,
		client: client,
		sync:   syncJob,
		mux:    http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("/healthz", s.handleHealth)
	s.mux.HandleFunc("/api/v1/system/info", s.handleSystemInfo)
	s.mux.HandleFunc("/api/v1/sync/trigger", s.handleSyncTrigger)
	s.mux.HandleFunc("/api/v1/wecom/callback", s.handleCallback)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"service":    "wecom-backup",
		"configured": s.client.IsConfigured(),
		"time":       time.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) handleSystemInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"name":                "wecom-backup",
		"version":             "0.1.0",
		"stage":               "framework",
		"env":                 s.cfg.AppEnv,
		"dataDir":             s.cfg.DataDir,
		"syncIntervalMinutes": s.cfg.SyncIntervalMinutes,
		"retentionDays":       s.cfg.RetentionDays,
		"enableFileBackup":    s.cfg.EnableFileBackup,
		"state":               s.store.Read(),
	})
}

func (s *Server) handleSyncTrigger(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}

	res := s.sync.Run()
	if res.OK {
		writeJSON(w, http.StatusOK, res)
		return
	}
	writeJSON(w, http.StatusBadRequest, res)
}

func (s *Server) handleCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMethodNotAllowed(w)
		return
	}

	body, _ := io.ReadAll(io.LimitReader(r.Body, 2*1024*1024))
	_ = r.Body.Close()

	// Placeholder: signature validation and decrypt logic should be added here.
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"received": true,
		"bodySize": len(body),
	})
}

func writeMethodNotAllowed(w http.ResponseWriter) {
	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	b, err := json.Marshal(payload)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"json_marshal_failed"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	w.WriteHeader(status)
	_, _ = w.Write(b)
}
