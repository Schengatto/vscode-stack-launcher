//go:build windows

package ui

import (
	"syscall"
	"unsafe"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/launcher"
)

const (
	vscodePickerTitle = "Select VS Code (Code.exe or code.cmd)"
	vscodeNotFoundMsg = "VS Code was not found on this computer.\n\nSelect its program file (Code.exe) in the next window."

	ofnNoChangeDir    = 0x00000008
	ofnPathMustExist  = 0x00000800
	ofnFileMustExist  = 0x00001000
	ofnExplorerStyle  = 0x00080000
	vscodePickerFlags = ofnNoChangeDir | ofnPathMustExist | ofnFileMustExist | ofnExplorerStyle
)

func (w *launcherWindow) newPlanAskingForVSCode(stack *config.Stack, forceSync bool) (*launcher.Plan, error) {
	return launcher.NewPlanAskingForVSCode(w.cfg, stack, getText(w.folder), forceSync, w.pickVSCodeExecutable)
}

func (w *launcherWindow) pickVSCodeExecutable() (string, bool) {
	messageBox(w.hwnd, vscodeNotFoundMsg, mbOK|mbIconInfo)
	selectedPath := make([]uint16, longPathBufferLength)
	filter := fileDialogFilter(
		"VS Code (Code.exe, code.cmd)", "Code.exe;code.cmd;Code - Insiders.exe;code-insiders.cmd;VSCodium.exe;codium.cmd",
		"All files", "*.*",
	)
	dialog := openFileName{
		hwndOwner:    w.hwnd,
		lpstrFilter:  &filter[0],
		nFilterIndex: 1,
		lpstrFile:    &selectedPath[0],
		nMaxFile:     uint32(len(selectedPath)),
		lpstrTitle:   utf16(vscodePickerTitle),
		flags:        vscodePickerFlags,
	}
	dialog.lStructSize = uint32(unsafe.Sizeof(dialog))
	accepted, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&dialog)))
	if accepted == 0 {
		return "", false
	}
	return syscall.UTF16ToString(selectedPath), true
}

func fileDialogFilter(descriptionsAndPatterns ...string) []uint16 {
	var buffer []uint16
	for _, part := range descriptionsAndPatterns {
		encodedPart, _ := syscall.UTF16FromString(part)
		buffer = append(buffer, encodedPart...)
	}
	return append(buffer, 0)
}
