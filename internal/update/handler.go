package update

import (
	"fmt"
	"os"
	"path/filepath"

	syncp "github.com/basecamp/omarchy-sync/internal/sync"
	"github.com/basecamp/omarchy-sync/internal/gitops"
)

// hookScript is the post-update hook content, embedded directly.
const hookScript = `#!/bin/bash
# omarchy-sync post-update hook
# Called by Omarchy after system update to signal the sync daemon
# to re-apply synced configs (omarchy-update may have reset them to defaults)

SIGNAL_FILE="${XDG_DATA_HOME:-$HOME/.local/share}/omarchy-sync/update-signal"
mkdir -p "$(dirname "$SIGNAL_FILE")"
touch "$SIGNAL_FILE"

# Also notify-send so user knows the daemon will re-apply
command -v notify-send >/dev/null && \
    notify-send "Omarchy Sync" "Omarchy updated. Re-applying your synced configs..." --icon=system-software-update 2>/dev/null || true
`

// Handler detects and recovers from omarchy-update config resets.
type Handler struct {
	HomeDir string
	RepoDir string
	Syncer  *syncp.Syncer
	Git     *gitops.Git
}

// New creates a Handler.
func New(homeDir, repoDir string, syncer *syncp.Syncer, git *gitops.Git) *Handler {
	return &Handler{
		HomeDir: homeDir,
		RepoDir: repoDir,
		Syncer:  syncer,
		Git:     git,
	}
}

// CheckAndReapply compares the current state of each path in repoPaths
// against what's in the sync repo. For any path where the local content
// differs from the repo version (indicating a reset by omarchy-refresh),
// re-applies the synced version from the repo using atomic write.
//
// Does NOT commit or push — the re-applied files stay local.
// The daemon should pause the watcher during this operation.
//
// Returns: list of files that were re-applied.
func (h *Handler) CheckAndReapply(repoPaths []string) ([]string, error) {
	var reapplied []string

	for _, rp := range repoPaths {
		matches, err := h.LocalMatchesRepo(rp)
		if err != nil {
			return reapplied, fmt.Errorf("checking %s: %w", rp, err)
		}
		if matches {
			continue
		}

		if err := h.Syncer.ApplyFile(rp); err != nil {
			return reapplied, fmt.Errorf("re-applying %s: %w", rp, err)
		}
		reapplied = append(reapplied, rp)
	}

	return reapplied, nil
}

// LocalMatchesRepo returns true if the file at homeDir/relPath has the same
// content as the file at repoDir/relPath.
// If the repo doesn't have the file: returns true (nothing to apply).
// If the local file doesn't exist: returns false (needs to be applied).
func (h *Handler) LocalMatchesRepo(repoRelPath string) (bool, error) {
	repoPath := filepath.Join(h.RepoDir, repoRelPath)
	if _, err := os.Stat(repoPath); os.IsNotExist(err) {
		return true, nil
	} else if err != nil {
		return false, fmt.Errorf("stat repo file %s: %w", repoPath, err)
	}

	localPath, err := h.Syncer.HomePathFor(repoRelPath)
	if err != nil {
		return false, err
	}

	if _, err := os.Stat(localPath); os.IsNotExist(err) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("stat local file %s: %w", localPath, err)
	}

	repoHash, err := syncp.HashFile(repoPath)
	if err != nil {
		return false, fmt.Errorf("hashing repo file %s: %w", repoPath, err)
	}

	localHash, err := syncp.HashFile(localPath)
	if err != nil {
		return false, fmt.Errorf("hashing local file %s: %w", localPath, err)
	}

	return repoHash == localHash, nil
}

// InstallPostUpdateHook writes the post-update hook script to
// ~/.config/omarchy/hooks/post-update and makes it executable.
// If the file already exists: SKIP (don't overwrite user's customization).
// The hook writes to a signal file that the daemon monitors.
func (h *Handler) InstallPostUpdateHook(signalFilePath string) error {
	hookDir := filepath.Join(h.HomeDir, ".config", "omarchy", "hooks")
	hookPath := filepath.Join(hookDir, "post-update")

	if _, err := os.Stat(hookPath); err == nil {
		return nil
	}

	if err := os.MkdirAll(hookDir, 0755); err != nil {
		return fmt.Errorf("creating hook dir %s: %w", hookDir, err)
	}

	if err := os.WriteFile(hookPath, []byte(hookScript), 0755); err != nil {
		return fmt.Errorf("writing hook %s: %w", hookPath, err)
	}

	return nil
}

// SignalFilePath returns the path of the signal file the hook writes to.
// Default: ~/.local/share/omarchy-sync/update-signal
func SignalFilePath(homeDir string) string {
	return filepath.Join(homeDir, ".local", "share", "omarchy-sync", "update-signal")
}
