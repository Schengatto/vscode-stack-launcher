package launcher

import (
	"errors"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/vscode"
)

var findVSCode = vscode.Find

type ExecutablePicker func() (path string, picked bool)

func NewPlanAskingForVSCode(cfg *config.Config, stack *config.Stack, folder string, forceSync bool, pick ExecutablePicker) (*Plan, error) {
	plan, err := NewPlan(cfg, stack, folder, forceSync)
	if !errors.Is(err, vscode.ErrNotFound) {
		return plan, err
	}
	selectedPath, picked := pick()
	if !picked {
		return nil, err
	}
	if saveErr := cfg.SaveCodeCommand(vscode.CommandLineLauncherFor(selectedPath)); saveErr != nil {
		return nil, saveErr
	}
	return NewPlan(cfg, stack, folder, forceSync)
}
