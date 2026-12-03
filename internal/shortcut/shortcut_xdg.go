//go:build !windows && !darwin

package shortcut

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Schengatto/vscode-stack-launcher/assets"
	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
	"github.com/Schengatto/vscode-stack-launcher/internal/ui"
)

const desktopEntryTemplate = `[Desktop Entry]
Type=Application
Name=VS Code Stack Launcher
Comment=Open VS Code with a profile tailored to your stack
Exec=%s
Icon=%s
Terminal=%t
Categories=Development;IDE;
`

func Install() error {
	executable, err := fsutil.ResolvedExecutablePath()
	if err != nil {
		return err
	}
	dataHome := xdgDataHome()
	iconPath, err := installIcon(dataHome)
	if err != nil {
		return err
	}
	opensInTerminal := !ui.HasGraphicalDialogs()
	desktopFile := filepath.Join(dataHome, "applications", config.AppName+".desktop")
	entry := fmt.Sprintf(desktopEntryTemplate, desktopExecQuoted(executable), iconPath, opensInTerminal)
	if err := fsutil.WriteFileCreatingDirs(desktopFile, []byte(entry)); err != nil {
		return err
	}
	fmt.Println("Installed:", desktopFile)
	if opensInTerminal {
		fmt.Println("Neither zenity nor kdialog was found: the launcher will open in a terminal with a text menu.")
		fmt.Println("No graphical dialogs (zenity or kdialog with a display): the folder right-click entries were not installed.")
		return nil
	}
	contextMenuPaths, err := installFileManagerEntries(dataHome, executable)
	for _, path := range contextMenuPaths {
		fmt.Println("Installed:", path)
	}
	if err != nil {
		return err
	}
	fmt.Println("Right-click a folder: Nautilus > Scripts, Dolphin and Nemo > " + contextMenuTitle)
	return nil
}

func xdgDataHome() string {
	if dataHome := os.Getenv("XDG_DATA_HOME"); dataHome != "" {
		return dataHome
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share")
}

func installIcon(dataHome string) (string, error) {
	iconPath := filepath.Join(dataHome, "icons", "hicolor", "256x256", "apps", config.AppName+".png")
	return iconPath, fsutil.WriteFileCreatingDirs(iconPath, assets.Icon)
}
