//go:build !windows

package platform

import "errors"

// RunElevated is unavailable outside Windows.
func RunElevated() error { return errors.New("elevation is only needed on Windows") }
