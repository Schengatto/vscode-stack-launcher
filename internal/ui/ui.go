package ui

import (
	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/launcher"
)

const windowTitle = "VS Code Stack Launcher"

type Options struct {
	ForceTextMenu bool
	ForceSync     bool
	Folder        string
}

func initialFolder(stack *config.Stack, presetFolder string) string {
	if presetFolder != "" {
		return presetFolder
	}
	return launcher.LastFolder(stack)
}
