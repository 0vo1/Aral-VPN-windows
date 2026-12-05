package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"aralvpn/internal/engine"
	"aralvpn/internal/link"
	"aralvpn/internal/mihomoconf"
	"aralvpn/internal/model"
	"aralvpn/internal/platform"
	"aralvpn/internal/store"
	"aralvpn/internal/sub"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const appVersion = "1.3.0"

// The built-in free subscription that ships with the app.
const (
	publicSubID   = "aral-free"
	publicSubName = "Aral Free"
	publicSubURL  = "https://raw.githubusercontent.com/Aral-Dev/Aral-config-free/main/Free%20Config"
)

// App is the Wails-bound backend.
type App struct {
	ctx context.Context
	dir string

	store   *store.Store
	engine  *engine.Manager
	fetcher *sub.Fetcher

	connMu sync.Mutex // serialises connect/disconnect/settings changes

	mu        sync.Mutex // guards the fields below
	active    *model.Node
	startedAt time.Time
	lastErr   string
	session   *model.Session
	sessionUp int64
	sessionDn int64
	killArmed bool
	killFail  bool
	quitting  bool

	tray       *platform.Tray
	tooltip    string
	notifyMu   sync.Mutex
	lastNotify map[string]time.Time
}

// NewApp creates the backend; everything else happens in startup.
func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = "."
	}
	a.dir = filepath.Join(base, "Aral VPN")
	if err := os.MkdirAll(a.dir, 0o755); err != nil {
		runtime.LogErrorf(ctx, "creating the data folder failed: %v", err)
	}

	st, err := store.Open(a.dir)
	if err != nil {
		runtime.LogErrorf(ctx, "loading the settings failed: %v", err)
		if fallback, ferr := store.Open(os.TempDir()); ferr == nil {
			st = fallback
		}
	}
	a.store = st
	a.engine = engine.New(filepath.Join(a.dir, "engine"))
	a.fetcher = sub.New()
	a.lastNotify = map[string]time.Time{}

	// A crash or a forced quit can leave the firewall kill switch armed. Clear
	// it before anything else so the user is never left without internet.
	if platform.RecoverKillSwitch(a.dir) {
		runtime.LogErrorf(ctx, "kill switch rules from a previous session were cleared")
	}

	a.ensurePublicSubscription()
	a.startTray()

	go a.statusLoop()

	snapshot := a.store.Snapshot()
	if snapshot.Settings.StartMinimized {
		go func() {
			time.Sleep(400 * time.Millisecond)
			// Never hide the window when the tray is unavailable: the app would
			// become unreachable.
			if a.ctx != nil && a.tray != nil {
				runtime.WindowHide(a.ctx)
			}
		}()
	}
	if snapshot.Settings.AutoConnect && snapshot.Settings.LastNodeID != "" {
		nodeID := snapshot.Settings.LastNodeID
		go func() {
			time.Sleep(1500 * time.Millisecond)
			if err := a.Connect(nodeID); err != nil {
				runtime.LogErrorf(a.ctx, "auto connect failed: %v", err)
			}
		}()
	}
}

func (a *App) shutdown(ctx context.Context) {
	a.connMu.Lock()
	defer a.connMu.Unlock()
	a.stopTray()
	if a.engine != nil {
		a.engine.Stop()
	}
	a.disarmKillSwitch()
	a.finalizeSession()
	_ = platform.RestoreSystemProxy(a.dir)
}

func (a *App) statusLoop() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for range ticker.C {
		if a.ctx == nil || a.store == nil {
			continue
		}
		a.emitStatus()
	}
}

func (a *App) emitStatus() {
	if a.ctx == nil {
		return
	}
	status := a.refreshStatus()
	runtime.EventsEmit(a.ctx, "status", status)
	a.updateTray(status)
}

// GetState returns the persisted settings, subscriptions and manual servers.
func (a *App) GetState() model.State {
	if a.store == nil {
		return model.State{}
	}
	return a.store.Snapshot()
}

