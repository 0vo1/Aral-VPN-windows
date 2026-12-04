// Package engine runs the mihomo core as a child process and talks to its
// local REST controller for traffic statistics and latency tests.
package engine

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrCoreMissing is returned when no mihomo binary is available.
var ErrCoreMissing = errors.New("mihomo core not found")

// Manager owns the core process. Its controller port and secret are fixed for
// the lifetime of the manager, so they can be read without locking.
type Manager struct {
	mu     sync.Mutex
	dir    string
	core   string
	ctrl   int
	secret string
	cmd    *exec.Cmd
	run    bool
	logs   *ring
	client *http.Client

	upTotal   int64
	downTotal int64
	upSpeed   int64
	downSpeed int64
	lastTick  time.Time
}

// New creates a manager rooted at dir.
func New(dir string) *Manager {
	return &Manager{
		dir:    dir,
		ctrl:   freePort(),
		secret: randomHex(12),
		logs:   &ring{max: 400},
		client: &http.Client{Timeout: 4 * time.Second},
	}
}

// Dir is the engine working directory.
func (m *Manager) Dir() string { return m.dir }

// ControllerPort is the port mihomo's REST API listens on.
func (m *Manager) ControllerPort() int { return m.ctrl }

// Secret is the controller password.
func (m *Manager) Secret() string { return m.secret }

// CorePath returns the mihomo binary path and whether it exists.
func (m *Manager) CorePath() (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.corePathLocked()
}

func (m *Manager) corePathLocked() (string, bool) {
	if m.core != "" {
		if _, err := os.Stat(m.core); err == nil {
			return m.core, true
		}
	}
	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "mihomo.exe"),
			filepath.Join(dir, "core", "mihomo.exe"),
			filepath.Join(dir, "mihomo"),
		)
	}
	candidates = append(candidates,
		filepath.Join(m.dir, "core", "mihomo.exe"),
		filepath.Join(m.dir, "core", "mihomo"),
	)
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			m.core = candidate
			return candidate, true
		}
	}
	return "", false
}

// Running reports whether the core process is alive.
func (m *Manager) Running() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.run
}

// Start writes the config and launches the core, waiting for its controller.
func (m *Manager) Start(cfg []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked()

	core, ok := m.corePathLocked()
	if !ok {
		return ErrCoreMissing
	}
	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		return err
	}
	cfgPath := filepath.Join(m.dir, "config.yaml")
	if err := os.WriteFile(cfgPath, cfg, 0o600); err != nil {
		return err
	}
	logDir := filepath.Join(m.dir, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return err
	}
	logFile, err := os.OpenFile(filepath.Join(logDir, "core.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}

	m.logs.Clear()
	cmd := exec.Command(core, "-d", m.dir, "-f", cfgPath)
	cmd.Dir = m.dir
	writer := io.MultiWriter(logFile, m.logs)
	cmd.Stdout = writer
	cmd.Stderr = writer
	setProcAttr(cmd)

	if err := cmd.Start(); err != nil {
		logFile.Close()
		return fmt.Errorf("starting core: %w", err)
	}
	m.cmd = cmd
	m.run = true
	m.upTotal, m.downTotal, m.upSpeed, m.downSpeed = 0, 0, 0, 0
	m.lastTick = time.Now()

	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
		logFile.Close()
		m.mu.Lock()
		if m.cmd == cmd {
			m.cmd = nil
			m.run = false
		}
		m.mu.Unlock()
	}()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if err := m.pingController(); err == nil {
			return nil
		}
		select {
		case <-exited:
			reason := m.logs.Last()
			if reason == "" {
				reason = "the core exited right after start"
			}
			return fmt.Errorf("%s", reason)
		case <-time.After(150 * time.Millisecond):
		}
	}
	m.stopLocked()
	return errors.New("the core did not become ready in time")
}

// Stop terminates the core process.
func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked()
}

func (m *Manager) stopLocked() {
	if m.cmd != nil && m.cmd.Process != nil {
		_ = m.cmd.Process.Kill()
	}
	m.cmd = nil
	m.run = false
	m.upSpeed, m.downSpeed = 0, 0
}

// Stats returns cumulative traffic and current speeds in bytes.
func (m *Manager) Stats() (up, down, upSpeed, downSpeed int64, err error) {
	if !m.Running() {
		return 0, 0, 0, 0, errors.New("engine is not running")
	}
	var payload struct {
		UploadTotal   int64 `json:"uploadTotal"`
		DownloadTotal int64 `json:"downloadTotal"`
	}
	if err := m.do(http.MethodGet, "/connections", &payload); err != nil {
		return 0, 0, 0, 0, err
	}
	m.mu.Lock()
	now := time.Now()
	elapsed := now.Sub(m.lastTick).Seconds()
	if elapsed <= 0.05 {
		elapsed = 1
	}
	if payload.DownloadTotal >= m.downTotal {
		m.downSpeed = int64(float64(payload.DownloadTotal-m.downTotal) / elapsed)
	} else {
		m.downSpeed = 0
	}
	if payload.UploadTotal >= m.upTotal {
		m.upSpeed = int64(float64(payload.UploadTotal-m.upTotal) / elapsed)
	} else {
		m.upSpeed = 0
	}
	m.upTotal = payload.UploadTotal
	m.downTotal = payload.DownloadTotal
	m.lastTick = now
	up, down, upSpeed, downSpeed = m.upTotal, m.downTotal, m.upSpeed, m.downSpeed
	m.mu.Unlock()
	return up, down, upSpeed, downSpeed, nil
}

