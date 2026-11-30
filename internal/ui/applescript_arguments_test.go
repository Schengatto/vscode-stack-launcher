package ui

import (
	"reflect"
	"testing"
)

var sampleKeyLabelPairs = []string{"go", "Go backend", "web", "Web frontend", "web-copy", "Web frontend"}

func TestAppleScriptArgumentsPassTextAsArgvAfterTheScript(t *testing.T) {
	got := appleScriptArguments("on run argv\nend run", "Title", "it's \"quoted\"")
	want := []string{"-e", "on run argv\nend run", "Title", "it's \"quoted\""}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLabelsOfKeepsOnlyTheLabels(t *testing.T) {
	got := labelsOf(sampleKeyLabelPairs)
	want := []string{"Go backend", "Web frontend", "Web frontend"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestKeyForLabelReturnsTheFirstMatchingKey(t *testing.T) {
	key, found := keyForLabel(sampleKeyLabelPairs, "Web frontend")
	if !found || key != "web" {
		t.Errorf("got %q, %v, want %q, true", key, found, "web")
	}
}

func TestKeyForLabelRejectsUnknownAndEmptyLabels(t *testing.T) {
	for _, label := range []string{"Rust", ""} {
		if key, found := keyForLabel(sampleKeyLabelPairs, label); found {
			t.Errorf("label %q: got key %q, want not found", label, key)
		}
	}
}

func TestTrimChosenPathDropsTheTrailingSlash(t *testing.T) {
	cases := map[string]string{
		"/Users/me/Projects/": "/Users/me/Projects",
		"/Users/me/Projects":  "/Users/me/Projects",
		"/":                   "/",
		"":                    "",
	}
	for chosenPath, want := range cases {
		if got := trimChosenPath(chosenPath); got != want {
			t.Errorf("trimChosenPath(%q) = %q, want %q", chosenPath, got, want)
		}
	}
}
