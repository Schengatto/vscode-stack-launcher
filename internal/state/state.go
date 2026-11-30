package state

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Schengatto/vscode-stack-launcher/internal/config"
	"github.com/Schengatto/vscode-stack-launcher/internal/fsutil"
)

func Path(key string) string {
	return filepath.Join(config.AppDir(), "state", key)
}

func Read(key string) string {
	data, err := os.ReadFile(Path(key))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func Write(key, value string) error {
	return fsutil.WriteFileCreatingDirs(Path(key), []byte(value))
}

func SafeName(name string) string {
	return strings.Map(replaceUnsafeFileNameRune, name)
}

func replaceUnsafeFileNameRune(r rune) rune {
	if isSafeFileNameRune(r) {
		return r
	}
	return '_'
}

func isSafeFileNameRune(r rune) bool {
	isLetter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
	isDigit := r >= '0' && r <= '9'
	return isLetter || isDigit || r == '.' || r == '_' || r == '-'
}
