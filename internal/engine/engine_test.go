package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestLifecycle exercises the real core binary when ARAL_TEST_CORE points at
// one, covering start, the controller handshake, traffic stats and shutdown.
func TestLifecycle(t *testing.T) {
	bin := os.Getenv("ARAL_TEST_CORE")
	if bin == "" {
		t.Skip("ARAL_TEST_CORE is not set")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "core"), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "core", "mihomo"), data, 0o755); err != nil {
		t.Fatal(err)
	}

	m := New(dir)
	cfg := []byte(fmt.Sprintf("mixed-port: 2081\nlog-level: info\nmode: rule\nexternal-controller: 127.0.0.1:%d\nsecret: %s\nproxies: []\nrules:\n  - MATCH,DIRECT\n", m.ControllerPort(), m.Secret()))
	if err := m.Start(cfg); err != nil {
		t.Fatalf("start: %v", err)
	}
	if !m.Running() {
		t.Fatal("engine should be running")
	}
	if _, _, _, _, err := m.Stats(); err != nil {
		t.Fatalf("stats: %v", err)
	}
	if got := m.Logs(); len(got) == 0 {
		t.Fatal("expected core logs to be captured")
	}
	m.Stop()
	time.Sleep(300 * time.Millisecond)
	if m.Running() {
		t.Fatal("engine should have stopped")
	}
}

func TestStartWithoutCore(t *testing.T) {
	m := New(t.TempDir())
	if err := m.Start([]byte("mixed-port: 2082\n")); err != ErrCoreMissing {
		t.Fatalf("expected ErrCoreMissing, got %v", err)
	}
}
