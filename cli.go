package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
)

const maxPositionalArguments = 2

const usage = `VS Code Stack Launcher %s

Usage:
  vscode-stack-launcher                    open the launcher
  vscode-stack-launcher <stack> [folder]   open a stack directly
  vscode-stack-launcher --list             list the available stacks

Options:
  --sync         reinstall / update the extensions of the selected profile
  --dry-run      print the VS Code commands instead of running them
  --init-config  create an editable stacks.conf in your user folder
  --install      add the launcher to the Start menu / application menu / ~/Applications
  --tui          use the text menu instead of dialogs (Linux, macOS)
  --version      print the version
  --help         show this help

Configuration is read from the first stacks.conf found in:
  %s
`

type options struct {
	Sync, DryRun, List, TUI, Install, InitConfig, Help, Version bool
	Args                                                        []string
}

func (o options) interactive() bool {
	return len(o.Args) == 0 && !o.List && !o.Install && !o.InitConfig && !o.Help && !o.Version
}

func parseArgs(argv []string) (options, error) {
	var opts options
	for _, arg := range argv {
		if isPositional(arg) {
			opts.Args = append(opts.Args, arg)
			continue
		}
		if err := opts.setFlag(arg); err != nil {
			return opts, err
		}
	}
	if len(opts.Args) > maxPositionalArguments {
		return opts, errors.New("too many arguments (see --help)")
	}
	return opts, nil
}

func isPositional(arg string) bool {
	return !strings.HasPrefix(arg, "-") || arg == "-"
}

func (o *options) setFlag(arg string) error {
	switch strings.ToLower(strings.TrimLeft(arg, "-")) {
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
		return fmt.Errorf("unknown option %q (see --help)", arg)
	}
	return nil
}

func printUsage() {
	configLocations := append(config.Candidates(), "(built-in defaults)")
	fmt.Printf(usage, version, strings.Join(configLocations, "\n  "))
}
