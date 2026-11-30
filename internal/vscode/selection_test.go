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

func appBundleBinFolder(appBundle string) string {
	return filepath.Join(appBundle, "Contents", "Resources", "app", "bin")
}

func TestCommandLineLauncherForAppBundlePicksTheBundledLauncher(t *testing.T) {
	appBundle := filepath.Join(t.TempDir(), "Visual Studio Code.app")
	launcher := filepath.Join(appBundleBinFolder(appBundle), "code")
	writeEmptyFile(t, launcher)
	if got := CommandLineLauncherFor(appBundle); got != launcher {
		t.Errorf("got %q, want %q", got, launcher)
	}
}

func TestCommandLineLauncherForAppBundleWithTrailingSlashPicksTheFirstLauncherFound(t *testing.T) {
	appBundle := filepath.Join(t.TempDir(), "VSCodium.APP")
	launcher := filepath.Join(appBundleBinFolder(appBundle), "codium")
	writeEmptyFile(t, launcher)
	if got := CommandLineLauncherFor(appBundle + "/"); got != launcher {
		t.Errorf("got %q, want %q", got, launcher)
	}
}

func TestCommandLineLauncherForAppBundleWithoutLauncherKeepsSelection(t *testing.T) {
	appBundle := filepath.Join(t.TempDir(), "Visual Studio Code.app") + "/"
	if err := os.MkdirAll(appBundleBinFolder(appBundle), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := CommandLineLauncherFor(appBundle); got != appBundle {
		t.Errorf("got %q, want %q", got, appBundle)
	}
}

func TestCommandLineLauncherForNonExecutableKeepsSelection(t *testing.T) {
	selected := filepath.Join(t.TempDir(), "code")
	if got := CommandLineLauncherFor(selected); got != selected {
		t.Errorf("got %q, want %q", got, selected)
	}
}
