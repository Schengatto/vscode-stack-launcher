//go:build windows

package ui

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/launcher"
)

const (
	windowClassName  = "VSCodeStackLauncher"
	goWinresIconName = "APP"
	firstIconID      = 1
	defaultDPI       = 96
	fontPointSize    = 12
	clientWidth      = 480
	clientHeight     = 452
	mainWindowStyle  = wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox
)

type launcherWindow struct {
	cfg          *config.Config
	presetFolder string
	hinst        uintptr
	hwnd         uintptr
	font         uintptr
	dpi          int
	list         uintptr
	folder       uintptr
	browse       uintptr
	sync         uintptr
	status       uintptr
	open         uintptr
	custom       uintptr
	busy         bool
	pending      *launcher.Plan
	installCh    chan error
}

var win *launcherWindow

func init() {
	runtime.LockOSThread()
}

func RunInteractive(cfg *config.Config, options Options) error {
	procSetProcessDPIAware.Call()
	enableVisualStyles()
	procCoInitializeEx.Call(0, coinitApartmentThreaded)

	win = &launcherWindow{cfg: cfg, presetFolder: options.Folder, dpi: defaultDPI, installCh: make(chan error, 1)}
	if err := win.create(); err != nil {
		return err
	}
	win.runMessageLoop()
	return nil
}

func (w *launcherWindow) create() error {
	w.hinst, _, _ = procGetModuleHandleW.Call(0)
	w.dpi = screenDPI()
	w.font = w.createFont()
	className := utf16(windowClassName)
	if err := w.registerWindowClass(className); err != nil {
		return err
	}
	if err := w.createMainWindow(className); err != nil {
		return err
	}
	w.createControls()
	w.populateStacks()
	procShowWindow.Call(w.hwnd, swShow)
	procUpdateWindow.Call(w.hwnd)
	procSetFocus.Call(w.list)
	return nil
}

func (w *launcherWindow) px(value int) int32 {
	return int32(value * w.dpi / defaultDPI)
}

func screenDPI() int {
	deviceContext, _, _ := procGetDC.Call(0)
	if deviceContext == 0 {
		return defaultDPI
	}
	defer procReleaseDC.Call(0, deviceContext)
	dpi, _, _ := procGetDeviceCaps.Call(deviceContext, logPixelsY)
	if dpi == 0 {
		return defaultDPI
	}
	return int(dpi)
}

func (w *launcherWindow) createFont() uintptr {
	font, _, _ := procCreateFontW.Call(
		uintptr(uint32(-w.px(fontPointSize))), 0, 0, 0, fwNormal, 0, 0, 0, defaultCharset, 0, 0, cleartypeQuality, 0,
		uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	return font
}

func (w *launcherWindow) loadAppIcon() uintptr {
	icon, _, _ := procLoadIconW.Call(w.hinst, uintptr(unsafe.Pointer(utf16(goWinresIconName))))
	if icon != 0 {
		return icon
	}
	icon, _, _ = procLoadIconW.Call(w.hinst, firstIconID)
	if icon != 0 {
		return icon
	}
	icon, _, _ = procLoadIconW.Call(0, idiApp)
	return icon
}

func (w *launcherWindow) registerWindowClass(className *uint16) error {
	icon := w.loadAppIcon()
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	windowClass := wndClassEx{
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     w.hinst,
		hIcon:         icon,
		hIconSm:       icon,
		hCursor:       cursor,
		hbrBackground: colorBtnFace + 1,
		lpszClassName: className,
	}
	windowClass.cbSize = uint32(unsafe.Sizeof(windowClass))
	if registered, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&windowClass))); registered == 0 {
		return fmt.Errorf("RegisterClassEx failed: %v", err)
	}
	return nil
}

func (w *launcherWindow) createMainWindow(className *uint16) error {
	width, height := w.windowSize()
	screenWidth, _, _ := procGetSystemMetrics.Call(smCxScreen)
	screenHeight, _, _ := procGetSystemMetrics.Call(smCyScreen)
	w.hwnd, _, _ = procCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16(windowTitle))),
		mainWindowStyle,
		uintptr((int32(screenWidth)-width)/2), uintptr((int32(screenHeight)-height)/2), uintptr(width), uintptr(height),
		0, 0, w.hinst, 0)
	if w.hwnd == 0 {
		return fmt.Errorf("could not create the launcher window")
	}
	return nil
}

func (w *launcherWindow) windowSize() (int32, int32) {
	bounds := rect{0, 0, w.px(clientWidth), w.px(clientHeight)}
	procAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&bounds)), mainWindowStyle, 0, 0)
	return bounds.right - bounds.left, bounds.bottom - bounds.top
}
