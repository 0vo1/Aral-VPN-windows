//go:build windows

// Package platform contains the Windows-specific integrations: the system
// proxy switch and the administrator check used by TUN mode.
package platform

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const internetSettings = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

type proxyBackup struct {
	Enable   uint32 `json:"enable"`
	Server   string `json:"server"`
	Override string `json:"override"`
}

func backupPath(stateDir string) string {
	return filepath.Join(stateDir, "proxy-backup.json")
}

// IsAdmin reports whether the process can create a TUN adapter.
func IsAdmin() bool {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return false
	}
	defer token.Close()
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return false
	}
	member, err := token.IsMember(admins)
	if err != nil {
		return false
	}
	return member
}

// SetSystemProxy points Windows at the local mixed port, remembering the
// previous settings so they can be restored on disconnect.
func SetSystemProxy(addr, stateDir string) error {
	path := backupPath(stateDir)
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		src, err := registry.OpenKey(registry.CURRENT_USER, internetSettings, registry.QUERY_VALUE|registry.SET_VALUE)
		if err != nil {
			return err
		}
		enable, _, _ := src.GetIntegerValue("ProxyEnable")
		server, _, _ := src.GetStringValue("ProxyServer")
		override, _, _ := src.GetStringValue("ProxyOverride")
		src.Close()
		backup := proxyBackup{Enable: uint32(enable), Server: server, Override: override}
		raw, err := json.MarshalIndent(backup, "", "  ")
		if err != nil {
			return err
		}
		if err := os.MkdirAll(stateDir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			return err
		}
	}

	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettings, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if err := key.SetDWordValue("ProxyEnable", 1); err != nil {
		return err
	}
	if err := key.SetStringValue("ProxyServer", addr); err != nil {
		return err
	}
	if current, _, _ := key.GetStringValue("ProxyOverride"); current == "" {
		_ = key.SetStringValue("ProxyOverride", "<local>")
	}
	notifyInternetSettings()
	return nil
}

// RestoreSystemProxy puts back whatever the user had before we connected.
func RestoreSystemProxy(stateDir string) error {
	path := backupPath(stateDir)
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var backup proxyBackup
	if err := json.Unmarshal(raw, &backup); err != nil {
		return err
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettings, registry.SET_VALUE)
	if err != nil {
		return err
	}
	err = key.SetDWordValue("ProxyEnable", backup.Enable)
	if backup.Server != "" {
		_ = key.SetStringValue("ProxyServer", backup.Server)
	}
	if backup.Override != "" {
		_ = key.SetStringValue("ProxyOverride", backup.Override)
	}
	key.Close()
	if err == nil {
		_ = os.Remove(path)
		notifyInternetSettings()
	}
	return err
}

var (
	wininet                = windows.NewLazySystemDLL("wininet.dll")
	procInternetSetOption  = wininet.NewProc("InternetSetOptionW")
	internetOptionRefresh  = 37
	internetOptionSettings = 39
)

func notifyInternetSettings() {
	_, _, _ = procInternetSetOption.Call(0, uintptr(internetOptionSettings), 0, 0)
	_, _, _ = procInternetSetOption.Call(0, uintptr(internetOptionRefresh), 0, 0)
}

// SystemProxyStatus reports whether Windows currently uses a proxy and which
// one. It never changes anything.
func SystemProxyStatus() (bool, string) {
	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettings, registry.QUERY_VALUE)
	if err != nil {
		return false, ""
	}
	defer key.Close()
	enable, _, _ := key.GetIntegerValue("ProxyEnable")
	server, _, _ := key.GetStringValue("ProxyServer")
	return enable == 1, server
}

// OpenPath reveals a folder in Explorer.
func OpenPath(path string) error {
	return syscallShellOpen(path)
}
