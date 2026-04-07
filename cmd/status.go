package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/basecamp/omarchy-sync/internal/daemon"
	"github.com/basecamp/omarchy-sync/internal/domain"
	"github.com/basecamp/omarchy-sync/internal/gitops"
	"github.com/basecamp/omarchy-sync/internal/manifest"
	"github.com/basecamp/omarchy-sync/internal/merge"
	syncp "github.com/basecamp/omarchy-sync/internal/sync"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show sync status",
	RunE:  runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(cmd.OutOrStdout(), "Not initialized. Run 'omarchy-sync init <repo-url>'")
		return nil
	}

	homeDir := resolveHome()
	repoPath := resolveRepoPath(cfg)
	manifestPath := resolveManifestPath(cfg)
	out := cmd.OutOrStdout()

	lock := &daemon.Lockfile{Path: filepath.Join(homeDir, domain.LockfilePath)}
	if lock.IsLocked() {
		fmt.Fprintln(out, "Daemon: running")
	} else {
		fmt.Fprintln(out, "Daemon: stopped")
	}

	git := gitops.New(repoPath)
	if !git.IsRepo() {
		fmt.Fprintln(out, "Repo: not found")
		return nil
	}

	if remote, err := git.RemoteGetURL(); err == nil {
		fmt.Fprintf(out, "Remote: %s\n", remote)
	}

	if logs, err := git.Log(1); err == nil && len(logs) > 0 {
		fmt.Fprintf(out, "Last sync: %s\n", logs[0].Date.Format("2006-01-02 15:04:05"))
	}

	m, err := manifest.Load(manifestPath)
	if err != nil {
		fmt.Fprintf(out, "Manifest: error loading (%v)\n", err)
		return nil
	}

	syncer := syncp.NewSyncer(homeDir, repoPath, int64(m.Settings.MaxFileSizeMB)*1024*1024)
	allPaths := m.AllPaths()

	var modified []string
	for _, absPath := range allPaths {
		repoRel, err := syncer.RepoPathFor(absPath)
		if err != nil {
			continue
		}
		repoFile := filepath.Join(repoPath, repoRel)

		homeHash, err1 := syncp.HashFile(absPath)
		repoHash, err2 := syncp.HashFile(repoFile)
		if err1 != nil && err2 != nil {
			continue
		}
		if err1 != nil || err2 != nil || homeHash != repoHash {
			modified = append(modified, absPath)
		}
	}

	if len(modified) > 0 {
		fmt.Fprintln(out, "Pending changes:")
		for _, p := range modified {
			fmt.Fprintf(out, "  M %s\n", p)
		}
	} else {
		fmt.Fprintln(out, "No pending changes")
	}

	merger := merge.New(repoPath)
	conflictBranches, err := merger.ListConflictBranches()
	if err == nil && len(conflictBranches) > 0 {
		fmt.Fprintln(out, "Conflicts:")
		for _, b := range conflictBranches {
			fmt.Fprintf(out, "  %s\n", b)
		}
	}

	return nil
}

