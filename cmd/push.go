package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/basecamp/omarchy-sync/internal/daemon"
	"github.com/basecamp/omarchy-sync/internal/domain"
	"github.com/basecamp/omarchy-sync/internal/gitops"
	"github.com/basecamp/omarchy-sync/internal/manifest"
	syncp "github.com/basecamp/omarchy-sync/internal/sync"
	"github.com/spf13/cobra"
)

var (
	pushDryRun bool
)

var pushCmd = &cobra.Command{
	Use:   "push",
	Short: "Push local changes to remote",
	RunE:  runPush,
}

func runPush(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	homeDir := resolveHome()
	repoPath := resolveRepoPath(cfg)
	manifestPath := resolveManifestPath(cfg)

	lock := &daemon.Lockfile{Path: filepath.Join(homeDir, domain.LockfilePath)}
	if lock.IsLocked() {
		return fmt.Errorf("daemon is running — stop it first or let it handle syncing")
	}
	if err := lock.Acquire(); err != nil {
		return fmt.Errorf("acquiring lock: %w", err)
	}
	defer lock.Release()

	m, err := manifest.Load(manifestPath)
	if err != nil {
		return fmt.Errorf("loading manifest: %w", err)
	}

	syncer := syncp.NewSyncer(homeDir, repoPath, int64(m.Settings.MaxFileSizeMB)*1024*1024)
	staged, err := syncer.StageAll(m.AllPaths())
	if err != nil {
		return fmt.Errorf("staging files: %w", err)
	}

	git := gitops.New(repoPath)
	if cfg.AuthToken != "" {
		if err := git.SetTokenAuth(cfg.AuthToken); err != nil {
			return fmt.Errorf("setting auth: %w", err)
		}
		defer git.ClearTokenAuth()
	}

	if err := git.Add("."); err != nil {
		return fmt.Errorf("git add: %w", err)
	}

	if !git.HasChanges() {
		fmt.Fprintln(cmd.OutOrStdout(), "Nothing to push")
		return nil
	}

	if pushDryRun {
		fmt.Fprintln(cmd.OutOrStdout(), "Dry-run: would push the following files:")
		for _, f := range staged {
			fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", f)
		}
		return nil
	}

	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}
	commitMsg := fmt.Sprintf("sync: manual push from %s", hostname)
	if _, err := git.Commit(commitMsg); err != nil {
		return fmt.Errorf("git commit: %w", err)
	}

	err = git.Push()
	if err != nil && gitops.IsNotFastForward(err) {
		if pullErr := git.Pull(); pullErr != nil {
			return fmt.Errorf("pull before retry push: %w", pullErr)
		}
		err = git.Push()
	}
	if err != nil {
		return fmt.Errorf("git push: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Pushed %d files\n", len(staged))
	return nil
}

func init() {
	pushCmd.Flags().BoolVar(&pushDryRun, "dry-run", false, "show what would be pushed without pushing")
}
