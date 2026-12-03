//go:build !windows && !darwin

package shortcut

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallFileManagerEntriesWritesEveryEntry(t *testing.T) {
	dataHome := t.TempDir()
	writtenPaths, err := installFileManagerEntries(dataHome, "/opt/vsl")
	if err != nil {
		t.Fatal(err)
	}
	expectedPaths := []string{
		filepath.Join(dataHome, "applications", "vscode-stack-launcher-open-folder.desktop"),
		filepath.Join(dataHome, "nautilus", "scripts", contextMenuTitle),
		filepath.Join(dataHome, "kio", "servicemenus", "vscode-stack-launcher.desktop"),
		filepath.Join(dataHome, "nemo", "actions", "vscode-stack-launcher.nemo_action"),
	}
	if len(writtenPaths) != len(expectedPaths) {
		t.Fatalf("got %v, want %v", writtenPaths, expectedPaths)
	}
	for index, expectedPath := range expectedPaths {
		if writtenPaths[index] != expectedPath {
			t.Errorf("path %d: got %s, want %s", index, writtenPaths[index], expectedPath)
		}
		if _, err := os.Stat(expectedPath); err != nil {
			t.Errorf("missing file: %v", err)
		}
	}
}

func TestInstallFileManagerEntriesMakesScriptsExecutable(t *testing.T) {
	dataHome := t.TempDir()
	if _, err := installFileManagerEntries(dataHome, "/opt/vsl"); err != nil {
		t.Fatal(err)
	}
	executablePaths := []string{
		filepath.Join(dataHome, "nautilus", "scripts", contextMenuTitle),
		filepath.Join(dataHome, "kio", "servicemenus", "vscode-stack-launcher.desktop"),
	}
	for _, path := range executablePaths {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o755 {
			t.Errorf("%s: mode %v, want 0755", path, info.Mode().Perm())
		}
	}
}
