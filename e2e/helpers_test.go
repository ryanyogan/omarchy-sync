package e2e_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/basecamp/omarchy-sync/internal/gitops"
	"github.com/basecamp/omarchy-sync/internal/merge"
	"github.com/basecamp/omarchy-sync/internal/reload"
	syncp "github.com/basecamp/omarchy-sync/internal/sync"
	"github.com/basecamp/omarchy-sync/internal/update"
)

// TestEnv sets up a complete test environment:
// - BareRemote: a bare git repo (the "server")
// - MachineA: fake $HOME dir with initialized omarchy-sync pointing to BareRemote
// - MachineB: fake $HOME dir with initialized omarchy-sync pointing to BareRemote
type TestEnv struct {
	BareRemote string
	MachineA   *Machine
	MachineB   *Machine
}

// Machine represents one machine in the sync topology.
type Machine struct {
	HomeDir     string
	RepoDir     string
	Syncer      *syncp.Syncer
	Git         *gitops.Git
	Merger      *merge.Merger
	Dispatcher  *reload.Dispatcher
	HashTracker *syncp.HashTracker
	Update      *update.Handler
}

const maxFileSize = 1 << 20 // 1MB

// SetupTestEnv creates the full two-machine + bare remote environment.
// Machine-A gets sample config files written to its $HOME.
// Both machines share the same bare remote.
func SetupTestEnv(t *testing.T) *TestEnv {
	t.Helper()

	// 1. Create bare remote
	bareDir := filepath.Join(t.TempDir(), "remote.git")
	if err := os.MkdirAll(bareDir, 0755); err != nil {
		t.Fatalf("mkdir bare: %v", err)
	}
	bare := gitops.New(bareDir)
	if err := bare.InitBare(); err != nil {
		t.Fatalf("init bare: %v", err)
	}

	// 2. Setup Machine-A
	machineA := setupMachine(t, bareDir, "machine-a")

	// Write sample config files to Machine-A's $HOME
	WriteFiles(t, machineA.HomeDir, SampleConfigFiles())

	// 3. Stage, commit, and push initial files from Machine-A
	for absPath := range SampleConfigFiles() {
		fullPath := filepath.Join(machineA.HomeDir, absPath)
		staged, err := machineA.Syncer.StageFile(fullPath)
		if err != nil {
			t.Fatalf("stage %s: %v", absPath, err)
		}
		if !staged {
			t.Fatalf("expected %s to be staged", absPath)
		}
	}
	if err := machineA.Git.Add("."); err != nil {
		t.Fatalf("git add: %v", err)
	}
	if _, err := machineA.Git.Commit("initial sync"); err != nil {
		t.Fatalf("git commit: %v", err)
	}
	if err := machineA.Git.Push(); err != nil {
		t.Fatalf("git push: %v", err)
	}

	// 4. Setup Machine-B (clones after initial push, so it has the files)
	machineB := setupMachine(t, bareDir, "machine-b")

	return &TestEnv{
		BareRemote: bareDir,
		MachineA:   machineA,
		MachineB:   machineB,
	}
}

// SetupTestEnvEmpty creates a two-machine environment with an empty remote.
// No files are pre-staged. Useful for tests that need full control.
func SetupTestEnvEmpty(t *testing.T) *TestEnv {
	t.Helper()

	bareDir := filepath.Join(t.TempDir(), "remote.git")
	if err := os.MkdirAll(bareDir, 0755); err != nil {
		t.Fatalf("mkdir bare: %v", err)
	}
	bare := gitops.New(bareDir)
	if err := bare.InitBare(); err != nil {
		t.Fatalf("init bare: %v", err)
	}

	// Machine-A: clone, seed with a dummy commit so main branch exists
	machineA := setupMachine(t, bareDir, "machine-a")
	writeFileAt(t, machineA.RepoDir, ".omarchy-sync", "initialized\n")
	if err := machineA.Git.Add("."); err != nil {
		t.Fatalf("git add: %v", err)
	}
	if _, err := machineA.Git.Commit("seed"); err != nil {
		t.Fatalf("git commit: %v", err)
	}
	if err := machineA.Git.Push(); err != nil {
		t.Fatalf("git push: %v", err)
	}

	// Machine-B: clone after seed
	machineB := setupMachine(t, bareDir, "machine-b")

	return &TestEnv{
		BareRemote: bareDir,
		MachineA:   machineA,
		MachineB:   machineB,
	}
}

