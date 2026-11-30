//go:build windows

package vscode

import (
	"os"
	"path/filepath"
)

func knownInstallPaths() []string {
	var paths []string
	for _, root := range installRoots() {
		paths = append(paths,
			filepath.Join(root, "Microsoft VS Code", "bin", "code.cmd"),
			filepath.Join(root, "Microsoft VS Code Insiders", "bin", "code-insiders.cmd"),
			filepath.Join(root, "VSCodium", "bin", "codium.cmd"),
		)
	}
	return paths
}

func installRoots() []string {
	var roots []string
	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		roots = append(roots, localAppData+`\Programs`)
	}
	if programFiles := os.Getenv("ProgramFiles"); programFiles != "" {
		roots = append(roots, programFiles)
	}
	return roots
}

func platformFallbackCommand() []string {
	return nil
}
