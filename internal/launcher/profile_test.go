package launcher

import (
	"errors"
	"testing"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
)

type fakeCodeCli struct {
	missingProfileReplies int
	installCalls          int
	openCalls             int
}

func (fake *fakeCodeCli) install(_ []string) ([]byte, error) {
	fake.installCalls++
	if fake.installCalls <= fake.missingProfileReplies {
		return []byte("Profile 'Java' not found.\n"), errors.New("exit status 1")
	}
	return []byte("Extension 'x.java' was successfully installed.\n"), nil
}

func (fake *fakeCodeCli) open(_ []string) error {
	fake.openCalls++
	return nil
}

func useFakeCodeCli(t *testing.T, fake *fakeCodeCli) {
	originalRun, originalDetached, originalDelay := runAndWait, runDetached, profileRegistrationDelay
	runAndWait, runDetached, profileRegistrationDelay = fake.install, fake.open, 0
	t.Cleanup(func() {
		runAndWait, runDetached, profileRegistrationDelay = originalRun, originalDetached, originalDelay
	})
}

func newJavaPlan() *Plan {
	return &Plan{Stack: &config.Stack{Profile: "Java"}, CodeCommand: []string{"code"}, Extensions: []string{"x.java"}}
}

func TestInstallIntoExistingProfileDoesNotOpenWindow(t *testing.T) {
	fake := &fakeCodeCli{}
	useFakeCodeCli(t, fake)
	if _, err := newJavaPlan().installIntoProfile(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fake.installCalls != 1 || fake.openCalls != 0 {
		t.Errorf("install calls %d, open calls %d", fake.installCalls, fake.openCalls)
	}
}

func TestInstallIntoMissingProfileOpensWindowThenRetries(t *testing.T) {
	fake := &fakeCodeCli{missingProfileReplies: 3}
	useFakeCodeCli(t, fake)
	plan := newJavaPlan()
	if _, err := plan.installIntoProfile(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := plan.Open(); err != nil {
		t.Fatalf("unexpected open error: %v", err)
	}
	if fake.installCalls != 4 || fake.openCalls != 1 {
		t.Errorf("install calls %d, open calls %d", fake.installCalls, fake.openCalls)
	}
}

func TestInstallGivesUpWhenProfileNeverAppears(t *testing.T) {
	fake := &fakeCodeCli{missingProfileReplies: profileRegistrationAttempts + 1}
	useFakeCodeCli(t, fake)
	if _, err := newJavaPlan().installIntoProfile(); err == nil {
		t.Fatal("expected an error")
	}
	if fake.installCalls != profileRegistrationAttempts+1 {
		t.Errorf("install calls %d", fake.installCalls)
	}
}
