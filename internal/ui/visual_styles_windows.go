//go:build windows

package ui

import (
	"os"
	"path/filepath"
	"unsafe"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
)

const commonControlsV6Manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <dependency>
    <dependentAssembly>
      <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0"
        processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
    </dependentAssembly>
  </dependency>
</assembly>`

func enableVisualStyles() {
	activateCommonControlsV6()
	initializeStandardControls()
}

func activateCommonControlsV6() {
	manifestPath := filepath.Join(os.TempDir(), config.AppName+"-comctl6.manifest")
	if err := os.WriteFile(manifestPath, []byte(commonControlsV6Manifest), 0o644); err != nil {
		return
	}
	activationContext := actCtx{lpSource: utf16(manifestPath)}
	activationContext.cbSize = uint32(unsafe.Sizeof(activationContext))
	handle, _, _ := procCreateActCtxW.Call(uintptr(unsafe.Pointer(&activationContext)))
	if handle == 0 || handle == invalidHandleValue {
		return
	}
	var cookie uintptr
	procActivateActCtx.Call(handle, uintptr(unsafe.Pointer(&cookie)))
}

func initializeStandardControls() {
	controls := initCommonControlsEx{dwICC: iccStandardClasses}
	controls.dwSize = uint32(unsafe.Sizeof(controls))
	procInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&controls)))
}
