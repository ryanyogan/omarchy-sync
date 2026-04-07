package packages

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDiffAdditionsOnly(t *testing.T) {
	local := &PackageList{
		Pacman: []string{"base", "git", "neovim"},
	}
	remote := &PackageList{
		Pacman: []string{"base", "fd", "git", "neovim", "ripgrep"},
	}

	diff := Diff(local, remote)

	want := []string{"fd", "ripgrep"}
	assertSliceEqual(t, "PacmanToInstall", diff.PacmanToInstall, want)

	if len(diff.AURToInstall) != 0 {
		t.Errorf("AURToInstall should be empty, got %v", diff.AURToInstall)
	}
	if len(diff.FlatpakToInstall) != 0 {
		t.Errorf("FlatpakToInstall should be empty, got %v", diff.FlatpakToInstall)
	}
}

func TestDiffNoRemovals(t *testing.T) {
	local := &PackageList{
		Pacman: []string{"base", "git", "neovim", "vim"},
	}
	remote := &PackageList{
		Pacman: []string{"base", "git", "neovim"},
	}

	diff := Diff(local, remote)

	if !diff.IsEmpty() {
		t.Errorf("diff should be empty (no removals), got pacman=%v aur=%v flatpak=%v",
			diff.PacmanToInstall, diff.AURToInstall, diff.FlatpakToInstall)
	}
}

func TestDiffAllTypes(t *testing.T) {
	local := &PackageList{
		Pacman:  []string{"base"},
		AUR:     []string{"paru"},
		Flatpak: []string{"org.inkscape.Inkscape"},
	}
	remote := &PackageList{
		Pacman:  []string{"base", "git"},
		AUR:     []string{"omarchy", "paru"},
		Flatpak: []string{"com.obsproject.Studio", "org.inkscape.Inkscape"},
	}

	diff := Diff(local, remote)

	assertSliceEqual(t, "PacmanToInstall", diff.PacmanToInstall, []string{"git"})
	assertSliceEqual(t, "AURToInstall", diff.AURToInstall, []string{"omarchy"})
	assertSliceEqual(t, "FlatpakToInstall", diff.FlatpakToInstall, []string{"com.obsproject.Studio"})
}

func TestDiffIsEmpty(t *testing.T) {
	same := &PackageList{Pacman: []string{"git"}}
	diff := Diff(same, same)

	if !diff.IsEmpty() {
		t.Error("identical lists should produce empty diff")
	}
}

func TestSetUnionMerge(t *testing.T) {
	a := &PackageList{Pacman: []string{"git", "neovim"}}
	b := &PackageList{Pacman: []string{"fd", "git"}}

	merged := Merge(a, b)

	want := []string{"fd", "git", "neovim"}
	assertSliceEqual(t, "Pacman", merged.Pacman, want)
}

func TestMergeAllTypes(t *testing.T) {
	a := &PackageList{
		Pacman:  []string{"base", "git"},
		AUR:     []string{"paru"},
		Flatpak: []string{"org.inkscape.Inkscape"},
	}
	b := &PackageList{
		Pacman:  []string{"base", "neovim"},
		AUR:     []string{"omarchy", "paru"},
		Flatpak: []string{"com.obsproject.Studio"},
	}

	merged := Merge(a, b)

	assertSliceEqual(t, "Pacman", merged.Pacman, []string{"base", "git", "neovim"})
	assertSliceEqual(t, "AUR", merged.AUR, []string{"omarchy", "paru"})
	assertSliceEqual(t, "Flatpak", merged.Flatpak, []string{"com.obsproject.Studio", "org.inkscape.Inkscape"})
}

func TestMergeEmptyLists(t *testing.T) {
	a := &PackageList{Pacman: []string{"git"}}
	b := &PackageList{}

	merged := Merge(a, b)
	assertSliceEqual(t, "Pacman", merged.Pacman, []string{"git"})
}

func TestInstallCommandsGeneration(t *testing.T) {
	diff := &PackageDiff{
		PacmanToInstall: []string{"ripgrep"},
		AURToInstall:    []string{"some-aur-pkg"},
	}

	cmds := InstallCommands(diff)

	if len(cmds) != 2 {
		t.Fatalf("expected 2 commands, got %d: %v", len(cmds), cmds)
	}
	if cmds[0] != "omarchy-pkg-add ripgrep" {
		t.Errorf("expected 'omarchy-pkg-add ripgrep', got %q", cmds[0])
	}
	if cmds[1] != "omarchy-pkg-aur-add some-aur-pkg" {
		t.Errorf("expected 'omarchy-pkg-aur-add some-aur-pkg', got %q", cmds[1])
	}
}

