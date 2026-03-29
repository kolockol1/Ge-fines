package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Store persists known fine IDs on disk.
type Store struct {
	path string
	mu   sync.Mutex
	ids  map[string]struct{}
}

func New(path string) *Store {
	return &Store{path: path, ids: make(map[string]struct{})}
}

func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			s.ids = make(map[string]struct{})
			return nil
		}
		return err
	}
	var payload struct {
		KnownIDs []string `json:"known_ids"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return fmt.Errorf("state file: %w", err)
	}
	s.ids = make(map[string]struct{}, len(payload.KnownIDs))
	for _, id := range payload.KnownIDs {
		if id != "" {
			s.ids[id] = struct{}{}
		}
	}
	return nil
}

func (s *Store) Has(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.ids[id]
	return ok
}

func (s *Store) Add(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ids[id] = struct{}{}
	return s.persistLocked()
}

func (s *Store) AddMany(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range ids {
		if id != "" {
			s.ids[id] = struct{}{}
		}
	}
	return s.persistLocked()
}

func (s *Store) persistLocked() error {
	dir := filepath.Dir(s.path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	payload := struct {
		KnownIDs []string `json:"known_ids"`
	}{}
	for id := range s.ids {
		payload.KnownIDs = append(payload.KnownIDs, id)
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
