// Package mihomoconf turns a parsed node plus the app settings into a mihomo
// (Clash.Meta) configuration file.
package mihomoconf

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"aralvpn/internal/model"

	"gopkg.in/yaml.v3"
)

// Input describes one engine run.
type Input struct {
	Node           model.Node
	ProxyMode      string
	RoutingMode    string
	Port           int
	ControllerPort int
	Secret         string
	LogLevel       string
	Device         string
	// Processes restricts the tunnel to these executables. When it is set the
	// configuration switches to rule mode with process rules and sends every
	// other program straight out.
	Processes []string
}

// Build renders the YAML configuration for a single selected node.
func Build(in Input) ([]byte, error) {
	proxy, err := ProxyMap(in.Node)
	if err != nil {
		return nil, err
	}
	if in.Port <= 0 || in.Port > 65535 {
		in.Port = 2080
	}
	if in.ControllerPort <= 0 {
		in.ControllerPort = 9091
	}
	if in.LogLevel == "" {
		in.LogLevel = "info"
	}
	if in.Device == "" {
		in.Device = "AralVPN"
	}
	name, _ := proxy["name"].(string)
	processes := model.CleanProcessNames(in.Processes)

	// Process rules only work in rule mode; anything else would proxy the
	// whole machine and defeat the point of picking programs.
	mode := modeOf(in.RoutingMode)
	findProcess := "off"
	if len(processes) > 0 {
		mode = "rule"
		findProcess = "strict"
	}

	cfg := map[string]any{
		"mixed-port":          in.Port,
		"allow-lan":           false,
		"bind-address":        "127.0.0.1",
		"mode":                mode,
		"log-level":           in.LogLevel,
		"ipv6":                false,
		"unified-delay":       true,
		"tcp-concurrent":      true,
		"find-process-mode":   findProcess,
		"external-controller": fmt.Sprintf("127.0.0.1:%d", in.ControllerPort),
		"secret":              in.Secret,
		"profile": map[string]any{
			"store-selected": false,
			"store-fake-ip":  false,
		},
		"dns": map[string]any{
			"enable":                  true,
			"ipv6":                    false,
			"enhanced-mode":           "fake-ip",
			"fake-ip-range":           "198.18.0.1/16",
			"default-nameserver":      []any{"1.1.1.1", "8.8.8.8"},
			"nameserver":              []any{"https://1.1.1.1/dns-query", "https://dns.google/dns-query"},
			"proxy-server-nameserver": []any{"https://1.1.1.1/dns-query"},
		},
		"proxies": []any{proxy},
		"proxy-groups": []any{
			map[string]any{
				"name":    "ARAL",
				"type":    "select",
				"proxies": []any{name},
			},
		},
		"rules": rules(processes),
	}
	if in.ProxyMode == model.ModeTUN {
		cfg["tun"] = map[string]any{
			"enable":                true,
			"stack":                 "gvisor",
			"device":                in.Device,
			"auto-route":            true,
			"auto-detect-interface": true,
			"dns-hijack":            []any{"any:53"},
			"mtu":                   9000,
			"strict-route":          false,
		}
	}
	return yaml.Marshal(cfg)
}

func modeOf(routing string) string {
	switch routing {
	case model.RoutingGlobal:
		return "global"
	case model.RoutingDirect:
		return "direct"
	}
	return "rule"
}

// rules keeps LAN traffic and the local proxy port off the tunnel and sends
// everything else through the selected node. No GeoIP database is needed.
//
// With a process list the order changes: the listed programs go to the tunnel
// first, and the final match sends every other program directly to the
// internet instead of through the node.
func rules(processes []string) []any {
	out := make([]any, 0, len(processes)+10)
	for _, name := range processes {
		out = append(out, "PROCESS-NAME,"+name+",ARAL")
	}
	out = append(out,
		"DOMAIN-SUFFIX,local,DIRECT",
		"IP-CIDR,127.0.0.0/8,DIRECT,no-resolve",
		"IP-CIDR,10.0.0.0/8,DIRECT,no-resolve",
		"IP-CIDR,172.16.0.0/12,DIRECT,no-resolve",
		"IP-CIDR,192.168.0.0/16,DIRECT,no-resolve",
		"IP-CIDR,169.254.0.0/16,DIRECT,no-resolve",
		"IP-CIDR6,fc00::/7,DIRECT,no-resolve",
		"DST-PORT,2080,DIRECT",
	)
	if len(processes) > 0 {
		return append(out, "MATCH,DIRECT")
	}
	return append(out, "MATCH,ARAL")
}

