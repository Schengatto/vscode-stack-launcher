//go:build windows

package console

import (
	"os"
	"syscall"
)

const attachParentProcess = ^uint32(0)

var procAttachConsole = syscall.NewLazyDLL("kernel32.dll").NewProc("AttachConsole")

func AttachToParent() {
	attached, _, _ := procAttachConsole.Call(uintptr(attachParentProcess))
	if attached == 0 {
		return
	}
	if consoleOutput, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
		os.Stdout = consoleOutput
		os.Stderr = consoleOutput
	}
}
