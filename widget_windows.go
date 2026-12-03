//go:build windows

package main

import (
	"errors"
	"math"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// The floating desktop widget is a small natively drawn Win32 window: a round,
// always-on-top button that sits beside the desktop, can be dragged anywhere
// and toggles the tunnel on click.
const (
	widgetClass  = "AralVPNWidget"
	widgetSize   = 84
	widgetMargin = 28

	wmDestroy      = 0x0002
	wmPaint        = 0x000F
	wmClose        = 0x0010
	wmNCHitTest    = 0x0084
	wmNCLButtonUp  = 0x00A2
	wmNCLButtonDbl = 0x00A3
	wmNCRButtonUp  = 0x00A5
	wmAppState     = 0x8001
	wmAppQuit      = 0x8002

	htCaption = 2

	wsPopup   = 0x80000000
	wsVisible = 0x10000000

	wsExTopmost    = 0x00000008
	wsExToolwin    = 0x00000080
	wsExNoActivate = 0x08000000

	smCxScreen = 0
	smCyScreen = 1

	psSolid = 0
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")

	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessageW = user32.NewProc("DispatchMessageW")
	procPostMessageW     = user32.NewProc("PostMessageW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procShowWindow       = user32.NewProc("ShowWindow")
	procUpdateWindow     = user32.NewProc("UpdateWindow")
	procInvalidateRect   = user32.NewProc("InvalidateRect")
	procGetClientRect    = user32.NewProc("GetClientRect")
	procBeginPaint       = user32.NewProc("BeginPaint")
	procEndPaint         = user32.NewProc("EndPaint")
	procGetSystemMetrics = user32.NewProc("GetSystemMetrics")
	procSetWindowPos     = user32.NewProc("SetWindowPos")
	procLoadCursorW      = user32.NewProc("LoadCursorW")
	procFillRect         = user32.NewProc("FillRect")

	procCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	procCreatePen        = gdi32.NewProc("CreatePen")
	procSelectObject     = gdi32.NewProc("SelectObject")
	procDeleteObject     = gdi32.NewProc("DeleteObject")
	procEllipse          = gdi32.NewProc("Ellipse")
	procMoveToEx         = gdi32.NewProc("MoveToEx")
	procLineTo           = gdi32.NewProc("LineTo")
	procSetBkMode        = gdi32.NewProc("SetBkMode")
)

type wndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menuName   *uint16
	className  *uint16
	iconSmall  uintptr
}

type point struct {
	x int32
	y int32
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

type rect struct {
	left   int32
	top    int32
	right  int32
	bottom int32
}

type paintStruct struct {
	hdc       uintptr
	erase     int32
	paint     rect
	restore   int32
	incUpdate int32
	reserved  [32]byte
}

type widgetState struct {
	mu        sync.Mutex
	app       *App
	hwnd      uintptr
	connected bool
	busy      bool
	theme     string
	nodeName  string
	thread    uintptr
	stopOnce  sync.Once
}

var (
	widget          = &widgetState{}
	widgetProcFn    = syscall.NewCallback(widgetProc)
	widgetVisible   bool
	widgetVisibleMu sync.Mutex
)

// startWidget creates the floating window on its own OS thread.
func startWidget(app *App) error {
	widgetVisibleMu.Lock()
	defer widgetVisibleMu.Unlock()
	if widgetVisible {
		return nil
	}

	widget.mu.Lock()
	if widget.app == nil {
		widget.app = app
	}
	if app.store != nil {
		widget.theme = app.store.Snapshot().Settings.Theme
	}
	widget.mu.Unlock()

	ready := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		err := createWidgetWindow(ready)
		if err != nil {
			return
		}
		var m msg
		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()

	select {
	case err := <-ready:
		if err != nil {
			return err
		}
		widgetVisible = true
		return nil
	case <-time.After(2 * time.Second):
		return errors.New("the desktop widget did not start in time")
	}
}

func createWidgetWindow(ready chan<- error) error {
	defer func() {
		if r := recover(); r != nil {
			ready <- errors.New("the desktop widget could not start")
		}
	}()

	hInstance, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString(widgetClass)
	cursor, _, _ := procLoadCursorW.Call(0, 32512) // IDC_ARROW

	wc := wndClassEx{
		style:      0x0020, // CS_OWNDC
		wndProc:    widgetProcFn,
		instance:   hInstance,
		cursor:     cursor,
		background: 0,
		className:  className,
	}
	wc.size = uint32(unsafe.Sizeof(wc))
	if atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 {
		_ = err
	}

	title, _ := syscall.UTF16PtrFromString("Aral VPN")
	sw, _, _ := procGetSystemMetrics.Call(smCxScreen)
	sh, _, _ := procGetSystemMetrics.Call(smCyScreen)
	x := int(sw) - widgetSize - widgetMargin
	y := int(sh) - widgetSize - widgetMargin - 48

	hwnd, _, err := procCreateWindowExW.Call(
		wsExTopmost|wsExToolwin|wsExNoActivate,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsPopup|wsVisible,
		uintptr(x), uintptr(y), widgetSize, widgetSize,
		0, 0, hInstance, 0,
	)
	if hwnd == 0 {
		ready <- errors.New("creating the desktop widget failed: " + err.Error())
		return errors.New("creating the desktop widget failed")
	}
	widget.mu.Lock()
	widget.hwnd = hwnd
	widget.mu.Unlock()

	procShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
	procUpdateWindow.Call(hwnd)
	ready <- nil
	return nil
}

// stopWidget closes the floating window.
func stopWidget() {
	widgetVisibleMu.Lock()
	visible := widgetVisible
	widgetVisible = false
	widgetVisibleMu.Unlock()
	if !visible {
		return
	}
	widget.mu.Lock()
	hwnd := widget.hwnd
	widget.hwnd = 0
	widget.mu.Unlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmAppQuit, 0, 0)
	}
}

