package vscode

import (
	"reflect"
	"testing"
)

func TestSplitCommandLine(t *testing.T) {
	got := splitCommandLine(`flatpak run  "com.visualstudio.code"`)
	want := []string{"flatpak", "run", "com.visualstudio.code"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	got = splitCommandLine(`"C:\Program Files\Microsoft VS Code\bin\code.cmd"`)
	if len(got) != 1 || got[0] != `C:\Program Files\Microsoft VS Code\bin\code.cmd` {
		t.Errorf("quoted path split wrongly: %q", got)
	}
}

func TestSplitCommandLineBlankInput(t *testing.T) {
	if got := splitCommandLine(" \t "); got != nil {
		t.Errorf("got %q, want nil", got)
	}
	if got := splitCommandLine(`""`); !reflect.DeepEqual(got, []string{""}) {
		t.Errorf("an empty quoted token must be kept, got %q", got)
	}
}

func TestResolveConfiguredCommandIgnoresBlankLine(t *testing.T) {
	if got := resolveConfiguredCommand("   "); got != nil {
		t.Errorf("got %q, want nil", got)
	}
}
