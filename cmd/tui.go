package cmd

import (
	"fmt"

	"github.com/basecamp/omarchy-sync/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Open the interactive dashboard",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := loadConfig()
		if err != nil {
			return fmt.Errorf("not initialized — run 'omarchy-sync init' first")
		}
		homeDir := resolveHome()
		repoPath := resolveRepoPath(cfg)
		m := tui.NewModel(homeDir, repoPath, Version)
		p := tea.NewProgram(m, tea.WithAltScreen())
		_, err = p.Run()
		return err
	},
}
