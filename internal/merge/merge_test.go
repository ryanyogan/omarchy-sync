package merge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/basecamp/omarchy-sync/internal/gitops"
)

func setupTestRepos(t *testing.T) (bare, machineA, machineB string) {
	t.Helper()
	tmp := t.TempDir()

	bare = filepath.Join(tmp, "remote.git")
	machineA = filepath.Join(tmp, "machine-a")
	machineB = filepath.Join(tmp, "machine-b")

	os.MkdirAll(bare, 0o755)

	gBare := gitops.New(bare)
	if err := gBare.InitBare(); err != nil {
		t.Fatal(err)
	}

	gA := gitops.New(machineA)
	if err := gA.Clone(bare); err != nil {
		t.Fatal(err)
	}
	configRepo(t, gA)

	os.WriteFile(filepath.Join(machineA, "seed.txt"), []byte("seed"), 0o644)
	gA.Add(".")
	gA.Commit("initial seed")
	if err := gA.Push(); err != nil {
		t.Fatal(err)
	}

	gB := gitops.New(machineB)
	if err := gB.Clone(bare); err != nil {
		t.Fatal(err)
	}
	configRepo(t, gB)

	return bare, machineA, machineB
}

func configRepo(t *testing.T, g *gitops.Git) {
	t.Helper()
	g.ConfigSet("user.name", "test")
	g.ConfigSet("user.email", "test@test.com")
}

