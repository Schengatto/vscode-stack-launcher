package config

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"strings"
)

const (
	noSection       = ""
	settingsSection = "settings"
	commonSection   = "common"
)

var (
	utf8ByteOrderMark = []byte("\xef\xbb\xbf")
	errNotKeyValue    = errors.New(`expected "key = value"`)
)

type parser struct {
	config       *Config
	section      string
	currentStack *Stack
}

func parse(data []byte, source string) (*Config, error) {
	lineParser := parser{config: newConfig(source)}
	scanner := bufio.NewScanner(bytes.NewReader(bytes.TrimPrefix(data, utf8ByteOrderMark)))
	for lineNumber := 1; scanner.Scan(); lineNumber++ {
		if err := lineParser.parseLine(scanner.Text()); err != nil {
			return nil, fmt.Errorf("%s, line %d: %w", source, lineNumber, err)
		}
	}
	return lineParser.config, scanner.Err()
}

func (p *parser) parseLine(rawLine string) error {
	line := strings.TrimSpace(rawLine)
	if isBlankOrComment(line) {
		return nil
	}
	if isSectionHeader(line) {
		p.enterSection(sectionName(line))
		return nil
	}
	key, value, found := strings.Cut(line, "=")
	if !found {
		return errNotKeyValue
	}
	p.applySetting(strings.TrimSpace(key), strings.TrimSpace(value))
	return nil
}

func isBlankOrComment(line string) bool {
	return line == "" || line[0] == '#' || line[0] == ';'
}

func isSectionHeader(line string) bool {
	return strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]")
}

func sectionName(header string) string {
	return strings.TrimSpace(header[1 : len(header)-1])
}

func (p *parser) enterSection(name string) {
	p.section = name
	p.currentStack = nil
	if name != settingsSection && name != commonSection {
		p.currentStack = p.config.findOrAddStack(name)
	}
}

func (p *parser) applySetting(key, value string) {
	switch p.section {
	case noSection:
	case settingsSection:
		p.applyGlobalSetting(key, value)
	case commonSection:
		p.applyCommonSetting(key, value)
	default:
		p.applyStackSetting(key, value)
	}
}

func (p *parser) applyGlobalSetting(key, value string) {
	if key == "code_command" {
		p.config.CodeCommand = value
	}
}

func (p *parser) applyCommonSetting(key, value string) {
	if key == "ext" {
		p.config.CommonExtensions = appendIfNotEmpty(p.config.CommonExtensions, value)
	}
}

func (p *parser) applyStackSetting(key, value string) {
	switch key {
	case "name":
		p.currentStack.Name = value
	case "profile":
		p.currentStack.Profile = value
	case "ext":
		p.currentStack.Extensions = appendIfNotEmpty(p.currentStack.Extensions, value)
	}
}

func appendIfNotEmpty(values []string, value string) []string {
	if value == "" {
		return values
	}
	return append(values, value)
}
