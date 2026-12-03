// VS Code Stack Launcher opens Visual Studio Code with the Default profile or
// with a profile dedicated to a development stack, installing a curated set of
// extensions into that profile the first time it is used.
//
// https://github.com/Schengatto/vscode-stack-launcher
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/console"
	"github.com/Schengatto/vscode-stack-launcher/internal/launcher"
	"github.com/Schengatto/vscode-stack-launcher/internal/shortcut"
	"github.com/Schengatto/vscode-stack-launcher/internal/ui"
)

var version = "dev"

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil || !opts.interactive() {
		console.AttachToParent()
	}
	if err != nil {
		fail(err)
	}
	if opts.Help {
		printUsage()
		return
	}
	if opts.Version {
		fmt.Println(version)
		return
	}
	reportFatal := fatalReporter(opts)
	cfg, err := config.Load()
	if err != nil {
		reportFatal(err)
	}
	if err := runSelectedMode(cfg, opts); err != nil {
		reportFatal(err)
	}
}

func fatalReporter(opts options) func(error) {
	if opts.interactive() {
		return ui.ShowFatal
	}
	return fail
}

func runSelectedMode(cfg *config.Config, opts options) error {
	switch {
	case opts.List:
		printStacks(cfg)
		return nil
	case opts.InitConfig:
		return initUserConfig()
	case opts.Install:
		return shortcut.Install()
	case len(opts.Args) > 0:
		return launchDirect(cfg, opts)
	default:
		return ui.RunInteractive(cfg, ui.Options{ForceTextMenu: opts.TUI, ForceSync: opts.Sync, Folder: opts.Folder})
	}
}

func printStacks(cfg *config.Config) {
	for _, stack := range cfg.Stacks {
		fmt.Printf("%-16s %s\n", stack.ID, stack.Name)
	}
}

func initUserConfig() error {
	path, err := config.EnsureUserConfig()
	if err != nil {
		return err
	}
	fmt.Println("Edit your stacks here:", path)
	return nil
}

func launchDirect(cfg *config.Config, opts options) error {
	stack := cfg.FindStack(opts.Args[0])
	if stack == nil {
		return fmt.Errorf("unknown stack %q, use --list to see the available stacks", opts.Args[0])
	}
	plan, err := launcher.NewPlan(cfg, stack, folderArgument(opts), opts.Sync)
	if err != nil {
		return err
	}
	if opts.DryRun {
		printDryRun(plan)
		return nil
	}
	if err := installExtensionsIfNeeded(plan); err != nil {
		return err
	}
	return plan.Open()
}

func folderArgument(opts options) string {
	if len(opts.Args) > 1 {
		return opts.Args[1]
	}
	return opts.Folder
}

func printDryRun(plan *launcher.Plan) {
	if plan.NeedsInstall {
		fmt.Println("[dry-run]", strings.Join(plan.InstallCommand(), " "))
	}
	fmt.Println("[dry-run]", strings.Join(plan.OpenCommand(), " "))
}

func installExtensionsIfNeeded(plan *launcher.Plan) error {
	if !plan.NeedsInstall {
		return nil
	}
	fmt.Fprintf(os.Stderr, "Installing %d extensions into the %q profile...\n", len(plan.Extensions), plan.Stack.Profile)
	return plan.Install()
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
