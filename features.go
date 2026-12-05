package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"aralvpn/internal/model"
	"aralvpn/internal/platform"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

/* --------------------------------------------------------------------------
 * Session tracking, history and analytics
 * ------------------------------------------------------------------------ */

func (a *App) recordUsage(up, down int64) {
	a.mu.Lock()
	a.sessionUp, a.sessionDn = up, down
	a.mu.Unlock()
}

func (a *App) captureUsage() {
	if up, down, _, _, err := a.engine.Stats(); err == nil {
		a.recordUsage(up, down)
	}
}

// finalizeSession writes the running session into the history and clears it.
func (a *App) finalizeSession() {
	a.mu.Lock()
	session := a.session
	a.session = nil
	up, down := a.sessionUp, a.sessionDn
	a.sessionUp, a.sessionDn = 0, 0
	a.mu.Unlock()
	if session == nil || a.store == nil {
		return
	}
	session.Up = up
	session.Down = down
	session.EndedAt = time.Now().Unix()
	if session.EndedAt <= session.StartedAt {
		session.EndedAt = session.StartedAt + 1
	}
	_ = a.store.Update(func(s *model.State) error {
		s.Sessions = append(s.Sessions, *session)
		return nil
	})
}

// GetAnalytics returns the connection history plus daily, monthly and lifetime
// totals. Everything is computed from recorded sessions.
func (a *App) GetAnalytics() model.Analytics {
	st := a.store.Snapshot()
	out := model.Analytics{History: []model.Session{}}

	history := make([]model.Session, len(st.Sessions))
	copy(history, st.Sessions)
	sort.Slice(history, func(i, j int) bool { return history[i].StartedAt > history[j].StartedAt })

	now := time.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).Unix()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Unix()

	for _, session := range history {
		out.Total.Up += session.Up
		out.Total.Down += session.Down
		out.Total.Sessions++
		if session.StartedAt >= monthStart {
			out.Month.Up += session.Up
			out.Month.Down += session.Down
			out.Month.Sessions++
		}
		if session.StartedAt >= dayStart {
			out.Today.Up += session.Up
			out.Today.Down += session.Down
			out.Today.Sessions++
		}
	}
	if len(history) > 200 {
		history = history[:200]
	}
	out.History = history

	a.mu.Lock()
	live := a.session
	up, down := a.sessionUp, a.sessionDn
	a.mu.Unlock()
	if live != nil {
		copyLive := *live
		copyLive.Up = up
		copyLive.Down = down
		out.Live = &copyLive
	}
	return out
}

// ClearHistory deletes the recorded sessions only. Settings and servers are
// untouched.
func (a *App) ClearHistory() error {
	return a.store.Update(func(s *model.State) error {
		s.Sessions = []model.Session{}
		return nil
	})
}

/* --------------------------------------------------------------------------
 * Server health and smart selection
 * ------------------------------------------------------------------------ */

func (a *App) persistHealth(results map[string]int) {
	if len(results) == 0 || a.store == nil {
		return
	}
	now := time.Now().Unix()
	_ = a.store.Update(func(s *model.State) error {
		if s.Health == nil {
			s.Health = map[string]model.NodeHealth{}
		}
		for id, delay := range results {
			s.Health[id] = model.NodeHealth{Delay: delay, CheckedAt: now}
		}
		return nil
	})
}

// SetFavorite pins or unpins a server.
func (a *App) SetFavorite(id string, favorite bool) error {
	return a.store.Update(func(s *model.State) error {
		if s.Favorites == nil {
			s.Favorites = []string{}
		}
		kept := s.Favorites[:0]
		for _, existing := range s.Favorites {
			if existing != id {
				kept = append(kept, existing)
			}
		}
		if favorite {
			kept = append(kept, id)
		}
		s.Favorites = kept
		return nil
	})
}

