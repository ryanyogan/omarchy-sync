package daemon

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/basecamp/omarchy-sync/internal/gitops"
	"github.com/basecamp/omarchy-sync/internal/manifest"
)

func setupDaemonTest(t *testing.T) (fakeHome, bareRemote, repoDir, manifestPath string) {
	t.Helper()

	fakeHome = t.TempDir()
	bareRemote = filepath.Join(t.TempDir(), "remote.git")
	repoDir = filepath.Join(fakeHome, ".local", "share", "omarchy-sync", "repo")

	t.Setenv("HOME", fakeHome)

	os.MkdirAll(bareRemote, 0755)
	gBare := gitops.New(bareRemote)
	if err := gBare.InitBare(); err != nil {
		t.Fatal(err)
	}

	gLocal := gitops.New(repoDir)
	if err := gLocal.Clone(bareRemote); err != nil {
		t.Fatal(err)
	}
	gLocal.ConfigSet("user.name", "test")
	gLocal.ConfigSet("user.email", "test@test.com")

	os.WriteFile(filepath.Join(repoDir, ".gitkeep"), []byte(""), 0644)
	gLocal.Add(".")
	gLocal.Commit("initial")
	if err := gLocal.Push(); err != nil {
		t.Fatal(err)
	}

	configDir := filepath.Join(fakeHome, ".config", "hypr")
	os.MkdirAll(configDir, 0755)
	os.WriteFile(filepath.Join(configDir, "bindings.conf"), []byte("initial"), 0644)

	manifestPath = filepath.Join(fakeHome, "manifest.toml")
	manifestContent := `[settings]
max_file_size_mb = 1
debounce_ms = 100
poll_interval_minutes = 60

[categories.hyprland]
enabled = true
description = "Hyprland"
reload = "hyprland"
paths = ["~/.config/hypr/bindings.conf"]
`
	os.WriteFile(manifestPath, []byte(manifestContent), 0644)

	return fakeHome, bareRemote, repoDir, manifestPath
}

func TestOutboundCycle(t *testing.T) {
	fakeHome, bareRemote, repoDir, manifestPath := setupDaemonTest(t)

	cfg := Config{
		ManifestPath: manifestPath,
		HomeDir:      fakeHome,
		RepoDir:      repoDir,
		RemoteURL:    bareRemote,
		PollInterval: 60 * time.Second,
	}

	d, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	errCh := make(chan error, 1)
	go func() { errCh <- d.Run() }()

	time.Sleep(500 * time.Millisecond)

	configFile := filepath.Join(fakeHome, ".config", "hypr", "bindings.conf")
	os.WriteFile(configFile, []byte("changed content"), 0644)

	gBare := gitops.New(bareRemote)
	deadline := time.After(5 * time.Second)
	var logs []gitops.LogEntry

	for {
		select {
		case <-deadline:
			t.Fatalf("timeout waiting for outbound commit in bare remote (logs: %v)", logs)
		default:
		}

		logs, err = gBare.Log(5)
		if err == nil {
			for _, entry := range logs {
				if len(entry.Message) > 5 && entry.Message[:5] == "sync:" {
					hostname, _ := os.Hostname()
					if hostname == "" || containsStr(entry.Message, hostname) || containsStr(entry.Message, "from") {
						d.Stop()
						<-errCh
						return
					}
				}
			}
		}

		time.Sleep(200 * time.Millisecond)
	}
}

func TestLockfilePreventsDuplicate(t *testing.T) {
	lockDir := t.TempDir()
	lockPath := filepath.Join(lockDir, "test.lock")

	lf := &Lockfile{Path: lockPath}

	if err := lf.Acquire(); err != nil {
		t.Fatalf("first acquire: %v", err)
	}

	err := lf.Acquire()
	if err != nil {
		if _, ok := err.(*ErrAlreadyLocked); !ok {
			t.Fatalf("expected ErrAlreadyLocked, got %T: %v", err, err)
		}
	}

	if err := lf.Release(); err != nil {
		t.Fatalf("release: %v", err)
	}

	if err := lf.Acquire(); err != nil {
		t.Fatalf("re-acquire after release: %v", err)
	}

	lf.Release()
}

func TestGracefulShutdown(t *testing.T) {
	fakeHome, bareRemote, repoDir, manifestPath := setupDaemonTest(t)

	cfg := Config{
		ManifestPath: manifestPath,
		HomeDir:      fakeHome,
		RepoDir:      repoDir,
		RemoteURL:    bareRemote,
		PollInterval: 60 * time.Second,
	}

	d, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	errCh := make(chan error, 1)
	go func() { errCh <- d.Run() }()

	time.Sleep(200 * time.Millisecond)

	d.Stop()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("daemon exited with error: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("daemon did not shut down within 3s")
	}

	lockPath := filepath.Join(fakeHome, ".local", "share", "omarchy-sync", "lock")
	if _, err := os.Stat(lockPath); err == nil {
		t.Error("lockfile should be removed after shutdown")
	}
}

func TestPollAndApplyNoError(t *testing.T) {
	fakeHome, bareRemote, repoDir, manifestPath := setupDaemonTest(t)

	cfg := Config{
		ManifestPath: manifestPath,
		HomeDir:      fakeHome,
		RepoDir:      repoDir,
		RemoteURL:    bareRemote,
		PollInterval: 60 * time.Second,
	}

	d, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}

	m, err := manifest.Load(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	d.manifest = m

	if err := d.pollAndApply(); err != nil {
		t.Fatalf("pollAndApply: %v", err)
	}
}

func containsStr(s, sub string) bool {
	return strings.Contains(s, sub)
}