func TestCleanFastForward(t *testing.T) {
	_, machineA, machineB := setupTestRepos(t)

	gA := gitops.New(machineA)
	os.WriteFile(filepath.Join(machineA, "new-file.txt"), []byte("from A"), 0o644)
	gA.Add(".")
	gA.Commit("add new-file from A")
	if err := gA.Push(); err != nil {
		t.Fatal(err)
	}

	m := New(machineB)
	result, err := m.Pull()
	if err != nil {
		t.Fatalf("Pull failed: %v", err)
	}

	if !result.Success {
		t.Error("expected Success=true")
	}
	if !result.FastForward {
		t.Error("expected FastForward=true")
	}
	if result.Conflicts != nil {
		t.Error("expected no conflicts")
	}

	content, err := os.ReadFile(filepath.Join(machineB, "new-file.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "from A" {
		t.Errorf("expected 'from A', got %q", string(content))
	}
}

func TestClean3WayMerge(t *testing.T) {
	_, machineA, machineB := setupTestRepos(t)

	gA := gitops.New(machineA)
	os.WriteFile(filepath.Join(machineA, "file-a.txt"), []byte("content from A"), 0o644)
	gA.Add(".")
	gA.Commit("add file-a from A")
	if err := gA.Push(); err != nil {
		t.Fatal(err)
	}

	gB := gitops.New(machineB)
	os.WriteFile(filepath.Join(machineB, "file-b.txt"), []byte("content from B"), 0o644)
	gB.Add(".")
	gB.Commit("add file-b from B")

	m := New(machineB)
	result, err := m.Pull()
	if err != nil {
		t.Fatalf("Pull failed: %v", err)
	}

	if !result.Success {
		t.Error("expected Success=true")
	}
	if result.Conflicts != nil {
		t.Error("expected no conflicts")
	}

	contentA, _ := os.ReadFile(filepath.Join(machineB, "file-a.txt"))
	if string(contentA) != "content from A" {
		t.Errorf("expected file-a.txt = 'content from A', got %q", string(contentA))
	}
	contentB, _ := os.ReadFile(filepath.Join(machineB, "file-b.txt"))
	if string(contentB) != "content from B" {
		t.Errorf("expected file-b.txt = 'content from B', got %q", string(contentB))
	}
}

func TestConflict_CreatesBranchPreservesOurs(t *testing.T) {
	_, machineA, machineB := setupTestRepos(t)

	gA := gitops.New(machineA)
	os.WriteFile(filepath.Join(machineA, "shared.txt"), []byte("version A"), 0o644)
	gA.Add(".")
	gA.Commit("A writes shared.txt")
	if err := gA.Push(); err != nil {
		t.Fatal(err)
	}

	gB := gitops.New(machineB)
	os.WriteFile(filepath.Join(machineB, "shared.txt"), []byte("version B"), 0o644)
	gB.Add(".")
	gB.Commit("B writes shared.txt")

	m := New(machineB)
	result, err := m.Pull()
	if err != nil {
		t.Fatalf("Pull failed: %v", err)
	}

	if !result.Success {
		t.Error("expected Success=true")
	}
	if result.Conflicts == nil {
		t.Fatal("expected conflicts, got nil")
	}
	if !strings.HasPrefix(result.Conflicts.BranchName, "conflicts/") {
		t.Errorf("expected branch prefix 'conflicts/', got %q", result.Conflicts.BranchName)
	}

	mainContent, _ := os.ReadFile(filepath.Join(machineB, "shared.txt"))
	if string(mainContent) != "version B" {
		t.Errorf("main should have our version 'version B', got %q", string(mainContent))
	}

	if err := gB.Checkout(result.Conflicts.BranchName); err != nil {
		t.Fatalf("checkout conflict branch: %v", err)
	}
	conflictContent, _ := os.ReadFile(filepath.Join(machineB, "shared.txt"))
	if !strings.Contains(string(conflictContent), "version A") && !strings.Contains(string(conflictContent), "<<<<") {
		t.Errorf("conflict branch should have their content or conflict markers, got %q", string(conflictContent))
	}
}

func TestDiverged(t *testing.T) {
	bare, machineA, machineB := setupTestRepos(t)

	gA := gitops.New(machineA)
	os.WriteFile(filepath.Join(machineA, "d1.txt"), []byte("1"), 0o644)
	gA.Add(".")
	gA.Commit("remote commit 1")
	os.WriteFile(filepath.Join(machineA, "d2.txt"), []byte("2"), 0o644)
	gA.Add(".")
	gA.Commit("remote commit 2")
	if err := gA.Push(); err != nil {
		t.Fatal(err)
	}

	_ = bare

	gB := gitops.New(machineB)
	if err := gB.Fetch(); err != nil {
		t.Fatal(err)
	}

	m := New(machineB)
	ahead, behind, err := m.Diverged()
	if err != nil {
		t.Fatalf("Diverged failed: %v", err)
	}
	if ahead != 0 {
		t.Errorf("expected ahead=0, got %d", ahead)
	}
	if behind != 2 {
		t.Errorf("expected behind=2, got %d", behind)
	}
}

func TestListConflictBranches(t *testing.T) {
	_, machineA, machineB := setupTestRepos(t)

	gA := gitops.New(machineA)
	gB := gitops.New(machineB)

	os.WriteFile(filepath.Join(machineA, "c1.txt"), []byte("A-v1"), 0o644)
	gA.Add(".")
	gA.Commit("A writes c1")
	gA.Push()

	os.WriteFile(filepath.Join(machineB, "c1.txt"), []byte("B-v1"), 0o644)
	gB.Add(".")
	gB.Commit("B writes c1")

	m := New(machineB)
	m.Pull()

	os.WriteFile(filepath.Join(machineA, "c2.txt"), []byte("A-v2"), 0o644)
	gA.Add(".")
	gA.Commit("A writes c2")
	gA.Push()

	os.WriteFile(filepath.Join(machineB, "c2.txt"), []byte("B-v2"), 0o644)
	gB.Add(".")
	gB.Commit("B writes c2")

	m.Pull()

	branches, err := m.ListConflictBranches()
	if err != nil {
		t.Fatalf("ListConflictBranches failed: %v", err)
	}
	if len(branches) < 1 {
		t.Errorf("expected at least 1 conflict branch, got %d", len(branches))
	}
	for _, b := range branches {
		if !strings.HasPrefix(b, "conflicts/") {
			t.Errorf("branch %q does not start with 'conflicts/'", b)
		}
	}
}

func TestExtractConflictedFiles(t *testing.T) {
	status := `UU shared.txt
M  clean.txt
UU other.txt
?? untracked.txt
AA both-added.txt`

	files := ExtractConflictedFiles(status)
	if len(files) != 3 {
		t.Fatalf("expected 3 conflicted files, got %d: %v", len(files), files)
	}
	expected := map[string]bool{"shared.txt": true, "other.txt": true, "both-added.txt": true}
	for _, f := range files {
		if !expected[f] {
			t.Errorf("unexpected file %q", f)
		}
	}
}

func TestPruneConflictBranches_OldBranchesRemoved(t *testing.T) {
	_, _, machineB := setupTestRepos(t)

	gB := gitops.New(machineB)
	gB.BranchCreate("conflicts/20200101-120000")
	gB.BranchCreate("conflicts/20190615-080000")
	gB.Checkout("main")

	m := New(machineB)
	pruned, err := m.PruneConflictBranches(24 * time.Hour)
	if err != nil {
		t.Fatalf("PruneConflictBranches: %v", err)
	}

	if len(pruned) != 2 {
		t.Fatalf("expected 2 pruned branches, got %d: %v", len(pruned), pruned)
	}

	branches, _ := m.ListConflictBranches()
	for _, b := range branches {
		if b == "conflicts/20200101-120000" || b == "conflicts/20190615-080000" {
			t.Errorf("branch %q should have been pruned", b)
		}
	}
}

func TestPruneConflictBranches_RecentBranchesKept(t *testing.T) {
	_, _, machineB := setupTestRepos(t)

	gB := gitops.New(machineB)
	recentName := "conflicts/" + time.Now().Format("20060102-150405")
	gB.BranchCreate(recentName)
	gB.Checkout("main")

	m := New(machineB)
	pruned, err := m.PruneConflictBranches(30 * 24 * time.Hour)
	if err != nil {
		t.Fatalf("PruneConflictBranches: %v", err)
	}

	if len(pruned) != 0 {
		t.Errorf("expected 0 pruned, got %d: %v", len(pruned), pruned)
	}

	branches, _ := m.ListConflictBranches()
	found := false
	for _, b := range branches {
		if b == recentName {
			found = true
		}
	}
	if !found {
		t.Errorf("recent branch %q should still exist", recentName)
	}
}

func TestPruneConflictBranches_MixedAges(t *testing.T) {
	_, _, machineB := setupTestRepos(t)

	gB := gitops.New(machineB)
	oldBranch := "conflicts/20200301-100000"
	recentBranch := "conflicts/" + time.Now().Format("20060102-150405")
	gB.BranchCreate(oldBranch)
	gB.BranchCreate(recentBranch)
	gB.Checkout("main")

	m := New(machineB)
	pruned, err := m.PruneConflictBranches(30 * 24 * time.Hour)
	if err != nil {
		t.Fatalf("PruneConflictBranches: %v", err)
	}

	if len(pruned) != 1 {
		t.Fatalf("expected 1 pruned, got %d: %v", len(pruned), pruned)
	}
	if pruned[0] != oldBranch {
		t.Errorf("expected pruned branch %q, got %q", oldBranch, pruned[0])
	}

	branches, _ := m.ListConflictBranches()
	for _, b := range branches {
		if b == oldBranch {
			t.Errorf("old branch %q should have been pruned", oldBranch)
		}
	}
	foundRecent := false
	for _, b := range branches {
		if b == recentBranch {
			foundRecent = true
		}
	}
	if !foundRecent {
		t.Errorf("recent branch %q should still exist", recentBranch)
	}
}

func TestPruneConflictBranches_NoBranches(t *testing.T) {
	_, _, machineB := setupTestRepos(t)

	m := New(machineB)
	pruned, err := m.PruneConflictBranches(24 * time.Hour)
	if err != nil {
		t.Fatalf("PruneConflictBranches: %v", err)
	}

	if len(pruned) != 0 {
		t.Errorf("expected empty slice, got %v", pruned)
	}
}

func TestPruneConflictBranches_InvalidTimestamp(t *testing.T) {
	_, _, machineB := setupTestRepos(t)

	gB := gitops.New(machineB)
	gB.BranchCreate("conflicts/invalid-format")
	gB.BranchCreate("conflicts/not-a-date")
	gB.Checkout("main")

	m := New(machineB)
	pruned, err := m.PruneConflictBranches(24 * time.Hour)
	if err != nil {
		t.Fatalf("PruneConflictBranches: %v", err)
	}

	if len(pruned) != 0 {
		t.Errorf("expected 0 pruned (invalid timestamps skipped), got %d: %v", len(pruned), pruned)
	}

	branches, _ := m.ListConflictBranches()
	found := 0
	for _, b := range branches {
		if b == "conflicts/invalid-format" || b == "conflicts/not-a-date" {
			found++
		}
	}
	if found != 2 {
		t.Errorf("expected both invalid branches to survive, found %d", found)
	}
}
