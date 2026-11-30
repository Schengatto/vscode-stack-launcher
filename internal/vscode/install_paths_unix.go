//go:build !windows

package vscode

import (
	"os"
	"os/exec"
	"path/filepath"
)

const flatpakApplicationID = "com.visualstudio.code"

func knownInstallPaths() []string {
	home, _ := os.UserHomeDir()
	return []string{
		"/usr/bin/code",
		"/usr/share/code/bin/code",
		"/snap/bin/code",
		"/usr/local/bin/code",
		"/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code",
		filepath.Join(home, "Applications/Visual Studio Code.app/Contents/Resources/app/bin/code"),
	}
}

func platformFallbackCommand() []string {
	if !isFlatpakApplicationInstalled() {
		return nil
	}
	return []string{"flatpak", "run", flatpakApplicationID}
}

func isFlatpakApplicationInstalled() bool {
	if _, err := exec.LookPath("flatpak"); err != nil {
		return false
	}
	return exec.Command("flatpak", "info", flatpakApplicationID).Run() == nil
}