// ConnectBest measures every server and connects to the fastest reachable one.
// It is only ever called on an explicit user action, so a manual choice is
// never overridden silently.
func (a *App) ConnectBest() (model.Node, error) {
	st := a.store.Snapshot()
	nodes := allNodes(st)
	if len(nodes) == 0 {
		return model.Node{}, errors.New("no servers available")
	}
	results := a.pingNodes(nodes)
	best, ok := pickBest(nodes, results, st.Favorites)
	if !ok {
		return model.Node{}, errors.New("no server answered the latency test")
	}
	if err := a.Connect(best.ID); err != nil {
		return model.Node{}, err
	}
	return best, nil
}

// pickBest prefers a reachable favourite, then the lowest latency.
func pickBest(nodes []model.Node, results map[string]int, favorites []string) (model.Node, bool) {
	fav := make(map[string]bool, len(favorites))
	for _, id := range favorites {
		fav[id] = true
	}
	var best model.Node
	bestDelay := 0
	found := false
	for _, node := range nodes {
		delay, ok := results[node.ID]
		if !ok || delay <= 0 {
			continue
		}
		if !found {
			best, bestDelay, found = node, delay, true
			continue
		}
		if fav[node.ID] && !fav[best.ID] {
			best, bestDelay = node, delay
			continue
		}
		if fav[node.ID] == fav[best.ID] && delay < bestDelay {
			best, bestDelay = node, delay
		}
	}
	return best, found
}

/* --------------------------------------------------------------------------
 * Kill switch
 * ------------------------------------------------------------------------ */

func (a *App) armKillSwitch(settings model.Settings) {
	// In per-app mode the programs that are not tunneled must keep working,
	// so blocking all other traffic would defeat the mode itself.
	if !settings.KillSwitch || settings.PerApp() {
		return
	}
	core, ok := a.engine.CorePath()
	if !ok {
		a.mu.Lock()
		a.killFail = true
		a.mu.Unlock()
		return
	}
	if !platform.IsAdmin() {
		a.mu.Lock()
		a.killFail = true
		a.mu.Unlock()
		a.notifyError(a.text("کلید قطع اضطراری به دسترسی مدیر نیاز دارد.", "The kill switch needs administrator rights."))
		return
	}
	if err := platform.EnableKillSwitch(core, a.dir); err != nil {
		a.mu.Lock()
		a.killFail = true
		a.mu.Unlock()
		a.notifyError(err.Error())
		return
	}
	a.mu.Lock()
	a.killArmed = true
	a.killFail = false
	a.mu.Unlock()
}

func (a *App) disarmKillSwitch() {
	a.mu.Lock()
	armed := a.killArmed
	a.mu.Unlock()
	if armed || platform.KillSwitchActive(a.dir) {
		_ = platform.DisableKillSwitch(a.dir)
	}
	a.mu.Lock()
	a.killArmed = false
	a.mu.Unlock()
}

// syncKillSwitch reconciles the firewall with the saved setting after a change.
func (a *App) syncKillSwitch(prev, next model.Settings, running bool) {
	switch {
	case !running || !next.KillSwitch || next.PerApp():
		a.disarmKillSwitch()
	case next.KillSwitch && !prev.KillSwitch:
		a.armKillSwitch(next)
	}
}

/* --------------------------------------------------------------------------
 * Notifications
 * ------------------------------------------------------------------------ */

func (a *App) text(fa, en string) string {
	if a.store != nil && a.store.Snapshot().Settings.Language == "en" {
		return en
	}
	return fa
}

// notify shows a toast unless the event family is switched off. Repeats of the
// same event inside minGap are dropped so the user never gets a stream of
// duplicate toasts.
func (a *App) notify(enabled bool, key, title, body string, minGap time.Duration) {
	if !enabled || a.dir == "" {
		return
	}
	a.notifyMu.Lock()
	if a.lastNotify == nil {
		a.lastNotify = map[string]time.Time{}
	}
	if last, ok := a.lastNotify[key]; ok && time.Since(last) < minGap {
		a.notifyMu.Unlock()
		return
	}
	a.lastNotify[key] = time.Now()
	a.notifyMu.Unlock()
	_ = platform.Notify(a.dir, title, body)
}

