// Package link parses VPN share links (vless, vmess, trojan, ss, hysteria2,
// hysteria, anytls, socks5, wireguard, tuic) into model.Node values.
package link

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"aralvpn/internal/model"
)

// Parse turns a share link into a node.
func Parse(raw string) (model.Node, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return model.Node{}, errors.New("empty link")
	}
	i := strings.Index(raw, "://")
	if i < 0 {
		return model.Node{}, errors.New("not a share link")
	}
	scheme := strings.ToLower(raw[:i])
	switch scheme {
	case "vless":
		return parseVless(raw)
	case "vmess":
		return parseVmess(raw)
	case "trojan":
		return parseTrojan(raw)
	case "ss":
		return parseShadowsocks(raw)
	case "hysteria2", "hy2":
		return parseHysteria2(raw)
	case "hysteria":
		return parseHysteria(raw)
	case "anytls":
		return parseAnyTLS(raw)
	case "socks", "socks5":
		return parseSocks(raw)
	case "wireguard", "wg":
		return parseWireguard(raw)
	case "tuic":
		return parseTUIC(raw)
	}
	return model.Node{}, fmt.Errorf("unsupported protocol %q", scheme)
}

func parseVless(raw string) (model.Node, error) {
	base, name := splitFragment(raw)
	u, err := url.Parse(base)
	if err != nil {
		return model.Node{}, err
	}
	if u.User == nil || u.User.Username() == "" {
		return model.Node{}, errors.New("vless: missing uuid")
	}
	port, err := portOf(u)
	if err != nil {
		return model.Node{}, err
	}
	q := u.Query()
	p := map[string]string{"uuid": u.User.Username()}
	network := def(q.Get("type"), "tcp")
	security := q.Get("security")
	if security == "" && q.Get("tls") == "tls" {
		security = "tls"
	}
	set(p, "network", network)
	set(p, "security", security)
	set(p, "sni", firstNonEmpty(q.Get("sni"), q.Get("peer"), q.Get("host")))
	set(p, "fp", firstNonEmpty(q.Get("fp"), q.Get("fingerprint")))
	set(p, "flow", q.Get("flow"))
	set(p, "alpn", q.Get("alpn"))
	set(p, "path", q.Get("path"))
	set(p, "host", q.Get("host"))
	set(p, "serviceName", firstNonEmpty(q.Get("serviceName"), q.Get("service-name")))
	if security == "reality" {
		set(p, "pbk", firstNonEmpty(q.Get("pbk"), q.Get("publicKey"), q.Get("public-key")))
		set(p, "sid", firstNonEmpty(q.Get("sid"), q.Get("shortId"), q.Get("short-id")))
	}
	if truthy(q.Get("allowInsecure")) || truthy(q.Get("insecure")) {
		p["allowInsecure"] = "1"
	}
	return finalize(model.Node{
		Name:     name,
		Protocol: "vless",
		Server:   u.Hostname(),
		Port:     port,
		Params:   p,
	}, raw), nil
}

func parseVmess(raw string) (model.Node, error) {
	body := strings.TrimSpace(strings.TrimPrefix(raw, "vmess://"))
	// Some converters append a fragment to vmess links.
	if i := strings.Index(body, "#"); i >= 0 {
		body = body[:i]
	}
	if i := strings.Index(body, "?"); i >= 0 {
		body = body[:i]
	}
	dec, err := decodeB64(body)
	if err != nil {
		return model.Node{}, errors.New("vmess: payload is not valid base64")
	}
	var obj map[string]any
	if err := json.Unmarshal(dec, &obj); err != nil {
		return model.Node{}, fmt.Errorf("vmess: %w", err)
	}
	server := str(obj["add"])
	if server == "" {
		return model.Node{}, errors.New("vmess: missing address")
	}
	port := intOf(obj["port"])
	if port <= 0 {
		return model.Node{}, errors.New("vmess: invalid port")
	}
	p := map[string]string{
		"uuid":    str(obj["id"]),
		"alterId": def(str(obj["aid"]), "0"),
		"cipher":  def(str(obj["scy"]), "auto"),
		"network": def(str(obj["net"]), "tcp"),
		"path":    str(obj["path"]),
		"host":    str(obj["host"]),
		"sni":     firstNonEmpty(str(obj["sni"]), str(obj["peer"])),
		"alpn":    str(obj["alpn"]),
		"fp":      str(obj["fp"]),
	}
	if p["uuid"] == "" {
		return model.Node{}, errors.New("vmess: missing uuid")
	}
	if strings.EqualFold(str(obj["tls"]), "tls") {
		p["security"] = "tls"
	}
	name := str(obj["ps"])
	return finalize(model.Node{
		Name:     name,
		Protocol: "vmess",
		Server:   server,
		Port:     port,
		Params:   p,
	}, raw), nil
}

