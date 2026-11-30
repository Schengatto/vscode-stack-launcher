//go:build !windows

package ui

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

type zenityProgress struct {
	cmd   *exec.Cmd
	input io.WriteCloser
}

func withProgress(tool, text string, work func() error) error {
	switch tool {
	case zenityTool:
		if progress, started := startZenityProgress(text); started {
			defer progress.close()
			return work()
		}
	case kdialogTool:
		_ = exec.Command(kdialogTool, "--title", windowTitle, "--passivepopup", text, "15").Start()
	case osascriptTool:
		startAppleScriptNotification(text)
	}
	fmt.Fprintln(os.Stderr, text)
	return work()
}

func startZenityProgress(text string) (*zenityProgress, bool) {
	cmd := exec.Command(zenityTool, "--progress", "--pulsate", "--auto-close", "--no-cancel",
		"--title="+windowTitle, "--text="+escapeMarkup(text), "--width=420")
	input, err := cmd.StdinPipe()
	if err != nil || cmd.Start() != nil {
		return nil, false
	}
	return &zenityProgress{cmd: cmd, input: input}, true
}

func (p *zenityProgress) close() {
	_ = p.input.Close()
	_ = p.cmd.Wait()
}
