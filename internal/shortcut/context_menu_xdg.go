//go:build !windows && !darwin

package shortcut

import (
	"os"
	"os/exec"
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
		{"applications/vscode-stack-launcher-open-folder.desktop", openFolderDesktopEntry(executable), 0o644},
		{"nautilus/scripts/" + contextMenuTitle, nautilusScript(executable), 0o755},
		{"kio/servicemenus/vscode-stack-launcher.desktop", dolphinServiceMenu(executable), 0o755},
		{"kservices5/ServiceMenus/vscode-stack-launcher.desktop", dolphinServiceMenu(executable), 0o644},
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
	refreshDesktopDatabase(filepath.Join(dataHome, "applications"))
	return writtenPaths, nil
}

func writeFileWithMode(path, content string, mode os.FileMode) error {
	if err := fsutil.WriteFileCreatingDirs(path, []byte(content)); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}

func refreshDesktopDatabase(applicationsFolder string) {
	command, err := exec.LookPath("update-desktop-database")
	if err != nil {
		return
	}
	_ = exec.Command(command, applicationsFolder).Run()
}
