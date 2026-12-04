//go:build !windows

package platform

// Notify is a no-op outside Windows.
func Notify(stateDir, title, body string) error { return nil }
