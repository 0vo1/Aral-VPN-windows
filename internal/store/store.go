// Package store persists the app state in a single JSON file.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"aralvpn/internal/model"
)

// How much history is kept. Old entries are pruned on every save so the file
// stays small on long-lived installs.
const (
	maxSessions   = 500
	maxSessionAge = 180 * 24 * time.Hour
	maxHealthAge  = 30 * 24 * time.Hour
)

// Store is a small mutex-protected JSON document.
type Store struct {
	mu    sync.Mutex
	path  string
	state model.State
}

// Open loads the state file, creating defaults when it is missing or corrupt.
// Older files are migrated in place; unknown fields are preserved by the
// typed decode being a superset of the previous schema.
func Open(dir string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, "state.json")}
	s.state = defaultState()
	if raw, err := os.ReadFile(s.path); err == nil {
		var loaded model.State
		if json.Unmarshal(raw, &loaded) == nil {
			s.state = loaded
			migrate(&s.state)
		}
	}
	normalize(&s.state)
	return s, nil
}

func defaultState() model.State {
	return model.State{
		SchemaVersion: model.SchemaVersion,
		Settings: model.Settings{
			Language:           "fa",
			ProxyMode:          model.ModeSystem,
			RoutingMode:        model.RoutingRule,
			MixedPort:          2080,
			AutoConnect:        false,
			Theme:              "dark",
			CloseToTray:        true,
			ProxyScope:         model.ScopeAll,
			ProxyApps:          []string{},
			NotifyConnect:      true,
			NotifyDisconnect:   false,
			NotifyError:        true,
			NotifySubscription: true,
			NotifyUpdate:       true,
		},
		Subscriptions: []model.Subscription{},
		ManualNodes:   []model.Node{},
		Favorites:     []string{},
		Health:        map[string]model.NodeHealth{},
		Sessions:      []model.Session{},
	}
}

// migrate fills in the defaults introduced after schema version 1 without
// touching any value the user already set.
func migrate(st *model.State) {
	if st.SchemaVersion < 2 {
		st.Settings.CloseToTray = true
		st.Settings.NotifyConnect = true
		st.Settings.NotifyError = true
		st.Settings.NotifySubscription = true
		st.Settings.NotifyUpdate = true
	}
	if st.SchemaVersion < 3 {
		// Per-app proxying arrived in this version; existing installs keep
		// routing the whole machine, exactly as before the update.
		st.Settings.ProxyScope = model.ScopeAll
		if st.Settings.ProxyApps == nil {
			st.Settings.ProxyApps = []string{}
		}
	}
	if st.SchemaVersion < model.SchemaVersion {
		st.SchemaVersion = model.SchemaVersion
	}
}

func normalize(st *model.State) {
	if st.SchemaVersion == 0 {
		st.SchemaVersion = model.SchemaVersion
	}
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
	if st.Settings.ProxyScope != model.ScopeApps {
		st.Settings.ProxyScope = model.ScopeAll
	}
	st.Settings.ProxyApps = model.CleanProcessNames(st.Settings.ProxyApps)
	if st.Settings.ProxyApps == nil {
		st.Settings.ProxyApps = []string{}
	}
	if len(st.Settings.ProxyApps) == 0 {
		// Nothing to route per program, so the whole machine is proxied.
		st.Settings.ProxyScope = model.ScopeAll
	}
	if st.Subscriptions == nil {
		st.Subscriptions = []model.Subscription{}
	}
	if st.ManualNodes == nil {
		st.ManualNodes = []model.Node{}
	}
	if st.Favorites == nil {
		st.Favorites = []string{}
	}
	if st.Health == nil {
		st.Health = map[string]model.NodeHealth{}
	}
	if st.Sessions == nil {
		st.Sessions = []model.Session{}
	}
	prune(st)
}

// prune drops stale health entries and old sessions.
func prune(st *model.State) {
	now := time.Now()
	cutoff := now.Add(-maxHealthAge).Unix()
	for id, health := range st.Health {
		if health.CheckedAt < cutoff {
			delete(st.Health, id)
		}
	}
	if len(st.Sessions) > maxSessions {
		st.Sessions = st.Sessions[len(st.Sessions)-maxSessions:]
	}
	sessionCutoff := now.Add(-maxSessionAge).Unix()
	if len(st.Sessions) > 0 && st.Sessions[0].StartedAt < sessionCutoff {
		kept := st.Sessions[:0]
		for _, session := range st.Sessions {
			if session.StartedAt >= sessionCutoff {
				kept = append(kept, session)
			}
		}
		st.Sessions = kept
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
	if out.Favorites == nil {
		out.Favorites = []string{}
	}
	if out.Health == nil {
		out.Health = map[string]model.NodeHealth{}
	}
	if out.Settings.ProxyApps == nil {
		out.Settings.ProxyApps = []string{}
	}
	if out.Sessions == nil {
		out.Sessions = []model.Session{}
	}
	return out
}

// SortSessions orders history newest first.
func SortSessions(list []model.Session) {
	sort.Slice(list, func(i, j int) bool { return list[i].StartedAt < list[j].StartedAt })
}
