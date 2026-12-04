//go:build windows

package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Kill switch implementation.
//
// Windows Firewall is the only supported, reboot-safe mechanism that works
// without shipping a kernel driver. While the switch is armed we add three
// rules and nothing else:
//
//	allow outbound from the mihomo core     (the tunnel itself)
//	allow outbound from Aral VPN            (controller, updates)
//	block every other outbound connection
//
// Windows evaluates allow rules before block rules, so the tunnel keeps
// working while any leak is dropped. Rules are removed on disconnect, on quit
// and on the next start after a crash (see RecoverKillSwitch). No existing
// firewall rule or proxy setting is modified or deleted.
const (
	killRuleBlock = "AralVPN KillSwitch Block"
	killRuleCore  = "AralVPN KillSwitch Allow Core"
	killRuleApp   = "AralVPN KillSwitch Allow App"
	killMarker    = "killswitch.json"
)

type killState struct {
	ArmedAt int64  `json:"armedAt"`
	Core    string `json:"core"`
}

// KillSwitchActive reports whether our block rule is currently installed.
func KillSwitchActive(stateDir string) bool {
	_, err := os.Stat(filepath.Join(stateDir, killMarker))
	return err == nil
}

// EnableKillSwitch arms the firewall rules. It requires administrator rights.
func EnableKillSwitch(corePath, stateDir string) error {
	if !IsAdmin() {
		return ErrNeedsAdmin
	}
	if corePath == "" {
		return errors.New("the engine path is unknown")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	// Write the marker first: if the process dies halfway the next start still
	// knows it has to clean up.
	marker := killState{ArmedAt: time.Now().Unix(), Core: corePath}
	raw, _ := json.Marshal(marker)
	if err := os.MkdirAll(stateDir, 0o755); err == nil {
		_ = os.WriteFile(filepath.Join(stateDir, killMarker), raw, 0o600)
	}

	ruleErr := netsh("advfirewall", "firewall", "add", "rule",
		"name="+killRuleCore, "dir=out", "action=allow",
		"program="+quoteProgram(corePath), "enable=yes", "profile=any")
	if ruleErr == nil {
		ruleErr = netsh("advfirewall", "firewall", "add", "rule",
			"name="+killRuleApp, "dir=out", "action=allow",
			"program="+quoteProgram(exe), "enable=yes", "profile=any")
	}
	if ruleErr == nil {
		ruleErr = netsh("advfirewall", "firewall", "add", "rule",
			"name="+killRuleBlock, "dir=out", "action=block", "enable=yes", "profile=any")
	}
	if ruleErr != nil {
		// Never leave a half-armed firewall behind.
		_ = disableRules()
		_ = os.Remove(filepath.Join(stateDir, killMarker))
		return fmt.Errorf("arming the kill switch failed: %w", ruleErr)
	}
	return nil
}

// DisableKillSwitch removes the rules and the crash marker.
func DisableKillSwitch(stateDir string) error {
	err := disableRules()
	_ = os.Remove(filepath.Join(stateDir, killMarker))
	return err
}

// RecoverKillSwitch clears rules left behind by a crash or a forced quit so the
// user's internet is never blocked by an app that is not running.
func RecoverKillSwitch(stateDir string) bool {
	if !KillSwitchActive(stateDir) {
		return false
	}
	_ = DisableKillSwitch(stateDir)
	return true
}

func disableRules() error {
	var firstErr error
	for _, name := range []string{killRuleBlock, killRuleCore, killRuleApp} {
		// Deleting the block rule first restores connectivity even if a later
		// delete fails.
		if err := netsh("advfirewall", "firewall", "delete", "rule", "name="+name); err != nil && firstErr == nil {
			if !isMissingRule(err) {
				firstErr = err
			}
		}
	}
	return firstErr
}

func quoteProgram(path string) string {
	return `"` + path + `"`
}

func isMissingRule(err error) bool {
	// netsh exits with 1 and prints "No rules match the specified criteria."
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "no rules match") || strings.Contains(text, "does not exist")
}

func netsh(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "netsh", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.CombinedOutput()
	if err != nil {
		text := string(out)
		if len(text) > 400 {
			text = text[:400]
		}
		return fmt.Errorf("%v: %s", err, text)
	}
	return nil
}
