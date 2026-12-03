package sub

import (
	"encoding/base64"
	"testing"
)

func TestParseLinkList(t *testing.T) {
	body := "vless://11111111-2222-3333-4444-555555555555@a.example:443?type=tcp&security=tls#One\n" +
		"trojan://pw@b.example:443#Two\n" +
		"# a comment\n"
	nodes, err := Parse(body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(nodes))
	}
}

func TestParseBase64List(t *testing.T) {
	plain := "vless://11111111-2222-3333-4444-555555555555@a.example:443?type=tcp&security=tls#One\n" +
		"hysteria2://pw@b.example:8443?sni=b.example#Two\n"
	encoded := base64.StdEncoding.EncodeToString([]byte(plain))
	nodes, err := Parse(encoded)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(nodes) != 2 || nodes[1].Protocol != "hysteria2" {
		t.Fatalf("unexpected nodes: %+v", nodes)
	}
}

func TestParseClashYAML(t *testing.T) {
	body := `mixed-port: 7890
proxies:
  - name: "Clash One"
    type: trojan
    server: c.example
    port: 443
    password: secret
    udp: true
  - name: "Clash Two"
    type: ss
    server: d.example
    port: 8388
    cipher: aes-128-gcm
    password: pw
proxy-groups:
  - name: PROXY
    type: select
    proxies: ["Clash One"]
`
	nodes, err := Parse(body)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(nodes))
	}
	if nodes[0].Name != "Clash One" || nodes[0].Protocol != "trojan" || nodes[0].Raw == nil {
		t.Fatalf("unexpected node: %+v", nodes[0])
	}
}

func TestParseRejectsHTML(t *testing.T) {
	if _, err := Parse("<html><body>denied</body></html>"); err == nil {
		t.Fatal("expected an error for an HTML page")
	}
}
