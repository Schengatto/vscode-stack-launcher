// VS Code Stack Launcher opens Visual Studio Code with the Default profile or
// with a profile dedicated to a development stack, installing a curated set of
// extensions into that profile the first time it is used.
//
// https://github.com/Schengatto/vscode-stack-launcher
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

type options struct {
	Sync, DryRun, List, TUI, Install, InitConfig, Help, Version bool
	Args                                                        []string
}

func (o options) interactive() bool {
	return len(o.Args) == 0 && !o.List && !o.Install && !o.InitConfig && !o.Help && !o.Version
}

func parseArgs(argv []string) (options, error) {
	var o options
	for _, a := range argv {
		if !strings.HasPrefix(a, "-") || a == "-" {
			o.Args = append(o.Args, a)
			continue
		}
		switch strings.ToLower(strings.TrimLeft(a, "-")) {
		case "sync":
			o.Sync = true
		case "dry-run", "dryrun":
			o.DryRun = true
		case "list":
			o.List = true
		case "tui":
			o.TUI = true
		case "install":
			o.Install = true
		case "init-config", "initconfig":
			o.InitConfig = true
		case "version", "v":
			o.Version = true
		case "help", "h", "?":
			o.Help = true
		default:
			return o, fmt.Errorf("unknown option %q (see --help)", a)
		}
	}
	if len(o.Args) > 2 {
		return o, errors.New("too many arguments (see --help)")
	}
	return o, nil
}

const usage = `VS Code Stack Launcher %s

Usage:
  vscode-stack-launcher                    open the launcher
  vscode-stack-launcher <stack> [folder]   open a stack directly
  vscode-stack-launcher --list             list the available stacks

Options:
  --sync         reinstall / update the extensions of the selected profile
  --dry-run      print the VS Code commands instead of running them
  --init-config  create an editable stacks.conf in your user folder
  --install      add the launcher to the Start menu / application menu
  --tui          use the text menu instead of dialogs (Linux)
  --version      print the version
  --help         show this help

Configuration is read from the first stacks.conf found in:
  %s
`

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil || !opts.interactive() {
		attachParentConsole()
	}
	if err != nil {
		fail(err)
	}

	switch {
	case opts.Help:
		fmt.Printf(usage, version, strings.Join(append(configCandidates(), "(built-in defaults)"), "\n  "))
		return
	case opts.Version:
		fmt.Println(version)
		return
	}

	cfg, err := loadConfig()
	if err != nil {
		if opts.interactive() {
			showFatal(err)
		}
		fail(err)
	}

	switch {
	case opts.List:
		for _, s := range cfg.Stacks {
			fmt.Printf("%-16s %s\n", s.ID, s.Name)
		}
	case opts.InitConfig:
		path, err := ensureUserConfig()
		if err != nil {
			fail(err)
		}
		fmt.Println("Edit your stacks here:", path)
	case opts.Install:
		if err := installShortcut(); err != nil {
			fail(err)
		}
	case len(opts.Args) > 0:
		if err := launchDirect(cfg, opts); err != nil {
			fail(err)
		}
	default:
		if err := runInteractive(cfg, opts); err != nil {
			showFatal(err)
		}
	}
}

func launchDirect(cfg *Config, opts options) error {
	st := cfg.Find(opts.Args[0])
	if st == nil {
		return fmt.Errorf("unknown stack %q, use --list to see the available stacks", opts.Args[0])
	}
	folder := ""
	if len(opts.Args) > 1 {
		folder = opts.Args[1]
	}
	plan, err := NewPlan(cfg, st, folder, opts.Sync)
	if err != nil {
		return err
	}
	if opts.DryRun {
		if plan.NeedsInstall {
			fmt.Println("[dry-run]", strings.Join(plan.InstallCommand(), " "))
		}
		fmt.Println("[dry-run]", strings.Join(plan.OpenCommand(), " "))
		return nil
	}
	if plan.NeedsInstall {
		fmt.Fprintf(os.Stderr, "Installing %d extensions into the %q profile...\n", len(plan.Exts), st.Profile)
		if err := plan.Install(); err != nil {
			return err
		}
	}
	return plan.Open()
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
