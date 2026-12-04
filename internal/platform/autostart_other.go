//go:build !windows

package platform

// SetAutoStart is a no-op outside Windows.
func SetAutoStart(enabled bool) error { return nil }

// AutoStartEnabled is always false outside Windows.
func AutoStartEnabled() bool { return false }
