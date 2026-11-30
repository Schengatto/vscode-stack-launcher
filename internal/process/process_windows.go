//go:build windows

package process

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const createNoWindow = 0x08000000

func RunWait(args []string) ([]byte, error) {
	return hiddenWindowCommand(args).CombinedOutput()
}

func RunDetached(args []string) error {
	cmd := hiddenWindowCommand(args)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func hiddenWindowCommand(args []string) *exec.Cmd {
	if isBatchFile(args[0]) {
		return batchFileCommand(args)
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.SysProcAttr = hiddenWindowAttributes()
	return cmd
}

func hiddenWindowAttributes() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}

func isBatchFile(path string) bool {
	extension := strings.ToLower(filepath.Ext(path))
	return extension == ".cmd" || extension == ".bat"
}

func batchFileCommand(args []string) *exec.Cmd {
	interpreter := commandInterpreter()
	cmd := exec.Command(interpreter)
	cmd.SysProcAttr = hiddenWindowAttributes()
	cmd.SysProcAttr.CmdLine = `"` + interpreter + `" /d /s /c "` + strings.Join(quoteEach(args), " ") + `"`
	return cmd
}

func commandInterpreter() string {
	if comspec := os.Getenv("ComSpec"); comspec != "" {
		return comspec
	}
	return filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
}

func quoteEach(args []string) []string {
	quoted := make([]string, len(args))
	for index, arg := range args {
		quoted[index] = `"` + arg + `"`
	}
	return quoted
}
