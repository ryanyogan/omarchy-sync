package reload

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/basecamp/omarchy-sync/internal/domain"
)

func TestComponentForPath(t *testing.T) {
	d := New("/home/test")

	tests := []struct {
		path     string
		expected domain.Component
	}{
		{"/home/test/.config/hypr/bindings.conf", domain.ComponentHyprland},
		{"/home/test/.config/hypr/hyprland.conf", domain.ComponentHyprland},
		{"/home/test/.config/waybar/config.jsonc", domain.ComponentWaybar},
		{"/home/test/.config/waybar/style.css", domain.ComponentWaybar},
		{"/home/test/.config/walker/config.toml", domain.ComponentWalker},
		{"/home/test/.config/kitty/kitty.conf", domain.ComponentKitty},
		{"/home/test/.config/ghostty/config", domain.ComponentGhostty},
		{"/home/test/.config/alacritty/alacritty.toml", domain.ComponentAlacritty},
		{"/home/test/.config/tmux/tmux.conf", domain.ComponentTmux},
		{"/home/test/.config/btop/btop.conf", domain.ComponentBtop},
		{"/home/test/.bashrc", domain.ComponentShell},
		{"/home/test/.config/starship.toml", domain.ComponentShell},
		{"/other/path/file.txt", domain.ComponentShell},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := d.ComponentForPath(tt.path)
			if got != tt.expected {
				t.Errorf("ComponentForPath(%q) = %q, want %q", tt.path, got, tt.expected)
			}
		})
	}
}

func TestComponentForPath_TrailingSlashOnHome(t *testing.T) {
	d := New("/home/test/")
	got := d.ComponentForPath("/home/test/.config/hypr/foo.conf")
	if got != domain.ComponentHyprland {
		t.Errorf("got %q, want %q", got, domain.ComponentHyprland)
	}
}

func TestDeduplication(t *testing.T) {
	var mu sync.Mutex
	calls := make(map[domain.Component]int)

	origReloadComponent := reloadComponentFunc
	reloadComponentFunc = func(d *Dispatcher, comp domain.Component, files []string) []error {
		mu.Lock()
		calls[comp]++
		mu.Unlock()
		return nil
	}
	defer func() { reloadComponentFunc = origReloadComponent }()

	d := New("/home/test")
	d.ReloadForPathsWithHook(
		[]string{
			"/home/test/.config/hypr/bindings.conf",
			"/home/test/.config/hypr/hyprland.conf",
			"/home/test/.config/waybar/config.jsonc",
		},
		false,
	)

	if calls[domain.ComponentHyprland] != 1 {
		t.Errorf("Hyprland reloaded %d times, want 1", calls[domain.ComponentHyprland])
	}
	if calls[domain.ComponentWaybar] != 1 {
		t.Errorf("Waybar reloaded %d times, want 1", calls[domain.ComponentWaybar])
	}
}

func TestNoReloadForShellPaths(t *testing.T) {
	var mu sync.Mutex
	calls := make(map[domain.Component]int)

	origReloadComponent := reloadComponentFunc
	reloadComponentFunc = func(d *Dispatcher, comp domain.Component, files []string) []error {
		mu.Lock()
		calls[comp]++
		mu.Unlock()
		return nil
	}
	defer func() { reloadComponentFunc = origReloadComponent }()

	d := New("/home/test")
	d.ReloadForPathsWithHook(
		[]string{"/home/test/.bashrc", "/home/test/.gitconfig"},
		false,
	)

	if calls[domain.ComponentShell] != 1 {
		t.Errorf("expected shell component dispatched once (for no-op), got %d", calls[domain.ComponentShell])
	}
}

func TestGracefulSkipMissingProcess(t *testing.T) {
	d := New("/home/test")
	errs := d.reloadSignal("kitty_nonexistent_process_xyz_12345", "SIGUSR1")
	if len(errs) != 0 {
		t.Errorf("expected no errors for missing process, got %v", errs)
	}
}

func TestAlacrittyTouchesFiles(t *testing.T) {
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "alacritty.toml")
	if err := os.WriteFile(configFile, []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}

	infoBefore, _ := os.Stat(configFile)

	d := New(tmpDir)
	errs := d.reloadAlacritty([]string{configFile})
	if len(errs) != 0 {
		t.Errorf("unexpected errors: %v", errs)
	}

	infoAfter, _ := os.Stat(configFile)
	if infoAfter.ModTime().Before(infoBefore.ModTime()) {
		t.Error("expected mtime to be updated after touch")
	}
}

func TestPostSyncHookExecuted(t *testing.T) {
	tmpDir := t.TempDir()
	hookDir := filepath.Join(tmpDir, ".config", "omarchy", "hooks")
	if err := os.MkdirAll(hookDir, 0755); err != nil {
		t.Fatal(err)
	}

	markerFile := filepath.Join(tmpDir, "hook-ran")
	hookScript := filepath.Join(hookDir, "post-sync")
	script := "#!/bin/sh\ntouch " + markerFile + "\n"
	if err := os.WriteFile(hookScript, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}

	d := New(tmpDir)
	errs := d.ReloadForPaths([]string{filepath.Join(tmpDir, ".bashrc")})
	if len(errs) != 0 {
		t.Errorf("unexpected errors: %v", errs)
	}

	if _, err := os.Stat(markerFile); os.IsNotExist(err) {
		t.Error("post-sync hook was not executed")
	}
}

func TestPostSyncHookSkippedWhenMissing(t *testing.T) {
	tmpDir := t.TempDir()
	d := New(tmpDir)
	errs := d.ReloadForPaths([]string{filepath.Join(tmpDir, ".bashrc")})
	if len(errs) != 0 {
		t.Errorf("unexpected errors when hook missing: %v", errs)
	}
}
