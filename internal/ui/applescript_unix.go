//go:build !windows

package ui

import (
	"os"
	"os/exec"

	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
)

const appleScriptVSCodePrompt = "VS Code was not found: select the Visual Studio Code app"

const appleScriptMenuScript = `on run argv
	activate
	set chosenLabels to choose from list (items 3 thru -1 of argv) with title (item 1 of argv) with prompt (item 2 of argv)
	if chosenLabels is false then error number -128
	return item 1 of chosenLabels
end run`

const appleScriptFolderPickerScript = `on run argv
	activate
	return POSIX path of (choose folder with prompt (item 1 of argv) default location (POSIX file (item 2 of argv)))
end run`

const appleScriptFilePickerScript = `on run argv
	activate
	return POSIX path of (choose file with prompt (item 1 of argv) default location (POSIX file "/Applications"))
end run`

const appleScriptErrorScript = `on run argv
	activate
	display dialog (item 2 of argv) with title (item 1 of argv) buttons {"OK"} default button 1 with icon stop
end run`

const appleScriptNotificationScript = `on run argv
	display notification (item 2 of argv) with title (item 1 of argv)
end run`

func runAppleScript(script string, arguments ...string) (string, error) {
	return dialogOutput(exec.Command(osascriptTool, appleScriptArguments(script, arguments...)...))
}

func appleScriptMenu(text string, keyLabelPairs []string) (string, error) {
	arguments := append([]string{windowTitle, text}, labelsOf(keyLabelPairs)...)
	chosenLabel, err := runAppleScript(appleScriptMenuScript, arguments...)
	if err != nil {
		return "", err
	}
	key, found := keyForLabel(keyLabelPairs, chosenLabel)
	if !found {
		return "", errCanceled
	}
	return key, nil
}

func appleScriptPickFolder(start string) (string, error) {
	chosenFolder, err := runAppleScript(appleScriptFolderPickerScript, folderPickerTitle, existingFolderOrHome(start))
	if err != nil {
		return "", err
	}
	return trimChosenPath(chosenFolder), nil
}

func appleScriptPickVSCode() (string, error) {
	return runAppleScript(appleScriptFilePickerScript, appleScriptVSCodePrompt)
}

func showAppleScriptError(message string) {
	_, _ = runAppleScript(appleScriptErrorScript, windowTitle, message)
}

func startAppleScriptNotification(text string) {
	_ = exec.Command(osascriptTool, appleScriptArguments(appleScriptNotificationScript, windowTitle, text)...).Start()
}

func existingFolderOrHome(folder string) string {
	if fsutil.IsDirectory(folder) {
		return folder
	}
	home, _ := os.UserHomeDir()
	return home
}
