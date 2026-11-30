package config

import (
	"os"
	"path/filepath"

	"github.com/Schengatto/vscode-stack-launcher/assets"
	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
)

const (
	AppName       = "vscode-stack-launcher"
	fileName      = "stacks.conf"
	builtInSource = "built-in"
)

func AppDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, AppName)
}

func Candidates() []string {
	paths := []string{userConfigPath()}
	if path := executableConfigPath(); path != "" {
		paths = append(paths, path)
	}
	return paths
}

func Load() (*Config, error) {
	for _, path := range Candidates() {
		if data, err := os.ReadFile(path); err == nil {
			return parse(data, path)
		}
	}
	return parse(assets.DefaultConfig, builtInSource)
}

func EnsureUserConfig() (string, error) {
	path := userConfigPath()
	if fsutil.PathExists(path) {
		return path, nil
	}
	return path, fsutil.WriteFileCreatingDirs(path, initialUserConfig())
}

func userConfigPath() string {
	return filepath.Join(AppDir(), fileName)
}

func executableConfigPath() string {
	executable, err := fsutil.ResolvedExecutablePath()
	if err != nil {
		return ""
	}
	return filepath.Join(filepath.Dir(executable), fileName)
}

func initialUserConfig() []byte {
	if data, err := os.ReadFile(executableConfigPath()); err == nil {
		return data
	}
	return assets.DefaultConfig
}
