//go:build windows

// Package platform contains the Windows-specific integrations: the tray icon,
// the system proxy switch, autostart, the firewall kill switch and
// notifications.
package platform

import (
	"errors"
	"os"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// TrayItem is one entry in the tray context menu. The menu is rebuilt every
// time it opens, so labels and check marks always reflect the live state.
type TrayItem struct {
	Label     string
	Checked   bool
	Disabled  bool
	Separator bool
	OnClick   func()
}

// Tray is a shell notification icon with a context menu.
type Tray struct {
	hwnd   windows.Handle
	icon   windows.Handle
	menuFn func() []TrayItem
	onShow func()

	mu      sync.Mutex
	items   []TrayItem
	running bool
	ready   chan struct{}
	err     error
}

const (
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmCommand       = 0x0111
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmTrayCallback  = 0x8001 // WM_APP + 1
	wmContextMenu   = 0x007B
	hwndMessage     = ^uintptr(2) // (HWND)-3, the message-only window parent
	nimAdd          = 0
	nimModify       = 1
	nimDelete       = 2
	nifMessage      = 0x00000001
	nifIcon         = 0x00000002
	nifTip          = 0x00000004
	tpmLeftAlign    = 0x0000
	tpmRightButton  = 0x0002
	tpmReturnCmd    = 0x0100
	tpmNoNotify     = 0x0080
	mfString        = 0x00000000
	mfSeparator     = 0x00000800
	mfChecked       = 0x00000008
	mfGrayed        = 0x00000001
	idiApplication  = 32512
	swShowNormal    = 1
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procRegisterClassEx  = user32.NewProc("RegisterClassExW")
	procCreateWindowEx   = user32.NewProc("CreateWindowExW")
	procDefWindowProc    = user32.NewProc("DefWindowProcW")
	procGetMessage       = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessage  = user32.NewProc("DispatchMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procPostMessage      = user32.NewProc("PostMessageW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procCreatePopupMenu  = user32.NewProc("CreatePopupMenu")
	procAppendMenu       = user32.NewProc("AppendMenuW")
	procTrackPopupMenu   = user32.NewProc("TrackPopupMenu")
	procDestroyMenu      = user32.NewProc("DestroyMenu")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procSetForeground    = user32.NewProc("SetForegroundWindow")
	procLoadIcon         = user32.NewProc("LoadIconW")
	procGetModuleHandle  = kernel32.NewProc("GetModuleHandleW")
	procShellNotifyIcon  = shell32.NewProc("Shell_NotifyIconW")
	procExtractIconEx    = shell32.NewProc("ExtractIconExW")
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSmall  windows.Handle
}

type point struct {
	X int32
	Y int32
}

type msg struct {
	HWnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type notifyIconData struct {
	CbSize           uint32
	HWnd             windows.Handle
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            windows.Handle
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     windows.Handle
}

var (
	trayClassOnce sync.Once
	trayClassErr  error
	trayClass     = "AralVPNTrayWindow"
)

func registerTrayClass(instance windows.Handle) error {
	trayClassOnce.Do(func() {
		class := wndClassEx{
			Style:     0,
			WndProc:   windows.NewCallback(trayWndProc),
			Instance:  instance,
			ClassName: windows.StringToUTF16Ptr(trayClass),
		}
		class.Size = uint32(unsafe.Sizeof(class))
		atom, _, err := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&class)))
		if atom == 0 {
			trayClassErr = err
		}
	})
	return trayClassErr
}

var (
	traysMu sync.Mutex
	trays   = map[windows.Handle]*Tray{}
)

func trayWndProc(hwnd windows.Handle, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmTrayCallback:
		event := uint32(lParam & 0xffff)
		switch event {
		case wmLButtonUp, wmLButtonDblClk:
			if tray := lookupTray(hwnd); tray != nil && tray.onShow != nil {
				go tray.onShow()
			}
		case wmRButtonUp, wmContextMenu:
			showTrayMenu(hwnd)
		}
		return 0
	case wmClose:
		_, _, _ = procDestroyWindow.Call(uintptr(hwnd))
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}
	result, _, _ := procDefWindowProc.Call(uintptr(hwnd), uintptr(message), wParam, lParam)
	return result
}

func lookupTray(hwnd windows.Handle) *Tray {
	traysMu.Lock()
	defer traysMu.Unlock()
	return trays[hwnd]
}

