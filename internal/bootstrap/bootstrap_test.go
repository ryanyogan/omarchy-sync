package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/basecamp/omarchy-sync/internal/gitops"
)

func setupBareRemote(t *testing.T, files map[string]string) string {
	t.Helper()

	bareDir := filepath.Join(t.TempDir(), "remote.git")
	os.MkdirAll(bareDir, 0755)
	bare := gitops.New(bareDir)
	if err := bare.InitBare(); err != nil {
		t.Fatalf("InitBare: %v", err)
	}

	workDir := filepath.Join(t.TempDir(), "work")
	os.MkdirAll(workDir, 0755)
	work := gitops.New(workDir)
	if err := work.Clone(bareDir); err != nil {
		t.Fatalf("Clone bare: %v", err)
	}
	work.ConfigSet("user.email", "test@test.com")
	work.ConfigSet("user.name", "Test")

	for relPath, content := range files {
		fullPath := filepath.Join(workDir, relPath)
		os.MkdirAll(filepath.Dir(fullPath), 0755)
		os.WriteFile(fullPath, []byte(content), 0644)
	}

	work.Add(".")
	work.Commit("initial commit")
	work.Push()

	return bareDir
}

func TestBootstrap_EmptyHome(t *testing.T) {
	repoFiles := map[string]string{
		"home/.config/hypr/bindings.conf": "bind = $mainMod, Q, exit",
		"home/.config/kitty/kitty.conf":   "font_size 12",
		"home/.bashrc":                    "export EDITOR=nvim",
		"manifest.toml":                   "[settings]\nmax_file_size_mb = 1\ndebounce_ms = 500\npoll_interval_minutes = 5\n",
		"packages/pacman-explicit.txt":    "git\nneovim\nripgrep\n",
		"packages/aur-explicit.txt":       "paru\n",
		"packages/flatpak.txt":            "",
	}

	bareDir := setupBareRemote(t, repoFiles)
	fakeHome := t.TempDir()

	result, err := Bootstrap(Config{
		RepoURL:   bareDir,
		HomeDir:   fakeHome,
		RepoDir:   filepath.Join(fakeHome, ".local", "share", "omarchy-sync", "repo"),
		ConfigDir: filepath.Join(fakeHome, ".config", "omarchy-sync"),
	})
	if err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}

	if len(result.AppliedFiles) == 0 {
		t.Fatal("expected AppliedFiles to be non-empty")
	}

	expectedFiles := map[string]string{
		".config/hypr/bindings.conf": "bind = $mainMod, Q, exit",
		".config/kitty/kitty.conf":   "font_size 12",
		".bashrc":                    "export EDITOR=nvim",
	}
	for relPath, wantContent := range expectedFiles {
		got, err := os.ReadFile(filepath.Join(fakeHome, relPath))
		if err != nil {
			t.Errorf("expected %s to exist: %v", relPath, err)
			continue
		}
		if string(got) != wantContent {
			t.Errorf("%s: got %q, want %q", relPath, got, wantContent)
		}
	}

	configToml := filepath.Join(fakeHome, ".config", "omarchy-sync", "config.toml")
	if _, err := os.Stat(configToml); err != nil {
		t.Errorf("config.toml should exist: %v", err)
	}

	manifest := filepath.Join(fakeHome, ".config", "omarchy-sync", "manifest.toml")
	if _, err := os.Stat(manifest); err != nil {
		t.Errorf("manifest.toml should be copied: %v", err)
	}

	hookPath := filepath.Join(fakeHome, ".config", "omarchy", "hooks", "post-update")
	if _, err := os.Stat(hookPath); err != nil {
		t.Errorf("post-update hook should be installed: %v", err)
	}

	if len(result.InstallCommands) == 0 {
		t.Error("expected InstallCommands to be non-empty")
	}

	hasGit := false
	for _, cmd := range result.InstallCommands {
		if strings.Contains(cmd, "git") {
			hasGit = true
		}
	}
	if !hasGit {
		t.Errorf("expected install commands to include git, got %v", result.InstallCommands)
	}
}

func TestBootstrap_ExistingConfigs_Overwritten(t *testing.T) {
	repoFiles := map[string]string{
		"home/.config/hypr/bindings.conf": "synced content",
		"home/.bashrc":                    "synced bashrc",
	}

	bareDir := setupBareRemote(t, repoFiles)
	fakeHome := t.TempDir()

	os.MkdirAll(filepath.Join(fakeHome, ".config", "hypr"), 0755)
	os.WriteFile(filepath.Join(fakeHome, ".config", "hypr", "bindings.conf"), []byte("existing content"), 0644)
	os.WriteFile(filepath.Join(fakeHome, ".bashrc"), []byte("existing bashrc"), 0644)

	result, err := Bootstrap(Config{
		RepoURL:   bareDir,
		HomeDir:   fakeHome,
		RepoDir:   filepath.Join(fakeHome, ".local", "share", "omarchy-sync", "repo"),
		ConfigDir: filepath.Join(fakeHome, ".config", "omarchy-sync"),
	})
	if err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}

	got, _ := os.ReadFile(filepath.Join(fakeHome, ".config", "hypr", "bindings.conf"))
	if string(got) != "synced content" {
		t.Errorf("bindings.conf: got %q, want %q", got, "synced content")
	}

	got2, _ := os.ReadFile(filepath.Join(fakeHome, ".bashrc"))
	if string(got2) != "synced bashrc" {
		t.Errorf(".bashrc: got %q, want %q", got2, "synced bashrc")
	}

	if len(result.Conflicts) != 2 {
		t.Errorf("expected 2 conflicts, got %d: %v", len(result.Conflicts), result.Conflicts)
	}
}

