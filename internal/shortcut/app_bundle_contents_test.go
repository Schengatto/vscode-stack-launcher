package shortcut

import (
	"strings"
	"testing"
)

func TestShellSingleQuotedEscapesSingleQuotes(t *testing.T) {
	cases := map[string]string{
		"/usr/local/bin/launcher":     `'/usr/local/bin/launcher'`,
		"/Users/me/My Apps/launcher":  `'/Users/me/My Apps/launcher'`,
		"/Users/o'neil/bin/$HOME/`x`": `'/Users/o'\''neil/bin/$HOME/` + "`x`'",
		"":                            `''`,
	}
	for text, want := range cases {
		if got := shellSingleQuoted(text); got != want {
			t.Errorf("shellSingleQuoted(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestLauncherScriptExecsTheQuotedExecutableWithAllArguments(t *testing.T) {
	got := launcherScriptFor("/Users/o'neil/launcher")
	want := "#!/bin/sh\nexec '/Users/o'\\''neil/launcher' \"$@\"\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestInfoPlistDeclaresTheBundle(t *testing.T) {
	plist := infoPlist("vscode-stack-launcher")
	expectedEntries := []string{
		"<key>CFBundleExecutable</key>\n\t<string>vscode-stack-launcher</string>",
		"<key>CFBundleIdentifier</key>\n\t<string>io.github.schengatto.vscode-stack-launcher</string>",
		"<key>CFBundleDisplayName</key>\n\t<string>VS Code Stack Launcher</string>",
		"<key>CFBundlePackageType</key>\n\t<string>APPL</string>",
		"<key>CFBundleIconFile</key>\n\t<string>icon</string>",
		"<key>LSMinimumSystemVersion</key>\n\t<string>11.0</string>",
	}
	for _, entry := range expectedEntries {
		if !strings.Contains(plist, entry) {
			t.Errorf("plist misses %q", entry)
		}
	}
}
