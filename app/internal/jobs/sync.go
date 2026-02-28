package jobs

import (
	"time"

	"wecom-backup-service/internal/state"
	"wecom-backup-service/internal/wecom"
)

type SyncJob struct {
	Client wecom.Client
	Store  *state.Store
}

func (j SyncJob) Run() wecom.SyncResult {
	res := j.Client.SyncOnce()
	result := "ok"
	if !res.OK {
		if res.Reason != "" {
			result = res.Reason
		} else {
			result = "failed"
		}
	}

	j.Store.Write(state.SyncState{
		LastSyncAt: time.Now().UTC().Format(time.RFC3339),
		LastResult: result,
	})

	return res
}