func (a *App) notifyConnected(node *model.Node) {
	if a.store == nil || node == nil {
		return
	}
	st := a.store.Snapshot()
	a.notify(st.Settings.NotifyConnect, "connect:"+node.ID,
		"Aral VPN",
		a.text("به "+node.Name+" متصل شد", "Connected to "+node.Name),
		3*time.Second)
}

func (a *App) notifyUnexpectedDrop(node *model.Node) {
	if a.store == nil {
		return
	}
	st := a.store.Snapshot()
	name := ""
	if node != nil {
		name = node.Name
	}
	body := a.text("اتصال به‌طور ناگهانی قطع شد.", "The VPN connection dropped unexpectedly.")
	if name != "" {
		body = a.text("اتصال به "+name+" قطع شد.", "Connection to "+name+" was lost.")
	}
	a.notify(st.Settings.NotifyError, "drop",
		"Aral VPN", body, 5*time.Second)
}

func (a *App) notifyError(message string) {
	if a.store == nil {
		return
	}
	st := a.store.Snapshot()
	a.notify(st.Settings.NotifyError, "error:"+message,
		"Aral VPN", message, 10*time.Second)
}

func (a *App) notifySubscription(name string, count int) {
	if a.store == nil {
		return
	}
	st := a.store.Snapshot()
	a.notify(st.Settings.NotifySubscription, "sub:"+name,
		"Aral VPN",
		a.text(fmt.Sprintf("%s به‌روز شد · %d کانفیگ", name, count), fmt.Sprintf("%s updated · %d configs", name, count)),
		4*time.Second)
}

/* --------------------------------------------------------------------------
 * Tray and window lifecycle
 * ------------------------------------------------------------------------ */

func (a *App) startTray() {
	tray, err := platform.StartTray("Aral VPN", a.showWindow, a.trayMenu)
	if err != nil {
		if a.ctx != nil {
			runtime.LogErrorf(a.ctx, "the tray icon could not be created: %v", err)
		}
		return
	}
	a.tray = tray
}

func (a *App) stopTray() {
	if a.tray != nil {
		a.tray.Stop()
		a.tray = nil
	}
}

func (a *App) showWindow() {
	if a.ctx == nil {
		return
	}
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
}

func (a *App) updateTray(status model.Status) {
	if a.tray == nil {
		return
	}
	text := "Aral VPN · " + a.text("قطع", "Disconnected")
	if status.Connected {
		text = "Aral VPN · " + a.text("متصل", "Connected") + " · " + status.NodeName
	}
	if text == a.tooltip {
		return
	}
	a.tooltip = text
	a.tray.SetTooltip(text)
}

// trayMenu is rebuilt each time the menu opens so it always shows live state.
func (a *App) trayMenu() []platform.TrayItem {
	a.mu.Lock()
	active := a.active
	a.mu.Unlock()

	statusLine := a.text("وضعیت: قطع", "Status: disconnected")
	items := []platform.TrayItem{{Label: a.text("Aral VPN", "Aral VPN"), Disabled: true}}
	if active != nil && a.engine.Running() {
		statusLine = a.text("وضعیت: متصل · ", "Status: connected · ") + active.Name
		items = append(items, platform.TrayItem{Label: statusLine, Disabled: true})
		items = append(items, platform.TrayItem{Separator: true})
		items = append(items, platform.TrayItem{
			Label: a.text("قطع اتصال", "Disconnect"),
			OnClick: func() {
				if err := a.Disconnect(); err != nil && a.ctx != nil {
					runtime.EventsEmit(a.ctx, "notice", err.Error())
				}
			},
		})
	} else {
		items = append(items, platform.TrayItem{Label: statusLine, Disabled: true})
		items = append(items, platform.TrayItem{Separator: true})
		items = append(items, platform.TrayItem{
			Label: a.text("اتصال", "Connect"),
			OnClick: func() {
				go a.connectFromTray()
			},
		})
		items = append(items, platform.TrayItem{
			Label: a.text("اتصال به سریع‌ترین سرور", "Connect to the fastest server"),
			OnClick: func() {
				go a.connectBestFromTray()
			},
		})
	}
	items = append(items, platform.TrayItem{Separator: true})
	items = append(items, platform.TrayItem{
		Label:   a.text("نمایش پنجره", "Show window"),
		OnClick: a.showWindow,
	})
	items = append(items, platform.TrayItem{
		Label: a.text("خروج", "Quit"),
		OnClick: func() {
			a.quitApp()
		},
	})
	return items
}

