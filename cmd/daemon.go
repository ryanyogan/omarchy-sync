package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Run as daemon",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintln(os.Stderr, "not implemented")
		os.Exit(1)
	},
}
