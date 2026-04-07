package update

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/basecamp/omarchy-sync/internal/gitops"
	syncp "github.com/basecamp/omarchy-sync/internal/sync"
)

func setupHandler(t *testing.T) (homeDir, repoDir string, h *Handler) {
	t.Helper()
	homeDir = t.TempDir()
	repoDir = t.TempDir()
	syncer := syncp.NewSyncer(homeDir, repoDir, 1<<20)
	git := gitops.New(repoDir)
	h = New(homeDir, repoDir, syncer, git)
	return
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0755)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("writeFile %s: %v", path, err)
	}
}

func TestCheckAndReapply_ResetsDetected(t *testing.T) {
	homeDir, repoDir, h := setupHandler(t)

	repoRelPath := "home/.config/hypr/bindings.conf"
	writeFile(t, filepath.Join(repoDir, repoRelPath), "custom content")
	writeFile(t, filepath.Join(homeDir, ".config/hypr/bindings.conf"), "default content")

	reapplied, err := h.CheckAndReapply([]string{repoRelPath})
	if err != nil {
		t.Fatalf("CheckAndReapply: %v", err)
	}

	if len(reapplied) != 1 || reapplied[0] != repoRelPath {
		t.Errorf("reapplied = %v, want [%s]", reapplied, repoRelPath)
	}

	got, err := os.ReadFile(filepath.Join(homeDir, ".config/hypr/bindings.conf"))
	if err != nil {
		t.Fatalf("reading re-applied file: %v", err)
	}
	if string(got) != "custom content" {
		t.Errorf("content = %q, want %q", got, "custom content")
	}
}

func TestCheckAndReapply_AlreadyMatches(t *testing.T) {
	homeDir, repoDir, h := setupHandler(t)

	repoRelPath := "home/.config/hypr/bindings.conf"
	writeFile(t, filepath.Join(repoDir, repoRelPath), "same content")
	writeFile(t, filepath.Join(homeDir, ".config/hypr/bindings.conf"), "same content")

	reapplied, err := h.CheckAndReapply([]string{repoRelPath})
	if err != nil {
		t.Fatalf("CheckAndReapply: %v", err)
	}

	if len(reapplied) != 0 {
		t.Errorf("reapplied = %v, want empty", reapplied)
	}
}

func TestCheckAndReapply_MultipleFiles(t *testing.T) {
	homeDir, repoDir, h := setupHandler(t)

	paths := []string{
		"home/.config/hypr/bindings.conf",
		"home/.config/mako/config",
		"home/.config/waybar/config.jsonc",
	}

	writeFile(t, filepath.Join(repoDir, paths[0]), "custom bindings")
	writeFile(t, filepath.Join(homeDir, ".config/hypr/bindings.conf"), "reset bindings")

	writeFile(t, filepath.Join(repoDir, paths[1]), "same mako")
	writeFile(t, filepath.Join(homeDir, ".config/mako/config"), "same mako")

	writeFile(t, filepath.Join(repoDir, paths[2]), "custom waybar")
	writeFile(t, filepath.Join(homeDir, ".config/waybar/config.jsonc"), "reset waybar")

	reapplied, err := h.CheckAndReapply(paths)
	if err != nil {
		t.Fatalf("CheckAndReapply: %v", err)
	}

	if len(reapplied) != 2 {
		t.Fatalf("reapplied %d files, want 2", len(reapplied))
	}
	if reapplied[0] != paths[0] || reapplied[1] != paths[2] {
		t.Errorf("reapplied = %v, want [%s, %s]", reapplied, paths[0], paths[2])
	}
}

func TestLocalMatchesRepo_IdenticalFiles(t *testing.T) {
	homeDir, repoDir, h := setupHandler(t)

	repoRelPath := "home/.config/test.conf"
	writeFile(t, filepath.Join(repoDir, repoRelPath), "identical")
	writeFile(t, filepath.Join(homeDir, ".config/test.conf"), "identical")

	matches, err := h.LocalMatchesRepo(repoRelPath)
	if err != nil {
		t.Fatalf("LocalMatchesRepo: %v", err)
	}
	if !matches {
		t.Error("expected match for identical files")
	}
}