// widgetSetState refreshes the widget colours and its tooltip state.
func widgetSetState(connected bool, nodeName string, coreReady bool) {
	widget.mu.Lock()
	widget.connected = connected
	widget.nodeName = nodeName
	widget.busy = !coreReady
	theme := widget.theme
	if widget.app != nil {
		theme = widget.app.store.Snapshot().Settings.Theme
		widget.theme = theme
	}
	hwnd := widget.hwnd
	widget.mu.Unlock()
	if hwnd != 0 {
		procInvalidateRect.Call(hwnd, 0, 1)
	}
}

func widgetProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmNCHitTest:
		return htCaption
	case wmNCLButtonUp:
		go toggleFromWidget()
		return 0
	case wmNCLButtonDbl, wmNCRButtonUp:
		go showMainWindow()
		return 0
	case wmAppState:
		procInvalidateRect.Call(hwnd, 0, 1)
		return 0
	case wmAppQuit:
		procDestroyWindow.Call(hwnd)
		procPostQuitMessage.Call(0)
		return 0
	case wmDestroy:
		widget.mu.Lock()
		widget.hwnd = 0
		widget.mu.Unlock()
		return 0
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmPaint:
		paintWidget(hwnd)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return ret
}

func paintWidget(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	var rc rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	w := int(rc.right)
	h := int(rc.bottom)
	if w <= 0 || h <= 0 {
		return
	}

	widget.mu.Lock()
	connected := widget.connected
	busy := widget.busy
	light := widget.theme == "light"
	widget.mu.Unlock()

	var bg, ring, glyph uintptr
	switch {
	case light:
		bg = rgb(250, 246, 240)
		ring = rgb(111, 78, 55)
		glyph = rgb(44, 27, 18)
	case connected:
		bg = rgb(56, 34, 22)
		ring = rgb(201, 179, 155)
		glyph = rgb(250, 246, 240)
	default:
		bg = rgb(32, 21, 14)
		ring = rgb(111, 78, 55)
		glyph = rgb(201, 179, 155)
	}
	if busy && !connected {
		glyph = rgb(150, 126, 106)
	}

	// Outer glow when the tunnel is up.
	if connected {
		glow := createBrush(rgb(60, 40, 27))
		if glow != 0 {
			fillRect(hdc, rc, glow)
			deleteObject(glow)
		}
	}

	brush := createBrush(bg)
	pen := createPen(ring, 2)
	oldBrush := selectObject(hdc, brush)
	oldPen := selectObject(hdc, pen)
	ellipse(hdc, 0, 0, w-1, h-1)

	// Inner ring for depth.
	inner := createPen(ring, 1)
	selectObject(hdc, inner)
	ellipse(hdc, 5, 5, w-6, h-6)

	// Power glyph: a circle with a gap at the top plus a vertical stroke.
	cx := float64(w) / 2
	cy := float64(h) / 2
	r := float64(w) * 0.2
	glyphPen := createPen(glyph, 3)
	selectObject(hdc, glyphPen)

	start := 300.0
	end := 600.0
	steps := 48
	px := cx + r*math.Cos(start*math.Pi/180)
	py := cy + r*math.Sin(start*math.Pi/180)
	moveTo(hdc, int(px), int(py))
	for i := 1; i <= steps; i++ {
		a := start + (end-start)*float64(i)/float64(steps)
		x := cx + r*math.Cos(a*math.Pi/180)
		y := cy + r*math.Sin(a*math.Pi/180)
		lineTo(hdc, int(x), int(y))
	}
	moveTo(hdc, int(cx), int(cy-r*0.95))
	lineTo(hdc, int(cx), int(cy-r*0.1))

	selectObject(hdc, oldPen)
	selectObject(hdc, oldBrush)
	deleteObject(brush)
	deleteObject(pen)
	deleteObject(inner)
	deleteObject(glyphPen)
}

