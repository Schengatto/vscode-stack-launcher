package vscode

import (
	"path/filepath"
	"strings"

	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
)

var commandLineLaunchers = []string{"code.cmd", "code-insiders.cmd", "codium.cmd"}

func CommandLineLauncherFor(selectedPath string) string {
	if !strings.EqualFold(filepath.Ext(selectedPath), ".exe") {
		return selectedPath
	}
	binFolder := filepath.Join(filepath.Dir(selectedPath), "bin")
	for _, launcher := range commandLineLaunchers {
		candidate := filepath.Join(binFolder, launcher)
		if fsutil.IsRegularFile(candidate) {
			return candidate
		}
	}
	return selectedPath
}
