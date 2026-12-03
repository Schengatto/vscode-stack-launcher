package shortcut

import (
	"strings"
	"testing"
)

func requireContains(t *testing.T, content string, expectedFragments ...string) {
	t.Helper()
	for _, fragment := range expectedFragments {
		if !strings.Contains(content, fragment) {
			t.Errorf("missing %q in:\n%s", fragment, content)
		}
	}
}

func TestDesktopExecQuotedEscapesReservedCharacters(t *testing.T) {
	got := desktopExecQuoted("/opt/my apps/a\"b$c")
	want := "\"/opt/my apps/a\\\\\"b\\\\$c\""
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestDesktopExecQuotedEscapesPercentAndBackslash(t *testing.T) {
	got := desktopExecQuoted(`/opt/50%\x`)
	want := `"/opt/50%%\\\\x"`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestOpenFolderDesktopEntry(t *testing.T) {
	requireContains(t, openFolderDesktopEntry("/opt/vsl"),
		"MimeType=inode/directory;",
		"NoDisplay=true",
		`Exec="/opt/vsl" --folder %f`,
		"Name=VS Code Stack Launcher",
	)
}

func TestNautilusScriptUsesSelectionOrCurrentFolder(t *testing.T) {
	script := nautilusScript("/opt/it's/vsl")
	if !strings.HasPrefix(script, "#!/bin/sh\n") {
		t.Fatalf("missing shebang in %q", script)
	}
	requireContains(t, script,
		`folder="${1:-$PWD}"`,
		`[ -d "$folder" ] || folder=$(dirname "$folder")`,
		`exec '/opt/it'\''s/vsl' --folder "$folder"`,
	)
}

func TestDolphinServiceMenu(t *testing.T) {
	requireContains(t, dolphinServiceMenu("/opt/vsl"),
		"MimeType=inode/directory;",
		"Actions=openWithStackLauncher;",
		"Name=Open with VS Code Stack Launcher",
		`Exec="/opt/vsl" --folder %f`,
		"X-KDE-ServiceTypes=KonqPopupMenu/Plugin",
		"Type=Service",
	)
}

func TestNemoAction(t *testing.T) {
	requireContains(t, nemoAction("/opt/vsl"),
		"[Nemo Action]",
		"Name=Open with VS Code Stack Launcher",
		`Exec='/opt/vsl' --folder %F`,
		"Selection=s",
		"Extensions=dir;",
	)
}

func TestNemoActionQuotesSingleQuoteInPath(t *testing.T) {
	requireContains(t, nemoAction("/opt/it's/vsl"), `Exec='/opt/it'\\''s/vsl' --folder %F`)
}
