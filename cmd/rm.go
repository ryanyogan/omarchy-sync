package cmd

import (
	"fmt"

	"github.com/basecamp/omarchy-sync/internal/gitops"
	syncp "github.com/basecamp/omarchy-sync/internal/sync"
	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:   "rm <path>",
	Short: "Remove a file from sync (preserves local copy)",
	Args:  cobra.ExactArgs(1),
	RunE:  runRm,
}

func runRm(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	homeDir := resolveHome()
	repoPath := resolveRepoPath(cfg)
	absPath := args[0]

	syncer := syncp.NewSyncer(homeDir, repoPath, 0)
	repoRel, err := syncer.RepoPathFor(absPath)
	if err != nil {
		return fmt.Errorf("resolving path: %w", err)
	}

	git := gitops.New(repoPath)
	if cfg.AuthToken != "" {
		if err := git.SetTokenAuth(cfg.AuthToken); err != nil {
			return fmt.Errorf("setting auth: %w", err)
		}
		defer git.ClearTokenAuth()
	}

	if _, err := git.RmCached(repoRel); err != nil {
		return fmt.Errorf("git rm --cached: %w", err)
	}

	preCommitHead, _ := git.RevParse("HEAD")

	commitMsg := fmt.Sprintf("sync: remove %s from sync", absPath)
	if _, err := git.Commit(commitMsg); err != nil {
		return fmt.Errorf("git commit: %w", err)
	}

	if err := git.Push(); err != nil {
		if preCommitHead != "" {
			git.ResetHard(preCommitHead)
		}
		return fmt.Errorf("git push: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Removed %s from sync (file preserved locally)\n", absPath)
	return nil
}