// GetStatus returns the current connection state.
func (a *App) GetStatus() model.Status {
	return a.refreshStatus()
}

func (a *App) refreshStatus() model.Status {
	st := a.store.Snapshot()
	corePath, coreReady := a.engine.CorePath()
	status := model.Status{
		Mode:      st.Settings.ProxyMode,
		CoreReady: coreReady,
		CorePath:  corePath,
		Scope:     st.Settings.ProxyScope,
		AppCount:  len(st.Settings.ProxyApps),
	}

	a.mu.Lock()
	active := a.active
	startedAt := a.startedAt
	lastErr := a.lastErr
	a.mu.Unlock()

	running := a.engine.Running()
	switch {
	case active != nil && running:
		status.Connected = true
		status.NodeID = active.ID
		status.NodeName = active.Name
		status.Protocol = active.Protocol
		status.Server = active.Server
		status.Port = active.Port
		status.StartedAt = startedAt.Unix()
		if up, down, upSpeed, downSpeed, err := a.engine.Stats(); err == nil {
			status.Up = up
			status.Down = down
			status.UpSpeed = upSpeed
			status.DownSpeed = downSpeed
			a.recordUsage(up, down)
		}
	case active != nil && !running:
		a.mu.Lock()
		lost := a.active
		a.active = nil
		a.startedAt = time.Time{}
		a.mu.Unlock()
		_ = platform.RestoreSystemProxy(a.dir)
		a.disarmKillSwitch()
		a.finalizeSession()
		_ = a.store.Update(func(s *model.State) error {
			s.ActiveNodeID = ""
			return nil
		})
		status.Error = "connection lost"
		status.KillSwitch = st.Settings.KillSwitch
		status.IsAdmin = platform.IsAdmin()
		a.notifyUnexpectedDrop(lost)
		return status
	}
	if status.Error == "" {
		status.Error = lastErr
	}
	// The kill switch never arms in per-app mode, so the interface must not
	// claim it is protecting anything there.
	status.KillSwitch = st.Settings.KillSwitch && !st.Settings.PerApp()
	status.IsAdmin = platform.IsAdmin()
	a.mu.Lock()
	status.KillSwitchArmed = a.killArmed
	status.KillSwitchFailed = a.killFail
	a.mu.Unlock()
	return status
}

// Connect starts the tunnel through the given server.
func (a *App) Connect(nodeID string) error {
	a.connMu.Lock()
	defer a.connMu.Unlock()

	// Switching servers while connected ends the previous session cleanly so
	// its traffic is not lost or counted twice.
	a.captureUsage()
	a.finalizeSession()

	st := a.store.Snapshot()
	node, err := findNode(st, nodeID)
	if err != nil {
		return err
	}
	if st.Settings.UsesTun() && !platform.IsAdmin() {
		return errors.New("TUN mode needs administrator privileges — run Aral VPN as administrator or switch to system proxy")
	}
	cfg, err := a.buildConfig(st.Settings, *node)
	if err != nil {
		return err
	}
	if err := a.engine.Start(cfg); err != nil {
		a.setLastErr(err.Error())
		_ = platform.RestoreSystemProxy(a.dir)
		a.emitStatus()
		return err
	}
	if !st.Settings.UsesTun() {
		if err := platform.SetSystemProxy(fmt.Sprintf("127.0.0.1:%d", st.Settings.MixedPort), a.dir); err != nil {
			a.engine.Stop()
			a.setLastErr("system proxy: " + err.Error())
			return fmt.Errorf("setting the system proxy failed: %w", err)
		}
	} else {
		_ = platform.RestoreSystemProxy(a.dir)
	}

	now := time.Now()
	a.mu.Lock()
	a.active = node
	a.startedAt = now
	a.lastErr = ""
	a.session = &model.Session{
		ID:        strconv.FormatInt(now.UnixNano(), 10),
		NodeID:    node.ID,
		NodeName:  node.Name,
		Protocol:  node.Protocol,
		Server:    node.Server,
		StartedAt: now.Unix(),
	}
	a.sessionUp, a.sessionDn = 0, 0
	a.mu.Unlock()

	_ = a.store.Update(func(s *model.State) error {
		s.ActiveNodeID = node.ID
		s.Settings.LastNodeID = node.ID
		return nil
	})
	a.armKillSwitch(st.Settings)
	a.emitStatus()
	a.notifyConnected(node)
	return nil
}

