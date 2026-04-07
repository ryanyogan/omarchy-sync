package cmd

import (
	"fmt"
	"time"

	"github.com/basecamp/omarchy-sync/internal/merge"
	"github.com/spf13/cobra"
)

var conflictsCmd = &cobra.Command{
	Use:   "conflicts",
	Short: "Manage conflict branches",
}

var conflictsPruneCmd = &cobra.Command{
	Use:   "prune",
	Short: "Remove conflict branches older than 30 days",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}

		repoPath := resolveRepoPath(cfg)
		merger := merge.New(repoPath)

		pruned, err := merger.PruneConflictBranches(30 * 24 * time.Hour)
		if err != nil {
			return fmt.Errorf("pruning conflict branches: %w", err)
		}

		if len(pruned) == 0 {
			fmt.Fprintf(cmd.OutOrStdout(), "No conflict branches to prune\n")
			return nil
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Pruned %d conflict branches:\n", len(pruned))
		for _, branch := range pruned {
			fmt.Fprintf(cmd.OutOrStdout(), "  - %s\n", branch)
		}
		return nil
	},
}

var conflictsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List conflict branches",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return err
		}

		repoPath := resolveRepoPath(cfg)
		merger := merge.New(repoPath)

		branches, err := merger.ListConflictBranches()
		if err != nil {
			return fmt.Errorf("listing conflict branches: %w", err)
		}

		if len(branches) == 0 {
			fmt.Fprintf(cmd.OutOrStdout(), "No conflict branches\n")
			return nil
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Conflict branches:\n")
		for _, branch := range branches {
			fmt.Fprintf(cmd.OutOrStdout(), "  - %s\n", branch)
		}
		return nil
	},
}

func init() {
	conflictsCmd.AddCommand(conflictsPruneCmd)
	conflictsCmd.AddCommand(conflictsListCmd)
}
