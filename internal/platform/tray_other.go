//go:build !windows

package platform

import "errors"

// TrayItem mirrors the Windows tray menu entry.
type TrayItem struct {
	Label     string
	Checked   bool
	Disabled  bool
	Separator bool
	OnClick   func()
}

// Tray is a no-op outside Windows.
type Tray struct{}

// StartTray reports that the tray is unavailable on this platform.
func StartTray(tooltip string, onShow func(), menu func() []TrayItem) (*Tray, error) {
	return nil, errors.New("the system tray is only available on Windows")
}

// SetTooltip is a no-op outside Windows.
func (t *Tray) SetTooltip(text string) {}

// Stop is a no-op outside Windows.
func (t *Tray) Stop() {}

// ErrNeedsAdmin is returned when an operation requires elevation.
var ErrNeedsAdmin = errors.New("this feature needs administrator privileges")
