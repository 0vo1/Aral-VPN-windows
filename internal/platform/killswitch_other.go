//go:build !windows

package platform

// KillSwitchActive is always false outside Windows.
func KillSwitchActive(stateDir string) bool { return false }

// EnableKillSwitch is unavailable outside Windows.
func EnableKillSwitch(corePath, stateDir string) error { return ErrNeedsAdmin }

// DisableKillSwitch is a no-op outside Windows.
func DisableKillSwitch(stateDir string) error { return nil }

// RecoverKillSwitch is a no-op outside Windows.
func RecoverKillSwitch(stateDir string) bool { return false }
