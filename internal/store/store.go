// Package store persists the app state in a single JSON file.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"aralvpn/internal/model"
)

// Store is a small mutex-protected JSON document.
type Store struct {
	mu    sync.Mutex
	path  string
	state model.State
}

// Open loads the state file, creating defaults when it is missing or corrupt.
func Open(dir string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, "state.json")}
	s.state = defaultState()
	if raw, err := os.ReadFile(s.path); err == nil {
		var loaded model.State
		if json.Unmarshal(raw, &loaded) == nil {
			s.state = loaded
		}
	}
	normalize(&s.state)
	return s, nil
}

func defaultState() model.State {
	return model.State{
		Settings: model.Settings{
			Language:    "fa",
			ProxyMode:   model.ModeSystem,
			RoutingMode: model.RoutingRule,
			MixedPort:   2080,
			AutoConnect: false,
			Theme:       "dark",
		},
		Subscriptions: []model.Subscription{},
		ManualNodes:   []model.Node{},
	}
}

func normalize(st *model.State) {
	if st.Settings.Language != "en" {
		st.Settings.Language = "fa"
	}
	if st.Settings.ProxyMode != model.ModeTUN {
		st.Settings.ProxyMode = model.ModeSystem
	}
	switch st.Settings.RoutingMode {
	case model.RoutingGlobal, model.RoutingDirect:
	default:
		st.Settings.RoutingMode = model.RoutingRule
	}
	if st.Settings.MixedPort <= 0 || st.Settings.MixedPort > 65535 {
		st.Settings.MixedPort = 2080
	}
	if st.Settings.Theme != "light" {
		st.Settings.Theme = "dark"
	}
	if st.Subscriptions == nil {
		st.Subscriptions = []model.Subscription{}
	}
	if st.ManualNodes == nil {
		st.ManualNodes = []model.Node{}
	}
}

// Snapshot returns a deep copy of the current state.
func (s *Store) Snapshot() model.State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return clone(s.state)
}

// Update mutates the state and writes it to disk.
func (s *Store) Update(fn func(*model.State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := clone(s.state)
	if err := fn(&next); err != nil {
		return err
	}
	normalize(&next)
	s.state = next
	return s.saveLocked()
}

func (s *Store) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func clone(st model.State) model.State {
	raw, err := json.Marshal(st)
	if err != nil {
		return st
	}
	var out model.State
	if json.Unmarshal(raw, &out) != nil {
		return st
	}
	if out.Subscriptions == nil {
		out.Subscriptions = []model.Subscription{}
	}
	if out.ManualNodes == nil {
		out.ManualNodes = []model.Node{}
	}
	return out
}
