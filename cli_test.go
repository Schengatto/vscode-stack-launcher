package main

import (
	"reflect"
	"testing"
)

func TestParseArgs(t *testing.T) {
	opts, err := parseArgs([]string{"java", "~/dev/app", "--dry-run", "-Sync"})
	if err != nil {
		t.Fatal(err)
	}
	if !opts.DryRun || !opts.Sync || !reflect.DeepEqual(opts.Args, []string{"java", "~/dev/app"}) {
		t.Errorf("unexpected options: %+v", opts)
	}
	if _, err := parseArgs([]string{"--nope"}); err == nil {
		t.Error("expected an error for an unknown option")
	}
}

func TestParseArgsRejectsTooManyArguments(t *testing.T) {
	if _, err := parseArgs([]string{"java", "dir", "extra"}); err == nil {
		t.Error("expected an error for a third positional argument")
	}
}

func TestParseArgsTreatsSingleDashAsPositional(t *testing.T) {
	opts, err := parseArgs([]string{"-"})
	if err != nil || !reflect.DeepEqual(opts.Args, []string{"-"}) {
		t.Errorf("got %+v, %v", opts, err)
	}
}

func TestInteractive(t *testing.T) {
	cases := map[string]struct {
		argv []string
		want bool
	}{
		"no arguments":      {nil, true},
		"only tui and sync": {[]string{"--tui", "--sync"}, true},
		"direct launch":     {[]string{"java"}, false},
		"list":              {[]string{"--list"}, false},
		"version":           {[]string{"-v"}, false},
	}
	for name, testCase := range cases {
		opts, err := parseArgs(testCase.argv)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if opts.interactive() != testCase.want {
			t.Errorf("%s: interactive() = %v", name, !testCase.want)
		}
	}
}

func TestFolderArgument(t *testing.T) {
	if got := folderArgument([]string{"java"}); got != "" {
		t.Errorf("got %q", got)
	}
	if got := folderArgument([]string{"java", "dir"}); got != "dir" {
		t.Errorf("got %q", got)
	}
}
