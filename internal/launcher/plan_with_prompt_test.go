package launcher

import (
	"testing"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/vscode"
)

func useFindThatNeedsConfiguredCommand(t *testing.T) {
	t.Helper()
	original := findVSCode
	findVSCode = func(configured string) ([]string, error) {
		if configured == "" {
			return nil, vscode.ErrNotFound
		}
		return []string{configured}, nil
	}
	t.Cleanup(func() { findVSCode = original })
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
}

func loadConfigAndStack(t *testing.T) (*config.Config, *config.Stack) {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	return cfg, &config.Stack{ID: "default"}
}

func TestNewPlanAskingForVSCodeSavesThePickedPath(t *testing.T) {
	useFindThatNeedsConfiguredCommand(t)
	cfg, stack := loadConfigAndStack(t)
	pick := func() (string, bool) { return "/opt/vscode/code", true }

	plan, err := NewPlanAskingForVSCode(cfg, stack, "", false, pick)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plan.CodeCommand) != 1 || plan.CodeCommand[0] != "/opt/vscode/code" {
		t.Errorf("code command = %q", plan.CodeCommand)
	}
	reloaded, err := config.Load()
	if err != nil || reloaded.CodeCommand != "/opt/vscode/code" {
		t.Errorf("reloaded %q, err %v", reloaded.CodeCommand, err)
	}
}

func TestNewPlanAskingForVSCodeKeepsTheErrorWhenNothingIsPicked(t *testing.T) {
	useFindThatNeedsConfiguredCommand(t)
	cfg, stack := loadConfigAndStack(t)
	pick := func() (string, bool) { return "", false }

	if _, err := NewPlanAskingForVSCode(cfg, stack, "", false, pick); err != vscode.ErrNotFound {
		t.Errorf("got %v", err)
	}
	if cfg.CodeCommand != "" {
		t.Errorf("code command = %q", cfg.CodeCommand)
	}
}

func TestNewPlanAskingForVSCodeDoesNotAskWhenVSCodeIsFound(t *testing.T) {
	useFindThatNeedsConfiguredCommand(t)
	cfg, stack := loadConfigAndStack(t)
	cfg.CodeCommand = "code"
	pick := func() (string, bool) {
		t.Error("picker must not be called")
		return "", false
	}

	if _, err := NewPlanAskingForVSCode(cfg, stack, "", false, pick); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
