package domain

import "time"

// Component represents a desktop component that can be reloaded
type Component string

const (
	ComponentHyprland   Component = "hyprland"
	ComponentWaybar     Component = "waybar"
	ComponentWalker     Component = "walker"
	ComponentMako       Component = "mako"
	ComponentKitty      Component = "kitty"
	ComponentGhostty    Component = "ghostty"
	ComponentAlacritty  Component = "alacritty"
	ComponentTmux       Component = "tmux"
	ComponentHypridle   Component = "hypridle"
	ComponentHyprsunset Component = "hyprsunset"
	ComponentBtop       Component = "btop"
	ComponentShell      Component = "shell"     // no reload — next session
	ComponentNeovim     Component = "neovim"    // no reload — next open
	ComponentGit        Component = "git"       // no reload
	ComponentStarship   Component = "starship"  // no reload
)

// ManifestEntry defines a sync path with its category and reload target
type ManifestEntry struct {
	Path        string    // glob pattern, relative to $HOME
	Category    string    // e.g., "hyprland", "shell", "packages"
	Component   Component // which component to reload on change
	Description string
}

// SyncConfig holds the daemon configuration
type SyncConfig struct {
	RemoteURL    string
	AuthToken    string
	RepoPath     string        // default: ~/.local/share/omarchy-sync/repo/
	PollInterval time.Duration // default: 5 minutes
	MaxFileSize  int64         // default: 1MB
}

// SyncState holds current sync state
type SyncState struct {
	LastSyncTime   time.Time
	LastCommitHash string
	PendingPaths   []string
	Conflicts      []ConflictInfo
}

// ConflictInfo describes a merge conflict
type ConflictInfo struct {
	FilePath   string
	BranchName string // conflicts/<timestamp>
	ResolvedAt time.Time
}

// ChangedPath represents a file change from the watcher
type ChangedPath struct {
	AbsPath   string
	Component Component
}
