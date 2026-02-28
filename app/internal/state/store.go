package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type SyncState struct {
	LastSyncAt string `json:"lastSyncAt"`
	LastResult string `json:"lastResult"`
}

type Store struct {
	mu   sync.Mutex
	file string
}

func NewStore(file string) *Store {
	return &Store{file: file}
}

func (s *Store) Read() SyncState {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.file), 0o755); err != nil {
		return SyncState{}
	}

	b, err := os.ReadFile(s.file)
	if err != nil {
		return SyncState{}
	}

	var st SyncState
	if err := json.Unmarshal(b, &st); err != nil {
		return SyncState{LastResult: "corrupted_state"}
	}
	return st
}

func (s *Store) Write(next SyncState) SyncState {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.file), 0o755); err != nil {
		return next
	}

	b, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return next
	}

	_ = os.WriteFile(s.file, b, 0o644)
	return next
}
