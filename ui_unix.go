//go:build !windows

package main

import (
	"bufio"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

//go:embed assets/icon.png
var iconPNG []byte

const dialogTitle = "VS Code Stack Launcher"

// dialogTool returns "zenity", "kdialog" or "" (text menu).
func dialogTool(forceTUI bool) string {
	if forceTUI || (os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "") {
		return ""
	}
	for _, tool := range []string{"zenity", "kdialog"} {
		if _, err := exec.LookPath(tool); err == nil {
			return tool
		}
	}
	return ""
}

var errCanceled = errors.New("canceled")

func runInteractive(cfg *Config, opts options) error {
	ui := dialogTool(opts.TUI)

	var items []string
	for _, s := range cfg.Stacks {
		items = append(items, s.ID, s.Name)
	}
	id, err := menu(ui, "Choose a stack", items)
	if err != nil {
		return ignoreCancel(err)
	}
	st := cfg.Find(id)
	if st == nil {
		return nil
	}

	last := LastFolder(st)
	var choices []string
	if last != "" {
		choices = append(choices, "last", "Last folder: "+last)
	}
	choices = append(choices, "pick", "Choose a folder...", "empty", "Empty window")
	how, err := menu(ui, "Open "+st.Name+" with", choices)
	if err != nil {
		return ignoreCancel(err)
	}

	folder := ""
	switch how {
	case "last":
		folder = last
	case "pick":
		start := last
		if start == "" {
			start, _ = os.UserHomeDir()
		}
		if folder, err = pickFolder(ui, start); err != nil || folder == "" {
			return ignoreCancel(err)
		}
	}

	plan, err := NewPlan(cfg, st, folder, opts.Sync)
	if err != nil {
		return err
	}
	if plan.NeedsInstall {
		if err := withProgress(ui, plan.InstallMessage(), plan.Install); err != nil {
			return err
		}
	}
	return plan.Open()
}

func ignoreCancel(err error) error {
	if errors.Is(err, errCanceled) {
		return nil
	}
	return err
}

// menu shows a list of (key, label) pairs and returns the chosen key.
func menu(ui, text string, pairs []string) (string, error) {
	switch ui {
	case "zenity":
		args := []string{"--list", "--title=" + dialogTitle, "--text=" + escapeMarkup(text),
			"--column=key", "--column=" + text, "--hide-column=1", "--print-column=1",
			"--hide-header", "--width=480", "--height=460"}
		out, err := exec.Command("zenity", append(args, pairs...)...).Output()
		if err != nil {
			return "", errCanceled
		}
		key, _, _ := strings.Cut(strings.TrimSpace(string(out)), "|")
		if key == "" {
			return "", errCanceled
		}
		return key, nil
	case "kdialog":
		args := append([]string{"--title", dialogTitle, "--menu", text}, pairs...)
		out, err := exec.Command("kdialog", args...).Output()
		if err != nil {
			return "", errCanceled
		}
		return strings.TrimSpace(string(out)), nil
	default:
		fmt.Fprintln(os.Stderr, text)
		for i := 0; i+1 < len(pairs); i += 2 {
			fmt.Fprintf(os.Stderr, "  %2d) %s\n", i/2+1, pairs[i+1])
		}
		fmt.Fprint(os.Stderr, "> ")
		line, err := stdin.ReadString('\n')
		if err != nil && line == "" {
			return "", errCanceled
		}
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil || n < 1 || n > len(pairs)/2 {
			return "", errCanceled
		}
		return pairs[(n-1)*2], nil
	}
}

var stdin = bufio.NewReader(os.Stdin)

func pickFolder(ui, start string) (string, error) {
	var out []byte
	var err error
	switch ui {
	case "zenity":
		out, err = exec.Command("zenity", "--file-selection", "--directory",
			"--title=Choose the project folder", "--filename="+start+"/").Output()
	case "kdialog":
		out, err = exec.Command("kdialog", "--title", "Choose the project folder",
			"--getexistingdirectory", start).Output()
	default:
		fmt.Fprintf(os.Stderr, "Folder [%s]: ", start)
		line, rerr := stdin.ReadString('\n')
		if rerr != nil && line == "" {
			return "", errCanceled
		}
		if line = strings.TrimSpace(line); line == "" {
			line = start
		}
		return line, nil
	}
	if err != nil {
		return "", errCanceled
	}
	return strings.TrimSpace(string(out)), nil
}

func withProgress(ui, text string, work func() error) error {
	switch ui {
	case "zenity":
		cmd := exec.Command("zenity", "--progress", "--pulsate", "--auto-close", "--no-cancel",
			"--title="+dialogTitle, "--text="+escapeMarkup(text), "--width=420")
		pipe, perr := cmd.StdinPipe()
		if perr == nil && cmd.Start() == nil {
			err := work()
			_ = pipe.Close()
			_ = cmd.Wait()
			return err
		}
	case "kdialog":
		_ = exec.Command("kdialog", "--title", dialogTitle, "--passivepopup", text, "15").Start()
	}
	fmt.Fprintln(os.Stderr, text)
	return work()
}

func showFatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	switch dialogTool(false) {
	case "zenity":
		_ = exec.Command("zenity", "--error", "--title="+dialogTitle, "--text="+escapeMarkup(err.Error())).Run()
	case "kdialog":
		_ = exec.Command("kdialog", "--title", dialogTitle, "--error", err.Error()).Run()
	}
	os.Exit(1)
}

func escapeMarkup(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// installShortcut creates a desktop entry so the launcher shows up in the
// application menu.
func installShortcut() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		home, _ := os.UserHomeDir()
		dataHome = filepath.Join(home, ".local", "share")
	}

	iconPath := filepath.Join(dataHome, "icons", "hicolor", "256x256", "apps", appName+".png")
	if err := os.MkdirAll(filepath.Dir(iconPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(iconPath, iconPNG, 0o644); err != nil {
		return err
	}

	terminal := "false"
	if dialogTool(false) == "" {
		terminal = "true"
	}
	entry := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=VS Code Stack Launcher
Comment=Open VS Code with a profile tailored to your stack
Exec="%s"
Icon=%s
Terminal=%s
Categories=Development;IDE;
`, exe, iconPath, terminal)

	desktop := filepath.Join(dataHome, "applications", appName+".desktop")
	if err := os.MkdirAll(filepath.Dir(desktop), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(desktop, []byte(entry), 0o644); err != nil {
		return err
	}
	fmt.Println("Installed:", desktop)
	if terminal == "true" {
		fmt.Println("Neither zenity nor kdialog was found: the launcher will open in a terminal with a text menu.")
	}
	return nil
}