func showTrayMenu(hwnd windows.Handle) {
	tray := lookupTray(hwnd)
	if tray == nil || tray.menuFn == nil {
		return
	}
	items := tray.menuFn()
	if len(items) == 0 {
		return
	}

	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	handlers := make(map[uintptr]func(), len(items))
	for index, item := range items {
		if item.Separator {
			procAppendMenu.Call(menu, mfSeparator, 0, 0)
			continue
		}
		id := uintptr(index + 1)
		flags := uintptr(mfString)
		if item.Disabled {
			flags |= mfGrayed
		}
		if item.Checked {
			flags |= mfChecked
		}
		label := windows.StringToUTF16Ptr(item.Label)
		procAppendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(label)))
		if item.OnClick != nil {
			handlers[id] = item.OnClick
		}
	}

	var cursor point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	// Required so the menu closes when the user clicks elsewhere.
	procSetForeground.Call(uintptr(hwnd))
	command, _, _ := procTrackPopupMenu.Call(
		menu,
		tpmReturnCmd|tpmNoNotify|tpmRightButton|tpmLeftAlign,
		uintptr(cursor.X),
		uintptr(cursor.Y),
		0,
		uintptr(hwnd),
		0,
	)
	procPostMessage.Call(uintptr(hwnd), 0, 0, 0)
	if handler, ok := handlers[command]; ok {
		go handler()
	}
}

// StartTray creates the notification icon. menu is called whenever the menu is
// about to open; onShow is called on a left click or double click.
func StartTray(tooltip string, onShow func(), menu func() []TrayItem) (*Tray, error) {
	if err := startTrayLoop(); err != nil {
		return nil, err
	}
	tray := &Tray{onShow: onShow, menuFn: menu, ready: make(chan struct{})}
	result := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		instance, _, _ := procGetModuleHandle.Call(0)
		if err := registerTrayClass(windows.Handle(instance)); err != nil {
			result <- err
			return
		}
		hwnd, _, err := procCreateWindowEx.Call(
			0,
			uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(trayClass))),
			uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("Aral VPN"))),
			0, 0, 0, 0, 0,
			hwndMessage, 0, instance, 0,
		)
		if hwnd == 0 {
			result <- err
			return
		}
		tray.hwnd = windows.Handle(hwnd)
		traysMu.Lock()
		trays[tray.hwnd] = tray
		traysMu.Unlock()

		icon, _, _ := procLoadIcon.Call(0, idiApplication)
		if exe, exeErr := os.Executable(); exeErr == nil {
			var small windows.Handle
			if extracted, _, _ := procExtractIconEx.Call(
				uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(exe))),
				0, 0, uintptr(unsafe.Pointer(&small)), 1,
			); extracted > 0 && small != 0 {
				icon = uintptr(small)
			}
		}
		tray.icon = windows.Handle(icon)

		data := notifyIconData{
			HWnd:             tray.hwnd,
			UID:              1,
			UFlags:           nifMessage | nifIcon | nifTip,
			UCallbackMessage: wmTrayCallback,
			HIcon:            tray.icon,
		}
		data.CbSize = uint32(unsafe.Sizeof(data))
		copy(data.SzTip[:], windows.StringToUTF16(tooltip))

		added, _, addErr := procShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&data)))
		if added == 0 {
			result <- addErr
			return
		}
		tray.mu.Lock()
		tray.running = true
		tray.mu.Unlock()
		close(tray.ready)
		result <- nil

		var message msg
		for {
			ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&message)))
			procDispatchMessage.Call(uintptr(unsafe.Pointer(&message)))
		}
		procShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&data)))
		traysMu.Lock()
		delete(trays, tray.hwnd)
		traysMu.Unlock()
	}()
	return tray, <-result
}

// startTrayLoop is a hook so callers can fail fast; the loop lives in the
// goroutine above.
func startTrayLoop() error { return nil }

// SetTooltip updates the hover text of the icon.
func (t *Tray) SetTooltip(text string) {
	if t == nil || t.hwnd == 0 {
		return
	}
	data := notifyIconData{
		HWnd:   t.hwnd,
		UID:    1,
		UFlags: nifTip,
	}
	data.CbSize = uint32(unsafe.Sizeof(data))
	copy(data.SzTip[:], windows.StringToUTF16(text))
	procShellNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(&data)))
}

// Stop removes the icon and ends the message loop.
func (t *Tray) Stop() {
	if t == nil || t.hwnd == 0 {
		return
	}
	procPostMessage.Call(uintptr(t.hwnd), wmClose, 0, 0)
}

// ErrNeedsAdmin is returned when an operation requires elevation.
var ErrNeedsAdmin = errors.New("this feature needs administrator privileges")
