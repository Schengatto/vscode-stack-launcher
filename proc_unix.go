//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func runWait(args []string) ([]byte, error) {
	return exec.Command(args[0], args[1:]...).CombinedOutput()
}

func runDetached(args []string) error {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func knownCodePaths() []string {
	home, _ := os.UserHomeDir()
	return []string{
		"/usr/bin/code",
		"/usr/share/code/bin/code",
		"/snap/bin/code",
		"/usr/local/bin/code",
		"/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code",
		filepath.Join(home, "Applications/Visual Studio Code.app/Contents/Resources/app/bin/code"),
	}
}

func platformFallbackCode() []string {
	if _, err := exec.LookPath("flatpak"); err == nil {
		if exec.Command("flatpak", "info", "com.visualstudio.code").Run() == nil {
			return []string{"flatpak", "run", "com.visualstudio.code"}
		}
	}
	return nil
}

func attachParentConsole() {}
