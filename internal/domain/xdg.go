package domain

import (
	"os"
	"path/filepath"
)

// ConfigHome returns $XDG_CONFIG_HOME or ~/.config/ if not set
func ConfigHome() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return xdg
	}
	return filepath.Join(os.Getenv("HOME"), ".config")
}

// DataHome returns $XDG_DATA_HOME or ~/.local/share/ if not set
func DataHome() string {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
		return xdg
	}
	return filepath.Join(os.Getenv("HOME"), ".local", "share")
}

// ExpandHome expands ~ to $HOME in a path
func ExpandHome(path string) string {
	if len(path) > 0 && path[0] == '~' {
		return filepath.Join(os.Getenv("HOME"), path[1:])
	}
	return path
}

// ResolveRepoPath returns the full path to the sync git repo
func ResolveRepoPath() string {
	return filepath.Join(os.Getenv("HOME"), DefaultRepoSubPath)
}

// ResolveLockfilePath returns the full lockfile path
func ResolveLockfilePath() string {
	return filepath.Join(os.Getenv("HOME"), LockfilePath)
}

// ResolveConfigPath returns the full config.toml path
func ResolveConfigPath() string {
	return filepath.Join(os.Getenv("HOME"), ConfigSubPath)
}
