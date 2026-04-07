package domain

import "time"

const (
	DefaultDebounceInterval = 500 * time.Millisecond
	DefaultPollInterval     = 5 * time.Minute
	DefaultMaxFileSize      = 1 * 1024 * 1024 // 1MB
	DefaultPushTimeout      = 30 * time.Second
	DefaultMaxPushRetries   = 3
	LockfilePath            = ".local/share/omarchy-sync/lock"       // relative to $HOME
	DefaultRepoSubPath      = ".local/share/omarchy-sync/repo"       // relative to $HOME
	ConfigSubPath           = ".config/omarchy-sync/config.toml"     // relative to $HOME
)

// TempFilePatterns lists file patterns that should never be synced
var TempFilePatterns = []string{
	"*.swp", "*.swo", "*~", "*.tmp",
	"*.bak.*",  // matches omarchy's timestamped backups
	".git",
	".DS_Store",
}

// ExcludedSymlinkTargetPrefixes — these symlink targets mean the source is theme/distro-managed
var ExcludedSymlinkTargetPrefixes = []string{
	".config/omarchy/current/theme/",
	".local/share/omarchy/",
}

// ReloadCommands maps each component to its reload command(s)
// These were verified on a real Omarchy 3.5 install
var ReloadCommands = map[Component][]string{
	ComponentHyprland:   {"hyprctl reload"},
	ComponentWaybar:     {"pkill -x waybar", "uwsm-app -- waybar"},  // pkill first, then restart
	ComponentHypridle:   {"pkill -x hypridle", "uwsm-app -- hypridle"},
	ComponentHyprsunset: {"pkill -x hyprsunset", "uwsm-app -- hyprsunset"},
	ComponentMako:       {"makoctl reload"},
	ComponentTmux:       {"tmux source-file ~/.config/tmux/tmux.conf"},
	ComponentWalker:     {"systemctl --user restart elephant.service"},
	// Alacritty, Kitty, Ghostty, Btop handled specially (signals/touch) — see reload package
}
