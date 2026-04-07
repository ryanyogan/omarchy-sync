package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/basecamp/omarchy-sync/internal/bootstrap"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init <repo-url>",
	Short: "Initialize omarchy-sync with a remote repository",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		repoURL := args[0]

		token, _ := bootstrap.ExtractToken(repoURL)
		if token == "" {
			if envToken := os.Getenv("OMARCHY_SYNC_TOKEN"); envToken != "" {
				if strings.HasPrefix(repoURL, "https://") {
					repoURL = fmt.Sprintf("https://%s@%s", envToken, repoURL[len("https://"):])
				}
			}
		}

		result, err := bootstrap.Bootstrap(bootstrap.Config{RepoURL: repoURL})
		if err != nil {
			fmt.Fprintf(os.Stderr, "bootstrap failed: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Applied %d files\n", len(result.AppliedFiles))

		if len(result.Conflicts) > 0 {
			fmt.Printf("Overwrote %d existing files with synced versions\n", len(result.Conflicts))
		}

		if len(result.InstallCommands) > 0 {
			fmt.Println("\nPackages to install:")
			for _, c := range result.InstallCommands {
				fmt.Printf("  %s\n", c)
			}
		}

		fmt.Println("\nBootstrap complete. Run `systemctl --user enable --now omarchy-sync` to start the daemon.")
	},
}
