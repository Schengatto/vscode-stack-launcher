package launcher

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
)

func TestWithoutCaseInsensitiveDuplicatesKeepsFirstSpelling(t *testing.T) {
	got := withoutCaseInsensitiveDuplicates([]string{"A.common", "x.java", "a.COMMON"})
	if !reflect.DeepEqual(got, []string{"A.common", "x.java"}) {
		t.Errorf("got %q", got)
	}
}

func TestExtensionSignatureIgnoresOrderAndIsLowercase(t *testing.T) {
	first := extensionSignature([]string{"b.Two", "a.One"})
	second := extensionSignature([]string{"a.One", "b.Two"})
	if first != second || first != "a.one,b.two" {
		t.Errorf("signatures differ: %q vs %q", first, second)
	}
}

func TestInstallCommand(t *testing.T) {
	plan := &Plan{
		Stack:       &config.Stack{Profile: "Java"},
		CodeCommand: []string{"code"},
		Extensions:  []string{"x.java", "y.java"},
	}
	want := []string{"code", "--profile", "Java", "--install-extension", "x.java", "--install-extension", "y.java"}
	if got := plan.InstallCommand(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestOpenCommand(t *testing.T) {
	defaultPlan := &Plan{Stack: &config.Stack{}, CodeCommand: []string{"flatpak", "run", "code"}}
	if got := defaultPlan.OpenCommand(); !reflect.DeepEqual(got, []string{"flatpak", "run", "code", "--new-window"}) {
		t.Errorf("default profile: got %q", got)
	}
	profilePlan := &Plan{Stack: &config.Stack{Profile: "Java"}, CodeCommand: []string{"code"}, Folder: "/src"}
	if got := profilePlan.OpenCommand(); !reflect.DeepEqual(got, []string{"code", "--profile", "Java", "/src"}) {
		t.Errorf("dedicated profile: got %q", got)
	}
	if !reflect.DeepEqual(defaultPlan.CodeCommand, []string{"flatpak", "run", "code"}) {
		t.Error("OpenCommand must not modify the code command")
	}
}

func TestResolveFolder(t *testing.T) {
	if folder, err := resolveFolder("  "); err != nil || folder != "" {
		t.Errorf("blank folder: %q, %v", folder, err)
	}
	directory := t.TempDir()
	if folder, err := resolveFolder(" " + directory + " "); err != nil || folder != directory {
		t.Errorf("existing folder: %q, %v", folder, err)
	}
	missing := filepath.Join(directory, "missing")
	if _, err := resolveFolder(missing); err == nil || err.Error() != "folder not found: "+missing {
		t.Errorf("missing folder: %v", err)
	}
}

func TestExpandHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	if got := expandHome("~/dev"); got != filepath.Join(home, "dev") {
		t.Errorf("got %q", got)
	}
	if got := expandHome("~dev"); got != "~dev" {
		t.Errorf("got %q", got)
	}
}

func TestLastLines(t *testing.T) {
	if got := lastLines("a\nb\nc\n", 2); got != "b\nc" {
		t.Errorf("got %q", got)
	}
}
