//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

// The launcher window is built directly on the Win32 API, so the executable
// has no dependencies and no console window.

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")

	procRegisterClassExW     = user32.NewProc("RegisterClassExW")
	procCreateWindowExW      = user32.NewProc("CreateWindowExW")
	procDefWindowProcW       = user32.NewProc("DefWindowProcW")
	procDestroyWindow        = user32.NewProc("DestroyWindow")
	procPostQuitMessage      = user32.NewProc("PostQuitMessage")
	procGetMessageW          = user32.NewProc("GetMessageW")
	procTranslateMessage     = user32.NewProc("TranslateMessage")
	procDispatchMessageW     = user32.NewProc("DispatchMessageW")
	procIsDialogMessageW     = user32.NewProc("IsDialogMessageW")
	procSendMessageW         = user32.NewProc("SendMessageW")
	procPostMessageW         = user32.NewProc("PostMessageW")
	procShowWindow           = user32.NewProc("ShowWindow")
	procUpdateWindow         = user32.NewProc("UpdateWindow")
	procSetWindowTextW       = user32.NewProc("SetWindowTextW")
	procGetWindowTextW       = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW = user32.NewProc("GetWindowTextLengthW")
	procEnableWindow         = user32.NewProc("EnableWindow")
	procSetFocus             = user32.NewProc("SetFocus")
	procMessageBoxW          = user32.NewProc("MessageBoxW")
	procLoadCursorW          = user32.NewProc("LoadCursorW")
	procLoadIconW            = user32.NewProc("LoadIconW")
	procGetSystemMetrics     = user32.NewProc("GetSystemMetrics")
	procAdjustWindowRectEx   = user32.NewProc("AdjustWindowRectEx")
	procSetProcessDPIAware   = user32.NewProc("SetProcessDPIAware")
	procGetDC                = user32.NewProc("GetDC")
	procReleaseDC            = user32.NewProc("ReleaseDC")
	procGetDeviceCaps        = gdi32.NewProc("GetDeviceCaps")
	procCreateFontW          = gdi32.NewProc("CreateFontW")
	procGetModuleHandleW     = kernel32.NewProc("GetModuleHandleW")
	procAttachConsole        = kernel32.NewProc("AttachConsole")
	procCreateActCtxW        = kernel32.NewProc("CreateActCtxW")
	procActivateActCtx       = kernel32.NewProc("ActivateActCtx")
	procSHBrowseForFolderW   = shell32.NewProc("SHBrowseForFolderW")
	procSHGetPathFromIDListW = shell32.NewProc("SHGetPathFromIDListW")
	procCoInitializeEx       = ole32.NewProc("CoInitializeEx")
	procCoTaskMemFree        = ole32.NewProc("CoTaskMemFree")
	procInitCommonControlsEx = comctl32.NewProc("InitCommonControlsEx")
)

