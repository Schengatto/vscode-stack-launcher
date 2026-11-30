package main

import (
	"bufio"
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const appName = "vscode-stack-launcher"

// defaultConfig is the stacks.conf shipped with the binary. It is used when
// no stacks.conf is found in the user configuration folder or next to the
// executable, so the launcher works as a single file.
//
//go:embed stacks.conf
var defaultConfig []byte

// Stack is a development stack bound to a VS Code profile.
type Stack struct {
	ID      string
	Name    string
	Profile string // empty for the Default profile
	Ext     []string
}

// Config is the parsed content of stacks.conf.
type Config struct {
	Source      string
	CodeCommand string
	Common      []string
	Stacks      []*Stack
}

// Find returns the stack with the given id, or nil.
func (c *Config) Find(id string) *Stack {
	for _, s := range c.Stacks {
		if strings.EqualFold(s.ID, id) {
			return s
		}
	}
	return nil
}

func userDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, appName)
}

func userConfigPath() string { return filepath.Join(userDir(), "stacks.conf") }

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return filepath.Dir(exe)
}

// configCandidates lists the places stacks.conf is looked up, in order.
func configCandidates() []string {
	paths := []string{userConfigPath()}
	if dir := exeDir(); dir != "" {
		paths = append(paths, filepath.Join(dir, "stacks.conf"))
	}
	return paths
}

func loadConfig() (*Config, error) {
	for _, p := range configCandidates() {
		data, err := os.ReadFile(p)
		if err == nil {
			return parseConfig(data, p)
		}
	}
	return parseConfig(defaultConfig, "built-in")
}

// ensureUserConfig makes sure a user-editable stacks.conf exists and returns
// its path. It starts from the configuration currently in use.
func ensureUserConfig() (string, error) {
	path := userConfigPath()
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	data := defaultConfig
	if dir := exeDir(); dir != "" {
		if local, err := os.ReadFile(filepath.Join(dir, "stacks.conf")); err == nil {
			data = local
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, data, 0o644)
}

func parseConfig(data []byte, source string) (*Config, error) {
	cfg := &Config{Source: source}
	def := &Stack{ID: "default", Name: "Default (standard profile)"}
	cfg.Stacks = append(cfg.Stacks, def)

	var section string
	var current *Stack
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := scanner.Text()
		if lineNo == 1 {
			line = strings.TrimPrefix(line, "\uFEFF")
		}
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSpace(line[1 : len(line)-1])
			current = nil
			if section != "settings" && section != "common" {
				current = cfg.Find(section)
				if current == nil {
					current = &Stack{ID: section, Name: section, Profile: section}
					cfg.Stacks = append(cfg.Stacks, current)
				}
			}
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s, line %d: expected \"key = value\"", source, lineNo)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		switch section {
		case "":
			// keys before the first section are ignored
		case "settings":
			if key == "code_command" {
				cfg.CodeCommand = value
			}
		case "common":
			if key == "ext" && value != "" {
				cfg.Common = append(cfg.Common, value)
			}
		default:
			switch key {
			case "name":
				current.Name = value
			case "profile":
				current.Profile = value
			case "ext":
				if value != "" {
					current.Ext = append(current.Ext, value)
				}
			}
		}
	}
	return cfg, scanner.Err()
}