func parseTrojan(raw string) (model.Node, error) {
	base, name := splitFragment(raw)
	u, err := url.Parse(base)
	if err != nil {
		return model.Node{}, err
	}
	if u.User == nil || u.User.Username() == "" {
		return model.Node{}, errors.New("trojan: missing password")
	}
	port, err := portOf(u)
	if err != nil {
		return model.Node{}, err
	}
	q := u.Query()
	password := u.User.Username()
	if pw, ok := u.User.Password(); ok {
		password = pw
	}
	p := map[string]string{
		"password":    password,
		"network":     def(q.Get("type"), "tcp"),
		"sni":         firstNonEmpty(q.Get("sni"), q.Get("peer"), q.Get("host")),
		"path":        q.Get("path"),
		"host":        q.Get("host"),
		"alpn":        q.Get("alpn"),
		"fp":          firstNonEmpty(q.Get("fp"), q.Get("fingerprint")),
		"serviceName": firstNonEmpty(q.Get("serviceName"), q.Get("service-name")),
	}
	if truthy(q.Get("allowInsecure")) || truthy(q.Get("insecure")) {
		p["allowInsecure"] = "1"
	}
	return finalize(model.Node{
		Name:     name,
		Protocol: "trojan",
		Server:   u.Hostname(),
		Port:     port,
		Params:   p,
	}, raw), nil
}

func parseShadowsocks(raw string) (model.Node, error) {
	base, name := splitFragment(raw)
	body := strings.TrimPrefix(base, "ss://")
	var query url.Values
	if i := strings.Index(body, "?"); i >= 0 {
		if q, err := url.ParseQuery(body[i+1:]); err == nil {
			query = q
		}
		body = body[:i]
	}
	if i := strings.Index(body, "/"); i >= 0 && strings.Contains(body[i:], "?") {
		body = body[:i]
	}

	var cred, hostport string
	if i := strings.LastIndex(body, "@"); i >= 0 {
		cred, hostport = body[:i], body[i+1:]
		if !strings.Contains(cred, ":") {
			dec, err := decodeB64(cred)
			if err != nil {
				return model.Node{}, errors.New("ss: invalid credentials")
			}
			cred = string(dec)
		}
	} else {
		dec, err := decodeB64(body)
		if err != nil {
			return model.Node{}, errors.New("ss: invalid link")
		}
		full := string(dec)
		i := strings.LastIndex(full, "@")
		if i < 0 {
			return model.Node{}, errors.New("ss: invalid link")
		}
		cred, hostport = full[:i], full[i+1:]
	}

	credParts := strings.SplitN(cred, ":", 2)
	if len(credParts) != 2 {
		return model.Node{}, errors.New("ss: invalid credentials")
	}
	method := strings.TrimSpace(credParts[0])
	password, err := url.QueryUnescape(credParts[1])
	if err != nil {
		password = credParts[1]
	}
	server, port, err := splitHostPort(hostport)
	if err != nil {
		return model.Node{}, err
	}
	if method == "" {
		return model.Node{}, errors.New("ss: missing cipher")
	}
	p := map[string]string{"cipher": method, "password": password}
	if query != nil {
		if spec := query.Get("plugin"); spec != "" {
			plugin, opts, err := ssPlugin(spec)
			if err != nil {
				return model.Node{}, err
			}
			p["plugin"] = plugin
			if len(opts) > 0 {
				if b, err := json.Marshal(opts); err == nil {
					p["pluginOpts"] = string(b)
				}
			}
		}
	}
	return finalize(model.Node{
		Name:     name,
		Protocol: "ss",
		Server:   server,
		Port:     port,
		Params:   p,
	}, raw), nil
}

