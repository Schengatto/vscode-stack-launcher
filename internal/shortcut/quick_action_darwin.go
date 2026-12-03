//go:build darwin

package shortcut

import (
	"os/exec"
	"path/filepath"

	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
)

const quickActionWorkflowName = contextMenuTitle + ".workflow"

func installQuickAction(home, executable string) (string, error) {
	workflow := filepath.Join(home, "Library", "Services", quickActionWorkflowName)
	files := []bundleFile{
		{path: filepath.Join(workflow, "Contents", "Info.plist"), data: []byte(quickActionInfoPlist())},
		{path: filepath.Join(workflow, "Contents", "document.wflow"), data: []byte(quickActionDocument(executable))},
	}
	for _, file := range files {
		if err := fsutil.WriteFileCreatingDirs(file.path, file.data); err != nil {
			return "", err
		}
	}
	_ = exec.Command("/System/Library/CoreServices/pbs", "-update").Run()
	return workflow, nil
}