func (a *App) connectFromTray() {
	st := a.store.Snapshot()
	if st.Settings.AutoSelect {
		if _, err := a.ConnectBest(); err != nil && a.ctx != nil {
			runtime.EventsEmit(a.ctx, "notice", err.Error())
		}
		return
	}
	target := st.Settings.LastNodeID
	if target == "" {
		if node, err := a.ConnectBest(); err == nil {
			_ = node
			return
		}
	}
	if err := a.Connect(target); err != nil && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "notice", err.Error())
	}
}

func (a *App) connectBestFromTray() {
	if _, err := a.ConnectBest(); err != nil && a.ctx != nil {
		runtime.EventsEmit(a.ctx, "notice", err.Error())
	}
}

// RequestClose is what the window close button calls. It hides to the tray when
// the user asked for background mode, otherwise it quits for real.
func (a *App) RequestClose() {
	if a.store != nil && a.store.Snapshot().Settings.CloseToTray {
		if a.ctx != nil {
			runtime.WindowHide(a.ctx)
		}
		return
	}
	a.quitApp()
}

// RequestMinimise hides the window to the tray when minimise-to-tray is on.
func (a *App) RequestMinimise() {
	if a.store != nil && a.store.Snapshot().Settings.MinimizeToTray {
		if a.ctx != nil {
			runtime.WindowHide(a.ctx)
		}
		return
	}
	if a.ctx != nil {
		runtime.WindowMinimise(a.ctx)
	}
}

// beforeClose is wired to Wails' OnBeforeClose. It keeps the app alive in the
// tray unless a real quit was requested.
func (a *App) beforeClose() bool {
	a.mu.Lock()
	quitting := a.quitting
	a.mu.Unlock()
	if quitting {
		return false
	}
	if a.store != nil && a.store.Snapshot().Settings.CloseToTray {
		if a.ctx != nil {
			runtime.WindowHide(a.ctx)
		}
		return true
	}
	return false
}

func (a *App) quitApp() {
	a.mu.Lock()
	a.quitting = true
	a.mu.Unlock()
	a.disarmKillSwitch()
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

// RestartElevated relaunches the app through UAC so TUN mode and the kill
// switch become available.
func (a *App) RestartElevated() error {
	if platform.IsAdmin() {
		return nil
	}
	if err := platform.RunElevated(); err != nil {
		return err
	}
	a.quitApp()
	return nil
}

/* --------------------------------------------------------------------------
 * Per-app proxying
 * ------------------------------------------------------------------------ */

// RunningApps lists the programs that are open right now so the user can send
// only those through the tunnel.
func (a *App) RunningApps() []model.AppInfo {
	return platform.RunningApps()
}

// PickApps opens the file picker and returns the chosen executables, which
// covers programs that are not running yet or live outside the usual folders.
func (a *App) PickApps() ([]model.AppInfo, error) {
	if a.ctx == nil {
		return nil, errors.New("the interface is not ready yet")
	}
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: a.text("انتخاب برنامه", "Choose an app"),
		Filters: []runtime.FileFilter{
			{DisplayName: a.text("برنامه‌ها (*.exe)", "Applications (*.exe)"), Pattern: "*.exe"},
		},
	})
	if err != nil {
		return nil, err
	}
	out := make([]model.AppInfo, 0, len(paths))
	for _, path := range paths {
		name := filepath.Base(path)
		if name == "" {
			continue
		}
		out = append(out, model.AppInfo{Name: name, Path: path})
	}
	return out, nil
}

