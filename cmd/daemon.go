package cmd

import (
	"github.com/basecamp/omarchy-sync/internal/daemon"
	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Run sync daemon (foreground)",
	RunE:  runDaemon,
}

func runDaemon(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	dcfg := daemon.Config{
		ManifestPath: resolveManifestPath(cfg),
		HomeDir:      resolveHome(),
		RepoDir:      resolveRepoPath(cfg),
		RemoteURL:    cfg.RemoteURL,
		AuthToken:    cfg.AuthToken,
	}

	d, err := daemon.New(dcfg)
	if err != nil {
		return err
	}
	return d.Run()
}
