//go:build !windows

package ui

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const (
	zenityTool    = "zenity"
	kdialogTool   = "kdialog"
	osascriptTool = "osascript"
	textMenuTool  = ""
)

var (
	errCanceled   = errors.New("canceled")
	standardInput = bufio.NewReader(os.Stdin)
)

func HasGraphicalDialogs() bool {
	return detectDialogTool(false) != textMenuTool
}

func ShowFatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	switch detectDialogTool(false) {
	case zenityTool:
		_ = exec.Command(zenityTool, "--error", "--title="+windowTitle, "--text="+escapeMarkup(err.Error())).Run()
	case kdialogTool:
		_ = exec.Command(kdialogTool, "--title", windowTitle, "--error", err.Error()).Run()
	case osascriptTool:
		showAppleScriptError(err.Error())
	}
	os.Exit(1)
}

func detectDialogTool(forceTextMenu bool) string {
	if forceTextMenu {
		return textMenuTool
	}
	for _, tool := range candidateDialogTools() {
		if _, err := exec.LookPath(tool); err == nil {
			return tool
		}
	}
	return textMenuTool
}

func candidateDialogTools() []string {
	if runtime.GOOS == "darwin" {
		return []string{osascriptTool}
	}
	if !hasGraphicalDisplay() {
		return nil
	}
	return []string{zenityTool, kdialogTool}
}

func hasGraphicalDisplay() bool {
	return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
}

func ignoreCancel(err error) error {
	if errors.Is(err, errCanceled) {
		return nil
	}
	return err
}

func dialogOutput(cmd *exec.Cmd) (string, error) {
	output, err := cmd.Output()
	if err != nil {
		return "", errCanceled
	}
	return strings.TrimSpace(string(output)), nil
}

func readInputLine() (string, error) {
	line, err := standardInput.ReadString('\n')
	if err != nil && line == "" {
		return "", errCanceled
	}
	return strings.TrimSpace(line), nil
}

func escapeMarkup(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}
