//go:build windows

package platform

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

// Windows toast notifications.
//
// Sending a toast needs the WinRT notification APIs. Calling them through a
// short PowerShell script keeps the app free of extra dependencies and of an
// installer that registers an AppUserModelID. The script is written once into
// the data folder and reused; every call is fire-and-forget so a missing or
// blocked PowerShell can never affect the connection itself.
const toastScript = `$ErrorActionPreference = "Stop"
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null
$template = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02)
$texts = $template.GetElementsByTagName("text")
$texts.Item(0).AppendChild($template.CreateTextNode($env:ARAL_TOAST_TITLE)) > $null
$texts.Item(1).AppendChild($template.CreateTextNode($env:ARAL_TOAST_BODY)) > $null
$toast = [Windows.UI.Notifications.ToastNotification]::new($template)
$notifier = [Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier("Aral VPN")
$notifier.Show($toast)
`

var (
	toastOnce sync.Once
	toastPath string
)

func ensureToastScript(stateDir string) string {
	toastOnce.Do(func() {
		if err := os.MkdirAll(stateDir, 0o755); err != nil {
			return
		}
		path := filepath.Join(stateDir, "toast.ps1")
		if err := os.WriteFile(path, []byte(toastScript), 0o600); err != nil {
			return
		}
		toastPath = path
	})
	return toastPath
}

// Notify shows a Windows toast. Failures are silent by design: a notification
// is never worth interrupting the user's connection.
func Notify(stateDir, title, body string) error {
	script := ensureToastScript(stateDir)
	if script == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	go func() {
		defer cancel()
		cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive",
			"-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden", "-File", script)
		cmd.Env = append(os.Environ(),
			"ARAL_TOAST_TITLE="+title,
			"ARAL_TOAST_BODY="+body,
		)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		_ = cmd.Run()
	}()
	return nil
}
