package vscode

import (
	"path/filepath"
	"strings"

	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
)

var (
	windowsCommandLineLaunchers   = []string{"code.cmd", "code-insiders.cmd", "codium.cmd"}
	appBundleCommandLineLaunchers = []string{"code", "code-insiders", "codium"}
)

func CommandLineLauncherFor(selectedPath string) string {
	if strings.EqualFold(filepath.Ext(selectedPath), ".exe") {
		binFolder := filepath.Join(filepath.Dir(selectedPath), "bin")
		return firstRegularFileIn(binFolder, windowsCommandLineLaunchers, selectedPath)
	}
	appBundle := strings.TrimRight(selectedPath, "/")
	if strings.EqualFold(filepath.Ext(appBundle), ".app") {
		binFolder := filepath.Join(appBundle, "Contents", "Resources", "app", "bin")
		return firstRegularFileIn(binFolder, appBundleCommandLineLaunchers, selectedPath)
	}
	return selectedPath
}

func firstRegularFileIn(folder string, fileNames []string, fallback string) string {
	for _, fileName := range fileNames {
		candidate := filepath.Join(folder, fileName)
		if fsutil.IsRegularFile(candidate) {
			return candidate
		}
	}
	return fallback
}
