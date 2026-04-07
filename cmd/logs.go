package cmd

import (
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Tail the daemon's systemd journal",
	RunE: func(cmd *cobra.Command, args []string) error {
		c := exec.Command("journalctl", "--user", "-u", "omarchy-sync.service", "-f", "--no-pager")
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		return c.Run()
	},
}
