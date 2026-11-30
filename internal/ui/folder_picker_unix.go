//go:build !windows

package ui

import (
	"fmt"
	"os"
	"os/exec"
)

const folderPickerTitle = "Choose the project folder"

func pickFolder(tool, start string) (string, error) {
	switch tool {
	case zenityTool:
		return dialogOutput(exec.Command(zenityTool, "--file-selection", "--directory",
			"--title="+folderPickerTitle, "--filename="+start+"/"))
	case kdialogTool:
		return dialogOutput(exec.Command(kdialogTool, "--title", folderPickerTitle,
			"--getexistingdirectory", start))
	case osascriptTool:
		return appleScriptPickFolder(start)
	default:
		return promptFolder(start)
	}
}

func promptFolder(defaultFolder string) (string, error) {
	fmt.Fprintf(os.Stderr, "Folder [%s]: ", defaultFolder)
	line, err := readInputLine()
	if err != nil {
		return "", err
	}
	if line == "" {
		return defaultFolder, nil
	}
	return line, nil
}
