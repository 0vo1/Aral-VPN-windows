// Package model holds the data types shared by the backend and the UI.
package model

import (
	"crypto/sha1"
	"encoding/hex"
	"strings"
	"time"
)

// Connection modes.
const (
	ModeSystem = "system" // set the Windows system proxy
	ModeTUN    = "tun"    // whole-machine tunnel (needs administrator)
)

// Proxy scopes decide which traffic goes through the tunnel.
const (
	ScopeAll  = "all"  // everything on the machine
	ScopeApps = "apps" // only the programs the user picked
)

// Routing modes, mapped 1:1 to mihomo's `mode`.
const (
	RoutingRule   = "rule"
	RoutingGlobal = "global"
	RoutingDirect = "direct"
)

// SchemaVersion is bumped whenever the persisted state gains fields whose
// defaults cannot be expressed by Go's zero value.
const SchemaVersion = 3

// Node is a single proxy server, either parsed from a share link or taken
// from a Clash/mihomo subscription. Raw keeps the original proxy mapping for
// subscription nodes so provider-specific options survive untouched.
type Node struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	Protocol       string            `json:"protocol"`
	Server         string            `json:"server"`
	Port           int               `json:"port"`
	Link           string            `json:"link,omitempty"`
	Params         map[string]string `json:"params,omitempty"`
	Raw            map[string]any    `json:"raw,omitempty"`
	SubscriptionID string            `json:"subscriptionId,omitempty"`
}

// Subscription is a remote list of nodes.
type Subscription struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	UpdatedAt time.Time `json:"updatedAt"`
	Nodes     []Node    `json:"nodes"`
	Error     string    `json:"error,omitempty"`
	// Public marks the built-in free subscription that ships with the app.
	Public bool `json:"public,omitempty"`
}

// NodeHealth is the last latency measurement for one server.
type NodeHealth struct {
	Delay     int   `json:"delay"` // milliseconds; 0 means it did not answer
	CheckedAt int64 `json:"checkedAt"`
}

// Settings are the user-tunable options.
type Settings struct {
	Language    string `json:"language"`    // fa | en
	ProxyMode   string `json:"proxyMode"`   // system | tun
	RoutingMode string `json:"routingMode"` // rule | global | direct
	MixedPort   int    `json:"mixedPort"`
	AutoConnect bool   `json:"autoConnect"`
	LastNodeID  string `json:"lastNodeId"`
	Theme       string `json:"theme"` // dark | light

	// Startup and background behaviour.
	AutoStart      bool `json:"autoStart"`
	StartMinimized bool `json:"startMinimized"`
	CloseToTray    bool `json:"closeToTray"`
	MinimizeToTray bool `json:"minimizeToTray"`

	// Network protection and smart selection.
	KillSwitch bool `json:"killSwitch"`
	AutoSelect bool `json:"autoSelect"`

	// Per-app proxying. Only the executables listed in ProxyApps use the
	// tunnel; everything else stays on the normal connection.
	ProxyScope string   `json:"proxyScope"` // all | apps
	ProxyApps  []string `json:"proxyApps"`  // executable names, e.g. chrome.exe

	// Windows notifications, one switch per event family.
	NotifyConnect      bool `json:"notifyConnect"`
	NotifyDisconnect   bool `json:"notifyDisconnect"`
	NotifyError        bool `json:"notifyError"`
	NotifySubscription bool `json:"notifySubscription"`
	NotifyUpdate       bool `json:"notifyUpdate"`
}

// PerApp reports whether the tunnel should only carry the selected programs.
func (s Settings) PerApp() bool {
	return s.ProxyScope == ScopeApps && len(s.ProxyApps) > 0
}

// UsesTun reports whether the connection needs the TUN adapter, which is the
// only transport that can tell programs apart.
func (s Settings) UsesTun() bool {
	return s.ProxyMode == ModeTUN || s.PerApp()
}