const (
	wsOverlapped   = 0x00000000
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsMinimizeBox  = 0x00020000
	wsChild        = 0x40000000
	wsVisible      = 0x10000000
	wsTabStop      = 0x00010000
	wsGroup        = 0x00020000
	wsVScroll      = 0x00200000
	wsExClientEdge = 0x00000200

	lbsNotify           = 0x0001
	lbsNoIntegralHeight = 0x0100
	esAutoHScroll       = 0x0080
	bsPushButton        = 0x0000
	bsDefPushButton     = 0x0001
	bsAutoCheckBox      = 0x0003
	ssLeft              = 0x0000

	wmDestroy  = 0x0002
	wmClose    = 0x0010
	wmSetFont  = 0x0030
	wmCommand  = 0x0111
	wmApp      = 0x8000
	wmInstDone = wmApp + 1

	lbAddString  = 0x0180
	lbSetCurSel  = 0x0186
	lbGetCurSel  = 0x0188
	lbnSelChange = 1
	lbnDblClk    = 2
	bnClicked    = 0
	bmGetCheck   = 0x00F0
	bstChecked   = 1

	idOK        = 1
	idCancel    = 2
	idList      = 100
	idFolder    = 101
	idBrowse    = 102
	idSync      = 103
	idStatus    = 104
	idCustomize = 105

	swShow       = 5
	colorBtnFace = 15
	idcArrow     = 32512
	idiApp       = 32512
	logPixelsY   = 90

	mbOK            = 0x00000000
	mbIconError     = 0x00000010
	mbIconInfo      = 0x00000040
	mbSetForeground = 0x00010000

	bifReturnOnlyFSDirs = 0x0001
	bifEditBox          = 0x0010
	bifNewDialogStyle   = 0x0040
	bffmInitialized     = 1
	bffmSetSelectionW   = 0x0400 + 103
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type point struct{ x, y int32 }

type msg struct {
	hwnd     uintptr
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       point
	lPrivate uint32
}

type rect struct{ left, top, right, bottom int32 }

type browseInfo struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

type actCtx struct {
	cbSize                 uint32
	dwFlags                uint32
	lpSource               *uint16
	wProcessorArchitecture uint16
	wLangID                uint16
	lpAssemblyDirectory    *uint16
	lpResourceName         *uint16
	lpApplicationName      *uint16
	hModule                uintptr
}

type initCommonControlsEx struct {
	dwSize uint32
	dwICC  uint32
}

func init() {
	// All window calls must happen on the same OS thread.
	runtime.LockOSThread()
}

func utf16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func sendMessage(hwnd uintptr, m uint32, w, l uintptr) uintptr {
	r, _, _ := procSendMessageW.Call(hwnd, uintptr(m), w, l)
	return r
}

func messageBox(owner uintptr, text string, flags uint32) {
	procMessageBoxW.Call(owner, uintptr(unsafe.Pointer(utf16(text))),
		uintptr(unsafe.Pointer(utf16("VS Code Stack Launcher"))), uintptr(flags|mbSetForeground))
}

func showFatal(err error) {
	messageBox(0, err.Error(), mbOK|mbIconError)
	os.Exit(1)
}

// enableVisualStyles activates Common Controls v6 so buttons, lists and
// text boxes use the modern Windows look even without an embedded manifest.
func enableVisualStyles() {
	const manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <dependency>
    <dependentAssembly>
      <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0"
        processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
    </dependentAssembly>
  </dependency>
</assembly>`
	path := filepath.Join(os.TempDir(), appName+"-comctl6.manifest")
	if err := os.WriteFile(path, []byte(manifest), 0o644); err == nil {
		ctx := actCtx{lpSource: utf16(path)}
		ctx.cbSize = uint32(unsafe.Sizeof(ctx))
		h, _, _ := procCreateActCtxW.Call(uintptr(unsafe.Pointer(&ctx)))
		if h != 0 && h != ^uintptr(0) {
			var cookie uintptr
			procActivateActCtx.Call(h, uintptr(unsafe.Pointer(&cookie)))
		}
	}
	icc := initCommonControlsEx{dwICC: 0x00004000} // ICC_STANDARD_CLASSES
	icc.dwSize = uint32(unsafe.Sizeof(icc))
	procInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc)))
}

// ------------------------------------------------------------------ launcher window

type launcherWindow struct {
	cfg       *Config
	hinst     uintptr
	hwnd      uintptr
	font      uintptr
	dpi       int
	list      uintptr
	folder    uintptr
	browse    uintptr
	sync      uintptr
	status    uintptr
	open      uintptr
	custom    uintptr
	busy      bool
	pending   *Plan
	installCh chan error
}

var win *launcherWindow

func (w *launcherWindow) px(v int) int32 { return int32(v * w.dpi / 96) }

func (w *launcherWindow) control(class, text string, style, exStyle uint32, x, y, cx, cy int, id uintptr) uintptr {
	h, _, _ := procCreateWindowExW.Call(
		uintptr(exStyle),
		uintptr(unsafe.Pointer(utf16(class))),
		uintptr(unsafe.Pointer(utf16(text))),
		uintptr(wsChild|wsVisible|style),
		uintptr(w.px(x)), uintptr(w.px(y)), uintptr(w.px(cx)), uintptr(w.px(cy)),
		w.hwnd, id, w.hinst, 0)
	sendMessage(h, wmSetFont, w.font, 1)
	return h
}

func getText(h uintptr) string {
	n, _, _ := procGetWindowTextLengthW.Call(h)
	buf := make([]uint16, n+1)
	procGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func setText(h uintptr, s string) {
	procSetWindowTextW.Call(h, uintptr(unsafe.Pointer(utf16(s))))
}

func enable(h uintptr, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	procEnableWindow.Call(h, v)
}

func runInteractive(cfg *Config, _ options) error {
	procSetProcessDPIAware.Call()
	enableVisualStyles()
	procCoInitializeEx.Call(0, 0x2) // COINIT_APARTMENTTHREADED, for the folder picker

	w := &launcherWindow{cfg: cfg, dpi: 96, installCh: make(chan error, 1)}
	win = w
	w.hinst, _, _ = procGetModuleHandleW.Call(0)

	if hdc, _, _ := procGetDC.Call(0); hdc != 0 {
		if d, _, _ := procGetDeviceCaps.Call(hdc, logPixelsY); d > 0 {
			w.dpi = int(d)
		}
		procReleaseDC.Call(0, hdc)
	}
	w.font, _, _ = procCreateFontW.Call(
		uintptr(uint32(-w.px(12))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(utf16("Segoe UI"))))

	className := utf16("VSCodeStackLauncher")
	// Icon embedded at build time (go-winres names it "APP"), else the default one.
	icon, _, _ := procLoadIconW.Call(w.hinst, uintptr(unsafe.Pointer(utf16("APP"))))
	if icon == 0 {
		icon, _, _ = procLoadIconW.Call(w.hinst, 1)
	}
	if icon == 0 {
		icon, _, _ = procLoadIconW.Call(0, idiApp)
	}
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	wc := wndClassEx{
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     w.hinst,
		hIcon:         icon,
		hIconSm:       icon,
		hCursor:       cursor,
		hbrBackground: colorBtnFace + 1,
		lpszClassName: className,
	}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	if r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx failed: %v", err)
	}

	const style = wsOverlapped | wsCaption | wsSysMenu | wsMinimizeBox
	clientW, clientH := 480, 452
	r := rect{0, 0, w.px(clientW), w.px(clientH)}
	procAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), style, 0, 0)
	width, height := r.right-r.left, r.bottom-r.top
	sw, _, _ := procGetSystemMetrics.Call(0)
	sh, _, _ := procGetSystemMetrics.Call(1)

	w.hwnd, _, _ = procCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16("VS Code Stack Launcher"))),
		style,
		uintptr((int32(sw)-width)/2), uintptr((int32(sh)-height)/2), uintptr(width), uintptr(height),
		0, 0, w.hinst, 0)
	if w.hwnd == 0 {
		return fmt.Errorf("could not create the launcher window")
	}

	w.control("STATIC", "Stack / profile", ssLeft, 0, 14, 12, 452, 18, 0)
	w.list = w.control("LISTBOX", "", wsTabStop|wsVScroll|lbsNotify|lbsNoIntegralHeight, wsExClientEdge, 14, 32, 452, 230, idList)
	w.control("STATIC", "Project folder (leave empty for an empty window)", ssLeft, 0, 14, 274, 452, 18, 0)
	w.folder = w.control("EDIT", "", wsTabStop|esAutoHScroll, wsExClientEdge, 14, 294, 352, 25, idFolder)
	w.browse = w.control("BUTTON", "Browse...", wsTabStop|bsPushButton, 0, 374, 293, 92, 27, idBrowse)
	w.sync = w.control("BUTTON", "Reinstall / update the profile extensions", wsTabStop|bsAutoCheckBox, 0, 14, 328, 452, 22, idSync)
	w.status = w.control("STATIC", "Pick a stack and press Open (or double-click it).", ssLeft, 0, 14, 358, 452, 40, idStatus)
	w.custom = w.control("BUTTON", "Customize stacks...", wsTabStop|wsGroup|bsPushButton, 0, 14, 408, 150, 30, idCustomize)
	w.open = w.control("BUTTON", "Open VS Code", wsTabStop|bsDefPushButton, 0, 330, 408, 136, 30, idOK)

	for _, s := range cfg.Stacks {
		sendMessage(w.list, lbAddString, 0, uintptr(unsafe.Pointer(utf16(s.Name))))
	}
	sendMessage(w.list, lbSetCurSel, 0, 0)
	w.onSelect()

	procShowWindow.Call(w.hwnd, swShow)
	procUpdateWindow.Call(w.hwnd)
	procSetFocus.Call(w.list)

	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if r, _, _ := procIsDialogMessageW.Call(w.hwnd, uintptr(unsafe.Pointer(&m))); r != 0 {
			continue
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

func wndProc(hwnd, message, wParam, lParam uintptr) uintptr {
	w := win
	switch message {
	case wmCommand:
		id, code := wParam&0xFFFF, (wParam>>16)&0xFFFF
		switch id {
		case idList:
			if code == lbnSelChange {
				w.onSelect()
			} else if code == lbnDblClk {
				w.onOpen()
			}
		case idBrowse:
			if code == bnClicked {
				w.onBrowse()
			}
		case idCustomize:
			if code == bnClicked {
				w.onCustomize()
			}
		case idOK:
			w.onOpen()
		case idCancel:
			if !w.busy {
				procDestroyWindow.Call(hwnd)
			}
		}
		return 0
	case wmInstDone:
		w.onInstallDone()
		return 0
	case wmClose:
		if !w.busy {
			procDestroyWindow.Call(hwnd)
		}
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, message, wParam, lParam)
	return r
}

func (w *launcherWindow) selected() *Stack {
	i := int32(sendMessage(w.list, lbGetCurSel, 0, 0))
	if i < 0 || int(i) >= len(w.cfg.Stacks) {
		return nil
	}
	return w.cfg.Stacks[i]
}

func (w *launcherWindow) onSelect() {
	if st := w.selected(); st != nil {
		setText(w.folder, LastFolder(st))
	}
}

func (w *launcherWindow) setBusy(busy bool) {
	w.busy = busy
	for _, h := range []uintptr{w.list, w.folder, w.browse, w.sync, w.open, w.custom} {
		enable(h, !busy)
	}
}

func (w *launcherWindow) onOpen() {
	if w.busy {
		return
	}
	st := w.selected()
	if st == nil {
		setText(w.status, "Pick a stack first.")
		return
	}
	forceSync := sendMessage(w.sync, bmGetCheck, 0, 0) == bstChecked
	plan, err := NewPlan(w.cfg, st, getText(w.folder), forceSync)
	if err != nil {
		messageBox(w.hwnd, err.Error(), mbOK|mbIconError)
		return
	}
	if !plan.NeedsInstall {
		w.finish(plan)
		return
	}
	w.setBusy(true)
	w.pending = plan
	setText(w.status, plan.InstallMessage())
	go func() {
		w.installCh <- plan.Install()
		procPostMessageW.Call(w.hwnd, wmInstDone, 0, 0)
	}()
}

func (w *launcherWindow) onInstallDone() {
	err := <-w.installCh
	w.setBusy(false)
	if err != nil {
		setText(w.status, "The extensions could not be installed.")
		messageBox(w.hwnd, err.Error(), mbOK|mbIconError)
		return
	}
	w.finish(w.pending)
}

func (w *launcherWindow) finish(plan *Plan) {
	setText(w.status, "Opening VS Code...")
	if err := plan.Open(); err != nil {
		messageBox(w.hwnd, "Could not start VS Code: "+err.Error(), mbOK|mbIconError)
		return
	}
	procDestroyWindow.Call(w.hwnd)
}

var browseCallback = syscall.NewCallback(func(hwnd, message, lParam, data uintptr) uintptr {
	if message == bffmInitialized && data != 0 {
		sendMessage(hwnd, bffmSetSelectionW, 1, data)
	}
	return 0
})

func (w *launcherWindow) onBrowse() {
	start := getText(w.folder)
	if start == "" {
		start, _ = os.UserHomeDir()
	}
	startPtr := utf16(start)
	display := make([]uint16, 260)
	bi := browseInfo{
		hwndOwner:      w.hwnd,
		pszDisplayName: &display[0],
		lpszTitle:      utf16("Choose the project folder"),
		ulFlags:        bifReturnOnlyFSDirs | bifNewDialogStyle | bifEditBox,
		lpfn:           browseCallback,
		lParam:         uintptr(unsafe.Pointer(startPtr)),
	}
	pidl, _, _ := procSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	runtime.KeepAlive(startPtr)
	if pidl == 0 {
		return
	}
	defer procCoTaskMemFree.Call(pidl)
	path := make([]uint16, 1024)
	if r, _, _ := procSHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&path[0]))); r != 0 {
		setText(w.folder, syscall.UTF16ToString(path))
	}
}

func (w *launcherWindow) onCustomize() {
	path, err := ensureUserConfig()
	if err != nil {
		messageBox(w.hwnd, "Could not create stacks.conf: "+err.Error(), mbOK|mbIconError)
		return
	}
	if err := exec.Command("notepad.exe", path).Start(); err != nil {
		messageBox(w.hwnd, "Open this file to customize your stacks:\n"+path, mbOK|mbIconInfo)
		return
	}
	setText(w.status, "Edit and save stacks.conf, then reopen the launcher to see your changes.")
}
