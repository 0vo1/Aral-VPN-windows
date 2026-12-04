//go:build windows

package platform

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

var (
	shell32DLL       = syscall.NewLazyDLL("shell32.dll")
	procShellExecute = shell32DLL.NewProc("ShellExecuteW")
)

// RunElevated relaunches the app through the UAC prompt. It is used by the
// kill switch and TUN mode, both of which need administrator rights.
func RunElevated() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString(exe)
	ret, _, callErr := procShellExecute.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		0,
		0,
		swShowNormal,
	)
	if ret <= 32 {
		if callErr != nil && callErr.Error() != "The operation completed successfully." {
			return callErr
		}
		return errors.New("the elevated launch was cancelled")
	}
	return nil
}
