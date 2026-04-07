package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadValidManifest(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	hyprDir := filepath.Join(home, ".config", "hypr")
	os.MkdirAll(hyprDir, 0o755)
	os.WriteFile(filepath.Join(hyprDir, "bindings.conf"), []byte("bind="), 0o644)

	m, err := Load("testdata/valid_manifest.toml")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if m.Settings.MaxFileSizeMB != 1 {
		t.Errorf("MaxFileSizeMB = %d, want 1", m.Settings.MaxFileSizeMB)
	}
	if m.Settings.DebounceMs != 500 {
		t.Errorf("DebounceMs = %d, want 500", m.Settings.DebounceMs)
	}
	if m.Settings.PollIntervalMinutes != 5 {
		t.Errorf("PollIntervalMinutes = %d, want 5", m.Settings.PollIntervalMinutes)
	}

	hypr, ok := m.Categories["hyprland"]
	if !ok {
		t.Fatal("category 'hyprland' not found")
	}
	if !hypr.Enabled {
		t.Error("hyprland should be enabled")
	}
	if hypr.Reload != "hyprland" {
		t.Errorf("hyprland reload = %q, want %q", hypr.Reload, "hyprland")
	}

	shell, ok := m.Categories["shell"]
	if !ok {
		t.Fatal("category 'shell' not found")
	}
	if shell.Enabled {
		t.Error("shell should be disabled")
	}
}

func TestLoadInvalidTOML(t *testing.T) {
	_, err := Load("testdata/nonexistent.toml")
	if err == nil {
		t.Fatal("expected error for nonexistent file, got nil")
	}
}

