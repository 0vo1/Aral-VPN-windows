//go:build !windows

// Package platform contains the platform-specific integrations. On non-Windows
// hosts the app still builds and runs, but the system proxy is a no-op.
package platform

import (
	"os/exec"
	"runtime"
)

// IsAdmin is always true off Windows so development builds behave predictably.
func IsAdmin() bool { return true }

// SetSystemProxy is a no-op outside Windows.
func SetSystemProxy(addr, stateDir string) error { return nil }

// RestoreSystemProxy is a no-op outside Windows.
func RestoreSystemProxy(stateDir string) error { return nil }

// SystemProxyStatus is always false outside Windows.
func SystemProxyStatus() (bool, string) { return false, "" }

// OpenPath opens a folder in the platform file manager.
func OpenPath(path string) error {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	return exec.Command(opener, path).Start()
}
