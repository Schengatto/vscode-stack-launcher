//go:build darwin

package shortcut

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallQuickActionWritesWorkflowBundle(t *testing.T) {
	home := t.TempDir()
	workflow, err := installQuickAction(home, "/opt/vsl")
	if err != nil {
		t.Fatal(err)
	}
	expectedWorkflow := filepath.Join(home, "Library", "Services", "Open with VS Code Stack Launcher.workflow")
	if workflow != expectedWorkflow {
		t.Fatalf("got %s, want %s", workflow, expectedWorkflow)
	}
	infoPlist, err := os.ReadFile(filepath.Join(workflow, "Contents", "Info.plist"))
	if err != nil {
		t.Fatal(err)
	}
	requireContains(t, string(infoPlist), contextMenuTitle)
	document, err := os.ReadFile(filepath.Join(workflow, "Contents", "document.wflow"))
	if err != nil {
		t.Fatal(err)
	}
	requireContains(t, string(document), "--folder", "/opt/vsl")
}
