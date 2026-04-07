package watcher

import (
	"os"
	"path/filepath"
	"strings"
)

var tempSuffixes = []string{".swp", ".swo", "~"}

// ShouldIgnore returns true if absPath should not be watched or emitted.
func ShouldIgnore(absPath string) bool {
	base := filepath.Base(absPath)

	if strings.HasPrefix(base, ".#") {
		return true
	}

	if strings.HasSuffix(absPath, ".omarchy-sync.tmp") {
		return true
	}

	if base == ".DS_Store" {
		return true
	}

	for _, part := range strings.Split(absPath, string(filepath.Separator)) {
		if part == ".git" {
			return true
		}
	}

	for _, suf := range tempSuffixes {
		if strings.HasSuffix(base, suf) {
			return true
		}
	}

	if strings.Contains(base, ".bak.") {
		return true
	}

	if matched, _ := filepath.Match("*.tmp*", base); matched {
		return true
	}

	return false
}

// IsDir returns true if absPath is a directory.
func IsDir(absPath string) bool {
	info, err := os.Stat(absPath)
	if err != nil {
		return false
	}
	return info.IsDir()
}
