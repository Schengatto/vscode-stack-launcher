//go:build !windows && !darwin

package shortcut

import (
	"os"
	"path/filepath"

	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
)

type fileManagerEntry struct {
	relativePath string
	content      string
	mode         os.FileMode
}

func installFileManagerEntries(dataHome, executable string) ([]string, error) {
	entries := []fileManagerEntry{
		{"nautilus/scripts/" + contextMenuTitle, nautilusScript(executable), 0o755},
		{"kio/servicemenus/vscode-stack-launcher.desktop", dolphinServiceMenu(executable), 0o755},
		{"nemo/actions/vscode-stack-launcher.nemo_action", nemoAction(executable), 0o644},
	}
	writtenPaths := make([]string, 0, len(entries))
	for _, entry := range entries {
		path := filepath.Join(dataHome, filepath.FromSlash(entry.relativePath))
		if err := writeFileWithMode(path, entry.content, entry.mode); err != nil {
			return writtenPaths, err
		}
		writtenPaths = append(writtenPaths, path)
	}
	return writtenPaths, nil
}

func writeFileWithMode(path, content string, mode os.FileMode) error {
	if err := fsutil.WriteFileCreatingDirs(path, []byte(content)); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}
