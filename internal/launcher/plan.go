package launcher

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/state"
	"github.com/Schengatto/vscode-stack-launcher/internal/vscode"
)

const (
	installLogKey         = "install.log"
	installErrorTailLines = 12
)

type Plan struct {
	Stack        *config.Stack
	CodeCommand  []string
	Extensions   []string
	NeedsInstall bool
	Folder       string

	signatureKey string
	signature    string
	windowOpened bool
}

func NewPlan(cfg *config.Config, stack *config.Stack, folder string, forceSync bool) (*Plan, error) {
	codeCommand, err := vscode.Find(cfg.CodeCommand)
	if err != nil {
		return nil, err
	}
	resolvedFolder, err := resolveFolder(folder)
	if err != nil {
		return nil, err
	}
	plan := &Plan{Stack: stack, CodeCommand: codeCommand, Folder: resolvedFolder}
	if stack.HasDedicatedProfile() {
		plan.prepareExtensions(cfg.CommonExtensions, forceSync)
	}
	return plan, nil
}

func (p *Plan) prepareExtensions(commonExtensions []string, forceSync bool) {
	p.Extensions = withoutCaseInsensitiveDuplicates(slices.Concat(commonExtensions, p.Stack.Extensions))
	p.signatureKey = "profile-" + state.SafeName(p.Stack.Profile)
	p.signature = extensionSignature(p.Extensions)
	p.NeedsInstall = len(p.Extensions) > 0 && (forceSync || state.Read(p.signatureKey) != p.signature)
}

func (p *Plan) InstallMessage() string {
	return fmt.Sprintf("Installing %d extensions into the %q profile.\nThis happens only on the first launch of a stack.",
		len(p.Extensions), p.Stack.Profile)
}

func (p *Plan) Install() error {
	output, err := p.installIntoProfile()
	_ = state.Write(installLogKey, string(output))
	if err != nil {
		return fmt.Errorf("extension installation failed (%v)\n\n%s\n\nFull log: %s",
			err, lastLines(string(output), installErrorTailLines), state.Path(installLogKey))
	}
	return state.Write(p.signatureKey, p.signature)
}

func lastLines(text string, count int) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) > count {
		lines = lines[len(lines)-count:]
	}
	return strings.Join(lines, "\n")
}

func (p *Plan) Open() error {
	if p.windowOpened {
		return nil
	}
	if p.Folder != "" {
		_ = state.Write(lastFolderKey(p.Stack), p.Folder)
	}
	if err := runDetached(p.OpenCommand()); err != nil {
		return err
	}
	p.windowOpened = true
	return nil
}
