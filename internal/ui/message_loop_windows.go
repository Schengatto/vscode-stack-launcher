//go:build windows

package ui

import "unsafe"

func (w *launcherWindow) runMessageLoop() {
	var message msg
	for getMessage(&message) {
		if isDialogMessage(w.hwnd, &message) {
			continue
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&message)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&message)))
	}
}

func getMessage(message *msg) bool {
	result, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(message)), 0, 0, 0)
	return int32(result) > 0
}

func isDialogMessage(hwnd uintptr, message *msg) bool {
	handled, _, _ := procIsDialogMessageW.Call(hwnd, uintptr(unsafe.Pointer(message)))
	return handled != 0
}

func wndProc(hwnd, message, wParam, lParam uintptr) uintptr {
	switch message {
	case wmCommand:
		win.onCommand(hwnd, lowWord(wParam), highWord(wParam))
	case wmInstDone:
		win.onInstallDone()
	case wmClose:
		win.closeUnlessBusy(hwnd)
	case wmDestroy:
		procPostQuitMessage.Call(0)
	default:
		result, _, _ := procDefWindowProcW.Call(hwnd, message, wParam, lParam)
		return result
	}
	return 0
}

func (w *launcherWindow) onCommand(hwnd, controlID, notification uintptr) {
	switch {
	case controlID == idList && notification == lbnSelChange:
		w.onSelect()
	case controlID == idList && notification == lbnDblClk:
		w.onOpen()
	case controlID == idBrowse && notification == bnClicked:
		w.onBrowse()
	case controlID == idCustomize && notification == bnClicked:
		w.onCustomize()
	case controlID == idOK:
		w.onOpen()
	case controlID == idCancel:
		w.closeUnlessBusy(hwnd)
	}
}

func (w *launcherWindow) closeUnlessBusy(hwnd uintptr) {
	if !w.busy {
		procDestroyWindow.Call(hwnd)
	}
}
