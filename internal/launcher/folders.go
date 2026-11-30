package launcher

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
	"github.com/Schengatto/vscode-stack-launcher/internal/state"
)

func LastFolder(stack *config.Stack) string {
	folder := state.Read(lastFolderKey(stack))
	if !fsutil.IsDirectory(folder) {
		return ""
	}
	return folder
}

func lastFolderKey(stack *config.Stack) string {
	return "folder-" + state.SafeName(stack.ID)
}

func resolveFolder(folder string) (string, error) {
	folder = strings.TrimSpace(folder)
	if folder == "" {
		return "", nil
	}
	absolute, err := filepath.Abs(expandHome(folder))
	if err != nil {
		return "", err
	}
	if !fsutil.IsDirectory(absolute) {
		return "", fmt.Errorf("folder not found: %s", folder)
	}
	return absolute, nil
}

func expandHome(path string) string {
	if !startsWithHomeShortcut(path) {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[1:])
}

func startsWithHomeShortcut(path string) bool {
	return path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`)
}
