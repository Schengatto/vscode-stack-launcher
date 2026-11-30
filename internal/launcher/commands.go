package launcher

import "slices"

func (p *Plan) InstallCommand() []string {
	command := slices.Concat(p.CodeCommand, []string{"--profile", p.Stack.Profile})
	for _, extension := range p.Extensions {
		command = append(command, "--install-extension", extension)
	}
	return command
}

func (p *Plan) OpenCommand() []string {
	command := slices.Clone(p.CodeCommand)
	if p.Stack.HasDedicatedProfile() {
		command = append(command, "--profile", p.Stack.Profile)
	}
	return append(command, p.windowTarget())
}

func (p *Plan) windowTarget() string {
	if p.Folder != "" {
		return p.Folder
	}
	return "--new-window"
}