func TestInstallCommandsEmpty(t *testing.T) {
	diff := &PackageDiff{}
	cmds := InstallCommands(diff)
	if len(cmds) != 0 {
		t.Errorf("empty diff should produce no commands, got %v", cmds)
	}
}

func TestFlatpakInstallCommands(t *testing.T) {
	diff := &PackageDiff{
		FlatpakToInstall: []string{"com.obsproject.Studio", "org.inkscape.Inkscape"},
	}

	cmds := FlatpakInstallCommands(diff)

	if len(cmds) != 2 {
		t.Fatalf("expected 2 commands, got %d", len(cmds))
	}
	if cmds[0] != "flatpak install -y com.obsproject.Studio" {
		t.Errorf("unexpected command: %q", cmds[0])
	}
	if cmds[1] != "flatpak install -y org.inkscape.Inkscape" {
		t.Errorf("unexpected command: %q", cmds[1])
	}
}

func TestCaptureFromFiles(t *testing.T) {
	pkgs, err := CaptureFromFiles(
		"testdata/pacman-explicit.txt",
		"testdata/aur-explicit.txt",
		"testdata/flatpak.txt",
	)
	if err != nil {
		t.Fatalf("CaptureFromFiles failed: %v", err)
	}

	wantPacman := []string{"base", "base-devel", "fd", "git", "go", "neovim", "ripgrep"}
	assertSliceEqual(t, "Pacman", pkgs.Pacman, wantPacman)

	wantAUR := []string{"omarchy", "paru"}
	assertSliceEqual(t, "AUR", pkgs.AUR, wantAUR)

	wantFlatpak := []string{"com.obsproject.Studio", "org.inkscape.Inkscape"}
	assertSliceEqual(t, "Flatpak", pkgs.Flatpak, wantFlatpak)
}

func TestWriteToFiles(t *testing.T) {
	tmp := t.TempDir()

	original := &PackageList{
		Pacman:  []string{"base", "git", "neovim"},
		AUR:     []string{"paru"},
		Flatpak: []string{"com.obsproject.Studio"},
	}

	if err := original.WriteToFiles(tmp); err != nil {
		t.Fatalf("WriteToFiles failed: %v", err)
	}

	pkgDir := filepath.Join(tmp, "packages")
	for _, name := range []string{"pacman-explicit.txt", "aur-explicit.txt", "flatpak.txt"} {
		if _, err := os.Stat(filepath.Join(pkgDir, name)); err != nil {
			t.Errorf("expected file %s to exist: %v", name, err)
		}
	}

	roundtrip, err := CaptureFromFiles(
		filepath.Join(pkgDir, "pacman-explicit.txt"),
		filepath.Join(pkgDir, "aur-explicit.txt"),
		filepath.Join(pkgDir, "flatpak.txt"),
	)
	if err != nil {
		t.Fatalf("round-trip CaptureFromFiles failed: %v", err)
	}

	assertSliceEqual(t, "Pacman roundtrip", roundtrip.Pacman, original.Pacman)
	assertSliceEqual(t, "AUR roundtrip", roundtrip.AUR, original.AUR)
	assertSliceEqual(t, "Flatpak roundtrip", roundtrip.Flatpak, original.Flatpak)
}

func TestWriteToFilesEmptyList(t *testing.T) {
	tmp := t.TempDir()

	empty := &PackageList{}
	if err := empty.WriteToFiles(tmp); err != nil {
		t.Fatalf("WriteToFiles with empty list failed: %v", err)
	}

	pkgDir := filepath.Join(tmp, "packages")
	data, err := os.ReadFile(filepath.Join(pkgDir, "pacman-explicit.txt"))
	if err != nil {
		t.Fatalf("reading empty pacman file: %v", err)
	}
	if len(data) != 0 {
		t.Errorf("empty list should produce empty file, got %q", string(data))
	}
}

func assertSliceEqual(t *testing.T, label string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s: length mismatch: got %d %v, want %d %v", label, len(got), got, len(want), want)
		return
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("%s[%d]: got %q, want %q", label, i, got[i], want[i])
		}
	}
}
