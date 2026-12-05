package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"aralvpn/internal/model"
)

// A state file written by version 1.1 must keep every user value and gain the
// new defaults, without losing subscriptions, servers or settings.
func TestOpenMigratesWithoutLosingData(t *testing.T) {
	dir := t.TempDir()
	legacy := `{
  "settings": {
    "language": "en",
    "proxyMode": "tun",
    "routingMode": "global",
    "mixedPort": 7890,
    "autoConnect": true,
    "lastNodeId": "abc",
    "theme": "light"
  },
  "subscriptions": [
    {"id": "s1", "name": "Mine", "url": "https://example.com/sub", "updatedAt": "2026-01-01T00:00:00Z",
     "nodes": [{"id": "abc", "name": "Node", "protocol": "vless", "server": "example.com", "port": 443}]}
  ],
  "manualNodes": [{"id": "m1", "name": "Manual", "protocol": "trojan", "server": "m.example", "port": 8443}],
  "activeNodeId": "abc"
}`
	path := filepath.Join(dir, "state.json")
	if err := os.WriteFile(path, []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := s.Snapshot()

	if got.Settings.Language != "en" || got.Settings.MixedPort != 7890 || got.Settings.LastNodeID != "abc" {
		t.Fatalf("legacy settings changed: %+v", got.Settings)
	}
	if got.Settings.Theme != "light" || got.Settings.ProxyMode != model.ModeTUN {
		t.Fatalf("legacy appearance or mode changed: %+v", got.Settings)
	}
	if !got.Settings.CloseToTray || !got.Settings.NotifyConnect {
		t.Fatalf("new defaults were not applied: %+v", got.Settings)
	}
	if len(got.Subscriptions) != 1 || len(got.Subscriptions[0].Nodes) != 1 {
		t.Fatalf("subscriptions lost: %+v", got.Subscriptions)
	}
	if len(got.ManualNodes) != 1 {
		t.Fatalf("manual nodes lost: %+v", got.ManualNodes)
	}
	if got.SchemaVersion != model.SchemaVersion {
		t.Fatalf("schema was not upgraded: %d", got.SchemaVersion)
	}
	if got.Health == nil || got.Sessions == nil || got.Favorites == nil {
		t.Fatal("new collections must be initialised")
	}
}

func TestPerAppScopeRoundTrips(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Update(func(st *model.State) error {
		st.Settings.ProxyScope = model.ScopeApps
		st.Settings.ProxyApps = []string{"chrome.exe", " C:\\Apps\\Telegram.exe ", "chrome.exe", ""}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := reopened.Snapshot().Settings
	if got.ProxyScope != model.ScopeApps {
		t.Fatalf("scope lost: %+v", got)
	}
	if len(got.ProxyApps) != 2 || got.ProxyApps[0] != "chrome.exe" || got.ProxyApps[1] != "Telegram.exe" {
		t.Fatalf("app list was not normalised: %+v", got.ProxyApps)
	}
	if !got.PerApp() {
		t.Fatal("per-app helper disagrees with the stored state")
	}
}

// An empty app list cannot route anything, so the app must fall back to the
// whole system instead of silently proxying nothing.
func TestEmptyAppListFallsBackToWholeSystem(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	if err := s.Update(func(st *model.State) error {
		st.Settings.ProxyScope = model.ScopeApps
		st.Settings.ProxyApps = []string{"  "}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got := s.Snapshot().Settings; got.ProxyScope != model.ScopeAll || got.PerApp() {
		t.Fatalf("scope did not fall back: %+v", got)
	}
}

func TestSessionsSurviveReload(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	session := model.Session{ID: "1", NodeName: "Node", StartedAt: time.Now().Unix(), EndedAt: time.Now().Unix() + 60, Up: 10, Down: 20}
	if err := s.Update(func(st *model.State) error {
		st.Sessions = append(st.Sessions, session)
		st.Favorites = append(st.Favorites, "node")
		st.Health["node"] = model.NodeHealth{Delay: 42, CheckedAt: time.Now().Unix()}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := reopened.Snapshot()
	if len(got.Sessions) != 1 || got.Sessions[0].ID != "1" {
		t.Fatalf("session lost: %+v", got.Sessions)
	}
	if len(got.Favorites) != 1 || got.Health["node"].Delay != 42 {
		t.Fatalf("favourites or health lost: %+v %+v", got.Favorites, got.Health)
	}
}

func TestOldHealthEntriesArePruned(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(dir)
	_ = s.Update(func(st *model.State) error {
		st.Health["old"] = model.NodeHealth{Delay: 90, CheckedAt: time.Now().Add(-60 * 24 * time.Hour).Unix()}
		st.Health["fresh"] = model.NodeHealth{Delay: 10, CheckedAt: time.Now().Unix()}
		return nil
	})
	got := s.Snapshot()
	if _, ok := got.Health["old"]; ok {
		t.Fatal("stale health entry was kept")
	}
	if _, ok := got.Health["fresh"]; !ok {
		t.Fatal("fresh health entry was pruned")
	}
}
