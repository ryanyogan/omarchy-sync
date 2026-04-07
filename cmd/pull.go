package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/basecamp/omarchy-sync/internal/daemon"
	"github.com/basecamp/omarchy-sync/internal/domain"
	"github.com/basecamp/omarchy-sync/internal/manifest"
	"github.com/basecamp/omarchy-sync/internal/merge"
	"github.com/basecamp/omarchy-sync/internal/reload"
	syncp "github.com/basecamp/omarchy-sync/internal/sync"
	"github.com/spf13/cobra"
)

var (
	pullDryRun bool
)

var pullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Pull remote changes and apply locally",
	RunE:  runPull,
}

func runPull(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	homeDir := resolveHome()
	repoPath := resolveRepoPath(cfg)
	manifestPath := resolveManifestPath(cfg)

	lock := &daemon.Lockfile{Path: filepath.Join(homeDir, domain.LockfilePath)}
	if err := lock.Acquire(); err != nil {
		return fmt.Errorf("acquiring lock: %w", err)
	}
	defer lock.Release()

	m, err := manifest.Load(manifestPath)
	if err != nil {
		return fmt.Errorf("loading manifest: %w", err)
	}

	merger := merge.New(repoPath)
	result, err := merger.Pull()
	if err != nil {
		return fmt.Errorf("pull: %w", err)
	}

	if result.Conflicts != nil {
		fmt.Fprintf(cmd.OutOrStdout(), "Conflicts saved to branch: %s\n", result.Conflicts.BranchName)
		fmt.Fprintf(cmd.OutOrStdout(), "Run 'git -C %s log %s' to see their version\n", repoPath, result.Conflicts.BranchName)
		fmt.Fprintf(cmd.OutOrStdout(), "Conflicted files: %v\n", result.Conflicts.ConflictedFiles)
	}

	if len(result.ChangedFiles) == 0 && result.Conflicts == nil {
		fmt.Fprintln(cmd.OutOrStdout(), "Already up to date")
		return nil
	}

	if pullDryRun {
		fmt.Fprintln(cmd.OutOrStdout(), "Dry-run: would apply the following files:")
		for _, f := range result.ChangedFiles {
			fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", f)
		}
		if result.Conflicts != nil {
			fmt.Fprintf(cmd.OutOrStdout(), "Conflicts would be saved to branch: %s\n", result.Conflicts.BranchName)
		}
		return nil
	}

	syncer := syncp.NewSyncer(homeDir, repoPath, int64(m.Settings.MaxFileSizeMB)*1024*1024)
	if len(result.ChangedFiles) > 0 {
		if err := syncer.ApplyAll(result.ChangedFiles); err != nil {
			return fmt.Errorf("applying changes: %w", err)
		}

		dispatcher := reload.New(homeDir)
		var homePaths []string
		for _, rf := range result.ChangedFiles {
			hp, err := syncer.HomePathFor(rf)
			if err == nil {
				homePaths = append(homePaths, hp)
			}
		}
		if errs := dispatcher.ReloadForPaths(homePaths); len(errs) > 0 {
			for _, e := range errs {
				fmt.Fprintf(cmd.ErrOrStderr(), "reload warning: %v\n", e)
			}
		}
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Applied %d files\n", len(result.ChangedFiles))
	return nil
}

func init() {
	pullCmd.Flags().BoolVar(&pullDryRun, "dry-run", false, "show what would be pulled without applying")
}
