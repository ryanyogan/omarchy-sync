package cmd

import (
	"fmt"
	"os"

	"github.com/basecamp/omarchy-sync/internal/service"
	"github.com/spf13/cobra"
)

var serviceCmd = &cobra.Command{
	Use:   "service",
	Short: "Manage the systemd user service",
	Long:  `Install, uninstall, or check the status of the omarchy-sync systemd user service.`,
}

var serviceInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install and enable the systemd user service",
	RunE: func(cmd *cobra.Command, args []string) error {
		homeDir := resolveHome()
		content := service.ServiceFileContent()

		if err := service.InstallService(content, homeDir); err != nil {
			return fmt.Errorf("installing service: %w", err)
		}

		fmt.Printf("installed: %s\n", service.ServiceFilePath(homeDir))
		fmt.Println("enable with: systemctl --user enable --now omarchy-sync.service")
		return nil
	},
}

var serviceUninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Disable and remove the systemd user service",
	RunE: func(cmd *cobra.Command, args []string) error {
		homeDir := resolveHome()

		if err := service.UninstallService(homeDir); err != nil {
			return fmt.Errorf("uninstalling service: %w", err)
		}

		fmt.Println("service uninstalled")
		return nil
	},
}

var serviceStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show service status",
	Run: func(cmd *cobra.Command, args []string) {
		homeDir := resolveHome()
		path := service.ServiceFilePath(homeDir)

		if _, err := os.Stat(path); os.IsNotExist(err) {
			fmt.Println("installed: no")
		} else {
			fmt.Printf("installed: %s\n", path)
		}

		if service.IsEnabled() {
			fmt.Println("enabled:   yes")
		} else {
			fmt.Println("enabled:   no")
		}

		if service.IsActive() {
			fmt.Println("active:    yes")
		} else {
			fmt.Println("active:    no")
		}
	},
}

func init() {
	serviceCmd.AddCommand(serviceInstallCmd)
	serviceCmd.AddCommand(serviceUninstallCmd)
	serviceCmd.AddCommand(serviceStatusCmd)
}