// Delay measures real latency through the tunnel via the controller.
func (m *Manager) Delay(proxy string) (int, error) {
	q := url.Values{}
	q.Set("timeout", "5000")
	q.Set("url", "http://www.gstatic.com/generate_204")
	var payload struct {
		Delay int `json:"delay"`
	}
	path := "/proxies/" + url.PathEscape(proxy) + "/delay?" + q.Encode()
	if err := m.do(http.MethodGet, path, &payload); err != nil {
		return 0, err
	}
	if payload.Delay <= 0 {
		return 0, errors.New("latency test failed")
	}
	return payload.Delay, nil
}

func (m *Manager) do(method, path string, out any) error {
	req, err := http.NewRequest(method, fmt.Sprintf("http://127.0.0.1:%d%s", m.ctrl, path), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.secret)
	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 400))
		return fmt.Errorf("controller error %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

// Version returns the running core version from its controller.
func (m *Manager) Version() (string, error) {
	var payload struct {
		Version string `json:"version"`
	}
	if err := m.do(http.MethodGet, "/version", &payload); err != nil {
		return "", err
	}
	return payload.Version, nil
}

func (m *Manager) pingController() error {
	var payload struct {
		Version string `json:"version"`
	}
	return m.do(http.MethodGet, "/version", &payload)
}

// Logs returns the tail of the core output.
func (m *Manager) Logs() []string {
	return m.logs.Lines()
}

// InstallCore downloads the latest Windows build of mihomo into the data dir.
func (m *Manager) InstallCore(progress func(string)) (string, error) {
	progress("Connecting to GitHub…")
	release, err := m.latestRelease()
	if err != nil {
		return "", err
	}
	asset := pickAsset(release.Assets)
	if asset.URL == "" {
		return "", errors.New("no Windows build found in the latest mihomo release")
	}

	progress("Downloading " + asset.Name + "…")
	req, err := http.NewRequest(http.MethodGet, asset.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "AralVPN/1.0")
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed with HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 120<<20))
	if err != nil {
		return "", err
	}

	bin, err := extractCore(asset.Name, data)
	if err != nil {
		return "", err
	}

	coreDir := filepath.Join(m.dir, "core")
	if err := os.MkdirAll(coreDir, 0o755); err != nil {
		return "", err
	}
	target := filepath.Join(coreDir, "mihomo.exe")
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, bin, 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, target); err != nil {
		return "", err
	}
	m.mu.Lock()
	m.core = target
	m.mu.Unlock()
	progress("Core installed")
	return target, nil
}

type releaseInfo struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

func (m *Manager) latestRelease() (releaseInfo, error) {
	var out releaseInfo
	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/MetaCubeX/mihomo/releases/latest", nil)
	if err != nil {
		return out, err
	}
	req.Header.Set("User-Agent", "AralVPN/1.0")
	req.Header.Set("Accept", "application/vnd.github+json")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("GitHub API returned HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, err
	}
	return out, nil
}

func pickAsset(assets []struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}) (picked struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}) {
	bestScore := -1
	for _, asset := range assets {
		name := strings.ToLower(asset.Name)
		if !strings.Contains(name, "windows-amd64") {
			continue
		}
		if strings.Contains(name, "compatible") || strings.Contains(name, "go1") || strings.Contains(name, "legacy") {
			continue
		}
		score := 0
		switch {
		case strings.HasSuffix(name, ".zip"):
			score = 2
		case strings.HasSuffix(name, ".gz"):
			score = 1
		default:
			continue
		}
		if score > bestScore {
			bestScore = score
			picked.Name = asset.Name
			picked.URL = asset.URL
		}
	}
	return picked
}

func extractCore(name string, data []byte) ([]byte, error) {
	lowered := strings.ToLower(name)
	if strings.HasSuffix(lowered, ".zip") {
		reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, err
		}
		for _, file := range reader.File {
			base := strings.ToLower(filepath.Base(file.Name))
			if strings.HasSuffix(base, ".exe") {
				rc, err := file.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(rc)
			}
		}
		return nil, errors.New("the downloaded archive contains no executable")
	}
	if strings.HasSuffix(lowered, ".gz") {
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		defer zr.Close()
		return io.ReadAll(zr)
	}
	return nil, errors.New("unsupported core archive")
}

func freePort() int {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 9091
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(buf)
}

// ring is a bounded log buffer.
type ring struct {
	mu    sync.Mutex
	lines []string
	part  string
	max   int
}

func (r *ring) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	text := r.part + string(p)
	parts := strings.Split(text, "\n")
	r.part = parts[len(parts)-1]
	for _, line := range parts[:len(parts)-1] {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		r.lines = append(r.lines, line)
	}
	if len(r.lines) > r.max {
		r.lines = r.lines[len(r.lines)-r.max:]
	}
	if len(r.part) > 4096 {
		r.part = ""
	}
	return len(p), nil
}

func (r *ring) Lines() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, len(r.lines))
	copy(out, r.lines)
	return out
}

func (r *ring) Last() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.lines) == 0 {
		return ""
	}
	return r.lines[len(r.lines)-1]
}

func (r *ring) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = nil
	r.part = ""
}
