package link

import (
	"testing"

	"aralvpn/internal/mihomoconf"
)

func TestParseVlessRealityWebSocket(t *testing.T) {
	node, err := Parse("vless://11111111-2222-3333-4444-555555555555@example.com:443?type=ws&security=reality&sni=cdn.example.com&fp=chrome&pbk=PUBKEY&sid=ab12&path=%2Fws&host=cdn.example.com&flow=xtls-rprx-vision#Amsterdam%20Edge")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if node.Protocol != "vless" || node.Server != "example.com" || node.Port != 443 {
		t.Fatalf("unexpected node: %+v", node)
	}
	if node.Name != "Amsterdam Edge" {
		t.Fatalf("fragment not decoded: %q", node.Name)
	}
	proxy, err := mihomoconf.ProxyMap(node)
	if err != nil {
		t.Fatalf("proxy map: %v", err)
	}
	if proxy["type"] != "vless" || proxy["uuid"] != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("bad vless mapping: %+v", proxy)
	}
	if proxy["tls"] != true || proxy["servername"] != "cdn.example.com" {
		t.Fatalf("tls not applied: %+v", proxy)
	}
	reality, ok := proxy["reality-opts"].(map[string]any)
	if !ok || reality["public-key"] != "PUBKEY" || reality["short-id"] != "ab12" {
		t.Fatalf("reality options missing: %+v", proxy["reality-opts"])
	}
	ws, ok := proxy["ws-opts"].(map[string]any)
	if !ok || ws["path"] != "/ws" {
		t.Fatalf("ws options missing: %+v", proxy["ws-opts"])
	}
	headers, _ := ws["headers"].(map[string]any)
	if headers["Host"] != "cdn.example.com" {
		t.Fatalf("ws host header missing: %+v", ws)
	}
	if proxy["flow"] != "xtls-rprx-vision" {
		t.Fatalf("flow missing: %+v", proxy)
	}
}

func TestParseVmess(t *testing.T) {
	// {"v":"2","ps":"Tokyo","add":"tokyo.example.com","port":"443","id":"uuid-1","aid":"0","net":"ws","host":"tokyo.example.com","path":"/ray","tls":"tls","sni":"tokyo.example.com"}
	node, err := Parse("vmess://eyJ2IjoiMiIsInBzIjoiVG9reW8iLCJhZGQiOiJ0b2t5by5leGFtcGxlLmNvbSIsInBvcnQiOiI0NDMiLCJpZCI6InV1aWQtMSIsImFpZCI6IjAiLCJuZXQiOiJ3cyIsImhvc3QiOiJ0b2t5by5leGFtcGxlLmNvbSIsInBhdGgiOiIvcmF5IiwidGxzIjoidGxzIiwic25pIjoidG9reW8uZXhhbXBsZS5jb20ifQ==")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if node.Protocol != "vmess" || node.Name != "Tokyo" || node.Port != 443 {
		t.Fatalf("unexpected node: %+v", node)
	}
	proxy, err := mihomoconf.ProxyMap(node)
	if err != nil {
		t.Fatalf("proxy map: %v", err)
	}
	if proxy["type"] != "vmess" || proxy["uuid"] != "uuid-1" || proxy["tls"] != true {
		t.Fatalf("bad vmess mapping: %+v", proxy)
	}
	if proxy["network"] != "ws" {
		t.Fatalf("network missing: %+v", proxy)
	}
}

func TestParseShadowsocksSIP002(t *testing.T) {
	// base64("aes-256-gcm:secret") = YWVzLTI1Ni1nY206c2VjcmV0
	node, err := Parse("ss://YWVzLTI1Ni1nY206c2VjcmV0@1.2.3.4:8388?plugin=obfs-local%3Bobfs%3Dtls%3Bobfs-host%3Dbing.com#SS%20Node")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if node.Protocol != "ss" || node.Server != "1.2.3.4" || node.Port != 8388 {
		t.Fatalf("unexpected node: %+v", node)
	}
	if node.Params["cipher"] != "aes-256-gcm" || node.Params["password"] != "secret" {
		t.Fatalf("bad credentials: %+v", node.Params)
	}
	proxy, err := mihomoconf.ProxyMap(node)
	if err != nil {
		t.Fatalf("proxy map: %v", err)
	}
	if proxy["plugin"] != "obfs" {
		t.Fatalf("plugin not mapped: %+v", proxy)
	}
	opts, _ := proxy["plugin-opts"].(map[string]any)
	if opts["mode"] != "tls" || opts["host"] != "bing.com" {
		t.Fatalf("plugin options wrong: %+v", opts)
	}
}