// Disconnect stops the tunnel and restores the previous system proxy.
func (a *App) Disconnect() error {
	a.connMu.Lock()
	defer a.connMu.Unlock()
	a.disconnectLocked()
	return nil
}

func (a *App) disconnectLocked() {
	a.captureUsage()
	a.engine.Stop()
	_ = platform.RestoreSystemProxy(a.dir)
	a.disarmKillSwitch()
	a.mu.Lock()
	a.active = nil
	a.startedAt = time.Time{}
	a.lastErr = ""
	a.mu.Unlock()
	a.finalizeSession()
	_ = a.store.Update(func(s *model.State) error {
		s.ActiveNodeID = ""
		return nil
	})
	a.emitStatus()
}

func (a *App) setLastErr(msg string) {
	a.mu.Lock()
	a.lastErr = msg
	a.mu.Unlock()
}

// AddSubscription fetches a subscription and stores its servers.
func (a *App) AddSubscription(name, rawURL string) error {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return errors.New("subscription link is required")
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("subscription link must start with http:// or https://")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	content, err := a.fetcher.Fetch(ctx, rawURL)
	if err != nil {
		return fmt.Errorf("could not download the subscription: %w", err)
	}
	nodes, err := sub.Parse(content)
	if err != nil {
		return err
	}
	id := model.MakeID(rawURL)
	for i := range nodes {
		nodes[i].SubscriptionID = id
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = u.Hostname()
	}
	err = a.store.Update(func(s *model.State) error {
		for i := range s.Subscriptions {
			if s.Subscriptions[i].ID == id {
				s.Subscriptions[i].Name = name
				s.Subscriptions[i].Nodes = nodes
				s.Subscriptions[i].UpdatedAt = time.Now()
				s.Subscriptions[i].Error = ""
				return nil
			}
		}
		s.Subscriptions = append(s.Subscriptions, model.Subscription{
			ID:        id,
			Name:      name,
			URL:       rawURL,
			UpdatedAt: time.Now(),
			Nodes:     nodes,
		})
		return nil
	})
	if err != nil {
		return err
	}
	a.emitStatus()
	return nil
}

// RemoveSubscription deletes a subscription and stops it if it was in use.
func (a *App) RemoveSubscription(id string) error {
	a.mu.Lock()
	active := a.active
	a.mu.Unlock()

	removedActive := false
	err := a.store.Update(func(s *model.State) error {
		kept := make([]model.Subscription, 0, len(s.Subscriptions))
		for _, item := range s.Subscriptions {
			if item.ID == id {
				if active != nil {
					for _, n := range item.Nodes {
						if n.ID == active.ID {
							removedActive = true
						}
					}
				}
				continue
			}
			kept = append(kept, item)
		}
		s.Subscriptions = kept
		if removedActive {
			s.ActiveNodeID = ""
		}
		return nil
	})
	if err != nil {
		return err
	}
	if removedActive {
		a.connMu.Lock()
		a.disconnectLocked()
		a.connMu.Unlock()
	}
	return nil
}