// ssPlugin maps SIP003 plugin strings onto mihomo's ss plugin options.
func ssPlugin(spec string) (string, map[string]any, error) {
	parts := strings.Split(spec, ";")
	name := strings.ToLower(strings.TrimSpace(parts[0]))
	opts := map[string]any{}
	var flags []string
	kv := map[string]string{}
	for _, part := range parts[1:] {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if i := strings.Index(part, "="); i >= 0 {
			kv[strings.ToLower(strings.TrimSpace(part[:i]))] = strings.TrimSpace(part[i+1:])
		} else {
			flags = append(flags, strings.ToLower(part))
		}
	}
	has := func(f string) bool {
		for _, x := range flags {
			if x == f {
				return true
			}
		}
		return false
	}
	switch name {
	case "v2ray-plugin":
		opts["mode"] = "websocket"
		if has("tls") {
			opts["tls"] = true
		}
		if h := kv["host"]; h != "" {
			opts["host"] = h
		}
		if p := kv["path"]; p != "" {
			opts["path"] = p
		}
		if has("mux") {
			opts["mux"] = true
		}
		return "v2ray-plugin", opts, nil
	case "obfs-local", "simple-obfs", "obfs":
		mode := "http"
		if strings.EqualFold(kv["obfs"], "tls") || has("obfs=tls") {
			mode = "tls"
		}
		opts["mode"] = mode
		if h := firstNonEmpty(kv["obfs-host"], kv["host"]); h != "" {
			opts["host"] = h
		}
		return "obfs", opts, nil
	case "shadow-tls":
		opts["host"] = kv["host"]
		opts["password"] = kv["password"]
		version := 3
		if v := kv["version"]; v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				version = n
			}
		}
		opts["version"] = version
		return "shadow-tls", opts, nil
	}
	return "", nil, fmt.Errorf("ss: unsupported plugin %q", name)
}

func parseHysteria2(raw string) (model.Node, error) {
	base, name := splitFragment(raw)
	base = strings.Replace(base, "hy2://", "hysteria2://", 1)
	u, err := url.Parse(base)
	if err != nil {
		return model.Node{}, err
	}
	port, err := portOf(u)
	if err != nil {
		return model.Node{}, err
	}
	q := u.Query()
	password := userPassword(u)
	if password == "" {
		password = q.Get("auth")
	}
	if password == "" {
		return model.Node{}, errors.New("hysteria2: missing password")
	}
	p := map[string]string{
		"password":     password,
		"sni":          firstNonEmpty(q.Get("sni"), q.Get("peer")),
		"obfs":         q.Get("obfs"),
		"obfsPassword": firstNonEmpty(q.Get("obfs-password"), q.Get("obfs_password")),
		"up":           firstNonEmpty(q.Get("up"), q.Get("upmbps")),
		"down":         firstNonEmpty(q.Get("down"), q.Get("downmbps")),
	}
	if truthy(q.Get("insecure")) || truthy(q.Get("allowInsecure")) || truthy(q.Get("allow_insecure")) {
		p["allowInsecure"] = "1"
	}
	return finalize(model.Node{
		Name:     name,
		Protocol: "hysteria2",
		Server:   u.Hostname(),
		Port:     port,
		Params:   p,
	}, raw), nil
}

func parseHysteria(raw string) (model.Node, error) {
	base, name := splitFragment(raw)
	u, err := url.Parse(base)
	if err != nil {
		return model.Node{}, err
	}
	port, err := portOf(u)
	if err != nil {
		return model.Node{}, err
	}
	q := u.Query()
	p := map[string]string{
		"auth":         firstNonEmpty(q.Get("auth"), q.Get("auth-str"), userPassword(u)),
		"sni":          firstNonEmpty(q.Get("peer"), q.Get("sni")),
		"obfs":         q.Get("obfs"),
		"obfsPassword": firstNonEmpty(q.Get("obfsParam"), q.Get("obfs-param")),
		"up":           firstNonEmpty(q.Get("upmbps"), q.Get("up")),
		"down":         firstNonEmpty(q.Get("downmbps"), q.Get("down")),
		"alpn":         q.Get("alpn"),
	}
	if truthy(q.Get("insecure")) || truthy(q.Get("allowInsecure")) {
		p["allowInsecure"] = "1"
	}
	if p["auth"] == "" {
		return model.Node{}, errors.New("hysteria: missing auth")
	}
	return finalize(model.Node{
		Name:     name,
		Protocol: "hysteria",
		Server:   u.Hostname(),
		Port:     port,
		Params:   p,
	}, raw), nil
}

