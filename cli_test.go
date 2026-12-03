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
	if got := folderArgument(options{Args: []string{"java"}}); got != "" {
		t.Errorf("got %q", got)
	}
	if got := folderArgument(options{Args: []string{"java", "dir"}, Folder: "other"}); got != "dir" {
		t.Errorf("got %q", got)
	}
	if got := folderArgument(options{Args: []string{"java"}, Folder: "other"}); got != "other" {
		t.Errorf("got %q", got)
	}
}

func TestParseArgsReadsFolderFlag(t *testing.T) {
	opts, err := parseArgs([]string{"--folder", `C:\dev\my app`, "--sync"})
	if err != nil {
		t.Fatal(err)
	}
	if opts.Folder != `C:\dev\my app` || !opts.Sync || len(opts.Args) != 0 || !opts.interactive() {
		t.Errorf("unexpected options: %+v", opts)
	}
}

func TestParseArgsRejectsFolderFlagWithoutPath(t *testing.T) {
	if _, err := parseArgs([]string{"--folder"}); err == nil {
		t.Error("expected an error for --folder without a path")
	}
}

func TestRepairQuotedDriveRoot(t *testing.T) {
	cases := map[string]string{
		`C:"`:          `C:\`,
		`C:" `:         `C:\`,
		`D:\`:          `D:\`,
		`C:\dev\app`:   `C:\dev\app`,
		"/home/me/app": "/home/me/app",
	}
	for input, want := range cases {
		if got := repairQuotedDriveRoot(input); got != want {
			t.Errorf("repairQuotedDriveRoot(%q) = %q, want %q", input, got, want)
		}
	}
}
