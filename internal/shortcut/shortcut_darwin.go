//go:build darwin

package shortcut

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Schengatto/vscode-stack-launcher/assets"
	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
)

const appBundleName = "VS Code Stack Launcher.app"

type bundleFile struct {
	path string
	data []byte
}

func Install() error {
	executable, err := fsutil.ResolvedExecutablePath()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	appBundle := filepath.Join(home, "Applications", appBundleName)
	if err := writeAppBundle(appBundle, executable); err != nil {
		return err
	}
	fmt.Println("Installed:", appBundle)
	quickAction, err := installQuickAction(home, executable)
	if err != nil {
		return err
	}
	fmt.Println("Installed:", quickAction)
	fmt.Println("Finder: right-click a folder > Quick Actions > " + contextMenuTitle)
	return nil
}

func writeAppBundle(appBundle, executable string) error {
	contents := filepath.Join(appBundle, "Contents")
	launcherScript := filepath.Join(contents, "MacOS", config.AppName)
	files := []bundleFile{
		{path: filepath.Join(contents, "Info.plist"), data: []byte(infoPlist(config.AppName))},
		{path: filepath.Join(contents, "Resources", "icon.icns"), data: encodeICNS(assets.Icon)},
		{path: launcherScript, data: []byte(launcherScriptFor(executable))},
	}
	for _, file := range files {
		if err := fsutil.WriteFileCreatingDirs(file.path, file.data); err != nil {
			return err
		}
	}
	return os.Chmod(launcherScript, 0o755)
}