func parseAnyTLS(raw string) (model.Node, error) {
	base, name := splitFragment(raw)
	u, err := url.Parse(base)
	if err != nil {
		return model.Node{}, err
	}
	port, err := portOf(u)
	if err != nil {
		return model.Node{}, err
	}
	q := u.Query()
	password := userPassword(u)
	if password == "" {
		return model.Node{}, errors.New("anytls: missing password")
	}
	p := map[string]string{
		"password": password,
		"sni":      firstNonEmpty(q.Get("sni"), q.Get("peer")),
		"fp":       firstNonEmpty(q.Get("fp"), q.Get("fingerprint")),
	}
	if truthy(q.Get("insecure")) || truthy(q.Get("allowInsecure")) {
		p["allowInsecure"] = "1"
	}
	return finalize(model.Node{
		Name:     name,
		Protocol: "anytls",
		Server:   u.Hostname(),
		Port:     port,
		Params:   p,
	}, raw), nil
}

func parseSocks(raw string) (model.Node, error) {
	base, name := splitFragment(raw)
	u, err := url.Parse(base)
	if err != nil {
		return model.Node{}, err
	}
	port, err := portOf(u)
	if err != nil {
		return model.Node{}, err
	}
	p := map[string]string{}
	if u.User != nil {
		user := u.User.Username()
		if !strings.Contains(user, ":") {
			if dec, err := decodeB64(user); err == nil && strings.Contains(string(dec), ":") {
				parts := strings.SplitN(string(dec), ":", 2)
				p["username"], p["password"] = parts[0], parts[1]
			} else {
				p["username"] = user
			}
		} else {
			parts := strings.SplitN(user, ":", 2)
			p["username"], p["password"] = parts[0], parts[1]
		}
		if pw, ok := u.User.Password(); ok {
			p["password"] = pw
		}
	}
	return finalize(model.Node{
		Name:     name,
		Protocol: "socks5",
		Server:   u.Hostname(),
		Port:     port,
		Params:   p,
	}, raw), nil
}

func parseWireguard(raw string) (model.Node, error) {
	base, name := splitFragment(raw)
	u, err := url.Parse(base)
	if err != nil {
		return model.Node{}, err
	}
	port, err := portOf(u)
	if err != nil {
		return model.Node{}, err
	}
	q := u.Query()
	p := map[string]string{
		"address":      firstNonEmpty(q.Get("address"), q.Get("ip"), q.Get("addr")),
		"publicKey":    firstNonEmpty(q.Get("publickey"), q.Get("public-key"), q.Get("peer"), q.Get("pbk")),
		"preSharedKey": firstNonEmpty(q.Get("presharedkey"), q.Get("pre-shared-key"), q.Get("psk")),
		"mtu":          q.Get("mtu"),
		"reserved":     q.Get("reserved"),
	}
	if u.User != nil {
		p["privateKey"] = u.User.Username()
		if pw, ok := u.User.Password(); ok {
			if p["publicKey"] == "" {
				p["publicKey"] = pw
			} else {
				p["preSharedKey"] = pw
			}
		}
	}
	if p["privateKey"] == "" || p["publicKey"] == "" {
		return model.Node{}, errors.New("wireguard: private and public keys are required")
	}
	return finalize(model.Node{
		Name:     name,
		Protocol: "wireguard",
		Server:   u.Hostname(),
		Port:     port,
		Params:   p,
	}, raw), nil
}

