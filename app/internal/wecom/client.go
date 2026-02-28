package wecom

import "time"

type Client struct {
	CorpID  string
	AgentID string
	Secret  string
}

type SyncResult struct {
	OK       bool   `json:"ok"`
	Reason   string `json:"reason,omitempty"`
	SyncedAt string `json:"syncedAt,omitempty"`
	Stats    struct {
		Users       int `json:"users"`
		Departments int `json:"departments"`
		Chats       int `json:"chats"`
		Files       int `json:"files"`
	} `json:"stats,omitempty"`
}

func (c Client) IsConfigured() bool {
	return c.CorpID != "" && c.AgentID != "" && c.Secret != ""
}

func (c Client) SyncOnce() SyncResult {
	if !c.IsConfigured() {
		return SyncResult{OK: false, Reason: "missing_credentials"}
	}

	res := SyncResult{OK: true, SyncedAt: time.Now().UTC().Format(time.RFC3339)}
	return res
}
