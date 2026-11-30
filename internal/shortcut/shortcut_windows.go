//go:build windows

package shortcut

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Schengatto/vscode-stack-launcher/internal/process"
)

const shortcutFileName = "VS Code Stack Launcher.lnk"

type installError struct {
	err    error
	output string
}

func (e *installError) Error() string {
	return "could not create the Start menu shortcut: " + e.err.Error() + "\n" + strings.TrimSpace(e.output)
}

func Install() error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	shortcutPath := filepath.Join(startMenuProgramsDir(), shortcutFileName)
	script := createShortcutScript(shortcutPath, executable)
	output, err := process.RunWait([]string{"powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script})
	if err != nil {
		return &installError{err: err, output: string(output)}
	}
	fmt.Println("Installed:", shortcutPath)
	fmt.Println("Search for \"VS Code Stack Launcher\" in the Start menu; right-click it to pin it to the taskbar.")
	return nil
}

func startMenuProgramsDir() string {
	return filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs")
}

func createShortcutScript(shortcutPath, executable string) string {
	return "$s = (New-Object -ComObject WScript.Shell).CreateShortcut(" + powerShellQuote(shortcutPath) + "); " +
		"$s.TargetPath = " + powerShellQuote(executable) + "; " +
		"$s.WorkingDirectory = " + powerShellQuote(filepath.Dir(executable)) + "; " +
		"$s.Description = 'Open VS Code with a profile tailored to your stack'; " +
		"$s.Save()"
}

func powerShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