func parseTUIC(raw string) (model.Node, error) {
	base, name := splitFragment(raw)
	u, err := url.Parse(base)
	if err != nil {
		return model.Node{}, err
	}
	port, err := portOf(u)
	if err != nil {
		return model.Node{}, err
	}
	q := u.Query()
	p := map[string]string{
		"sni":        firstNonEmpty(q.Get("sni"), q.Get("peer")),
		"alpn":       def(q.Get("alpn"), "h3"),
		"congestion": firstNonEmpty(q.Get("congestion_control"), q.Get("congestion-controller")),
		"udpMode":    firstNonEmpty(q.Get("udp_relay_mode"), q.Get("udp-relay-mode")),
	}
	if u.User != nil {
		p["uuid"] = u.User.Username()
		if pw, ok := u.User.Password(); ok {
			p["password"] = pw
		}
	}
	if p["uuid"] == "" {
		return model.Node{}, errors.New("tuic: missing uuid")
	}
	if truthy(q.Get("allow_insecure")) || truthy(q.Get("insecure")) || truthy(q.Get("allowInsecure")) {
		p["allowInsecure"] = "1"
	}
	return finalize(model.Node{
		Name:     name,
		Protocol: "tuic",
		Server:   u.Hostname(),
		Port:     port,
		Params:   p,
	}, raw), nil
}

func finalize(n model.Node, raw string) model.Node {
	n.Link = raw
	n.Name = sanitizeName(n.Name)
	if n.Name == "" {
		n.Name = n.Protocol + " · " + n.Server
	}
	n.ID = model.MakeID(raw)
	return n
}

func sanitizeName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	name = strings.Trim(name, "-_ |")
	runes := []rune(name)
	if len(runes) > 80 {
		name = string(runes[:80])
	}
	return name
}

func splitFragment(raw string) (string, string) {
	if i := strings.Index(raw, "#"); i >= 0 {
		body := raw[:i]
		name, err := url.QueryUnescape(raw[i+1:])
		if err != nil {
			name = raw[i+1:]
		}
		return body, strings.TrimSpace(name)
	}
	return raw, ""
}

func portOf(u *url.URL) (int, error) {
	ps := u.Port()
	if ps == "" {
		return 0, errors.New("missing port")
	}
	p, err := strconv.Atoi(ps)
	if err != nil || p <= 0 || p > 65535 {
		return 0, errors.New("invalid port")
	}
	return p, nil
}

func splitHostPort(s string) (string, int, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") {
		if i := strings.LastIndex(s, "]:"); i >= 0 {
			port, err := strconv.Atoi(s[i+2:])
			if err != nil || port <= 0 {
				return "", 0, errors.New("invalid port")
			}
			return s[1:i], port, nil
		}
		return "", 0, errors.New("missing port")
	}
	i := strings.LastIndex(s, ":")
	if i < 0 {
		return "", 0, errors.New("missing port")
	}
	port, err := strconv.Atoi(s[i+1:])
	if err != nil || port <= 0 || port > 65535 {
		return "", 0, errors.New("invalid port")
	}
	return s[:i], port, nil
}

func userPassword(u *url.URL) string {
	if u.User == nil {
		return ""
	}
	if pw, ok := u.User.Password(); ok {
		return pw
	}
	return u.User.Username()
}

func decodeB64(s string) ([]byte, error) {
	t := strings.TrimSpace(s)
	t = strings.NewReplacer("\n", "", "\r", "", " ", "+").Replace(t)
	encodings := []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	}
	for _, enc := range encodings {
		if b, err := enc.DecodeString(t); err == nil {
			return b, nil
		}
	}
	// Tolerate missing padding.
	if pad := len(t) % 4; pad != 0 {
		t += strings.Repeat("=", 4-pad)
		if b, err := base64.StdEncoding.DecodeString(t); err == nil {
			return b, nil
		}
	}
	return nil, errors.New("invalid base64")
}

func set(m map[string]string, k, v string) {
	v = strings.TrimSpace(v)
	if v != "" {
		m[k] = v
	}
}

func truthy(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func def(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func str(v any) string {
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case json.Number:
		return t.String()
	case bool:
		if t {
			return "true"
		}
		return "false"
	case nil:
		return ""
	}
	return fmt.Sprint(v)
}

func intOf(v any) int {
	n, _ := strconv.Atoi(str(v))
	return n
}