/* --------------------------------------------------------------------------
 * Network diagnostics
 * ------------------------------------------------------------------------ */

// RunDiagnostics probes the things that usually break a connection. It never
// changes a network setting.
func (a *App) RunDiagnostics() model.Diagnostics {
	st := a.store.Snapshot()
	var checks []model.Check

	checks = append(checks, probe("internet", func() (bool, string) {
		client := &http.Client{Timeout: 6 * time.Second}
		resp, err := client.Get("https://www.gstatic.com/generate_204")
		if err != nil {
			return false, err.Error()
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 400 {
			return false, fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return true, fmt.Sprintf("HTTP %d", resp.StatusCode)
	}))

	checks = append(checks, probe("dns", func() (bool, string) {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		addresses, err := net.DefaultResolver.LookupHost(ctx, "www.example.com")
		if err != nil {
			return false, err.Error()
		}
		if len(addresses) == 0 {
			return false, "no address returned"
		}
		return true, fmt.Sprintf("%d addresses", len(addresses))
	}))

	checks = append(checks, probe("server", func() (bool, string) {
		node, ok := a.currentNode(st)
		if !ok {
			return false, "no server selected"
		}
		addr := net.JoinHostPort(node.Server, strconv.Itoa(node.Port))
		start := time.Now()
		conn, err := net.DialTimeout("tcp", addr, 4*time.Second)
		if err != nil {
			return false, maskHost(addr) + ": " + err.Error()
		}
		_ = conn.Close()
		return true, fmt.Sprintf("%s · %d ms", maskHost(addr), time.Since(start).Milliseconds())
	}))

	checks = append(checks, probe("core", func() (bool, string) {
		if !a.engine.Running() {
			return false, "the engine is not running"
		}
		version, err := a.engine.Version()
		if err != nil {
			return false, err.Error()
		}
		return true, "mihomo " + version
	}))

	checks = append(checks, probe("mode", func() (bool, string) {
		if st.Settings.PerApp() {
			if !platform.IsAdmin() {
				return false, "per-app mode needs administrator rights"
			}
			return true, fmt.Sprintf("TUN · %d program(s)", len(st.Settings.ProxyApps))
		}
		if st.Settings.ProxyMode == model.ModeTUN {
			if !platform.IsAdmin() {
				return false, "TUN mode needs administrator rights"
			}
			return true, "TUN"
		}
		enabled, server := platform.SystemProxyStatus()
		want := fmt.Sprintf("127.0.0.1:%d", st.Settings.MixedPort)
		if !enabled {
			return false, "system proxy is off"
		}
		if server != want {
			return false, "system proxy points at " + server
		}
		return true, server
	}))

	checks = append(checks, probe("killswitch", func() (bool, string) {
		if st.Settings.PerApp() {
			return true, "inactive in per-app mode"
		}
		if !st.Settings.KillSwitch {
			return true, "disabled"
		}
		if platform.KillSwitchActive(a.dir) {
			return true, "armed"
		}
		if !platform.IsAdmin() {
			return false, "needs administrator rights"
		}
		return false, "not armed"
	}))

	checks = append(checks, probe("permissions", func() (bool, string) {
		if platform.IsAdmin() {
			return true, "administrator"
		}
		return true, "standard user"
	}))

	report := buildReport(appVersion, st, checks)
	return model.Diagnostics{
		GeneratedAt: time.Now().Unix(),
		Checks:      checks,
		Report:      report,
	}
}

func probe(key string, fn func() (bool, string)) model.Check {
	start := time.Now()
	ok, detail := fn()
	return model.Check{
		Key:      key,
		OK:       ok,
		Detail:   detail,
		Duration: time.Since(start).Milliseconds(),
	}
}

func (a *App) currentNode(st model.State) (model.Node, bool) {
	a.mu.Lock()
	active := a.active
	a.mu.Unlock()
	if active != nil {
		return *active, true
	}
	if st.Settings.LastNodeID != "" {
		if node, err := findNode(st, st.Settings.LastNodeID); err == nil {
			return *node, true
		}
	}
	return model.Node{}, false
}

// maskHost keeps the port and the first label so a report can be shared
// without exposing the full server address.
func maskHost(addr string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "server"
	}
	if ip := net.ParseIP(host); ip != nil {
		return "server:" + port
	}
	parts := strings.Split(host, ".")
	if len(parts) > 0 && len(parts[len(parts)-1]) <= 3 {
		parts[len(parts)-1] = "***"
	}
	return strings.Join(parts, ".") + ":" + port
}

// buildReport renders a copyable plain-text report. It contains no share
// links, credentials or subscription URLs.
func buildReport(version string, st model.State, checks []model.Check) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Aral VPN diagnostics\n")
	fmt.Fprintf(&b, "Generated: %s\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(&b, "Version: %s\n", version)
	fmt.Fprintf(&b, "Mode: %s / %s\n", st.Settings.ProxyMode, st.Settings.RoutingMode)
	fmt.Fprintf(&b, "Scope: %s (%d program(s))\n", st.Settings.ProxyScope, len(st.Settings.ProxyApps))
	fmt.Fprintf(&b, "Local port: %d\n", st.Settings.MixedPort)
	fmt.Fprintf(&b, "Servers: %d\n", len(allNodes(st)))
	fmt.Fprintf(&b, "Kill switch setting: %v\n\n", st.Settings.KillSwitch)
	for _, check := range checks {
		state := "OK"
		if !check.OK {
			state = "FAIL"
		}
		fmt.Fprintf(&b, "[%s] %-12s %4dms  %s\n", state, check.Key, check.Duration, check.Detail)
	}
	return b.String()
}

// SaveDiagnostics writes the last report next to the app data and returns its
// path so the user can attach it to a support message.
func (a *App) SaveDiagnostics() (string, error) {
	report := a.RunDiagnostics().Report
	path := filepath.Join(a.dir, fmt.Sprintf("diagnostics-%s.txt", time.Now().Format("20060102-150405")))
	if err := os.WriteFile(path, []byte(report), 0o600); err != nil {
		return "", err
	}
	return path, nil
}

/* --------------------------------------------------------------------------
 * Updates
 * ------------------------------------------------------------------------ */

// CheckForUpdates compares the running version with the latest GitHub release.
func (a *App) CheckForUpdates() (model.UpdateInfo, error) {
	info := model.UpdateInfo{Current: appVersion}
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/0vo1/Aral-VPN-windows/releases/latest", nil)
	if err != nil {
		return info, err
	}
	req.Header.Set("User-Agent", "AralVPN/"+appVersion)
	req.Header.Set("Accept", "application/vnd.github+json")
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return info, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return info, errors.New("no published release found")
	}
	if resp.StatusCode != http.StatusOK {
		return info, fmt.Errorf("GitHub returned HTTP %d", resp.StatusCode)
	}
	var payload struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return info, err
	}
	info.Latest = strings.TrimPrefix(payload.TagName, "v")
	info.Available = info.Latest != "" && compareVersions(info.Latest, appVersion) > 0
	if info.Available && a.store != nil {
		st := a.store.Snapshot()
		a.notify(st.Settings.NotifyUpdate, "update:"+info.Latest,
			"Aral VPN",
			a.text("نسخه "+info.Latest+" در دسترس است.", "Version "+info.Latest+" is available."),
			12*time.Hour)
	}
	return info, nil
}

func compareVersions(a, b string) int {
	split := func(v string) []int {
		parts := strings.Split(strings.TrimSpace(v), ".")
		out := make([]int, len(parts))
		for i, part := range parts {
			digits := ""
			for _, r := range part {
				if r < '0' || r > '9' {
					break
				}
				digits += string(r)
			}
			out[i], _ = strconv.Atoi(digits)
		}
		return out
	}
	left, right := split(a), split(b)
	for i := 0; i < len(left) || i < len(right); i++ {
		var l, r int
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		if l != r {
			if l > r {
				return 1
			}
			return -1
		}
	}
	return 0
}
