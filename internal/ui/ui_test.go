package ui

import (
	"testing"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
)

func TestInitialFolderPrefersPresetFolder(t *testing.T) {
	stack := &config.Stack{ID: "initial-folder-test-stack-never-launched"}
	if got := initialFolder(stack, "/projects/app"); got != "/projects/app" {
		t.Errorf("got %q, want the preset folder", got)
	}
	if got := initialFolder(stack, ""); got != "" {
		t.Errorf("got %q, want no folder for a stack never launched", got)
	}
}