// ProxyMap converts a node into a mihomo proxy mapping.
func ProxyMap(n model.Node) (map[string]any, error) {
	if n.Raw != nil {
		cp := deepCopy(n.Raw).(map[string]any)
		cp["name"] = n.Name
		if _, ok := cp["type"]; !ok {
			return nil, fmt.Errorf("node %q has no protocol type", n.Name)
		}
		return cp, nil
	}
	if n.Server == "" || n.Port <= 0 {
		return nil, fmt.Errorf("node %q is missing its address", n.Name)
	}
	p := n.Params
	if p == nil {
		p = map[string]string{}
	}
	m := map[string]any{
		"name":   n.Name,
		"server": n.Server,
		"port":   n.Port,
		"udp":    true,
	}

	switch n.Protocol {
	case "vless":
		m["type"] = "vless"
		m["uuid"] = p["uuid"]
		security := p["security"]
		if security == "tls" || security == "reality" {
			m["tls"] = true
		}
		if s := p["sni"]; s != "" {
			m["servername"] = s
		}
		if f := p["flow"]; f != "" {
			m["flow"] = f
		}
		if f := p["fp"]; f != "" {
			m["client-fingerprint"] = f
		}
		if a := p["alpn"]; a != "" {
			m["alpn"] = splitList(a)
		}
		if truthy(p["allowInsecure"]) {
			m["skip-cert-verify"] = true
		}
		if security == "reality" {
			m["tls"] = true
			m["reality-opts"] = map[string]any{
				"public-key": p["pbk"],
				"short-id":   p["sid"],
			}
			if _, ok := m["client-fingerprint"]; !ok {
				m["client-fingerprint"] = "chrome"
			}
		}
		applyTransport(m, p["network"], p)

	case "vmess":
		m["type"] = "vmess"
		m["uuid"] = p["uuid"]
		alterID := 0
		if v, err := strconv.Atoi(p["alterId"]); err == nil {
			alterID = v
		}
		m["alterId"] = alterID
		m["cipher"] = def(p["cipher"], "auto")
		if p["security"] == "tls" {
			m["tls"] = true
		}
		if s := p["sni"]; s != "" {
			m["servername"] = s
		}
		if a := p["alpn"]; a != "" {
			m["alpn"] = splitList(a)
		}
		if f := p["fp"]; f != "" {
			m["client-fingerprint"] = f
		}
		applyTransport(m, p["network"], p)

	case "trojan":
		m["type"] = "trojan"
		m["password"] = p["password"]
		if s := p["sni"]; s != "" {
			m["sni"] = s
		}
		if a := p["alpn"]; a != "" {
			m["alpn"] = splitList(a)
		}
		if f := p["fp"]; f != "" {
			m["client-fingerprint"] = f
		}
		if truthy(p["allowInsecure"]) {
			m["skip-cert-verify"] = true
		}
		applyTransport(m, p["network"], p)

	case "ss":
		m["type"] = "ss"
		m["cipher"] = p["cipher"]
		m["password"] = p["password"]
		if plugin := p["plugin"]; plugin != "" {
			m["plugin"] = plugin
			if raw := p["pluginOpts"]; raw != "" {
				var opts map[string]any
				if err := json.Unmarshal([]byte(raw), &opts); err == nil {
					m["plugin-opts"] = opts
				}
			}
		}

	case "hysteria2":
		m["type"] = "hysteria2"
		m["password"] = p["password"]
		if s := p["sni"]; s != "" {
			m["sni"] = s
		}
		if o := p["obfs"]; o != "" {
			m["obfs"] = o
			if op := p["obfsPassword"]; op != "" {
				m["obfs-password"] = op
			}
		}
		if truthy(p["allowInsecure"]) {
			m["skip-cert-verify"] = true
		}
		if up := p["up"]; up != "" {
			m["up"] = mbps(up)
		}
		if down := p["down"]; down != "" {
			m["down"] = mbps(down)
		}

	case "hysteria":
		m["type"] = "hysteria"
		m["auth-str"] = p["auth"]
		m["protocol"] = "udp"
		if s := p["sni"]; s != "" {
			m["sni"] = s
		}
		if o := p["obfs"]; o != "" {
			m["obfs"] = o
			if op := p["obfsPassword"]; op != "" {
				m["obfs-param"] = op
			}
		}
		if a := p["alpn"]; a != "" {
			m["alpn"] = splitList(a)
		}
		if truthy(p["allowInsecure"]) {
			m["skip-cert-verify"] = true
		}
		if up := p["up"]; up != "" {
			m["up"] = mbps(up)
		}
		if down := p["down"]; down != "" {
			m["down"] = mbps(down)
		}

	case "anytls":
		m["type"] = "anytls"
		m["password"] = p["password"]
		if s := p["sni"]; s != "" {
			m["sni"] = s
		}
		if f := p["fp"]; f != "" {
			m["client-fingerprint"] = f
		}
		if truthy(p["allowInsecure"]) {
			m["skip-cert-verify"] = true
		}

	case "socks5":
		m["type"] = "socks5"
		if v := p["username"]; v != "" {
			m["username"] = v
		}
		if v := p["password"]; v != "" {
			m["password"] = v
		}

	case "wireguard":
		m["type"] = "wireguard"
		m["private-key"] = p["privateKey"]
		m["public-key"] = p["publicKey"]
		if v := p["preSharedKey"]; v != "" {
			m["pre-shared-key"] = v
		}
		if v := p["address"]; v != "" {
			m["ip"] = strings.Join(splitList(v), ",")
		}
		mtu := 1420
		if v, err := strconv.Atoi(p["mtu"]); err == nil && v > 0 {
			mtu = v
		}
		m["mtu"] = mtu
		if v := p["reserved"]; v != "" {
			var reserved []int
			for _, part := range splitList(v) {
				if n, err := strconv.Atoi(strings.TrimSpace(part)); err == nil {
					reserved = append(reserved, n)
				}
			}
			if len(reserved) > 0 {
				m["reserved"] = reserved
			}
		}

	case "tuic":
		m["type"] = "tuic"
		m["uuid"] = p["uuid"]
		m["password"] = p["password"]
		if s := p["sni"]; s != "" {
			m["sni"] = s
		}
		m["alpn"] = splitList(def(p["alpn"], "h3"))
		if v := p["congestion"]; v != "" {
			m["congestion-controller"] = v
		}
		if v := p["udpMode"]; v != "" {
			m["udp-relay-mode"] = v
		}
		if truthy(p["allowInsecure"]) {
			m["skip-cert-verify"] = true
		}

	default:
		return nil, fmt.Errorf("unsupported protocol %q", n.Protocol)
	}
	return m, nil
}