func TestParseShadowsocksLegacy(t *testing.T) {
	// base64("chacha20-ietf-poly1305:pass@example.org:443")
	node, err := Parse("ss://Y2hhY2hhMjAtaWV0Zi1wb2x5MTMwNTpwYXNzQGV4YW1wbGUub3JnOjQ0Mw==#Legacy")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if node.Server != "example.org" || node.Port != 443 || node.Params["password"] != "pass" {
		t.Fatalf("unexpected node: %+v", node)
	}
}

func TestParseTrojan(t *testing.T) {
	node, err := Parse("trojan://password@example.net:8443?type=grpc&serviceName=svc&sni=example.net&allowInsecure=1#Trojan%20Node")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if node.Protocol != "trojan" || node.Params["password"] != "password" {
		t.Fatalf("unexpected node: %+v", node)
	}
	proxy, err := mihomoconf.ProxyMap(node)
	if err != nil {
		t.Fatalf("proxy map: %v", err)
	}
	if proxy["network"] != "grpc" || proxy["skip-cert-verify"] != true {
		t.Fatalf("bad trojan mapping: %+v", proxy)
	}
	grpc, _ := proxy["grpc-opts"].(map[string]any)
	if grpc["grpc-service-name"] != "svc" {
		t.Fatalf("grpc service name missing: %+v", grpc)
	}
}

func TestParseHysteria2(t *testing.T) {
	node, err := Parse("hysteria2://letmein@example.com:8443?sni=example.com&insecure=1&obfs=salamander&obfs-password=obfssecret#HY2")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	proxy, err := mihomoconf.ProxyMap(node)
	if err != nil {
		t.Fatalf("proxy map: %v", err)
	}
	if proxy["type"] != "hysteria2" || proxy["password"] != "letmein" {
		t.Fatalf("bad hysteria2 mapping: %+v", proxy)
	}
	if proxy["obfs"] != "salamander" || proxy["obfs-password"] != "obfssecret" {
		t.Fatalf("obfs missing: %+v", proxy)
	}
	if proxy["skip-cert-verify"] != true {
		t.Fatalf("insecure flag lost: %+v", proxy)
	}
}

func TestParseAnyTLS(t *testing.T) {
	node, err := Parse("anytls://secret@example.com:443?sni=example.com&insecure=1#AnyTLS")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	proxy, err := mihomoconf.ProxyMap(node)
	if err != nil {
		t.Fatalf("proxy map: %v", err)
	}
	if proxy["type"] != "anytls" || proxy["password"] != "secret" || proxy["sni"] != "example.com" {
		t.Fatalf("bad anytls mapping: %+v", proxy)
	}
}

func TestParseSocksAndWireguardAndTUIC(t *testing.T) {
	socks, err := Parse("socks5://user:pw@127.0.0.1:1080#Socks")
	if err != nil {
		t.Fatalf("socks parse: %v", err)
	}
	if socks.Params["username"] != "user" || socks.Params["password"] != "pw" {
		t.Fatalf("socks credentials: %+v", socks.Params)
	}

	wg, err := Parse("wireguard://cHJpdmF0ZQ==@wg.example.com:51820?publickey=cHVibGlj&address=10.0.0.2/32&mtu=1280&reserved=1,2,3#WG")
	if err != nil {
		t.Fatalf("wireguard parse: %v", err)
	}
	wgProxy, err := mihomoconf.ProxyMap(wg)
	if err != nil {
		t.Fatalf("wireguard map: %v", err)
	}
	if wgProxy["private-key"] != "cHJpdmF0ZQ==" || wgProxy["public-key"] != "cHVibGlj" {
		t.Fatalf("wireguard keys: %+v", wgProxy)
	}
	if wgProxy["mtu"] != 1280 {
		t.Fatalf("wireguard mtu: %+v", wgProxy)
	}
	if wgProxy["ip"] != "10.0.0.2/32" {
		t.Fatalf("wireguard address: %+v", wgProxy["ip"])
	}

	tuic, err := Parse("tuic://uuid-1:pw@example.com:443?sni=example.com&alpn=h3&congestion_control=bbr#TUIC")
	if err != nil {
		t.Fatalf("tuic parse: %v", err)
	}
	tuicProxy, err := mihomoconf.ProxyMap(tuic)
	if err != nil {
		t.Fatalf("tuic map: %v", err)
	}
	if tuicProxy["type"] != "tuic" || tuicProxy["uuid"] != "uuid-1" || tuicProxy["congestion-controller"] != "bbr" {
		t.Fatalf("bad tuic mapping: %+v", tuicProxy)
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	for _, raw := range []string{"", "not a link", "http://example.com", "vless://example.com:443", "ss://@@@"} {
		if _, err := Parse(raw); err == nil {
			t.Fatalf("expected an error for %q", raw)
		}
	}
}