func toggleFromWidget() {
	widget.mu.Lock()
	app := widget.app
	widget.busy = true
	hwnd := widget.hwnd
	widget.mu.Unlock()
	if hwnd != 0 {
		procInvalidateRect.Call(hwnd, 0, 1)
	}
	if app == nil {
		return
	}
	if err := app.ToggleConnection(); err != nil {
		wruntime.LogErrorf(app.ctx, "widget toggle failed: %v", err)
	}
	widget.mu.Lock()
	widget.busy = false
	widget.mu.Unlock()
	if hwnd != 0 {
		procInvalidateRect.Call(hwnd, 0, 1)
	}
}

func showMainWindow() {
	widget.mu.Lock()
	app := widget.app
	widget.mu.Unlock()
	if app == nil || app.ctx == nil {
		return
	}
	wruntime.WindowUnminimise(app.ctx)
	wruntime.WindowShow(app.ctx)
	wruntime.WindowSetAlwaysOnTop(app.ctx, false)
}

func (a *App) startWidget() {
	if a.store == nil {
		return
	}
	if a.store.Snapshot().Settings.WidgetHidden {
		return
	}
	if err := startWidget(a); err != nil {
		wruntime.LogErrorf(a.ctx, "desktop widget: %v", err)
	}
}

/* ---------- thin Win32 helpers ---------- */

func rgb(r, g, b uint8) uintptr {
	return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16
}

func createBrush(color uintptr) uintptr {
	h, _, _ := procCreateSolidBrush.Call(color)
	return h
}

func createPen(color uintptr, width int) uintptr {
	h, _, _ := procCreatePen.Call(psSolid, uintptr(width), color)
	return h
}

func selectObject(hdc, obj uintptr) uintptr {
	old, _, _ := procSelectObject.Call(hdc, obj)
	return old
}

func deleteObject(obj uintptr) {
	if obj != 0 {
		procDeleteObject.Call(obj)
	}
}

func ellipse(hdc uintptr, l, t, r, b int) {
	procEllipse.Call(hdc, uintptr(l), uintptr(t), uintptr(r), uintptr(b))
}

func fillRect(hdc uintptr, rc rect, brush uintptr) {
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), brush)
}

func moveTo(hdc uintptr, x, y int) {
	procMoveToEx.Call(hdc, uintptr(x), uintptr(y), 0)
}

func lineTo(hdc uintptr, x, y int) {
	procLineTo.Call(hdc, uintptr(x), uintptr(y))
}

var procPostQuitMessage = user32.NewProc("PostQuitMessage")
