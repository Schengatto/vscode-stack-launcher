package config

import (
	"reflect"
	"testing"

	"github.com/Schengatto/vscode-stack-launcher/assets"
)

func TestParse(t *testing.T) {
	source := "\xef\xbb\xbf# comment\n" +
		"[settings]\ncode_command = code-insiders\n\n" +
		"[common]\next = a.common\n; another comment\n" +
		"[java]\nname = Java\nprofile = Java\next = x.java\next = a.common\n" +
		"[dotnet]\nname = C# / .NET\next = y.net\n"

	cfg, err := parse([]byte(source), "test")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CodeCommand != "code-insiders" {
		t.Errorf("code_command = %q", cfg.CodeCommand)
	}
	if !reflect.DeepEqual(cfg.CommonExtensions, []string{"a.common"}) {
		t.Errorf("common = %v", cfg.CommonExtensions)
	}
	if len(cfg.Stacks) != 3 || cfg.Stacks[0].ID != "default" || cfg.Stacks[0].HasDedicatedProfile() {
		t.Fatalf("stacks = %+v", cfg.Stacks)
	}
	java := cfg.FindStack("JAVA")
	if java == nil || java.Name != "Java" || !reflect.DeepEqual(java.Extensions, []string{"x.java", "a.common"}) {
		t.Errorf("java = %+v", java)
	}
	dotnet := cfg.FindStack("dotnet")
	if dotnet == nil || dotnet.Name != "C# / .NET" || dotnet.Profile != "dotnet" {
		t.Errorf("dotnet = %+v (a '#' inside a value must not start a comment; profile defaults to the id)", dotnet)
	}
}

func TestParseIgnoresKeysBeforeFirstSectionAndEmptyValues(t *testing.T) {
	cfg, err := parse([]byte("ext = stray\n[common]\next =\n[java]\next = \nname = Java\n"), "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.CommonExtensions) != 0 {
		t.Errorf("common = %v", cfg.CommonExtensions)
	}
	java := cfg.FindStack("java")
	if java == nil || len(java.Extensions) != 0 || java.Name != "Java" {
		t.Errorf("java = %+v", java)
	}
}

func TestParseReopenedSectionExtendsTheSameStack(t *testing.T) {
	cfg, err := parse([]byte("[java]\next = a\n[settings]\n[java]\next = b\n"), "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Stacks) != 2 || !reflect.DeepEqual(cfg.FindStack("java").Extensions, []string{"a", "b"}) {
		t.Errorf("stacks = %+v", cfg.Stacks)
	}
}

func TestParseError(t *testing.T) {
	_, err := parse([]byte("[java]\nnot a key value\n"), "test")
	if err == nil || err.Error() != `test, line 2: expected "key = value"` {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestBuiltInConfig(t *testing.T) {
	cfg, err := parse(assets.DefaultConfig, builtInSource)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Stacks) < 2 {
		t.Fatal("the built-in configuration defines no stacks")
	}
	for _, stack := range cfg.Stacks[1:] {
		if !stack.HasDedicatedProfile() || len(stack.Extensions) == 0 {
			t.Errorf("stack %q needs a profile and at least one extension", stack.ID)
		}
	}
}