// CleanProcessNames normalises a list of executables: it drops blanks and
// duplicates, keeps only the file name, and refuses entries that would break
// the generated rule list.
func CleanProcessNames(list []string) []string {
	out := make([]string, 0, len(list))
	seen := make(map[string]bool, len(list))
	for _, raw := range list {
		name := strings.TrimSpace(raw)
		if i := strings.LastIndexAny(name, `\/`); i >= 0 {
			name = name[i+1:]
		}
		if name == "" || len(name) > 96 {
			continue
		}
		if strings.ContainsAny(name, ",\r\n\t|") {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, name)
		if len(out) >= 64 {
			break
		}
	}
	return out
}

// AppInfo is a program the user can route through the tunnel.
type AppInfo struct {
	Name string `json:"name"`
	Path string `json:"path,omitempty"`
}

// Session is one completed connection, kept for the analytics view.
type Session struct {
	ID        string `json:"id"`
	NodeID    string `json:"nodeId"`
	NodeName  string `json:"nodeName"`
	Protocol  string `json:"protocol"`
	Server    string `json:"server"`
	StartedAt int64  `json:"startedAt"`
	EndedAt   int64  `json:"endedAt"`
	Up        int64  `json:"up"`
	Down      int64  `json:"down"`
}

// Usage is an aggregate over a set of sessions.
type Usage struct {
	Up       int64 `json:"up"`
	Down     int64 `json:"down"`
	Sessions int   `json:"sessions"`
}

// Analytics is the payload for the analytics view.
type Analytics struct {
	History []Session `json:"history"`
	Today   Usage     `json:"today"`
	Month   Usage     `json:"month"`
	Total   Usage     `json:"total"`
	Live    *Session  `json:"live,omitempty"`
}

// State is everything that is persisted between runs.
type State struct {
	SchemaVersion int                   `json:"schemaVersion"`
	Settings      Settings              `json:"settings"`
	Subscriptions []Subscription        `json:"subscriptions"`
	ManualNodes   []Node                `json:"manualNodes"`
	ActiveNodeID  string                `json:"activeNodeId"`
	Favorites     []string              `json:"favorites"`
	Health        map[string]NodeHealth `json:"health"`
	Sessions      []Session             `json:"sessions"`
}

// Status is the live connection snapshot pushed to the UI every second.
type Status struct {
	Connected bool   `json:"connected"`
	NodeID    string `json:"nodeId"`
	NodeName  string `json:"nodeName"`
	Protocol  string `json:"protocol"`
	Server    string `json:"server"`
	Port      int    `json:"port"`
	Mode      string `json:"mode"`
	StartedAt int64  `json:"startedAt"`
	Up        int64  `json:"up"`
	Down      int64  `json:"down"`
	UpSpeed   int64  `json:"upSpeed"`
	DownSpeed int64  `json:"downSpeed"`
	CoreReady bool   `json:"coreReady"`
	CorePath  string `json:"corePath"`
	Error     string `json:"error"`

	KillSwitch       bool `json:"killSwitch"` // the user enabled the feature
	KillSwitchArmed  bool `json:"killSwitchArmed"`
	KillSwitchFailed bool `json:"killSwitchFailed"`
	IsAdmin          bool `json:"isAdmin"`

	Scope    string `json:"scope"`    // all | apps
	AppCount int    `json:"appCount"` // programs routed in apps scope
}

// Check is one network diagnostics probe.
type Check struct {
	Key      string `json:"key"`
	OK       bool   `json:"ok"`
	Detail   string `json:"detail"`
	Duration int64  `json:"duration"` // milliseconds
	Skipped  bool   `json:"skipped"`
}

// Diagnostics is the result of a diagnostics run.
type Diagnostics struct {
	GeneratedAt int64   `json:"generatedAt"`
	Checks      []Check `json:"checks"`
	Report      string  `json:"report"`
}

// UpdateInfo is the result of a version check.
type UpdateInfo struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
}

// MakeID builds a stable short identifier from a seed string.
func MakeID(seed string) string {
	sum := sha1.Sum([]byte(seed))
	return hex.EncodeToString(sum[:8])
}
