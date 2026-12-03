//go:build windows

package platform

import (
	"os/exec"
	"syscall"
)

func syscallShellOpen(path string) error {
	cmd := exec.Command("explorer", path)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Start()
}
