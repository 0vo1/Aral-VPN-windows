package mihomoconf

import (
	"strings"
	"testing"

	"aralvpn/internal/model"

	"gopkg.in/yaml.v3"
)

func sampleNode() model.Node {
	return model.Node{
		ID:       "abc",
		Name:     "Test Node",
		Protocol: "vless",
		Server:   "example.com",
		Port:     443,
		Params: map[string]string{
			"uuid":     "11111111-2222-3333-4444-555555555555",
			"network":  "ws",
			"security": "tls",
			"sni":      "example.com",
			"path":     "/ws",
			"host":     "example.com",
		},
	}
}

func build(t *testing.T, input Input) map[string]any {
	t.Helper()
	raw, err := Build(input)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("yaml: %v", err)
	}
	return doc
}

func TestBuildSystemProxy(t *testing.T) {
	doc := build(t, Input{
		Node:           sampleNode(),
		ProxyMode:      model.ModeSystem,
		RoutingMode:    model.RoutingRule,
		Port:           2080,
		ControllerPort: 9091,
		Secret:         "s3cret",
	})
	if doc["mixed-port"] != 2080 || doc["mode"] != "rule" {
		t.Fatalf("unexpected core settings: %+v", doc)
	}
	if doc["find-process-mode"] != "off" {
		t.Fatalf("process matching must stay off for the whole system: %v", doc["find-process-mode"])
	}
	if doc["external-controller"] != "127.0.0.1:9091" || doc["secret"] != "s3cret" {
		t.Fatalf("controller settings wrong: %+v", doc)
	}
	if _, ok := doc["tun"]; ok {
		t.Fatalf("tun must stay off in system proxy mode")
	}
	proxies, _ := doc["proxies"].([]any)
	if len(proxies) != 1 {
		t.Fatalf("expected one proxy, got %d", len(proxies))
	}
	groups, _ := doc["proxy-groups"].([]any)
	if len(groups) != 1 {
		t.Fatalf("expected one proxy group")
	}
	group := groups[0].(map[string]any)
	if group["name"] != "ARAL" {
		t.Fatalf("group name: %+v", group)
	}
	rules, _ := doc["rules"].([]any)
	if len(rules) == 0 || !strings.HasSuffix(rules[len(rules)-1].(string), "MATCH,ARAL") {
		t.Fatalf("final rule must route through the tunnel: %+v", rules)
	}
}

func TestBuildTUNAndGlobal(t *testing.T) {
	doc := build(t, Input{
		Node:        sampleNode(),
		ProxyMode:   model.ModeTUN,
		RoutingMode: model.RoutingGlobal,
		Port:        7890,
	})
	tun, ok := doc["tun"].(map[string]any)
	if !ok {
		t.Fatalf("tun block missing")
	}
	if tun["enable"] != true || tun["stack"] != "gvisor" {
		t.Fatalf("tun block wrong: %+v", tun)
	}
	if doc["mode"] != "global" {
		t.Fatalf("mode: %v", doc["mode"])
	}
}

func TestBuildPerApp(t *testing.T) {
	doc := build(t, Input{
		Node:        sampleNode(),
		ProxyMode:   model.ModeTUN,
		RoutingMode: model.RoutingGlobal,
		Processes:   []string{"chrome.exe", " C:\\Apps\\Telegram.exe "},
	})
	if doc["mode"] != "rule" {
		t.Fatalf("per-app mode must always use rule routing: %v", doc["mode"])
	}
	if doc["find-process-mode"] != "strict" {
		t.Fatalf("process matching was not enabled: %v", doc["find-process-mode"])
	}
	if _, ok := doc["tun"].(map[string]any); !ok {
		t.Fatal("per-app mode needs the tunnel")
	}
	rules, _ := doc["rules"].([]any)
	if len(rules) < 3 {
		t.Fatalf("unexpected rules: %+v", rules)
	}
	if rules[0] != "PROCESS-NAME,chrome.exe,ARAL" || rules[1] != "PROCESS-NAME,Telegram.exe,ARAL" {
		t.Fatalf("selected programs must be routed first: %+v", rules)
	}
	if last := rules[len(rules)-1]; last != "MATCH,DIRECT" {
		t.Fatalf("everything else must stay off the tunnel: %v", last)
	}
}

func TestBuildDirectMode(t *testing.T) {
	doc := build(t, Input{Node: sampleNode(), RoutingMode: model.RoutingDirect})
	if doc["mode"] != "direct" {
		t.Fatalf("mode: %v", doc["mode"])
	}
}

func TestProxyMapClashRaw(t *testing.T) {
	node := model.Node{
		Name: "From YAML",
		Raw: map[string]any{
			"name":     "provider-name",
			"type":     "trojan",
			"server":   "provider.example",
			"port":     443,
			"password": "pw",
			"network":  "ws",
			"ws-opts":  map[string]any{"path": "/x"},
		},
	}
	proxy, err := ProxyMap(node)
	if err != nil {
		t.Fatalf("proxy map: %v", err)
	}
	if proxy["name"] != "From YAML" {
		t.Fatalf("name not overridden: %+v", proxy)
	}
	if proxy["ws-opts"] == nil {
		t.Fatalf("provider options lost")
	}
	// The original mapping must not be mutated.
	if node.Raw["name"] != "provider-name" {
		t.Fatalf("source mapping was mutated")
	}
}
