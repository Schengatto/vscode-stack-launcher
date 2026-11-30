package config

import "testing"

func TestWithCodeCommand(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "replaces the empty setting",
			content: "# top\n[settings]\ncode_command =\n\n[common]\next = a.b\n",
			want:    "# top\n[settings]\ncode_command = X\n\n[common]\next = a.b\n",
		},
		{
			name:    "replaces an existing value",
			content: "[settings]\ncode_command = old\n[go]\nname = Go\n",
			want:    "[settings]\ncode_command = X\n[go]\nname = Go\n",
		},
		{
			name:    "adds the setting under an existing header",
			content: "[settings]\n; nothing\n[go]\nname = Go\n",
			want:    "[settings]\ncode_command = X\n; nothing\n[go]\nname = Go\n",
		},
		{
			name:    "creates the section when missing",
			content: "[go]\nname = Go\n",
			want:    "[settings]\ncode_command = X\n\n[go]\nname = Go\n",
		},
		{
			name:    "ignores code_command outside the settings section",
			content: "[go]\ncode_command = other\n",
			want:    "[settings]\ncode_command = X\n\n[go]\ncode_command = other\n",
		},
		{
			name:    "ignores a commented setting",
			content: "[settings]\n# code_command = old\n",
			want:    "[settings]\ncode_command = X\n# code_command = old\n",
		},
		{
			name:    "keeps Windows line breaks",
			content: "[settings]\r\ncode_command =\r\n[go]\r\n",
			want:    "[settings]\r\ncode_command = X\r\n[go]\r\n",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := withCodeCommand(testCase.content, "X"); got != testCase.want {
				t.Errorf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestQuoteIfContainsBlank(t *testing.T) {
	if got := quoteIfContainsBlank(`C:\Tools\code.cmd`); got != `C:\Tools\code.cmd` {
		t.Errorf("got %q", got)
	}
	if got := quoteIfContainsBlank(`D:\VS Code\bin\code.cmd`); got != `"D:\VS Code\bin\code.cmd"` {
		t.Errorf("got %q", got)
	}
}

func TestSaveCodeCommandIsReadBackByLoad(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.SaveCodeCommand(`D:\VS Code\bin\code.cmd`); err != nil {
		t.Fatal(err)
	}
	reloaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.CodeCommand != `"D:\VS Code\bin\code.cmd"` || cfg.CodeCommand != reloaded.CodeCommand {
		t.Errorf("saved %q, reloaded %q", cfg.CodeCommand, reloaded.CodeCommand)
	}
	if len(reloaded.Stacks) != len(cfg.Stacks) {
		t.Errorf("stacks changed: %d vs %d", len(reloaded.Stacks), len(cfg.Stacks))
	}
}
