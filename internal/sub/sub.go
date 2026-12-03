// Package sub fetches and parses subscription lists: plain share-link lists,
// base64 encoded lists, and Clash/mihomo YAML provider files.
package sub

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"aralvpn/internal/link"
	"aralvpn/internal/model"

	"gopkg.in/yaml.v3"
)

// Fetcher downloads subscriptions.
type Fetcher struct {
	client *http.Client
}

// New returns a fetcher with sane timeouts.
func New() *Fetcher {
	return &Fetcher{
		client: &http.Client{
			Timeout: 40 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 6 {
					return errors.New("too many redirects")
				}
				return nil
			},
		},
	}
}

// Fetch downloads the raw subscription body.
func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "clash-verge/v2.0.0 AralVPN/1.0")
	req.Header.Set("Accept", "*/*")
	resp, err := f.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("subscription returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// Parse extracts nodes from a subscription body.
func Parse(content string) ([]model.Node, error) {
	text := strings.TrimSpace(strings.TrimPrefix(content, "\ufeff"))
	if text == "" {
		return nil, errors.New("subscription is empty")
	}
	lowered := strings.ToLower(text)
	if strings.HasPrefix(lowered, "<!doctype") || strings.HasPrefix(lowered, "<html") {
		return nil, errors.New("subscription returned a web page, not a node list")
	}
	if looksLikeYAML(lowered) {
		if nodes, err := parseClashYAML(text); err == nil && len(nodes) > 0 {
			return nodes, nil
		}
	}
	if !strings.Contains(text, "://") {
		if dec, err := decodeAny(text); err == nil {
			text = string(dec)
			if looksLikeYAML(strings.ToLower(text)) {
				if nodes, err := parseClashYAML(text); err == nil && len(nodes) > 0 {
					return nodes, nil
				}
			}
		}
	}

	var nodes []model.Node
	var firstErr string
	for _, line := range splitLines(text) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		node, err := link.Parse(line)
		if err != nil {
			if firstErr == "" && strings.Contains(line, "://") {
				firstErr = err.Error()
			}
			continue
		}
		nodes = append(nodes, node)
	}
	if len(nodes) == 0 {
		if firstErr != "" {
			return nil, fmt.Errorf("no usable nodes (%s)", firstErr)
		}
		return nil, errors.New("subscription contains no nodes")
	}
	return nodes, nil
}

func looksLikeYAML(lowered string) bool {
	return strings.Contains(lowered, "proxies:") ||
		strings.Contains(lowered, "proxy-groups:") ||
		strings.Contains(lowered, "mixed-port:")
}

func parseClashYAML(text string) ([]model.Node, error) {
	var doc struct {
		Proxies []map[string]any `yaml:"proxies"`
	}
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil {
		return nil, err
	}
	nodes := make([]model.Node, 0, len(doc.Proxies))
	for _, entry := range doc.Proxies {
		name := toString(entry["name"])
		kind := strings.ToLower(toString(entry["type"]))
		server := toString(entry["server"])
		port := toInt(entry["port"])
		if kind == "" || server == "" || port <= 0 {
			continue
		}
		nodes = append(nodes, model.Node{
			ID:       model.MakeID(name + "|" + server + "|" + fmt.Sprint(port)),
			Name:     name,
			Protocol: kind,
			Server:   server,
			Port:     port,
			Raw:      entry,
		})
	}
	if len(nodes) == 0 {
		return nil, errors.New("clash subscription has no proxies")
	}
	return nodes, nil
}

func decodeAny(s string) ([]byte, error) {
	t := strings.NewReplacer("\n", "", "\r", "", " ", "+").Replace(strings.TrimSpace(s))
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	} {
		if b, err := enc.DecodeString(t); err == nil {
			return b, nil
		}
	}
	if pad := len(t) % 4; pad != 0 {
		if b, err := base64.StdEncoding.DecodeString(t + strings.Repeat("=", 4-pad)); err == nil {
			return b, nil
		}
	}
	return nil, errors.New("not base64")
}

func splitLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.Split(text, "\n")
}

func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case nil:
		return ""
	}
	return fmt.Sprint(v)
}

func toInt(v any) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		var n int
		fmt.Sscanf(t, "%d", &n)
		return n
	}
	return 0
}
