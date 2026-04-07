package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/basecamp/omarchy-sync/internal/gitops"
	"github.com/basecamp/omarchy-sync/internal/manifest"
	syncp "github.com/basecamp/omarchy-sync/internal/sync"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Show what would be pushed",
	RunE:  runDiff,
}

func runDiff(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	homeDir := resolveHome()
	repoPath := resolveRepoPath(cfg)
	manifestPath := resolveManifestPath(cfg)

	m, err := manifest.Load(manifestPath)
	if err != nil {
		return fmt.Errorf("loading manifest: %w", err)
	}

	syncer := syncp.NewSyncer(homeDir, repoPath, int64(m.Settings.MaxFileSizeMB)*1024*1024)
	allPaths := m.AllPaths()

	var changed []string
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
			changed = append(changed, absPath)
		}
	}

	if len(changed) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No differences")
		return nil
	}

	fmt.Fprintln(cmd.OutOrStdout(), "Files that would be pushed:")
	for _, p := range changed {
		fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", p)
	}

	git := gitops.New(repoPath)
	if _, err := syncer.StageAll(changed); err == nil {
		if err := git.Add("."); err == nil {
			diff, err := git.Diff("--cached")
			if err == nil && diff != "" {
				fmt.Fprintln(cmd.OutOrStdout())
				fmt.Fprint(cmd.OutOrStdout(), diff)
			}
			git.ResetHead()
		}
	}

	return nil
}
