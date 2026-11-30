package vscode

import (
	"errors"
	"os/exec"

	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
)

var (
	commandNamesOnPath = []string{"code", "code-insiders", "codium"}

	ErrNotFound = errors.New("VS Code was not found.\n\nMake sure the 'code' command works in a terminal, " +
		"or set code_command in stacks.conf.")
)

func Find(configuredCommandLine string) ([]string, error) {
	finders := []func() []string{
		func() []string { return resolveConfiguredCommand(configuredCommandLine) },
		findOnPath,
		findAtKnownInstallPath,
		platformFallbackCommand,
	}
	for _, find := range finders {
		if command := find(); command != nil {
			return command, nil
		}
	}
	return nil, ErrNotFound
}

func resolveConfiguredCommand(commandLine string) []string {
	parts := splitCommandLine(commandLine)
	if len(parts) == 0 {
		return nil
	}
	if path, err := exec.LookPath(parts[0]); err == nil {
		parts[0] = path
	}
	return parts
}

func findOnPath() []string {
	for _, name := range commandNamesOnPath {
		if path, err := exec.LookPath(name); err == nil {
			return []string{path}
		}
	}
	return nil
}

func findAtKnownInstallPath() []string {
	for _, path := range knownInstallPaths() {
		if fsutil.IsRegularFile(path) {
			return []string{path}
		}
	}
	return nil
}
