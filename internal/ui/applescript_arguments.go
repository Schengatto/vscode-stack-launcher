package ui

import "path"

func appleScriptArguments(script string, arguments ...string) []string {
	return append([]string{"-e", script}, arguments...)
}

func labelsOf(keyLabelPairs []string) []string {
	labels := make([]string, 0, len(keyLabelPairs)/2)
	for index := 1; index < len(keyLabelPairs); index += 2 {
		labels = append(labels, keyLabelPairs[index])
	}
	return labels
}

func keyForLabel(keyLabelPairs []string, label string) (string, bool) {
	if label == "" {
		return "", false
	}
	for index := 0; index+1 < len(keyLabelPairs); index += 2 {
		if keyLabelPairs[index+1] == label {
			return keyLabelPairs[index], true
		}
	}
	return "", false
}

func trimChosenPath(chosenPath string) string {
	if chosenPath == "" {
		return ""
	}
	return path.Clean(chosenPath)
}
