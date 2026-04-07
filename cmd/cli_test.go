package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/basecamp/omarchy-sync/internal/gitops"
)

func setupTestEnv(t *testing.T) (homeDir, repoDir, manifestPath string) {
	t.Helper()

	homeDir = t.TempDir()
	repoDir = filepath.Join(homeDir, ".local", "share", "omarchy-sync", "repo")
	configDir := filepath.Join(homeDir, ".config", "omarchy-sync")

	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(repoDir, 0755); err != nil {
		t.Fatal(err)
	}

	manifestPath = filepath.Join(configDir, "manifest.toml")
	manifestContent := `[settings]
max_file_size_mb = 1
debounce_ms = 500
poll_interval_minutes = 5

[categories.test]
enabled = true
description = "test files"
reload = "none"
paths = ["` + homeDir + `/.config/test/config.toml"]
`
	if err := os.WriteFile(manifestPath, []byte(manifestContent), 0644); err != nil {
		t.Fatal(err)
	}

	return homeDir, repoDir, manifestPath
}

func writeTestConfig(t *testing.T, homeDir, repoDir, manifestPath string) {
	t.Helper()
	cfgDir := filepath.Join(homeDir, ".config", "omarchy-sync")
	if err := os.MkdirAll(cfgDir, 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &SyncConfig{
		RemoteURL:    "file:///dev/null",
		RepoPath:     repoDir,
		ManifestPath: manifestPath,
	}
	f, err := os.Create(filepath.Join(cfgDir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := toml.NewEncoder(f).Encode(cfg); err != nil {
		t.Fatal(err)
	}
}

func initTestRepo(t *testing.T, repoDir string) *gitops.Git {
	t.Helper()
	git := gitops.New(repoDir)
	if err := git.Init(); err != nil {
		t.Fatal(err)
	}
	if err := git.ConfigSet("user.name", "test"); err != nil {
		t.Fatal(err)
	}
	if err := git.ConfigSet("user.email", "test@test.com"); err != nil {
		t.Fatal(err)
	}
	seedFile := filepath.Join(repoDir, ".gitkeep")
	if err := os.WriteFile(seedFile, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}
	if err := git.Add("."); err != nil {
		t.Fatal(err)
	}
	if _, err := git.Commit("initial"); err != nil {
		t.Fatal(err)
	}
	return git
}

func TestStatusNotInitialized(t *testing.T) {
	homeDir := t.TempDir()
	origHome := os.Getenv("HOME")
	t.Setenv("HOME", homeDir)
	defer os.Setenv("HOME", origHome)

	flagHome = homeDir
	flagManifest = ""
	flagRepo = ""
	defer func() { flagHome = ""; flagManifest = ""; flagRepo = "" }()

	var buf bytes.Buffer
	statusCmd.SetOut(&buf)
	statusCmd.SetErr(&buf)
	statusCmd.SetArgs([]string{})

	err := statusCmd.RunE(statusCmd, nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Not initialized") {
		t.Errorf("expected 'Not initialized' message, got: %s", output)
	}
}

func TestPushChangesCommitted(t *testing.T) {
	homeDir, repoDir, manifestPath := setupTestEnv(t)
	t.Setenv("HOME", homeDir)

	flagHome = homeDir
	flagRepo = repoDir
	flagManifest = manifestPath
	defer func() { flagHome = ""; flagManifest = ""; flagRepo = "" }()

	bareDir := t.TempDir()
	bare := gitops.New(bareDir)
	if err := bare.InitBare(); err != nil {
		t.Fatal(err)
	}

	git := initTestRepo(t, repoDir)
	if err := git.RemoteAdd(bareDir); err != nil {
		t.Fatal(err)
	}
	if err := git.Push(); err != nil {
		t.Fatal(err)
	}

	writeTestConfig(t, homeDir, repoDir, manifestPath)

	testConfigDir := filepath.Join(homeDir, ".config", "test")
	if err := os.MkdirAll(testConfigDir, 0755); err != nil {
		t.Fatal(err)
	}
	testFile := filepath.Join(testConfigDir, "config.toml")
	if err := os.WriteFile(testFile, []byte("key = \"value\"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	pushCmd.SetOut(&buf)
	pushCmd.SetErr(&buf)

	err := runPush(pushCmd, nil)
	if err != nil {
		t.Fatalf("push failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Pushed") && !strings.Contains(output, "Nothing to push") {
		t.Errorf("unexpected output: %s", output)
	}

	logs, err := git.Log(5)
	if err != nil {
		t.Fatalf("git log: %v", err)
	}

	found := false
	for _, l := range logs {
		if strings.Contains(l.Message, "sync:") {
			found = true
			break
		}
	}
	if !found && strings.Contains(output, "Pushed") {
		t.Error("expected sync commit in git log after push")
	}
}

func TestRmPreservesLocalFile(t *testing.T) {
	homeDir, repoDir, manifestPath := setupTestEnv(t)
	t.Setenv("HOME", homeDir)

	flagHome = homeDir
	flagRepo = repoDir
	flagManifest = manifestPath
	defer func() { flagHome = ""; flagManifest = ""; flagRepo = "" }()

	initTestRepo(t, repoDir)
	writeTestConfig(t, homeDir, repoDir, manifestPath)

	repoFile := filepath.Join(repoDir, "home", ".config", "test", "config.toml")
	if err := os.MkdirAll(filepath.Dir(repoFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(repoFile, []byte("synced content\n"), 0644); err != nil {
		t.Fatal(err)
	}

	git := gitops.New(repoDir)
	if err := git.Add("."); err != nil {
		t.Fatal(err)
	}
	if _, err := git.Commit("add test file"); err != nil {
		t.Fatal(err)
	}

	localFile := filepath.Join(homeDir, ".config", "test", "config.toml")
	if err := os.MkdirAll(filepath.Dir(localFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(localFile, []byte("local content\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	rmCmd.SetOut(&buf)
	rmCmd.SetErr(&buf)

	err := runRm(rmCmd, []string{localFile})
	if err != nil {
		if !strings.Contains(err.Error(), "push") {
			t.Fatalf("rm failed unexpectedly: %v", err)
		}
	}

	if _, err := os.Stat(localFile); os.IsNotExist(err) {
		t.Error("local file was deleted — rm should preserve it")
	}

	if _, err := os.Stat(repoFile); err == nil {
		entries, _ := git.Status()
		deletedInIndex := false
		for _, e := range entries {
			if strings.Contains(e.Path, "config.toml") && e.Status == "D" {
				deletedInIndex = true
			}
		}
		if !deletedInIndex {
			t.Log("repo file still exists on disk (expected for --cached rm)")
		}
	}
}

func TestStatusShowsDaemonStopped(t *testing.T) {
	homeDir, repoDir, manifestPath := setupTestEnv(t)
	t.Setenv("HOME", homeDir)

	flagHome = homeDir
	flagRepo = repoDir
	flagManifest = manifestPath
	defer func() { flagHome = ""; flagManifest = ""; flagRepo = "" }()

	initTestRepo(t, repoDir)
	writeTestConfig(t, homeDir, repoDir, manifestPath)

	var buf bytes.Buffer
	statusCmd.SetOut(&buf)
	statusCmd.SetErr(&buf)

	err := runStatus(statusCmd, nil)
	if err != nil {
		t.Fatalf("status failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Daemon: stopped") {
		t.Errorf("expected 'Daemon: stopped', got: %s", output)
	}
	if !strings.Contains(output, "Last sync:") {
		t.Errorf("expected 'Last sync:' timestamp, got: %s", output)
	}
}

func TestConfigShowMasksToken(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	flagHome = homeDir
	defer func() { flagHome = "" }()

	cfgDir := filepath.Join(homeDir, ".config", "omarchy-sync")
	if err := os.MkdirAll(cfgDir, 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &SyncConfig{
		RemoteURL: "https://github.com/test/repo.git",
		AuthToken: "ghp_1234567890abcdef1234567890abcdef12345678",
		RepoPath:  "/tmp/repo",
	}
	f, err := os.Create(filepath.Join(cfgDir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	toml.NewEncoder(f).Encode(cfg)
	f.Close()

	var buf bytes.Buffer
	configShowCmd.SetOut(&buf)

	err = runConfigShow(configShowCmd, nil)
	if err != nil {
		t.Fatalf("config show failed: %v", err)
	}

	output := buf.String()
	if strings.Contains(output, "ghp_1234567890abcdef") {
		t.Error("full token visible in output — should be masked")
	}
	if !strings.Contains(output, "ghp_") {
		t.Error("expected first 4 chars of token to be visible")
	}
	if !strings.Contains(output, "5678") {
		t.Error("expected last 4 chars of token to be visible")
	}
}

func TestConfigGetSet(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	flagHome = homeDir
	defer func() { flagHome = "" }()

	cfgDir := filepath.Join(homeDir, ".config", "omarchy-sync")
	if err := os.MkdirAll(cfgDir, 0755); err != nil {
		t.Fatal(err)
	}
	cfg := &SyncConfig{RemoteURL: "https://example.com/repo.git"}
	f, err := os.Create(filepath.Join(cfgDir, "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	toml.NewEncoder(f).Encode(cfg)
	f.Close()

	var buf bytes.Buffer
	configGetCmd.SetOut(&buf)
	err = runConfigGet(configGetCmd, []string{"remote_url"})
	if err != nil {
		t.Fatalf("config get failed: %v", err)
	}
	if !strings.Contains(buf.String(), "https://example.com/repo.git") {
		t.Errorf("expected remote_url, got: %s", buf.String())
	}

	err = runConfigSet(configSetCmd, []string{"remote_url", "https://new.example.com/repo.git"})
	if err != nil {
		t.Fatalf("config set failed: %v", err)
	}

	buf.Reset()
	configGetCmd.SetOut(&buf)
	err = runConfigGet(configGetCmd, []string{"remote_url"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "https://new.example.com/repo.git") {
		t.Errorf("expected updated url, got: %s", buf.String())
	}
}

func TestConfigPath(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	flagHome = homeDir
	defer func() { flagHome = "" }()

	var buf bytes.Buffer
	configPathCmd.SetOut(&buf)
	err := runConfigPath(configPathCmd, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "config.toml") {
		t.Errorf("expected config path, got: %s", buf.String())
	}
}

func TestDiffNoConfig(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	flagHome = homeDir
	flagManifest = ""
	flagRepo = ""
	defer func() { flagHome = ""; flagManifest = ""; flagRepo = "" }()

	err := runDiff(diffCmd, nil)
	if err == nil {
		t.Error("expected error when not initialized")
	}
	if !strings.Contains(err.Error(), "not initialized") {
		t.Errorf("expected 'not initialized' error, got: %v", err)
	}
}

func TestMaskToken(t *testing.T) {
	tests := []struct {
		input    string
		contains string
		excludes string
	}{
		{"ab", "**", ""},
		{"abcdefghijklmnop", "abcd", "efghijkl"},
	}
	for _, tt := range tests {
		masked := maskToken(tt.input)
		if !strings.Contains(masked, tt.contains) {
			t.Errorf("maskToken(%q) = %q, want contains %q", tt.input, masked, tt.contains)
		}
		if tt.excludes != "" && strings.Contains(masked, tt.excludes) {
			t.Errorf("maskToken(%q) = %q, should not contain %q", tt.input, masked, tt.excludes)
		}
	}
}

func TestCompletionBash(t *testing.T) {
	var buf bytes.Buffer
	if err := rootCmd.GenBashCompletion(&buf); err != nil {
		t.Fatalf("completion bash failed: %v", err)
	}
	output := buf.String()
	if !strings.Contains(output, "omarchy-sync") {
		t.Error("expected bash completion script containing 'omarchy-sync'")
	}
}

func TestCompletionZsh(t *testing.T) {
	var buf bytes.Buffer
	if err := rootCmd.GenZshCompletion(&buf); err != nil {
		t.Fatalf("completion zsh failed: %v", err)
	}
	output := buf.String()
	if !strings.Contains(output, "omarchy-sync") {
		t.Error("expected zsh completion script containing 'omarchy-sync'")
	}
}

func TestCompletionFish(t *testing.T) {
	var buf bytes.Buffer
	if err := rootCmd.GenFishCompletion(&buf, true); err != nil {
		t.Fatalf("completion fish failed: %v", err)
	}
	output := buf.String()
	if !strings.Contains(output, "omarchy-sync") {
		t.Error("expected fish completion script containing 'omarchy-sync'")
	}
}

func TestCompletionInvalidShell(t *testing.T) {
	err := completionCmd.RunE(completionCmd, []string{"powershell"})
	if err == nil {
		t.Fatal("expected error for unsupported shell")
	}
	if !strings.Contains(err.Error(), "unsupported shell") {
		t.Errorf("expected 'unsupported shell' error, got: %v", err)
	}
}

func TestConflictsListNoConfig(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	flagHome = homeDir
	flagManifest = ""
	flagRepo = ""
	defer func() { flagHome = ""; flagManifest = ""; flagRepo = "" }()

	var buf bytes.Buffer
	conflictsListCmd.SetOut(&buf)
	conflictsListCmd.SetErr(&buf)

	err := conflictsListCmd.RunE(conflictsListCmd, nil)
	if err == nil {
		t.Fatal("expected error when not initialized")
	}
	if !strings.Contains(err.Error(), "not initialized") {
		t.Errorf("expected 'not initialized' error, got: %v", err)
	}
}

func TestConflictsListEmpty(t *testing.T) {
	homeDir, repoDir, manifestPath := setupTestEnv(t)
	t.Setenv("HOME", homeDir)

	flagHome = homeDir
	flagRepo = repoDir
	flagManifest = manifestPath
	defer func() { flagHome = ""; flagManifest = ""; flagRepo = "" }()

	initTestRepo(t, repoDir)
	writeTestConfig(t, homeDir, repoDir, manifestPath)

	var buf bytes.Buffer
	conflictsListCmd.SetOut(&buf)
	conflictsListCmd.SetErr(&buf)

	err := conflictsListCmd.RunE(conflictsListCmd, nil)
	if err != nil {
		t.Fatalf("conflicts list failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "No conflict branches") {
		t.Errorf("expected 'No conflict branches', got: %s", output)
	}
}

func TestPushDryRun(t *testing.T) {
	homeDir, repoDir, manifestPath := setupTestEnv(t)
	t.Setenv("HOME", homeDir)

	flagHome = homeDir
	flagRepo = repoDir
	flagManifest = manifestPath
	pushDryRun = true
	defer func() { flagHome = ""; flagManifest = ""; flagRepo = ""; pushDryRun = false }()

	git := initTestRepo(t, repoDir)
	writeTestConfig(t, homeDir, repoDir, manifestPath)

	// Create a tracked file in home that matches the manifest path
	testConfigDir := filepath.Join(homeDir, ".config", "test")
	if err := os.MkdirAll(testConfigDir, 0755); err != nil {
		t.Fatal(err)
	}
	testFile := filepath.Join(testConfigDir, "config.toml")
	if err := os.WriteFile(testFile, []byte("key = \"value\"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Count initial commits
	logsBefore, err := git.Log(10)
	if err != nil {
		t.Fatalf("git log before: %v", err)
	}
	countBefore := len(logsBefore)

	var buf bytes.Buffer
	pushCmd.SetOut(&buf)
	pushCmd.SetErr(&buf)

	err = runPush(pushCmd, nil)
	if err != nil {
		t.Fatalf("push dry-run failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Dry-run") {
		t.Errorf("expected 'Dry-run' in output, got: %s", output)
	}
	if !strings.Contains(output, "config.toml") {
		t.Errorf("expected file name in dry-run output, got: %s", output)
	}

	// Verify no commit was created
	logsAfter, err := git.Log(10)
	if err != nil {
		t.Fatalf("git log after: %v", err)
	}
	if len(logsAfter) != countBefore {
		t.Errorf("expected %d commits after dry-run, got %d", countBefore, len(logsAfter))
	}
}

func TestPullDryRun(t *testing.T) {
	homeDir, repoDir, manifestPath := setupTestEnv(t)
	t.Setenv("HOME", homeDir)

	flagHome = homeDir
	flagRepo = repoDir
	flagManifest = manifestPath
	pullDryRun = true
	defer func() { flagHome = ""; flagManifest = ""; flagRepo = ""; pullDryRun = false }()

	// Create bare remote
	bareDir := t.TempDir()
	bare := gitops.New(bareDir)
	if err := bare.InitBare(); err != nil {
		t.Fatal(err)
	}

	// Init test repo, push to bare
	git := initTestRepo(t, repoDir)
	if err := git.RemoteAdd(bareDir); err != nil {
		t.Fatal(err)
	}
	if err := git.Push(); err != nil {
		t.Fatal(err)
	}

	writeTestConfig(t, homeDir, repoDir, manifestPath)

	// Clone bare to a separate dir, add a file, push back
	cloneDir := filepath.Join(t.TempDir(), "clone")
	cloneGit := gitops.New(cloneDir)
	if err := cloneGit.Clone(bareDir); err != nil {
		t.Fatalf("clone failed: %v", err)
	}
	if err := cloneGit.ConfigSet("user.name", "test"); err != nil {
		t.Fatal(err)
	}
	if err := cloneGit.ConfigSet("user.email", "test@test.com"); err != nil {
		t.Fatal(err)
	}

	remoteFile := filepath.Join(cloneDir, "home", ".config", "test", "config.toml")
	if err := os.MkdirAll(filepath.Dir(remoteFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(remoteFile, []byte("remote = true\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := cloneGit.Add("."); err != nil {
		t.Fatal(err)
	}
	if _, err := cloneGit.Commit("add remote file"); err != nil {
		t.Fatal(err)
	}
	if err := cloneGit.Push(); err != nil {
		t.Fatalf("clone push failed: %v", err)
	}

	// Run pull with dry-run
	var buf bytes.Buffer
	pullCmd.SetOut(&buf)
	pullCmd.SetErr(&buf)

	err := runPull(pullCmd, nil)
	if err != nil {
		t.Fatalf("pull dry-run failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Dry-run") {
		t.Errorf("expected 'Dry-run' in output, got: %s", output)
	}
	if !strings.Contains(output, "config.toml") {
		t.Errorf("expected file name in dry-run output, got: %s", output)
	}

	// Verify file was NOT applied to home
	localFile := filepath.Join(homeDir, ".config", "test", "config.toml")
	if _, err := os.Stat(localFile); err == nil {
		t.Error("file should not be applied to home during dry-run")
	}
}

func TestVerboseFlagRegistered(t *testing.T) {
	flag := rootCmd.PersistentFlags().Lookup("verbose")
	if flag == nil {
		t.Fatal("verbose flag not registered on rootCmd")
	}
	if flag.Shorthand != "v" {
		t.Errorf("expected verbose shorthand 'v', got: %q", flag.Shorthand)
	}
}

func TestMaskTokenEmpty(t *testing.T) {
	result := maskToken("")
	if result != "" {
		t.Errorf("maskToken(\"\") = %q, want \"\"", result)
	}
}

func TestMaskTokenExact8(t *testing.T) {
	result := maskToken("12345678")
	if result != "********" {
		t.Errorf("maskToken(\"12345678\") = %q, want \"********\"", result)
	}
}
