package service

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed omarchy-sync.service
var serviceFileContent string

// ServiceFileContent returns the embedded .service file content.
func ServiceFileContent() string {
	return serviceFileContent
}

// ServiceFilePath returns ~/.config/systemd/user/omarchy-sync.service.
func ServiceFilePath(homeDir string) string {
	return filepath.Join(homeDir, ".config", "systemd", "user", "omarchy-sync.service")
}

// InstallService copies the omarchy-sync.service file to
// ~/.config/systemd/user/omarchy-sync.service and runs systemctl --user daemon-reload.
func InstallService(content, homeDir string) error {
	path := ServiceFilePath(homeDir)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("creating systemd user dir: %w", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("writing service file: %w", err)
	}

	cmd := exec.Command("systemctl", "--user", "daemon-reload")
	_ = cmd.Run()

	return nil
}

// UninstallService disables the service, stops it, removes the service file,
// and reloads the systemd daemon.
func UninstallService(homeDir string) error {
	cmd := exec.Command("systemctl", "--user", "disable", "omarchy-sync.service")
	_ = cmd.Run()

	cmd = exec.Command("systemctl", "--user", "stop", "omarchy-sync.service")
	_ = cmd.Run()

	path := ServiceFilePath(homeDir)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing service file: %w", err)
	}

	cmd = exec.Command("systemctl", "--user", "daemon-reload")
	_ = cmd.Run()

	return nil
}

// IsEnabled returns true if the service is enabled (systemctl --user is-enabled).
func IsEnabled() bool {
	cmd := exec.Command("systemctl", "--user", "is-enabled", "omarchy-sync.service")
	return cmd.Run() == nil
}

// IsActive returns true if the service is currently running.
func IsActive() bool {
	cmd := exec.Command("systemctl", "--user", "is-active", "omarchy-sync.service")
	return cmd.Run() == nil
}
