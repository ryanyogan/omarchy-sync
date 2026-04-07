package e2e_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConflictCreatesBranchPreservesOurs(t *testing.T) {
	env := SetupTestEnv(t)

	// Given: Machine-B has the initial state applied
	applyAllFromRepo(t, env.MachineB)

	// When: Machine-A modifies bindings.conf and pushes
	writeFileAt(t, env.MachineA.HomeDir, ".config/hypr/bindings.conf", "machine-a content\n")
	stageAndCommit(t, env.MachineA, ".config/hypr/bindings.conf", "A modifies bindings")
	if err := env.MachineA.Git.Push(); err != nil {
		t.Fatalf("Machine-A push: %v", err)
	}

	// When: Machine-B modifies the SAME file and commits (but doesn't push)
	writeFileAt(t, env.MachineB.HomeDir, ".config/hypr/bindings.conf", "machine-b content\n")
	stageAndCommit(t, env.MachineB, ".config/hypr/bindings.conf", "B modifies bindings")

	// When: Machine-B pulls (conflict expected)
	result, err := env.MachineB.Merger.Pull()
	if err != nil {
		t.Fatalf("Machine-B pull: %v", err)
	}

	// Then: merge succeeded with conflicts recorded
	if !result.Success {
		t.Error("expected Success=true")
	}
	if result.Conflicts == nil {
		t.Fatal("expected conflicts, got nil")
	}

	// Then: conflict branch was created
	if !strings.HasPrefix(result.Conflicts.BranchName, "conflicts/") {
		t.Errorf("expected branch prefix 'conflicts/', got %q", result.Conflicts.BranchName)
	}
	if !env.MachineB.Git.BranchExists(result.Conflicts.BranchName) {
		t.Errorf("conflict branch %q does not exist", result.Conflicts.BranchName)
	}

	// Then: main branch preserves our (Machine-B's) content
	mainContent, err := os.ReadFile(filepath.Join(env.MachineB.RepoDir, "home/.config/hypr/bindings.conf"))
	if err != nil {
		t.Fatalf("read main bindings.conf: %v", err)
	}
	if string(mainContent) != "machine-b content\n" {
		t.Errorf("main should have 'machine-b content', got %q", string(mainContent))
	}

	// Then: conflict branch has the incoming (Machine-A's) content or conflict markers
	if err := env.MachineB.Git.Checkout(result.Conflicts.BranchName); err != nil {
		t.Fatalf("checkout conflict branch: %v", err)
	}
	conflictContent, err := os.ReadFile(filepath.Join(env.MachineB.RepoDir, "home/.config/hypr/bindings.conf"))
	if err != nil {
		t.Fatalf("read conflict branch bindings.conf: %v", err)
	}
	hasTheirContent := strings.Contains(string(conflictContent), "machine-a content")
	hasConflictMarkers := strings.Contains(string(conflictContent), "<<<<")
	if !hasTheirContent && !hasConflictMarkers {
		t.Errorf("conflict branch should have their content or conflict markers, got %q", string(conflictContent))
	}

	// Cleanup: go back to main
	env.MachineB.Git.Checkout("main")
}

func TestConflictBranchListedAfterConflict(t *testing.T) {
	env := SetupTestEnv(t)
	applyAllFromRepo(t, env.MachineB)

	// Given: no conflict branches initially
	branches, err := env.MachineB.Merger.ListConflictBranches()
	if err != nil {
		t.Fatalf("list conflict branches: %v", err)
	}
	if len(branches) != 0 {
		t.Fatalf("expected 0 conflict branches initially, got %d", len(branches))
	}

	// When: create a conflict
	writeFileAt(t, env.MachineA.HomeDir, ".config/waybar/style.css", "from-A\n")
	stageAndCommit(t, env.MachineA, ".config/waybar/style.css", "A modifies waybar")
	env.MachineA.Git.Push()

	writeFileAt(t, env.MachineB.HomeDir, ".config/waybar/style.css", "from-B\n")
	stageAndCommit(t, env.MachineB, ".config/waybar/style.css", "B modifies waybar")

	env.MachineB.Merger.Pull()

	// Then: exactly one conflict branch exists
	branches, err = env.MachineB.Merger.ListConflictBranches()
	if err != nil {
		t.Fatalf("list conflict branches: %v", err)
	}
	if len(branches) != 1 {
		t.Fatalf("expected 1 conflict branch, got %d: %v", len(branches), branches)
	}
	if !strings.HasPrefix(branches[0], "conflicts/") {
		t.Errorf("branch %q missing 'conflicts/' prefix", branches[0])
	}
}

func TestNonConflictingChangesNoConflict(t *testing.T) {
	env := SetupTestEnv(t)
	applyAllFromRepo(t, env.MachineB)

	// When: Machine-A modifies one file, Machine-B modifies a different file
	writeFileAt(t, env.MachineA.HomeDir, ".config/hypr/bindings.conf", "A-only change\n")
	stageAndCommit(t, env.MachineA, ".config/hypr/bindings.conf", "A modifies bindings")
	env.MachineA.Git.Push()

	writeFileAt(t, env.MachineB.HomeDir, ".config/waybar/style.css", "B-only change\n")
	stageAndCommit(t, env.MachineB, ".config/waybar/style.css", "B modifies waybar")

	// Then: pull succeeds without conflicts (clean 3-way merge)
	result, err := env.MachineB.Merger.Pull()
	if err != nil {
		t.Fatalf("pull: %v", err)
	}
	if !result.Success {
		t.Error("expected Success=true")
	}
	if result.Conflicts != nil {
		t.Error("expected no conflicts for non-overlapping changes")
	}

	// Both files should have their respective changes in Machine-B's repo
	bindingsContent, _ := os.ReadFile(filepath.Join(env.MachineB.RepoDir, "home/.config/hypr/bindings.conf"))
	if string(bindingsContent) != "A-only change\n" {
		t.Errorf("expected A's bindings change, got %q", string(bindingsContent))
	}
	waybarContent, _ := os.ReadFile(filepath.Join(env.MachineB.RepoDir, "home/.config/waybar/style.css"))
	if string(waybarContent) != "B-only change\n" {
		t.Errorf("expected B's waybar change, got %q", string(waybarContent))
	}
}
