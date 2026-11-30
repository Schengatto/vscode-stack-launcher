//go:build !windows

package ui

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func menu(tool, text string, keyLabelPairs []string) (string, error) {
	switch tool {
	case zenityTool:
		return zenityMenu(text, keyLabelPairs)
	case kdialogTool:
		return kdialogMenu(text, keyLabelPairs)
	case osascriptTool:
		return appleScriptMenu(text, keyLabelPairs)
	default:
		return textMenu(text, keyLabelPairs)
	}
}

func zenityMenu(text string, keyLabelPairs []string) (string, error) {
	args := []string{"--list", "--title=" + windowTitle, "--text=" + escapeMarkup(text),
		"--column=key", "--column=" + text, "--hide-column=1", "--print-column=1",
		"--hide-header", "--width=480", "--height=460"}
	output, err := dialogOutput(exec.Command(zenityTool, append(args, keyLabelPairs...)...))
	if err != nil {
		return "", err
	}
	key, _, _ := strings.Cut(output, "|")
	if key == "" {
		return "", errCanceled
	}
	return key, nil
}

func kdialogMenu(text string, keyLabelPairs []string) (string, error) {
	args := append([]string{"--title", windowTitle, "--menu", text}, keyLabelPairs...)
	return dialogOutput(exec.Command(kdialogTool, args...))
}

func textMenu(text string, keyLabelPairs []string) (string, error) {
	printTextMenu(text, keyLabelPairs)
	line, err := readInputLine()
	if err != nil {
		return "", err
	}
	choice, err := strconv.Atoi(line)
	if err != nil || choice < 1 || choice > len(keyLabelPairs)/2 {
		return "", errCanceled
	}
	return keyLabelPairs[(choice-1)*2], nil
}

func printTextMenu(text string, keyLabelPairs []string) {
	fmt.Fprintln(os.Stderr, text)
	for index := 0; index+1 < len(keyLabelPairs); index += 2 {
		fmt.Fprintf(os.Stderr, "  %2d) %s\n", index/2+1, keyLabelPairs[index+1])
	}
	fmt.Fprint(os.Stderr, "> ")
}
