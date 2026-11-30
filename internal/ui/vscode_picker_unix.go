//go:build !windows

package ui

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/launcher"
)

const vscodePickerTitle = "VS Code was not found: select its executable"

func newPlanAskingForVSCode(tool string, cfg *config.Config, stack *config.Stack, folder string, forceSync bool) (*launcher.Plan, error) {
	pick := func() (string, bool) {
		selectedPath, err := pickVSCodeExecutable(tool)
		return selectedPath, err == nil && selectedPath != ""
	}
	return launcher.NewPlanAskingForVSCode(cfg, stack, folder, forceSync, pick)
}

func pickVSCodeExecutable(tool string) (string, error) {
	home, _ := os.UserHomeDir()
	switch tool {
	case zenityTool:
		return dialogOutput(exec.Command(zenityTool, "--file-selection", "--title="+vscodePickerTitle, "--filename="+home+"/"))
	case kdialogTool:
		return dialogOutput(exec.Command(kdialogTool, "--title", vscodePickerTitle, "--getopenfilename", home))
	case osascriptTool:
		return appleScriptPickVSCode()
	default:
		fmt.Fprint(os.Stderr, "VS Code was not found. Path to its executable: ")
		return readInputLine()
	}
}
