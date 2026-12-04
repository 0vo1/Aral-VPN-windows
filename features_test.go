package main

import (
	"strings"
	"testing"

	"aralvpn/internal/model"
)

func TestPickBestPrefersReachableFavourite(t *testing.T) {
	nodes := []model.Node{
		{ID: "fast", Name: "Fast"},
		{ID: "fav", Name: "Favourite"},
		{ID: "dead", Name: "Dead"},
	}
	results := map[string]int{"fast": 20, "fav": 90, "dead": 0}

	best, ok := pickBest(nodes, results, []string{"fav"})
	if !ok || best.ID != "fav" {
		t.Fatalf("expected the favourite, got %q (%v)", best.ID, ok)
	}

	best, ok = pickBest(nodes, results, nil)
	if !ok || best.ID != "fast" {
		t.Fatalf("expected the fastest reachable node, got %q", best.ID)
	}

	best, ok = pickBest(nodes, results, []string{"dead"})
	if !ok || best.ID != "fast" {
		t.Fatalf("an unreachable favourite must be skipped, got %q", best.ID)
	}

	if _, ok := pickBest(nodes, map[string]int{"dead": 0}, nil); ok {
		t.Fatal("no reachable server should report failure")
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.2.0", "1.1.0", 1},
		{"1.1.0", "1.1.0", 0},
		{"1.1.9", "1.2.0", -1},
		{"2", "1.9.9", 1},
		{"1.2.0-beta", "1.1.0", 1},
	}
	for _, test := range cases {
		if got := compareVersions(test.a, test.b); got != test.want {
			t.Fatalf("compareVersions(%q, %q) = %d, want %d", test.a, test.b, got, test.want)
		}
	}
}

func TestMaskHostHidesAddress(t *testing.T) {
	if got := maskHost("node.example.com:443"); got != "node.example.***:443" {
		t.Fatalf("unexpected mask %q", got)
	}
	if got := maskHost("203.0.113.9:8443"); strings.Contains(got, "203.0.113") {
		t.Fatalf("ip address leaked: %q", got)
	}
	if got := maskHost("garbage"); got != "server" {
		t.Fatalf("unexpected fallback %q", got)
	}
}

func TestBuildReportOmitsLinks(t *testing.T) {
	state := model.State{Settings: model.Settings{ProxyMode: model.ModeSystem, RoutingMode: model.RoutingRule, MixedPort: 2080}}
	report := buildReport("1.2.0", state, []model.Check{{Key: "internet", OK: true, Detail: "HTTP 204", Duration: 12}})
	if strings.Contains(report, "vless://") || strings.Contains(report, "http") {
		t.Fatalf("report must not contain links: %s", report)
	}
	if !strings.Contains(report, "[OK] internet") {
		t.Fatalf("report is missing the check line: %s", report)
	}
}