func TestLocalMatchesRepo_DifferentFiles(t *testing.T) {
	homeDir, repoDir, h := setupHandler(t)

	repoRelPath := "home/.config/test.conf"
	writeFile(t, filepath.Join(repoDir, repoRelPath), "repo version")
	writeFile(t, filepath.Join(homeDir, ".config/test.conf"), "local version")

	matches, err := h.LocalMatchesRepo(repoRelPath)
	if err != nil {
		t.Fatalf("LocalMatchesRepo: %v", err)
	}
	if matches {
		t.Error("expected no match for different files")
	}
}

func TestLocalMatchesRepo_RepoFileMissing(t *testing.T) {
	_, _, h := setupHandler(t)

	matches, err := h.LocalMatchesRepo("home/.config/nonexistent.conf")
	if err != nil {
		t.Fatalf("LocalMatchesRepo: %v", err)
	}
	if !matches {
		t.Error("expected true when repo file missing (nothing to apply)")
	}
}

func TestLocalMatchesRepo_LocalFileMissing(t *testing.T) {
	_, repoDir, h := setupHandler(t)

	repoRelPath := "home/.config/test.conf"
	writeFile(t, filepath.Join(repoDir, repoRelPath), "repo content")

	matches, err := h.LocalMatchesRepo(repoRelPath)
	if err != nil {
		t.Fatalf("LocalMatchesRepo: %v", err)
	}
	if matches {
		t.Error("expected false when local file missing (needs apply)")
	}
}

func TestInstallPostUpdateHook_WritesScript(t *testing.T) {
	homeDir, _, h := setupHandler(t)

	signalPath := SignalFilePath(homeDir)
	if err := h.InstallPostUpdateHook(signalPath); err != nil {
		t.Fatalf("InstallPostUpdateHook: %v", err)
	}

	hookPath := filepath.Join(homeDir, ".config", "omarchy", "hooks", "post-update")
	info, err := os.Stat(hookPath)
	if err != nil {
		t.Fatalf("hook file missing: %v", err)
	}

	if info.Mode().Perm() != 0755 {
		t.Errorf("perm = %o, want 0755", info.Mode().Perm())
	}

	content, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("reading hook: %v", err)
	}

	if !strings.Contains(string(content), "update-signal") {
		t.Error("hook should contain update-signal reference")
	}
	if !strings.Contains(string(content), "#!/bin/bash") {
		t.Error("hook should start with shebang")
	}
}

func TestInstallPostUpdateHook_SkipsIfExists(t *testing.T) {
	homeDir, _, h := setupHandler(t)

	hookPath := filepath.Join(homeDir, ".config", "omarchy", "hooks", "post-update")
	writeFile(t, hookPath, "custom content")

	signalPath := SignalFilePath(homeDir)
	if err := h.InstallPostUpdateHook(signalPath); err != nil {
		t.Fatalf("InstallPostUpdateHook: %v", err)
	}

	got, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("reading hook: %v", err)
	}
	if string(got) != "custom content" {
		t.Errorf("hook was overwritten: got %q, want %q", got, "custom content")
	}
}

func TestSignalFilePath(t *testing.T) {
	got := SignalFilePath("/home/testuser")
	want := "/home/testuser/.local/share/omarchy-sync/update-signal"
	if got != want {
		t.Errorf("SignalFilePath = %q, want %q", got, want)
	}
}

func TestCheckAndReapply_LocalFileMissing_CreatesIt(t *testing.T) {
	homeDir, repoDir, h := setupHandler(t)

	repoRelPath := "home/.config/hypr/bindings.conf"
	writeFile(t, filepath.Join(repoDir, repoRelPath), "repo content")

	reapplied, err := h.CheckAndReapply([]string{repoRelPath})
	if err != nil {
		t.Fatalf("CheckAndReapply: %v", err)
	}

	if len(reapplied) != 1 {
		t.Fatalf("reapplied %d files, want 1", len(reapplied))
	}

	got, err := os.ReadFile(filepath.Join(homeDir, ".config/hypr/bindings.conf"))
	if err != nil {
		t.Fatalf("reading file: %v", err)
	}
	if string(got) != "repo content" {
		t.Errorf("content = %q, want %q", got, "repo content")
	}
}

func TestCheckAndReapply_RepoFileMissing_Skips(t *testing.T) {
	_, _, h := setupHandler(t)

	reapplied, err := h.CheckAndReapply([]string{"home/.config/nonexistent.conf"})
	if err != nil {
		t.Fatalf("CheckAndReapply: %v", err)
	}

	if len(reapplied) != 0 {
		t.Errorf("reapplied = %v, want empty", reapplied)
	}
}
