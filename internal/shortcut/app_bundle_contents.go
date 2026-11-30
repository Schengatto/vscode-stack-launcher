package shortcut

import (
	"fmt"
	"strings"
)

const infoPlistTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>%s</string>
	<key>CFBundleIdentifier</key>
	<string>io.github.schengatto.vscode-stack-launcher</string>
	<key>CFBundleName</key>
	<string>VS Code Stack Launcher</string>
	<key>CFBundleDisplayName</key>
	<string>VS Code Stack Launcher</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleIconFile</key>
	<string>icon</string>
	<key>CFBundleInfoDictionaryVersion</key>
	<string>6.0</string>
	<key>LSMinimumSystemVersion</key>
	<string>11.0</string>
</dict>
</plist>
`

func infoPlist(executableName string) string {
	return fmt.Sprintf(infoPlistTemplate, executableName)
}

func launcherScriptFor(executable string) string {
	return "#!/bin/sh\nexec " + shellSingleQuoted(executable) + " \"$@\"\n"
}

func shellSingleQuoted(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}
