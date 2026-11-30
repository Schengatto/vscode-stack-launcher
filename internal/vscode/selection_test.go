package vscode

import (
	"os"
	"path/filepath"
	"testing"
)

func writeEmptyFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCommandLineLauncherForExecutablePicksTheBinLauncher(t *testing.T) {
	root := t.TempDir()
	executable := filepath.Join(root, "Code.exe")
	launcher := filepath.Join(root, "bin", "code.cmd")
	writeEmptyFile(t, executable)
	writeEmptyFile(t, launcher)
	if got := CommandLineLauncherFor(executable); got != launcher {
		t.Errorf("got %q, want %q", got, launcher)
	}
}

func TestCommandLineLauncherForExecutableWithoutBinKeepsSelection(t *testing.T) {
	executable := filepath.Join(t.TempDir(), "Code.EXE")
	writeEmptyFile(t, executable)
	if got := CommandLineLauncherFor(executable); got != executable {
		t.Errorf("got %q, want %q", got, executable)
	}
}

func TestCommandLineLauncherForNonExecutableKeepsSelection(t *testing.T) {
	selected := filepath.Join(t.TempDir(), "code")
	if got := CommandLineLauncherFor(selected); got != selected {
		t.Errorf("got %q, want %q", got, selected)
	}
}
