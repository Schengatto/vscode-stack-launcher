package vscode

import "strings"

func splitCommandLine(commandLine string) []string {
	var parts []string
	var token strings.Builder
	inQuotes, hasToken := false, false
	flushToken := func() {
		if hasToken {
			parts = append(parts, token.String())
			token.Reset()
			hasToken = false
		}
	}
	for _, character := range commandLine {
		switch {
		case character == '"':
			inQuotes = !inQuotes
			hasToken = true
		case isBlank(character) && !inQuotes:
			flushToken()
		default:
			token.WriteRune(character)
			hasToken = true
		}
	}
	flushToken()
	return parts
}

func isBlank(character rune) bool {
	return character == ' ' || character == '\t'
}
