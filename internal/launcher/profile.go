package launcher

import (
	"fmt"
	"strings"
	"time"

	"github.com/Schengatto/vscode-stack-launcher/internal/process"
)

const profileRegistrationAttempts = 30

var (
	runAndWait               = process.RunWait
	runDetached              = process.RunDetached
	profileRegistrationDelay = time.Second
)

func (p *Plan) installIntoProfile() ([]byte, error) {
	output, err := runAndWait(p.InstallCommand())
	if err == nil || !p.isMissingProfile(output) {
		return output, err
	}
	if openErr := p.Open(); openErr != nil {
		return output, openErr
	}
	return p.installOnceProfileIsRegistered()
}

func (p *Plan) installOnceProfileIsRegistered() (output []byte, err error) {
	for attempt := 0; attempt < profileRegistrationAttempts; attempt++ {
		time.Sleep(profileRegistrationDelay)
		output, err = runAndWait(p.InstallCommand())
		if err == nil || !p.isMissingProfile(output) {
			return output, err
		}
	}
	return output, err
}

func (p *Plan) isMissingProfile(output []byte) bool {
	return strings.Contains(string(output), fmt.Sprintf("Profile '%s' not found", p.Stack.Profile))
}
