package main

import (
	"log"
	"net/http"
	"path/filepath"
	"strconv"

	"wecom-backup-service/internal/config"
	"wecom-backup-service/internal/httpapi"
	"wecom-backup-service/internal/jobs"
	"wecom-backup-service/internal/state"
	"wecom-backup-service/internal/wecom"
)

func main() {
	cfg := config.Load()
	store := state.NewStore(filepath.Join(cfg.DataDir, "state", "sync-state.json"))
	client := wecom.Client{
		CorpID:  cfg.CorpID,
		AgentID: cfg.AgentID,
		Secret:  cfg.Secret,
	}
	syncJob := jobs.SyncJob{Client: client, Store: store}

	s := httpapi.New(cfg, store, client, syncJob)
	addr := ":" + strconv.Itoa(cfg.Port)

	log.Printf("wecom-backup listening on %d", cfg.Port)
	if err := http.ListenAndServe(addr, s.Handler()); err != nil {
		log.Fatal(err)
	}
}
