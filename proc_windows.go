//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const createNoWindow = 0x08000000

// command builds an exec.Cmd that never flashes a console window. Batch files
// such as code.cmd are run through cmd.exe /s so that paths with spaces
// ("Microsoft VS Code") keep their quotes.
func command(args []string) *exec.Cmd {
	attr := &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	ext := strings.ToLower(filepath.Ext(args[0]))
	if ext == ".cmd" || ext == ".bat" {
		comspec := os.Getenv("ComSpec")
		if comspec == "" {
			comspec = filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
		}
		quoted := make([]string, len(args))
		for i, a := range args {
			quoted[i] = `"` + a + `"`
		}
		cmd := exec.Command(comspec)
		attr.CmdLine = `"` + comspec + `" /d /s /c "` + strings.Join(quoted, " ") + `"`
		cmd.SysProcAttr = attr
		return cmd
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.SysProcAttr = attr
	return cmd
}

func runWait(args []string) ([]byte, error) {
	return command(args).CombinedOutput()
}

func runDetached(args []string) error {
	cmd := command(args)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func knownCodePaths() []string {
	var paths []string
	for _, base := range []string{os.Getenv("LOCALAPPDATA") + `\Programs`, os.Getenv("ProgramFiles")} {
		if base == "" || base == `\Programs` {
			continue
		}
		paths = append(paths,
			filepath.Join(base, "Microsoft VS Code", "bin", "code.cmd"),
			filepath.Join(base, "Microsoft VS Code Insiders", "bin", "code-insiders.cmd"),
			filepath.Join(base, "VSCodium", "bin", "codium.cmd"),
		)
	}
	return paths
}

func platformFallbackCode() []string { return nil }

// attachParentConsole lets the GUI-subsystem executable print to the
// terminal it was started from (for --list, --help and the like).
func attachParentConsole() {
	const attachParentProcess = ^uint32(0)
	r, _, _ := procAttachConsole.Call(uintptr(attachParentProcess))
	if r == 0 {
		return
	}
	if f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
		os.Stdout = f
		os.Stderr = f
	}
}

// installShortcut adds a Start menu shortcut pointing to this executable.
func installShortcut() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	programs := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs")
	lnk := filepath.Join(programs, "VS Code Stack Launcher.lnk")
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	script := "$s = (New-Object -ComObject WScript.Shell).CreateShortcut(" + q(lnk) + "); " +
		"$s.TargetPath = " + q(exe) + "; " +
		"$s.WorkingDirectory = " + q(filepath.Dir(exe)) + "; " +
		"$s.Description = 'Open VS Code with a profile tailored to your stack'; " +
		"$s.Save()"
	out, err := runWait([]string{"powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script})
	if err != nil {
		return &shortcutError{err: err, out: string(out)}
	}
	fmt.Println("Installed:", lnk)
	fmt.Println("Search for \"VS Code Stack Launcher\" in the Start menu; right-click it to pin it to the taskbar.")
	return nil
}

type shortcutError struct {
	err error
	out string
}

func (e *shortcutError) Error() string {
	return "could not create the Start menu shortcut: " + e.err.Error() + "\n" + strings.TrimSpace(e.out)
}