func TestAllPathsOnlyEnabled(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	hyprDir := filepath.Join(home, ".config", "hypr")
	os.MkdirAll(hyprDir, 0o755)
	os.WriteFile(filepath.Join(hyprDir, "bindings.conf"), []byte("bind="), 0o644)

	bashrc := filepath.Join(home, ".bashrc")
	os.WriteFile(bashrc, []byte("# shell"), 0o644)

	m, err := Load("testdata/valid_manifest.toml")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	allPaths := m.AllPaths()
	for _, p := range allPaths {
		if p == bashrc {
			t.Errorf("disabled shell path %q should not appear in AllPaths()", bashrc)
		}
	}

	bindingsPath := filepath.Join(home, ".config", "hypr", "bindings.conf")
	found := false
	for _, p := range allPaths {
		if p == bindingsPath {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("enabled path %q not found in AllPaths(); got %v", bindingsPath, allPaths)
	}
}

func TestGlobExpansion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	luaDir := filepath.Join(home, ".config", "nvim", "lua", "plugins")
	os.MkdirAll(luaDir, 0o755)
	os.WriteFile(filepath.Join(luaDir, "init.lua"), []byte("--"), 0o644)
	os.WriteFile(filepath.Join(luaDir, "keymaps.lua"), []byte("--"), 0o644)
	os.WriteFile(filepath.Join(luaDir, "readme.md"), []byte("# not lua"), 0o644)

	manifest := `
[settings]
max_file_size_mb = 1
debounce_ms = 500
poll_interval_minutes = 5

[categories.nvim]
enabled = true
description = "nvim lua"
reload = "none"
paths = ["~/.config/nvim/lua/**/*.lua"]
`
	manifestPath := filepath.Join(home, "test_glob.toml")
	os.WriteFile(manifestPath, []byte(manifest), 0o644)

	m, err := Load(manifestPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	paths := m.AllPaths()
	if len(paths) != 2 {
		t.Fatalf("expected 2 lua files, got %d: %v", len(paths), paths)
	}

	for _, p := range paths {
		if filepath.Ext(p) != ".lua" {
			t.Errorf("unexpected non-lua file: %s", p)
		}
	}
}

func TestXDGRespected(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	xdgConfig := filepath.Join(home, "custom-config")
	t.Setenv("XDG_CONFIG_HOME", xdgConfig)

	testDir := filepath.Join(xdgConfig, "myapp")
	os.MkdirAll(testDir, 0o755)
	testFile := filepath.Join(testDir, "config.toml")
	os.WriteFile(testFile, []byte("key=val"), 0o644)

	manifest := `
[settings]
max_file_size_mb = 1
debounce_ms = 500
poll_interval_minutes = 5

[categories.myapp]
enabled = true
description = "test xdg"
reload = "none"
paths = ["$XDG_CONFIG_HOME/myapp/config.toml"]
`
	manifestPath := filepath.Join(home, "test_xdg.toml")
	os.WriteFile(manifestPath, []byte(manifest), 0o644)

	m, err := Load(manifestPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	paths := m.AllPaths()
	if len(paths) != 1 {
		t.Fatalf("expected 1 path, got %d: %v", len(paths), paths)
	}
	if paths[0] != testFile {
		t.Errorf("path = %q, want %q", paths[0], testFile)
	}
}

func TestSymlinkExclusion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	themeDir := filepath.Join(home, ".config", "omarchy", "current", "theme")
	os.MkdirAll(themeDir, 0o755)
	themeFile := filepath.Join(themeDir, "colors.conf")
	os.WriteFile(themeFile, []byte("color=#fff"), 0o644)

	linkDir := filepath.Join(home, ".config", "test")
	os.MkdirAll(linkDir, 0o755)
	linkPath := filepath.Join(linkDir, "theme.conf")
	os.Symlink(themeFile, linkPath)

	realFile := filepath.Join(linkDir, "real.conf")
	os.WriteFile(realFile, []byte("real"), 0o644)

	manifest := `
[settings]
max_file_size_mb = 1
debounce_ms = 500
poll_interval_minutes = 5

[categories.test]
enabled = true
description = "symlink test"
reload = "none"
paths = ["~/.config/test/theme.conf", "~/.config/test/real.conf"]
`
	manifestPath := filepath.Join(home, "test_symlink.toml")
	os.WriteFile(manifestPath, []byte(manifest), 0o644)

	m, err := Load(manifestPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	paths := m.AllPaths()
	for _, p := range paths {
		if p == linkPath {
			t.Errorf("symlink to excluded target should be filtered: %s", p)
		}
	}

	found := false
	for _, p := range paths {
		if p == realFile {
			found = true
		}
	}
	if !found {
		t.Errorf("real file %q should be in paths; got %v", realFile, paths)
	}
}

func TestTempFileFiltered(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := filepath.Join(home, ".config", "editor")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "config.lua"), []byte("--"), 0o644)
	os.WriteFile(filepath.Join(dir, "config.lua.swp"), []byte("swap"), 0o644)
	os.WriteFile(filepath.Join(dir, "backup~"), []byte("bak"), 0o644)

	manifest := `
[settings]
max_file_size_mb = 1
debounce_ms = 500
poll_interval_minutes = 5

[categories.editor]
enabled = true
description = "temp file test"
reload = "none"
paths = ["~/.config/editor/"]
`
	manifestPath := filepath.Join(home, "test_temp.toml")
	os.WriteFile(manifestPath, []byte(manifest), 0o644)

	m, err := Load(manifestPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	paths := m.AllPaths()
	for _, p := range paths {
		base := filepath.Base(p)
		if base == "config.lua.swp" || base == "backup~" {
			t.Errorf("temp file should be filtered: %s", p)
		}
	}

	found := false
	for _, p := range paths {
		if filepath.Base(p) == "config.lua" {
			found = true
		}
	}
	if !found {
		t.Error("config.lua should be in paths")
	}
}

func TestDuplicatePathsError(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	os.WriteFile(filepath.Join(home, ".bashrc"), []byte("# shell"), 0o644)

	_, err := Load("testdata/invalid_duplicate.toml")
	if err == nil {
		t.Fatal("expected duplicate path error, got nil")
	}
}

func TestCategoryForPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	hyprDir := filepath.Join(home, ".config", "hypr")
	os.MkdirAll(hyprDir, 0o755)
	bindingsFile := filepath.Join(hyprDir, "bindings.conf")
	os.WriteFile(bindingsFile, []byte("bind="), 0o644)

	m, err := Load("testdata/valid_manifest.toml")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	cat := m.CategoryForPath(bindingsFile)
	if cat != "hyprland" {
		t.Errorf("CategoryForPath() = %q, want %q", cat, "hyprland")
	}

	cat = m.CategoryForPath("/nonexistent/path")
	if cat != "" {
		t.Errorf("CategoryForPath(nonexistent) = %q, want empty", cat)
	}
}

func TestReloadComponentForPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	hyprDir := filepath.Join(home, ".config", "hypr")
	os.MkdirAll(hyprDir, 0o755)
	bindingsFile := filepath.Join(hyprDir, "bindings.conf")
	os.WriteFile(bindingsFile, []byte("bind="), 0o644)

	m, err := Load("testdata/valid_manifest.toml")
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	reload := m.ReloadComponentForPath(bindingsFile)
	if reload != "hyprland" {
		t.Errorf("ReloadComponentForPath() = %q, want %q", reload, "hyprland")
	}

	reload = m.ReloadComponentForPath("/nonexistent/path")
	if reload != "" {
		t.Errorf("ReloadComponentForPath(nonexistent) = %q, want empty", reload)
	}
}