func TestExtractToken(t *testing.T) {
	token, cleanURL := ExtractToken("https://ghp_abc123@github.com/user/repo.git")
	if token != "ghp_abc123" {
		t.Errorf("token = %q, want %q", token, "ghp_abc123")
	}
	if cleanURL != "https://github.com/user/repo.git" {
		t.Errorf("cleanURL = %q, want %q", cleanURL, "https://github.com/user/repo.git")
	}

	token2, url2 := ExtractToken("https://github.com/user/repo.git")
	if token2 != "" {
		t.Errorf("token2 = %q, want empty", token2)
	}
	if url2 != "https://github.com/user/repo.git" {
		t.Errorf("url2 = %q, want %q", url2, "https://github.com/user/repo.git")
	}
}

func TestWriteConfig(t *testing.T) {
	dir := t.TempDir()

	err := WriteConfig(dir, "https://github.com/user/repo.git", "ghp_token", "/home/test/.local/share/omarchy-sync/repo")
	if err != nil {
		t.Fatalf("WriteConfig: %v", err)
	}

	configPath := filepath.Join(dir, "config.toml")
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("reading config.toml: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "github.com/user/repo.git") {
		t.Errorf("config.toml should contain remote URL, got:\n%s", content)
	}
	if !strings.Contains(content, "ghp_token") {
		t.Errorf("config.toml should contain auth token, got:\n%s", content)
	}
	if !strings.Contains(content, "omarchy-sync/repo") {
		t.Errorf("config.toml should contain repo path, got:\n%s", content)
	}
}

func TestWriteConfig_Permissions(t *testing.T) {
	dir := t.TempDir()

	err := WriteConfig(dir, "https://github.com/user/repo.git", "ghp_secret_token", "/tmp/repo")
	if err != nil {
		t.Fatalf("WriteConfig: %v", err)
	}

	configPath := filepath.Join(dir, "config.toml")
	info, err := os.Stat(configPath)
	if err != nil {
		t.Fatalf("stat config.toml: %v", err)
	}

	if info.Mode().Perm() != 0600 {
		t.Errorf("config.toml permissions = %o, want 0600", info.Mode().Perm())
	}
}

func TestBootstrap_PartialResult_OnApplyFailure(t *testing.T) {
	// Create repo with two files: one that will apply fine, one that will fail.
	// Files are walked lexicographically, so "home/aaa.conf" applies before "home/zzz/nested.conf".
	repoFiles := map[string]string{
		"home/aaa.conf":        "first file",
		"home/zzz/nested.conf": "second file",
	}

	bareDir := setupBareRemote(t, repoFiles)
	fakeHome := t.TempDir()

	// Create a regular file at fakeHome/zzz so that MkdirAll fails when
	// ApplyFile tries to create fakeHome/zzz/ as a directory.
	os.WriteFile(filepath.Join(fakeHome, "zzz"), []byte("blocker"), 0644)

	result, err := Bootstrap(Config{
		RepoURL:   bareDir,
		HomeDir:   fakeHome,
		RepoDir:   filepath.Join(fakeHome, ".local", "share", "omarchy-sync", "repo"),
		ConfigDir: filepath.Join(fakeHome, ".config", "omarchy-sync"),
	})

	if err == nil {
		t.Fatal("expected error from partial bootstrap, got nil")
	}
	if result == nil {
		t.Fatal("expected partial result, got nil")
	}
	if len(result.AppliedFiles) == 0 {
		t.Error("expected at least one file applied before failure")
	}

	// The first file should have been applied successfully
	foundFirst := false
	for _, f := range result.AppliedFiles {
		if strings.Contains(f, "aaa.conf") {
			foundFirst = true
		}
	}
	if !foundFirst {
		t.Errorf("expected aaa.conf in AppliedFiles, got %v", result.AppliedFiles)
	}

	// The failing file should NOT be in AppliedFiles
	for _, f := range result.AppliedFiles {
		if strings.Contains(f, "zzz/nested.conf") {
			t.Error("zzz/nested.conf should not be in AppliedFiles since it failed")
		}
	}
}
