package shortcut

import (
	"fmt"
	"strings"
)

const contextMenuTitle = "Open with VS Code Stack Launcher"

var desktopExecEscaper = strings.NewReplacer(
	`\`, `\\\\`,
	`"`, `\\"`,
	"`", "\\\\`",
	`$`, `\\$`,
	`%`, `%%`,
)

func desktopExecQuoted(executable string) string {
	return `"` + desktopExecEscaper.Replace(executable) + `"`
}

func openFolderDesktopEntry(executable string) string {
	return fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=VS Code Stack Launcher
Comment=%s
Exec=%s --folder %%f
Icon=vscode-stack-launcher
MimeType=inode/directory;
NoDisplay=true
Terminal=false
Categories=Development;IDE;
`, contextMenuTitle, desktopExecQuoted(executable))
}

func nautilusScript(executable string) string {
	return "#!/bin/sh\n" +
		"folder=\"${1:-$PWD}\"\n" +
		"[ -d \"$folder\" ] || folder=$(dirname \"$folder\")\n" +
		"exec " + shellSingleQuoted(executable) + " --folder \"$folder\"\n"
}

func dolphinServiceMenu(executable string) string {
	return fmt.Sprintf(`[Desktop Entry]
Type=Service
X-KDE-ServiceTypes=KonqPopupMenu/Plugin
MimeType=inode/directory;
Actions=openWithStackLauncher;

[Desktop Action openWithStackLauncher]
Name=%s
Icon=vscode-stack-launcher
Exec=%s --folder %%f
`, contextMenuTitle, desktopExecQuoted(executable))
}

func nemoAction(executable string) string {
	return fmt.Sprintf(`[Nemo Action]
Name=%s
Comment=%s
Exec=%s --folder %%F
Icon-Name=vscode-stack-launcher
Selection=s
Extensions=dir;
`, contextMenuTitle, contextMenuTitle, strings.ReplaceAll(shellSingleQuoted(executable), `\`, `\\`))
}
