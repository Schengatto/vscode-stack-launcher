package config

import (
	"os"
	"strings"

	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
)

const codeCommandKey = "code_command"

func (c *Config) SaveCodeCommand(executablePath string) error {
	path, err := EnsureUserConfig()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	command := quoteIfContainsBlank(executablePath)
	if err := fsutil.WriteFileCreatingDirs(path, []byte(withCodeCommand(string(data), command))); err != nil {
		return err
	}
	c.CodeCommand = command
	return nil
}

func quoteIfContainsBlank(path string) string {
	if strings.ContainsAny(path, " \t") {
		return `"` + path + `"`
	}
	return path
}

func withCodeCommand(content, command string) string {
	lineBreak := "\n"
	if strings.Contains(content, "\r\n") {
		lineBreak = "\r\n"
	}
	setting := codeCommandKey + " = " + command
	lines := strings.Split(content, lineBreak)
	headerIndex, settingIndexes := findSettingsLines(lines)
	for _, index := range settingIndexes {
		lines[index] = setting
	}
	if len(settingIndexes) == 0 {
		lines = insertSetting(lines, headerIndex, setting)
	}
	return strings.Join(lines, lineBreak)
}

func findSettingsLines(lines []string) (headerIndex int, settingIndexes []int) {
	headerIndex = -1
	inSettings := false
	for index, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if isSectionHeader(line) {
			inSettings = sectionName(line) == settingsSection
			if inSettings && headerIndex < 0 {
				headerIndex = index
			}
			continue
		}
		if inSettings && isCodeCommandLine(line) {
			settingIndexes = append(settingIndexes, index)
		}
	}
	return headerIndex, settingIndexes
}

func isCodeCommandLine(line string) bool {
	if isBlankOrComment(line) {
		return false
	}
	key, _, found := strings.Cut(line, "=")
	return found && strings.TrimSpace(key) == codeCommandKey
}

func insertSetting(lines []string, headerIndex int, setting string) []string {
	if headerIndex < 0 {
		return append([]string{"[" + settingsSection + "]", setting, ""}, lines...)
	}
	inserted := append([]string{setting}, lines[headerIndex+1:]...)
	return append(lines[:headerIndex+1], inserted...)
}
