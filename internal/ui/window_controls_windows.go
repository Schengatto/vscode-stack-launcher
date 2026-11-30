//go:build windows

package ui

import "unsafe"

type controlSpec struct {
	class         string
	text          string
	style         uint32
	extendedStyle uint32
	x, y          int
	width, height int
	id            uintptr
}

func (w *launcherWindow) createControls() {
	w.addControl(controlSpec{class: "STATIC", text: "Stack / profile", style: ssLeft,
		x: 14, y: 12, width: 452, height: 18})
	w.list = w.addControl(controlSpec{class: "LISTBOX",
		style:         wsTabStop | wsVScroll | lbsNotify | lbsNoIntegralHeight,
		extendedStyle: wsExClientEdge, x: 14, y: 32, width: 452, height: 230, id: idList})
	w.addControl(controlSpec{class: "STATIC", text: "Project folder (leave empty for an empty window)", style: ssLeft,
		x: 14, y: 274, width: 452, height: 18})
	w.folder = w.addControl(controlSpec{class: "EDIT", style: wsTabStop | esAutoHScroll,
		extendedStyle: wsExClientEdge, x: 14, y: 294, width: 352, height: 25, id: idFolder})
	w.browse = w.addControl(controlSpec{class: "BUTTON", text: "Browse...", style: wsTabStop | bsPushButton,
		x: 374, y: 293, width: 92, height: 27, id: idBrowse})
	w.sync = w.addControl(controlSpec{class: "BUTTON", text: "Reinstall / update the profile extensions",
		style: wsTabStop | bsAutoCheckBox, x: 14, y: 328, width: 452, height: 22, id: idSync})
	w.status = w.addControl(controlSpec{class: "STATIC", text: "Pick a stack and press Open (or double-click it).",
		style: ssLeft, x: 14, y: 358, width: 452, height: 40, id: idStatus})
	w.custom = w.addControl(controlSpec{class: "BUTTON", text: "Customize stacks...",
		style: wsTabStop | wsGroup | bsPushButton, x: 14, y: 408, width: 150, height: 30, id: idCustomize})
	w.open = w.addControl(controlSpec{class: "BUTTON", text: "Open VS Code", style: wsTabStop | bsDefPushButton,
		x: 330, y: 408, width: 136, height: 30, id: idOK})
}

func (w *launcherWindow) addControl(spec controlSpec) uintptr {
	hwnd, _, _ := procCreateWindowExW.Call(
		uintptr(spec.extendedStyle),
		uintptr(unsafe.Pointer(utf16(spec.class))),
		uintptr(unsafe.Pointer(utf16(spec.text))),
		uintptr(wsChild|wsVisible|spec.style),
		uintptr(w.px(spec.x)), uintptr(w.px(spec.y)), uintptr(w.px(spec.width)), uintptr(w.px(spec.height)),
		w.hwnd, spec.id, w.hinst, 0)
	sendMessage(hwnd, wmSetFont, w.font, 1)
	return hwnd
}

func (w *launcherWindow) populateStacks() {
	for _, stack := range w.cfg.Stacks {
		sendMessage(w.list, lbAddString, 0, uintptr(unsafe.Pointer(utf16(stack.Name))))
	}
	sendMessage(w.list, lbSetCurSel, 0, 0)
	w.onSelect()
}
