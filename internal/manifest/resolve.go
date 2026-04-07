package manifest

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/basecamp/omarchy-sync/internal/domain"
)

func expandPath(p string) string {
	p = domain.ExpandHome(p)

	if strings.Contains(p, "$XDG_CONFIG_HOME") {
		p = strings.ReplaceAll(p, "$XDG_CONFIG_HOME", domain.ConfigHome())
	}
	if strings.Contains(p, "$XDG_DATA_HOME") {
		p = strings.ReplaceAll(p, "$XDG_DATA_HOME", domain.DataHome())
	}

	return filepath.Clean(p)
}

func resolvePaths(patterns []string) ([]string, error) {
	var result []string
	for _, pattern := range patterns {
		expanded := expandPath(pattern)

		if strings.Contains(expanded, "**") {
			matches, err := expandDoubleStar(expanded)
			if err != nil {
				return nil, err
			}
			result = append(result, matches...)
			continue
		}

		if containsGlobMeta(expanded) {
			matches, err := filepath.Glob(expanded)
			if err != nil {
				return nil, err
			}
			result = append(result, matches...)
			continue
		}

		if strings.HasSuffix(pattern, "/") {
			entries, err := walkDir(expanded)
			if err != nil {
				continue
			}
			result = append(result, entries...)
			continue
		}

		if _, err := os.Lstat(expanded); err == nil {
			result = append(result, expanded)
		}
	}
	return result, nil
}

// expandDoubleStar handles patterns containing ** by walking the directory tree.
// Go's filepath.Glob doesn't support ** so we split on it and walk.
func expandDoubleStar(pattern string) ([]string, error) {
	idx := strings.Index(pattern, "**")
	base := pattern[:idx]
	suffix := pattern[idx+2:]

	suffix = strings.TrimPrefix(suffix, string(filepath.Separator))

	base = filepath.Clean(base)
	if _, err := os.Stat(base); os.IsNotExist(err) {
		return nil, nil
	}

	var matches []string
	err := filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}

		if suffix == "" {
			matches = append(matches, path)
			return nil
		}

		matched, matchErr := filepath.Match(suffix, filepath.Base(path))
		if matchErr != nil {
			return matchErr
		}
		if matched {
			matches = append(matches, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return matches, nil
}

func walkDir(dir string) ([]string, error) {
	dir = filepath.Clean(dir)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil, err
	}

	var files []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func containsGlobMeta(p string) bool {
	return strings.ContainsAny(p, "*?[")
}

func isExcludedSymlink(path string) bool {
	target, err := os.Readlink(path)
	if err != nil {
		return false
	}

	home := os.Getenv("HOME")
	if filepath.IsAbs(target) && strings.HasPrefix(target, home) {
		target = strings.TrimPrefix(target, home+string(filepath.Separator))
	}

	for _, prefix := range domain.ExcludedSymlinkTargetPrefixes {
		if strings.HasPrefix(target, prefix) {
			return true
		}
	}
	return false
}

func filterExcludedSymlinks(paths []string) []string {
	var filtered []string
	for _, p := range paths {
		if isExcludedSymlink(p) {
			continue
		}
		filtered = append(filtered, p)
	}
	return filtered
}

func filterTempFiles(paths []string) []string {
	var filtered []string
	for _, p := range paths {
		if isTempFile(filepath.Base(p)) {
			continue
		}
		filtered = append(filtered, p)
	}
	return filtered
}

func isTempFile(name string) bool {
	for _, pattern := range domain.TempFilePatterns {
		matched, _ := filepath.Match(pattern, name)
		if matched {
			return true
		}
	}
	return false
}
