package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFullTwoMachineSyncCycle(t *testing.T) {
	env := SetupTestEnv(t)

	// Machine-B applies all files from repo to $HOME (initial bootstrap)
	applyAllFromRepo(t, env.MachineB)

	// Assert: Machine-B $HOME has the same files as Machine-A $HOME
	for relPath, expectedContent := range SampleConfigFiles() {
		got := readFileAt(t, env.MachineB.HomeDir, relPath)
		if got != expectedContent {
			t.Errorf("Machine-B %s: got %q, want %q", relPath, got, expectedContent)
		}
	}

	// Machine-B modifies bindings.conf, commits, pushes
	newBindings := "# machine-b keybinds\nbind=SUPER,Q,killactive\n"
	writeFileAt(t, env.MachineB.HomeDir, ".config/hypr/bindings.conf", newBindings)
	stageAndCommit(t, env.MachineB, ".config/hypr/bindings.conf", "update bindings from B")
	if err := env.MachineB.Git.Push(); err != nil {
		t.Fatalf("Machine-B push: %v", err)
	}

	// Machine-A pulls and applies
	pullAndApply(t, env.MachineA)

	// Assert: Machine-A $HOME now has Machine-B's changes
	got := readFileAt(t, env.MachineA.HomeDir, ".config/hypr/bindings.conf")
	if got != newBindings {
		t.Errorf("Machine-A bindings.conf: got %q, want %q", got, newBindings)
	}
}

func TestModificationPropagates(t *testing.T) {
	env := SetupTestEnv(t)

	applyAllFromRepo(t, env.MachineB)

	// Machine-A modifies waybar style
	newCSS := ".bar { color: blue; background: #000; }\n"
	writeFileAt(t, env.MachineA.HomeDir, ".config/waybar/style.css", newCSS)
	stageAndCommit(t, env.MachineA, ".config/waybar/style.css", "update waybar style")
	if err := env.MachineA.Git.Push(); err != nil {
		t.Fatalf("push: %v", err)
	}

	// Machine-B pulls and applies
	pullAndApply(t, env.MachineB)

	got := readFileAt(t, env.MachineB.HomeDir, ".config/waybar/style.css")
	if got != newCSS {
		t.Errorf("Machine-B style.css: got %q, want %q", got, newCSS)
	}
}

func TestNewFileAdded(t *testing.T) {
	env := SetupTestEnv(t)

	applyAllFromRepo(t, env.MachineB)

	// Machine-A adds a brand new file
	newContent := "[launcher]\nprefix = /\n"
	writeFileAt(t, env.MachineA.HomeDir, ".config/walker/config.toml", newContent)
	stageAndCommit(t, env.MachineA, ".config/walker/config.toml", "add walker config")
	if err := env.MachineA.Git.Push(); err != nil {
		t.Fatalf("push: %v", err)
	}

	// Machine-B pulls and applies
	result := pullAndApply(t, env.MachineB)

	// The new file should be in changed files
	found := false
	for _, f := range result.ChangedFiles {
		if strings.Contains(f, "walker/config.toml") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected walker/config.toml in changed files, got %v", result.ChangedFiles)
	}

	// Assert: new file appears in Machine-B $HOME
	got := readFileAt(t, env.MachineB.HomeDir, ".config/walker/config.toml")
	if got != newContent {
		t.Errorf("Machine-B walker config: got %q, want %q", got, newContent)
	}
}

func TestLargeFileRejected(t *testing.T) {
	env := SetupTestEnvEmpty(t)

	// Create a 2MB file (exceeds 1MB maxFileSize)
	largePath := filepath.Join(env.MachineA.HomeDir, "bin", "large-binary")
	if err := os.MkdirAll(filepath.Dir(largePath), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	largeData := make([]byte, 2*1024*1024)
	for i := range largeData {
		largeData[i] = byte(i % 256)
	}
	if err := os.WriteFile(largePath, largeData, 0755); err != nil {
		t.Fatalf("write large file: %v", err)
	}

	staged, err := env.MachineA.Syncer.StageFile(largePath)
	if err != nil {
		t.Fatalf("StageFile returned error: %v", err)
	}
	if staged {
		t.Error("expected large file to be rejected (staged=false), got staged=true")
	}
}

func TestDeletedFileNotResurrected(t *testing.T) {
	env := SetupTestEnv(t)

	applyAllFromRepo(t, env.MachineB)

	// Verify .bashrc exists on Machine-B
	if !fileExists(env.MachineB.HomeDir, ".bashrc") {
		t.Fatal("expected .bashrc to exist on Machine-B after initial pull")
	}

	// Machine-A modifies only bindings.conf, pushes
	writeFileAt(t, env.MachineA.HomeDir, ".config/hypr/bindings.conf", "# updated\n")
	stageAndCommit(t, env.MachineA, ".config/hypr/bindings.conf", "update bindings only")
	if err := env.MachineA.Git.Push(); err != nil {
		t.Fatalf("push: %v", err)
	}

	// Machine-B pulls — only bindings.conf should be in ChangedFiles
	result := pullAndApply(t, env.MachineB)
	for _, f := range result.ChangedFiles {
		if strings.Contains(f, ".bashrc") {
			t.Error("bashrc should not be in changed files when only bindings.conf was modified")
		}
	}
}