func setupMachine(t *testing.T, bareRemote, name string) *Machine {
	t.Helper()

	base := t.TempDir()
	homeDir := filepath.Join(base, name, "home")
	repoDir := filepath.Join(base, name, "repo")

	if err := os.MkdirAll(homeDir, 0755); err != nil {
		t.Fatalf("mkdir home: %v", err)
	}

	g := gitops.New(repoDir)
	if err := g.Clone(bareRemote); err != nil {
		t.Fatalf("clone for %s: %v", name, err)
	}
	g.ConfigSet("user.name", "test-"+name)
	g.ConfigSet("user.email", name+"@test.com")

	syncer := syncp.NewSyncer(homeDir, repoDir, maxFileSize)
	merger := merge.New(repoDir)
	dispatcher := reload.New(homeDir)
	handler := update.New(homeDir, repoDir, syncer, g)

	return &Machine{
		HomeDir:     homeDir,
		RepoDir:     repoDir,
		Syncer:      syncer,
		Git:         g,
		Merger:      merger,
		Dispatcher:  dispatcher,
		HashTracker: syncer.HashTracker,
		Update:      handler,
	}
}

// SampleConfigFiles returns a map of relative paths (from $HOME) to content.
// These represent typical Omarchy config files for testing.
func SampleConfigFiles() map[string]string {
	return map[string]string{
		".config/hypr/bindings.conf": "# custom keybinds\nbind=SUPER,Return,exec,terminal\n",
		".config/waybar/style.css":   ".bar { color: red; }\n",
		".bashrc":                    "alias ll='ls -la'\nexport PATH=$PATH:~/.local/bin\n",
	}
}

// WriteFiles writes a map of relative paths to a home directory.
func WriteFiles(t *testing.T, homeDir string, files map[string]string) {
	t.Helper()
	for relPath, content := range files {
		writeFileAt(t, homeDir, relPath, content)
	}
}

// writeFileAt writes content to dir/relPath, creating parent dirs as needed.
func writeFileAt(t *testing.T, dir, relPath, content string) {
	t.Helper()
	fullPath := filepath.Join(dir, relPath)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		t.Fatalf("mkdir for %s: %v", relPath, err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", relPath, err)
	}
}

// readFileAt reads content from dir/relPath.
func readFileAt(t *testing.T, dir, relPath string) string {
	t.Helper()
	fullPath := filepath.Join(dir, relPath)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatalf("read %s: %v", fullPath, err)
	}
	return string(data)
}

// fileExists returns true if dir/relPath exists.
func fileExists(dir, relPath string) bool {
	_, err := os.Stat(filepath.Join(dir, relPath))
	return err == nil
}

// stageAndCommit stages a file from $HOME to repo, git adds, and commits.
func stageAndCommit(t *testing.T, m *Machine, homeRelPath, message string) {
	t.Helper()
	absPath := filepath.Join(m.HomeDir, homeRelPath)
	staged, err := m.Syncer.StageFile(absPath)
	if err != nil {
		t.Fatalf("stage %s: %v", homeRelPath, err)
	}
	if !staged {
		t.Fatalf("expected %s to be staged", homeRelPath)
	}
	if err := m.Git.Add("."); err != nil {
		t.Fatalf("git add: %v", err)
	}
	if _, err := m.Git.Commit(message); err != nil {
		t.Fatalf("git commit: %v", err)
	}
}

// gitShowFile reads a file from a specific git ref (e.g., "origin/main").
func gitShowFile(t *testing.T, g *gitops.Git, ref, path string) string {
	t.Helper()
	out, err := gitShowRaw(g, ref+":"+path)
	if err != nil {
		t.Fatalf("git show %s:%s: %v", ref, path, err)
	}
	return out
}

func gitShowRaw(g *gitops.Git, refPath string) (string, error) {
	cmd := exec.Command("git", "show", refPath)
	cmd.Dir = g.RepoPath
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s: %s", err, stderr.String())
	}
	return stdout.String(), nil
}

// pullAndApply runs Merger.Pull() and applies changed files via Syncer.
// Only applies files under home/ (skips packages/ and other non-home paths).
func pullAndApply(t *testing.T, m *Machine) *merge.MergeResult {
	t.Helper()
	result, err := m.Merger.Pull()
	if err != nil {
		t.Fatalf("pull: %v", err)
	}
	if !result.Success {
		t.Fatal("pull was not successful")
	}
	var homePaths []string
	for _, f := range result.ChangedFiles {
		if strings.HasPrefix(f, "home/") {
			homePaths = append(homePaths, f)
		}
	}
	if len(homePaths) > 0 {
		if err := m.Syncer.ApplyAll(homePaths); err != nil {
			t.Fatalf("apply: %v", err)
		}
	}
	return result
}

// applyAllFromRepo walks the repo's home/ directory and applies every file to $HOME.
// Used after initial clone when ChangedFiles may be empty.
func applyAllFromRepo(t *testing.T, m *Machine) {
	t.Helper()
	homePrefix := filepath.Join(m.RepoDir, "home")
	var repoPaths []string
	filepath.Walk(homePrefix, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(m.RepoDir, path)
		repoPaths = append(repoPaths, rel)
		return nil
	})
	if len(repoPaths) > 0 {
		if err := m.Syncer.ApplyAll(repoPaths); err != nil {
			t.Fatalf("applyAllFromRepo: %v", err)
		}
	}
}
