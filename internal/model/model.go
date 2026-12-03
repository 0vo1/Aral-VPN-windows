// Package model holds the data types shared by the backend and the UI.
package model

import (
	"crypto/sha1"
	"encoding/hex"
	"time"
)

// Connection modes.
const (
	ModeSystem = "system" // set the Windows system proxy
	ModeTUN    = "tun"    // whole-machine tunnel (needs administrator)
)

// Routing modes, mapped 1:1 to mihomo's `mode`.
const (
	RoutingRule   = "rule"
	RoutingGlobal = "global"
	RoutingDirect = "direct"
)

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

// Settings are the user-tunable options.
type Settings struct {
	Language     string `json:"language"`    // fa | en
	ProxyMode    string `json:"proxyMode"`   // system | tun
	RoutingMode  string `json:"routingMode"` // rule | global | direct
	MixedPort    int    `json:"mixedPort"`
	AutoConnect  bool   `json:"autoConnect"`
	LastNodeID   string `json:"lastNodeId"`
	Theme        string `json:"theme"`        // dark | light
	WidgetHidden bool   `json:"widgetHidden"` // hide the floating desktop widget
}

// State is everything that is persisted between runs.
type State struct {
	Settings      Settings       `json:"settings"`
	Subscriptions []Subscription `json:"subscriptions"`
	ManualNodes   []Node         `json:"manualNodes"`
	ActiveNodeID  string         `json:"activeNodeId"`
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
}

// MakeID builds a stable short identifier from a seed string.
func MakeID(seed string) string {
	sum := sha1.Sum([]byte(seed))
	return hex.EncodeToString(sum[:8])
}