func applyTransport(m map[string]any, network string, p map[string]string) {
	switch network {
	case "ws":
		m["network"] = "ws"
		opts := map[string]any{"path": def(p["path"], "/")}
		if h := p["host"]; h != "" {
			opts["headers"] = map[string]any{"Host": h}
		}
		m["ws-opts"] = opts
	case "grpc":
		m["network"] = "grpc"
		m["grpc-opts"] = map[string]any{"grpc-service-name": p["serviceName"]}
	case "h2", "http":
		m["network"] = "h2"
		opts := map[string]any{}
		if v := p["path"]; v != "" {
			opts["path"] = v
		}
		if h := p["host"]; h != "" {
			opts["host"] = splitList(h)
		}
		m["h2-opts"] = opts
	case "httpupgrade":
		m["network"] = "httpupgrade"
		opts := map[string]any{}
		if v := p["path"]; v != "" {
			opts["path"] = v
		}
		if h := p["host"]; h != "" {
			opts["headers"] = map[string]any{"Host": h}
		}
		m["httpupgrade-opts"] = opts
	}
}

func splitList(s string) []string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == '|' || r == ' '
	})
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func mbps(value string) string {
	v := strings.TrimSpace(value)
	if v == "" {
		return ""
	}
	if strings.Contains(strings.ToLower(v), "mbps") || strings.Contains(strings.ToLower(v), "mb") {
		return v
	}
	return v + " Mbps"
}

func def(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func truthy(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func deepCopy(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = deepCopy(val)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[fmt.Sprint(k)] = deepCopy(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = deepCopy(val)
		}
		return out
	}
	return v
}