// RefreshSubscription downloads a subscription again and returns the number of
// configs it now holds.
func (a *App) RefreshSubscription(id string) (int, error) {
	st := a.store.Snapshot()
	var target *model.Subscription
	for i := range st.Subscriptions {
		if st.Subscriptions[i].ID == id {
			target = &st.Subscriptions[i]
			break
		}
	}
	if target == nil {
		return 0, errors.New("subscription not found")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	content, err := a.fetcher.Fetch(ctx, target.URL)
	if err != nil {
		_ = a.store.Update(func(s *model.State) error {
			for i := range s.Subscriptions {
				if s.Subscriptions[i].ID == id {
					s.Subscriptions[i].Error = err.Error()
				}
			}
			return nil
		})
		return 0, fmt.Errorf("could not download the subscription: %w", err)
	}
	nodes, err := sub.Parse(content)
	if err != nil {
		_ = a.store.Update(func(s *model.State) error {
			for i := range s.Subscriptions {
				if s.Subscriptions[i].ID == id {
					s.Subscriptions[i].Error = err.Error()
				}
			}
			return nil
		})
		return 0, err
	}
	for i := range nodes {
		nodes[i].SubscriptionID = id
	}
	err = a.store.Update(func(s *model.State) error {
		for i := range s.Subscriptions {
			if s.Subscriptions[i].ID == id {
				s.Subscriptions[i].Nodes = nodes
				s.Subscriptions[i].UpdatedAt = time.Now()
				s.Subscriptions[i].Error = ""
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	a.notifySubscription(st.Subscriptions[indexOfSubscription(st, id)].Name, len(nodes))
	return len(nodes), nil
}

func indexOfSubscription(st model.State, id string) int {
	for i := range st.Subscriptions {
		if st.Subscriptions[i].ID == id {
			return i
		}
	}
	return 0
}

// AddLinks imports one or more share links entered by hand.
func (a *App) AddLinks(text string) (int, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var nodes []model.Node
	var failures []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		node, err := link.Parse(line)
		if err != nil {
			failures = append(failures, err.Error())
			continue
		}
		nodes = append(nodes, node)
	}
	if len(nodes) == 0 {
		if len(failures) > 0 {
			return 0, fmt.Errorf("no usable link (%s)", failures[0])
		}
		return 0, errors.New("paste at least one share link")
	}
	added := 0
	err := a.store.Update(func(s *model.State) error {
		existing := make(map[string]bool, len(s.ManualNodes))
		for _, n := range s.ManualNodes {
			existing[n.ID] = true
		}
		for _, n := range nodes {
			if existing[n.ID] {
				continue
			}
			s.ManualNodes = append(s.ManualNodes, n)
			existing[n.ID] = true
			added++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return added, nil
}

// RemoveNode deletes a manually added server or a server inside a subscription.
func (a *App) RemoveNode(id string) error {
	return a.store.Update(func(s *model.State) error {
		kept := make([]model.Node, 0, len(s.ManualNodes))
		for _, n := range s.ManualNodes {
			if n.ID != id {
				kept = append(kept, n)
			}
		}
		s.ManualNodes = kept
		for i := range s.Subscriptions {
			nodes := make([]model.Node, 0, len(s.Subscriptions[i].Nodes))
			for _, n := range s.Subscriptions[i].Nodes {
				if n.ID != id {
					nodes = append(nodes, n)
				}
			}
			s.Subscriptions[i].Nodes = nodes
		}
		return nil
	})
}

// PingNode measures latency for one server. Connected servers are measured
// through the tunnel; others are probed directly.
func (a *App) PingNode(id string) (int, error) {
	st := a.store.Snapshot()
	node, err := findNode(st, id)
	if err != nil {
		return 0, err
	}
	a.mu.Lock()
	active := a.active
	a.mu.Unlock()
	if active != nil && active.ID == node.ID && a.engine.Running() {
		delay, err := a.engine.Delay("ARAL")
		if err == nil {
			a.persistHealth(map[string]int{node.ID: delay})
		}
		return delay, err
	}
	delay, err := tcpPing(node.Server, node.Port)
	if err == nil {
		a.persistHealth(map[string]int{node.ID: delay})
	}
	return delay, err
}

// PingAll measures latency for every known server.
func (a *App) PingAll() map[string]int {
	st := a.store.Snapshot()
	return a.pingNodes(allNodes(st))
}

// PingSubscription measures latency for every config inside a subscription.
func (a *App) PingSubscription(id string) map[string]int {
	st := a.store.Snapshot()
	results := map[string]int{}
	for _, sub := range st.Subscriptions {
		if sub.ID != id {
			continue
		}
		results = a.pingNodes(sub.Nodes)
	}
	return results
}

// SetTheme stores the interface theme without restarting the tunnel.
func (a *App) SetTheme(theme string) error {
	if err := a.store.Update(func(s *model.State) error {
		if theme == "light" {
			s.Settings.Theme = "light"
		} else {
			s.Settings.Theme = "dark"
		}
		return nil
	}); err != nil {
		return err
	}
	a.emitStatus()
	return nil
}

// SaveSettings persists the settings, restarting the tunnel if needed.
func (a *App) SaveSettings(in model.Settings) error {
	if in.MixedPort < 1024 || in.MixedPort > 65535 {
		return errors.New("the local port must be between 1024 and 65535")
	}
	switch in.ProxyMode {
	case model.ModeSystem, model.ModeTUN:
	default:
		return errors.New("invalid proxy mode")
	}
	switch in.RoutingMode {
	case model.RoutingRule, model.RoutingGlobal, model.RoutingDirect:
	default:
		return errors.New("invalid routing mode")
	}
	switch in.ProxyScope {
	case model.ScopeApps:
		in.ProxyApps = model.CleanProcessNames(in.ProxyApps)
		if len(in.ProxyApps) == 0 {
			return errors.New("per-app mode needs at least one selected app")
		}
		// Only the full tunnel can tell programs apart, so this scope always
		// runs it and never touches the system proxy.
		in.ProxyMode = model.ModeTUN
		in.RoutingMode = model.RoutingRule
	default:
		in.ProxyScope = model.ScopeAll
	}
	if in.UsesTun() && !platform.IsAdmin() {
		if in.ProxyScope == model.ScopeApps {
			return errors.New("per-app proxying needs administrator privileges — run Aral VPN as administrator")
		}
		return errors.New("TUN mode needs administrator privileges")
	}
	if in.Language != "en" {
		in.Language = "fa"
	}

	a.connMu.Lock()
	defer a.connMu.Unlock()

	prev := a.store.Snapshot().Settings
	if err := a.store.Update(func(s *model.State) error {
		s.Settings = in
		return nil
	}); err != nil {
		return err
	}
	if in.AutoStart != prev.AutoStart {
		if err := platform.SetAutoStart(in.AutoStart); err != nil {
			return fmt.Errorf("autostart: %w", err)
		}
	}

	a.mu.Lock()
	active := a.active
	a.mu.Unlock()
	if active == nil || !a.engine.Running() {
		if in.ProxyMode == model.ModeTUN {
			_ = platform.RestoreSystemProxy(a.dir)
		}
		a.syncKillSwitch(prev, in, false)
		a.emitStatus()
		return nil
	}
	cfg, err := a.buildConfig(in, *active)
	if err != nil {
		return err
	}
	if err := a.engine.Start(cfg); err != nil {
		a.setLastErr(err.Error())
		return err
	}
	if !in.UsesTun() {
		if err := platform.SetSystemProxy(fmt.Sprintf("127.0.0.1:%d", in.MixedPort), a.dir); err != nil {
			return err
		}
	} else {
		_ = platform.RestoreSystemProxy(a.dir)
	}
	a.syncKillSwitch(prev, in, true)
	a.emitStatus()
	return nil
}

// InstallCore downloads the mihomo core into the app data folder.
func (a *App) InstallCore() (string, error) {
	path, err := a.engine.InstallCore(func(message string) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "core-progress", message)
		}
	})
	if err != nil {
		return "", err
	}
	a.emitStatus()
	return path, nil
}

// GetLogs returns the tail of the core log.
func (a *App) GetLogs() []string {
	return a.engine.Logs()
}

// OpenDataDir opens the app data folder in Explorer.
func (a *App) OpenDataDir() error {
	return platform.OpenPath(a.dir)
}

// AppVersion returns the app version.
func (a *App) AppVersion() string { return appVersion }

func (a *App) buildConfig(settings model.Settings, node model.Node) ([]byte, error) {
	var processes []string
	if settings.PerApp() {
		processes = settings.ProxyApps
	}
	return mihomoconf.Build(mihomoconf.Input{
		Node:           node,
		ProxyMode:      settings.ProxyMode,
		RoutingMode:    settings.RoutingMode,
		Port:           settings.MixedPort,
		ControllerPort: a.engine.ControllerPort(),
		Secret:         a.engine.Secret(),
		LogLevel:       "info",
		Device:         "AralVPN",
		Processes:      processes,
	})
}

func findNode(st model.State, id string) (*model.Node, error) {
	for i := range st.ManualNodes {
		if st.ManualNodes[i].ID == id {
			node := st.ManualNodes[i]
			return &node, nil
		}
	}
	for i := range st.Subscriptions {
		for j := range st.Subscriptions[i].Nodes {
			if st.Subscriptions[i].Nodes[j].ID == id {
				node := st.Subscriptions[i].Nodes[j]
				return &node, nil
			}
		}
	}
	return nil, errors.New("server not found")
}

func allNodes(st model.State) []model.Node {
	out := make([]model.Node, 0, len(st.ManualNodes)+16)
	out = append(out, st.ManualNodes...)
	for _, sub := range st.Subscriptions {
		out = append(out, sub.Nodes...)
	}
	return out
}

// ensurePublicSubscription makes sure the built-in free subscription exists,
// then refreshes it in the background when it has no configs yet.
func (a *App) ensurePublicSubscription() {
	if a.store == nil {
		return
	}
	_ = a.store.Update(func(s *model.State) error {
		for i := range s.Subscriptions {
			if s.Subscriptions[i].ID == publicSubID {
				s.Subscriptions[i].Public = true
				s.Subscriptions[i].URL = publicSubURL
				return nil
			}
		}
		s.Subscriptions = append(s.Subscriptions, model.Subscription{
			ID:     publicSubID,
			Name:   publicSubName,
			URL:    publicSubURL,
			Public: true,
			Nodes:  []model.Node{},
		})
		return nil
	})

	st := a.store.Snapshot()
	for _, sub := range st.Subscriptions {
		if sub.ID == publicSubID && len(sub.Nodes) == 0 {
			go func() {
				time.Sleep(700 * time.Millisecond)
				if _, err := a.RefreshSubscription(publicSubID); err != nil {
					runtime.LogErrorf(a.ctx, "public subscription failed: %v", err)
				}
				a.emitStatus()
			}()
		}
	}
}

// pingNodes probes a set of nodes concurrently, returning id -> delay in ms
// where 0 means the node did not answer.
func (a *App) pingNodes(nodes []model.Node) map[string]int {
	results := make(map[string]int, len(nodes))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)

	a.mu.Lock()
	active := a.active
	a.mu.Unlock()
	running := a.engine.Running()

	for _, node := range nodes {
		wg.Add(1)
		go func(node model.Node) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			delay := 0
			if running && active != nil && active.ID == node.ID {
				if d, err := a.engine.Delay("ARAL"); err == nil {
					delay = d
				}
			} else if d, err := tcpPing(node.Server, node.Port); err == nil {
				delay = d
			}
			mu.Lock()
			results[node.ID] = delay
			mu.Unlock()
		}(node)
	}
	wg.Wait()
	a.persistHealth(results)
	return results
}

func tcpPing(host string, port int) (int, error) {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), 2500*time.Millisecond)
	if err != nil {
		return 0, err
	}
	_ = conn.Close()
	return int(time.Since(start).Milliseconds()), nil
}
