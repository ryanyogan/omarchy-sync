package e2e_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/basecamp/omarchy-sync/internal/packages"
)

func TestPackageSetUnionMerge(t *testing.T) {
	env := SetupTestEnvEmpty(t)

	// Given: Machine-A has packages [base, git, neovim] and pushes
	pkgA := &packages.PackageList{
		Pacman: []string{"base", "git", "neovim"},
	}
	if err := pkgA.WriteToFiles(env.MachineA.RepoDir); err != nil {
		t.Fatalf("write packages A: %v", err)
	}
	env.MachineA.Git.Add(".")
	if _, err := env.MachineA.Git.Commit("A: add packages"); err != nil {
		t.Fatalf("commit A: %v", err)
	}
	if err := env.MachineA.Git.Push(); err != nil {
		t.Fatalf("push A: %v", err)
	}

	// Given: Machine-B pulls to sync with A
	if _, err := env.MachineB.Merger.Pull(); err != nil {
		t.Fatalf("pull B initial: %v", err)
	}

	// Given: Machine-B has packages [base, git, ripgrep] — overwrites A's list
	pkgB := &packages.PackageList{
		Pacman: []string{"base", "git", "ripgrep"},
	}
	if err := pkgB.WriteToFiles(env.MachineB.RepoDir); err != nil {
		t.Fatalf("write packages B: %v", err)
	}
	env.MachineB.Git.Add(".")
	if _, err := env.MachineB.Git.Commit("B: update packages"); err != nil {
		t.Fatalf("commit B: %v", err)
	}

	// When: Machine-A adds tmux and pushes (creating divergence)
	pkgA2 := &packages.PackageList{
		Pacman: []string{"base", "git", "neovim", "tmux"},
	}
	if err := pkgA2.WriteToFiles(env.MachineA.RepoDir); err != nil {
		t.Fatalf("write packages A2: %v", err)
	}
	env.MachineA.Git.Add(".")
	if _, err := env.MachineA.Git.Commit("A: add tmux"); err != nil {
		t.Fatalf("commit A2: %v", err)
	}
	if err := env.MachineA.Git.Push(); err != nil {
		t.Fatalf("push A2: %v", err)
	}

	// When: Machine-B tries to push (should fail: non-fast-forward)
	pushErr := env.MachineB.Git.Push()
	if pushErr == nil {
		t.Fatal("expected push to fail (non-fast-forward)")
	}

	// When: Machine-B fetches and reads remote's package list BEFORE merging
	if err := env.MachineB.Git.Fetch(); err != nil {
		t.Fatalf("fetch B: %v", err)
	}

	// Read remote packages by checking out origin/main content to a temp dir
	remotePkgDir := t.TempDir()
	remotePkgPkgDir := filepath.Join(remotePkgDir, "packages")
	if err := os.MkdirAll(remotePkgPkgDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for _, name := range []string{"pacman-explicit.txt", "aur-explicit.txt", "flatpak.txt"} {
		content := gitShowFile(t, env.MachineB.Git, "origin/main", "packages/"+name)
		if err := os.WriteFile(filepath.Join(remotePkgPkgDir, name), []byte(content), 0644); err != nil {
			t.Fatalf("write temp %s: %v", name, err)
		}
	}
	remotePkgs, err := packages.CaptureFromFiles(
		filepath.Join(remotePkgPkgDir, "pacman-explicit.txt"),
		filepath.Join(remotePkgPkgDir, "aur-explicit.txt"),
		filepath.Join(remotePkgPkgDir, "flatpak.txt"),
	)
	if err != nil {
		t.Fatalf("read remote packages: %v", err)
	}

	// When: set-union merge of local (B's) and remote (A's) packages
	merged := packages.Merge(pkgB, remotePkgs)

	// When: do the git merge first (handles the git-level conflict)
	mergeResult, mergeErr := env.MachineB.Merger.Pull()
	if mergeErr != nil {
		t.Fatalf("pull B: %v", mergeErr)
	}
	if !mergeResult.Success {
		t.Fatal("expected pull to succeed")
	}

	// Then: write the application-level merged packages over the git merge result
	if err := merged.WriteToFiles(env.MachineB.RepoDir); err != nil {
		t.Fatalf("write merged packages: %v", err)
	}
	env.MachineB.Git.Add(".")
	if env.MachineB.Git.HasChanges() {
		if _, err := env.MachineB.Git.Commit("B: merge packages"); err != nil {
			t.Fatalf("commit merged: %v", err)
		}
	}
	if err := env.MachineB.Git.Push(); err != nil {
		t.Fatalf("push merged: %v", err)
	}

	// Then: merged list = [base, git, neovim, ripgrep, tmux] (union, sorted)
	expected := []string{"base", "git", "neovim", "ripgrep", "tmux"}
	if len(merged.Pacman) != len(expected) {
		t.Fatalf("expected %d packages, got %d: %v", len(expected), len(merged.Pacman), merged.Pacman)
	}
	for i, pkg := range expected {
		if merged.Pacman[i] != pkg {
			t.Errorf("package[%d]: got %q, want %q", i, merged.Pacman[i], pkg)
		}
	}

	// Then: Machine-A can pull and see the merged list
	if _, err := env.MachineA.Merger.Pull(); err != nil {
		t.Fatalf("pull A final: %v", err)
	}
	finalPkgs, err := packages.CaptureFromFiles(
		filepath.Join(env.MachineA.RepoDir, "packages", "pacman-explicit.txt"),
		filepath.Join(env.MachineA.RepoDir, "packages", "aur-explicit.txt"),
		filepath.Join(env.MachineA.RepoDir, "packages", "flatpak.txt"),
	)
	if err != nil {
		t.Fatalf("read final packages on A: %v", err)
	}
	if len(finalPkgs.Pacman) != len(expected) {
		t.Fatalf("Machine-A final packages: expected %d, got %d: %v", len(expected), len(finalPkgs.Pacman), finalPkgs.Pacman)
	}
}

func TestPackageDiffDetectsNewPackages(t *testing.T) {
	local := &packages.PackageList{
		Pacman:  []string{"base", "git"},
		AUR:     []string{"yay"},
		Flatpak: []string{},
	}
	remote := &packages.PackageList{
		Pacman:  []string{"base", "git", "neovim"},
		AUR:     []string{"yay", "paru"},
		Flatpak: []string{"org.mozilla.firefox"},
	}

	diff := packages.Diff(local, remote)
	if diff.IsEmpty() {
		t.Fatal("expected non-empty diff")
	}
	if len(diff.PacmanToInstall) != 1 || diff.PacmanToInstall[0] != "neovim" {
		t.Errorf("PacmanToInstall: got %v, want [neovim]", diff.PacmanToInstall)
	}
	if len(diff.AURToInstall) != 1 || diff.AURToInstall[0] != "paru" {
		t.Errorf("AURToInstall: got %v, want [paru]", diff.AURToInstall)
	}
	if len(diff.FlatpakToInstall) != 1 || diff.FlatpakToInstall[0] != "org.mozilla.firefox" {
		t.Errorf("FlatpakToInstall: got %v, want [org.mozilla.firefox]", diff.FlatpakToInstall)
	}
}

func TestPackageWriteAndReadRoundTrip(t *testing.T) {
	dir := t.TempDir()

	original := &packages.PackageList{
		Pacman:  []string{"base", "git", "neovim"},
		AUR:     []string{"paru", "yay"},
		Flatpak: []string{"org.mozilla.firefox"},
	}

	if err := original.WriteToFiles(dir); err != nil {
		t.Fatalf("write: %v", err)
	}

	// Verify files exist
	for _, name := range []string{"pacman-explicit.txt", "aur-explicit.txt", "flatpak.txt"} {
		if _, err := os.Stat(filepath.Join(dir, "packages", name)); err != nil {
			t.Errorf("expected %s to exist: %v", name, err)
		}
	}

	loaded, err := packages.CaptureFromFiles(
		filepath.Join(dir, "packages", "pacman-explicit.txt"),
		filepath.Join(dir, "packages", "aur-explicit.txt"),
		filepath.Join(dir, "packages", "flatpak.txt"),
	)
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	assertSliceEqual(t, "Pacman", loaded.Pacman, original.Pacman)
	assertSliceEqual(t, "AUR", loaded.AUR, original.AUR)
	assertSliceEqual(t, "Flatpak", loaded.Flatpak, original.Flatpak)
}

func assertSliceEqual(t *testing.T, name string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s: got %d items %v, want %d items %v", name, len(got), got, len(want), want)
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("%s[%d]: got %q, want %q", name, i, got[i], want[i])
		}
	}
}
