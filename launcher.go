package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Plan describes what launching a stack involves: which extensions to
// install (if any) and which VS Code window to open.
type Plan struct {
	Stack        *Stack
	Code         []string
	Exts         []string
	NeedsInstall bool
	Folder       string

	sigKey string
	sig    string
}

// NewPlan validates the request and works out whether the stack profile
// still needs its extensions installed.
func NewPlan(cfg *Config, st *Stack, folder string, forceSync bool) (*Plan, error) {
	code, err := findCode(cfg)
	if err != nil {
		return nil, err
	}
	p := &Plan{Stack: st, Code: code}

	if folder = strings.TrimSpace(folder); folder != "" {
		abs, err := filepath.Abs(expandHome(folder))
		if err != nil {
			return nil, err
		}
		if info, err := os.Stat(abs); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("folder not found: %s", folder)
		}
		p.Folder = abs
	}

	if st.Profile != "" {
		seen := map[string]bool{}
		for _, e := range append(append([]string{}, cfg.Common...), st.Ext...) {
			if key := strings.ToLower(e); !seen[key] {
				seen[key] = true
				p.Exts = append(p.Exts, e)
			}
		}
		sorted := append([]string{}, p.Exts...)
		sort.Strings(sorted)
		p.sig = strings.ToLower(strings.Join(sorted, ","))
		p.sigKey = "profile-" + safeName(st.Profile)
		p.NeedsInstall = len(p.Exts) > 0 && (forceSync || readState(p.sigKey) != p.sig)
	}
	return p, nil
}

// InstallCommand returns the VS Code command that installs the profile extensions.
func (p *Plan) InstallCommand() []string {
	cmd := append([]string{}, p.Code...)
	cmd = append(cmd, "--profile", p.Stack.Profile)
	for _, e := range p.Exts {
		cmd = append(cmd, "--install-extension", e)
	}
	return cmd
}

// OpenCommand returns the VS Code command that opens the window.
func (p *Plan) OpenCommand() []string {
	cmd := append([]string{}, p.Code...)
	if p.Stack.Profile != "" {
		cmd = append(cmd, "--profile", p.Stack.Profile)
	}
	if p.Folder != "" {
		return append(cmd, p.Folder)
	}
	return append(cmd, "--new-window")
}

// InstallMessage is the progress text shown while extensions are installed.
func (p *Plan) InstallMessage() string {
	return fmt.Sprintf("Installing %d extensions into the %q profile.\nThis happens only on the first launch of a stack.", len(p.Exts), p.Stack.Profile)
}

// Install installs the profile extensions and records that it was done.
func (p *Plan) Install() error {
	out, err := runWait(p.InstallCommand())
	_ = writeState("install.log", string(out))
	if err != nil {
		return fmt.Errorf("extension installation failed (%v)\n\n%s\n\nFull log: %s",
			err, lastLines(string(out), 12), filepath.Join(stateDir(), "install.log"))
	}
	return writeState(p.sigKey, p.sig)
}

// Open starts VS Code without waiting for it.
func (p *Plan) Open() error {
	if p.Folder != "" {
		_ = writeState("folder-"+safeName(p.Stack.ID), p.Folder)
	}
	return runDetached(p.OpenCommand())
}

// LastFolder returns the folder last opened with the given stack, if it still exists.
func LastFolder(st *Stack) string {
	dir := readState("folder-" + safeName(st.ID))
	if dir == "" {
		return ""
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return ""
	}
	return dir
}

// ------------------------------------------------------------------ VS Code lookup

func findCode(cfg *Config) ([]string, error) {
	if cfg.CodeCommand != "" {
		parts := splitCommand(cfg.CodeCommand)
		if len(parts) > 0 {
			if path, err := exec.LookPath(parts[0]); err == nil {
				parts[0] = path
			}
			return parts, nil
		}
	}
	for _, name := range []string{"code", "code-insiders", "codium"} {
		if path, err := exec.LookPath(name); err == nil {
			return []string{path}, nil
		}
	}
	for _, path := range knownCodePaths() {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return []string{path}, nil
		}
	}
	if cmd := platformFallbackCode(); cmd != nil {
		return cmd, nil
	}
	return nil, errors.New("VS Code was not found.\n\nMake sure the 'code' command works in a terminal, " +
		"or set code_command in stacks.conf.")
}

// ------------------------------------------------------------------ state

func stateDir() string { return filepath.Join(userDir(), "state") }

func readState(key string) string {
	data, err := os.ReadFile(filepath.Join(stateDir(), key))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func writeState(key, value string) error {
	if err := os.MkdirAll(stateDir(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(stateDir(), key), []byte(value), 0o644)
}

// ------------------------------------------------------------------ helpers

func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, s)
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}

// splitCommand splits a command line on spaces, honouring double quotes.
func splitCommand(s string) []string {
	var parts []string
	var cur strings.Builder
	inQuotes, has := false, false
	for _, r := range s {
		switch {
		case r == '"':
			inQuotes = !inQuotes
			has = true
		case (r == ' ' || r == '\t') && !inQuotes:
			if has {
				parts = append(parts, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	if has {
		parts = append(parts, cur.String())
	}
	return parts
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
