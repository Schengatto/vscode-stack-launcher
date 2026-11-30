//go:build !windows

package vscode

import (
	"os"
	"os/exec"
	"path/filepath"
)

const flatpakApplicationID = "com.visualstudio.code"

var macOSBundledLaunchers = []string{
	"Visual Studio Code.app/Contents/Resources/app/bin/code",
	"Visual Studio Code - Insiders.app/Contents/Resources/app/bin/code",
	"Visual Studio Code - Insiders.app/Contents/Resources/app/bin/code-insiders",
	"VSCodium.app/Contents/Resources/app/bin/codium",
}

func knownInstallPaths() []string {
	home, _ := os.UserHomeDir()
	paths := []string{
		"/usr/bin/code",
		"/usr/share/code/bin/code",
		"/snap/bin/code",
		"/usr/local/bin/code",
	}
	for _, bundledLauncher := range macOSBundledLaunchers {
		paths = append(paths, inApplicationsFolders(home, bundledLauncher)...)
	}
	return append(paths, "/opt/homebrew/bin/code", "/opt/homebrew/bin/codium")
}

func inApplicationsFolders(home, relativePath string) []string {
	return []string{
		filepath.Join("/Applications", relativePath),
		filepath.Join(home, "Applications", relativePath),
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
