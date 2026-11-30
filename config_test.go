package main

import (
	"reflect"
	"testing"
)

func TestParseConfig(t *testing.T) {
	src := "\uFEFF# comment\n" +
		"[settings]\ncode_command = code-insiders\n\n" +
		"[common]\next = a.common\n; another comment\n" +
		"[java]\nname = Java\nprofile = Java\next = x.java\next = a.common\n" +
		"[dotnet]\nname = C# / .NET\next = y.net\n"

	cfg, err := parseConfig([]byte(src), "test")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CodeCommand != "code-insiders" {
		t.Errorf("code_command = %q", cfg.CodeCommand)
	}
	if !reflect.DeepEqual(cfg.Common, []string{"a.common"}) {
		t.Errorf("common = %v", cfg.Common)
	}
	if len(cfg.Stacks) != 3 || cfg.Stacks[0].ID != "default" || cfg.Stacks[0].Profile != "" {
		t.Fatalf("stacks = %+v", cfg.Stacks)
	}
	java := cfg.Find("JAVA")
	if java == nil || java.Name != "Java" || !reflect.DeepEqual(java.Ext, []string{"x.java", "a.common"}) {
		t.Errorf("java = %+v", java)
	}
	dotnet := cfg.Find("dotnet")
	if dotnet == nil || dotnet.Name != "C# / .NET" || dotnet.Profile != "dotnet" {
		t.Errorf("dotnet = %+v (a '#' inside a value must not start a comment; profile defaults to the id)", dotnet)
	}
}

func TestParseConfigError(t *testing.T) {
	if _, err := parseConfig([]byte("[java]\nnot a key value\n"), "test"); err == nil {
		t.Error("expected an error for a line without '='")
	}
}

func TestBuiltInConfig(t *testing.T) {
	cfg, err := parseConfig(defaultConfig, "built-in")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Stacks) < 2 {
		t.Fatal("the built-in configuration defines no stacks")
	}
	for _, s := range cfg.Stacks[1:] {
		if s.Profile == "" || len(s.Ext) == 0 {
			t.Errorf("stack %q needs a profile and at least one extension", s.ID)
		}
	}
}

func TestSplitCommand(t *testing.T) {
	got := splitCommand(`flatpak run  "com.visualstudio.code"`)
	want := []string{"flatpak", "run", "com.visualstudio.code"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	got = splitCommand(`"C:\Program Files\Microsoft VS Code\bin\code.cmd"`)
	if len(got) != 1 || got[0] != `C:\Program Files\Microsoft VS Code\bin\code.cmd` {
		t.Errorf("quoted path split wrongly: %q", got)
	}
}

func TestParseArgs(t *testing.T) {
	o, err := parseArgs([]string{"java", "~/dev/app", "--dry-run", "-Sync"})
	if err != nil {
		t.Fatal(err)
	}
	if !o.DryRun || !o.Sync || !reflect.DeepEqual(o.Args, []string{"java", "~/dev/app"}) {
		t.Errorf("unexpected options: %+v", o)
	}
	if _, err := parseArgs([]string{"--nope"}); err == nil {
		t.Error("expected an error for an unknown option")
	}
}
