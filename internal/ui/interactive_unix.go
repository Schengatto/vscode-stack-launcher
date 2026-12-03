//go:build !windows

package ui

import (
	"os"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/launcher"
)

const (
	lastFolderChoice  = "last"
	pickFolderChoice  = "pick"
	emptyWindowChoice = "empty"
)

func RunInteractive(cfg *config.Config, options Options) error {
	tool := detectDialogTool(options.ForceTextMenu)
	stack, err := chooseStack(tool, cfg)
	if err != nil || stack == nil {
		return ignoreCancel(err)
	}
	folder, err := folderFor(tool, stack, options.Folder)
	if err != nil {
		return ignoreCancel(err)
	}
	plan, err := newPlanAskingForVSCode(tool, cfg, stack, folder, options.ForceSync)
	if err != nil {
		return err
	}
	if err := installWithProgress(tool, plan); err != nil {
		return err
	}
	return plan.Open()
}

func chooseStack(tool string, cfg *config.Config) (*config.Stack, error) {
	var keyLabelPairs []string
	for _, stack := range cfg.Stacks {
		keyLabelPairs = append(keyLabelPairs, stack.ID, stack.Name)
	}
	id, err := menu(tool, "Choose a stack", keyLabelPairs)
	if err != nil {
		return nil, err
	}
	return cfg.FindStack(id), nil
}

func folderFor(tool string, stack *config.Stack, presetFolder string) (string, error) {
	if presetFolder != "" {
		return presetFolder, nil
	}
	return chooseFolder(tool, stack)
}

func chooseFolder(tool string, stack *config.Stack) (string, error) {
	lastFolder := launcher.LastFolder(stack)
	choice, err := menu(tool, "Open "+stack.Name+" with", folderMenuItems(lastFolder))
	if err != nil {
		return "", err
	}
	switch choice {
	case lastFolderChoice:
		return lastFolder, nil
	case pickFolderChoice:
		return pickNewFolder(tool, lastFolder)
	default:
		return "", nil
	}
}

func folderMenuItems(lastFolder string) []string {
	var keyLabelPairs []string
	if lastFolder != "" {
		keyLabelPairs = append(keyLabelPairs, lastFolderChoice, "Last folder: "+lastFolder)
	}
	return append(keyLabelPairs, pickFolderChoice, "Choose a folder...", emptyWindowChoice, "Empty window")
}

func pickNewFolder(tool, lastFolder string) (string, error) {
	start := lastFolder
	if start == "" {
		start, _ = os.UserHomeDir()
	}
	folder, err := pickFolder(tool, start)
	if err == nil && folder == "" {
		return "", errCanceled
	}
	return folder, err
}

func installWithProgress(tool string, plan *launcher.Plan) error {
	if !plan.NeedsInstall {
		return nil
	}
	return withProgress(tool, plan.InstallMessage(), plan.Install)
}
