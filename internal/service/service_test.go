package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServiceFileContent(t *testing.T) {
	content := ServiceFileContent()

	for _, expected := range []string{
		"[Unit]",
		"[Service]",
		"[Install]",
		"Type=notify",
		"WantedBy=graphical-session.target",
		"omarchy-sync daemon",
	} {
		if !strings.Contains(content, expected) {
			t.Errorf("service file missing %q", expected)
		}
	}
}

func TestServiceFilePath(t *testing.T) {
	path := ServiceFilePath("/home/test")
	expected := "/home/test/.config/systemd/user/omarchy-sync.service"
	if path != expected {
		t.Errorf("got %q, want %q", path, expected)
	}
}

func TestInstallService(t *testing.T) {
	homeDir := t.TempDir()
	content := ServiceFileContent()

	if err := InstallService(content, homeDir); err != nil {
		t.Fatalf("InstallService: %v", err)
	}

	path := ServiceFilePath(homeDir)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading installed service file: %v", err)
	}

	if string(data) != content {
		t.Error("installed content does not match embedded content")
	}
}

func TestUninstallService(t *testing.T) {
	homeDir := t.TempDir()

	if err := InstallService(ServiceFileContent(), homeDir); err != nil {
		t.Fatalf("InstallService: %v", err)
	}

	path := ServiceFilePath(homeDir)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("service file should exist after install: %v", err)
	}

	if err := UninstallService(homeDir); err != nil {
		t.Fatalf("UninstallService: %v", err)
	}

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("service file should be removed after uninstall")
	}
}

func TestInstallCreatesDirectory(t *testing.T) {
	homeDir := t.TempDir()
	expected := filepath.Join(homeDir, ".config", "systemd", "user")

	if err := InstallService(ServiceFileContent(), homeDir); err != nil {
		t.Fatalf("InstallService: %v", err)
	}

	info, err := os.Stat(expected)
	if err != nil {
		t.Fatalf("systemd user dir not created: %v", err)
	}
	if !info.IsDir() {
		t.Error("expected directory")
	}
}
