package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:   "rm",
	Short: "Remove files from sync",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintln(os.Stderr, "not implemented")
		os.Exit(1)
	},
}
