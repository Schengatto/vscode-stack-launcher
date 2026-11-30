//go:build windows

package ui

import (
	"os"
	"syscall"
	"unsafe"
)

func ShowFatal(err error) {
	messageBox(0, err.Error(), mbOK|mbIconError)
	os.Exit(1)
}

func utf16(text string) *uint16 {
	pointer, _ := syscall.UTF16PtrFromString(text)
	return pointer
}

func sendMessage(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	result, _, _ := procSendMessageW.Call(hwnd, uintptr(message), wParam, lParam)
	return result
}

func messageBox(owner uintptr, text string, flags uint32) {
	procMessageBoxW.Call(owner, uintptr(unsafe.Pointer(utf16(text))),
		uintptr(unsafe.Pointer(utf16(windowTitle))), uintptr(flags|mbSetForeground))
}

func getText(hwnd uintptr) string {
	length, _, _ := procGetWindowTextLengthW.Call(hwnd)
	buffer := make([]uint16, length+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buffer[0])), length+1)
	return syscall.UTF16ToString(buffer)
}

func setText(hwnd uintptr, text string) {
	procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(utf16(text))))
}

func enable(hwnd uintptr, enabled bool) {
	procEnableWindow.Call(hwnd, boolToUintptr(enabled))
}

func boolToUintptr(value bool) uintptr {
	if value {
		return 1
	}
	return 0
}

func lowWord(value uintptr) uintptr {
	return value & 0xFFFF
}

func highWord(value uintptr) uintptr {
	return (value >> 16) & 0xFFFF
}
