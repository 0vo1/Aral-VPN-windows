//go:build windows

package platform

import (
	"sort"
	"strings"
	"unsafe"

	"aralvpn/internal/model"

	"golang.org/x/sys/windows"
)

// systemProcesses never make sense as a per-app choice and only add noise to
// the picker.
var systemProcesses = map[string]bool{
	"system":            true,
	"system idle process": true,
	"registry":          true,
	"memory compression": true,
	"secure system":     true,
	"smss.exe":          true,
	"csrss.exe":         true,
	"wininit.exe":       true,
	"winlogon.exe":      true,
	"services.exe":      true,
	"lsass.exe":         true,
	"dwm.exe":           true,
	"fontdrvhost.exe":   true,
	"conhost.exe":       true,
	"svchost.exe":       true,
	"runtimebroker.exe": true,
	"searchhost.exe":    true,
	"taskhostw.exe":     true,
	"ctfmon.exe":        true,
	"dllhost.exe":       true,
	"sihost.exe":        true,
	"wlanext.exe":       true,
	"audiodg.exe":       true,
	"spoolsv.exe":       true,
	"werfault.exe":      true,
}

// RunningApps lists the programs that are currently open, so the user can pick
// the ones that should use the tunnel. It never changes anything.
func RunningApps() []model.AppInfo {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return []model.AppInfo{}
	}
	defer windows.CloseHandle(snapshot)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	out := make([]model.AppInfo, 0, 64)
	seen := make(map[string]bool, 64)
	for err := windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		name := strings.TrimSpace(windows.UTF16ToString(entry.ExeFile[:]))
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] || systemProcesses[key] || key == "aralvpn.exe" {
			continue
		}
		path := processPath(entry.ProcessID)
		if path == "" {
			// Protected or already gone: it cannot be listed meaningfully.
			continue
		}
		seen[key] = true
		out = append(out, model.AppInfo{Name: name, Path: path})
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

func processPath(pid uint32) string {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(handle)
	buf := make([]uint16, windows.MAX_PATH)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(handle, 0, &buf[0], &size); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:size])
}
