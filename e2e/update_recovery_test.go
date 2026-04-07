package e2e_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/basecamp/omarchy-sync/internal/update"
)

func TestUpdateRecovery(t *testing.T) {
	env := SetupTestEnv(t)

	// Given: Machine-A has synced bindings.conf with "custom content"
	customContent := "# my custom keybinds\nbind=SUPER,Return,exec,alacritty\n"
	writeFileAt(t, env.MachineA.HomeDir, ".config/hypr/bindings.conf", customContent)
	stageAndCommit(t, env.MachineA, ".config/hypr/bindings.conf", "custom bindings")
	if err := env.MachineA.Git.Push(); err != nil {
		t.Fatalf("push: %v", err)
	}

	// Given: the repo has the custom content
	repoContent := readFileAt(t, env.MachineA.RepoDir, "home/.config/hypr/bindings.conf")
	if repoContent != customContent {
		t.Fatalf("repo should have custom content, got %q", repoContent)
	}

	// When: omarchy-update overwrites bindings.conf with default content
	defaultContent := "# default hyprland bindings\nbind=SUPER,Return,exec,kitty\n"
	writeFileAt(t, env.MachineA.HomeDir, ".config/hypr/bindings.conf", defaultContent)

	// Verify the local file was actually overwritten
	localContent := readFileAt(t, env.MachineA.HomeDir, ".config/hypr/bindings.conf")
	if localContent != defaultContent {
		t.Fatalf("local should have default content after simulated update, got %q", localContent)
	}

	// When: CheckAndReapply is called with the repo paths
	repoPaths := []string{"home/.config/hypr/bindings.conf"}
	reapplied, err := env.MachineA.Update.CheckAndReapply(repoPaths)
	if err != nil {
		t.Fatalf("CheckAndReapply: %v", err)
	}

	// Then: bindings.conf was re-applied
	if len(reapplied) != 1 {
		t.Fatalf("expected 1 reapplied file, got %d: %v", len(reapplied), reapplied)
	}
	if reapplied[0] != "home/.config/hypr/bindings.conf" {
		t.Errorf("expected reapplied path 'home/.config/hypr/bindings.conf', got %q", reapplied[0])
	}

	// Then: local file has custom content again
	restored := readFileAt(t, env.MachineA.HomeDir, ".config/hypr/bindings.conf")
	if restored != customContent {
		t.Errorf("expected restored content %q, got %q", customContent, restored)
	}

	// Then: the reset was NOT pushed to remote (default content not in remote)
	// Pull on Machine-B to verify remote still has custom content
	env.MachineB.Git.Fetch()
	remoteBranch := filepath.Join(env.MachineB.RepoDir, "home/.config/hypr/bindings.conf")
	// Machine-B needs to pull to get the latest
	pullAndApply(t, env.MachineB)
	remoteContent, err := os.ReadFile(remoteBranch)
	if err != nil {
		t.Fatalf("read remote bindings.conf: %v", err)
	}
	if string(remoteContent) != customContent {
		t.Errorf("remote should still have custom content, got %q", string(remoteContent))
	}
}

func TestUpdateRecoveryNoChangeWhenMatching(t *testing.T) {
	env := SetupTestEnv(t)

	// Given: local file matches repo (no update happened)
	repoPaths := []string{"home/.config/hypr/bindings.conf"}

	reapplied, err := env.MachineA.Update.CheckAndReapply(repoPaths)
	if err != nil {
		t.Fatalf("CheckAndReapply: %v", err)
	}

	// Then: nothing was reapplied
	if len(reapplied) != 0 {
		t.Errorf("expected 0 reapplied files, got %d: %v", len(reapplied), reapplied)
	}
}

func TestUpdateRecoveryMultipleFiles(t *testing.T) {
	env := SetupTestEnv(t)

	// Given: Machine-A has custom content for multiple files
	customBindings := "# custom bindings v2\n"
	customCSS := ".bar { color: green; }\n"
	writeFileAt(t, env.MachineA.HomeDir, ".config/hypr/bindings.conf", customBindings)
	writeFileAt(t, env.MachineA.HomeDir, ".config/waybar/style.css", customCSS)

	stageAndCommit(t, env.MachineA, ".config/hypr/bindings.conf", "custom bindings v2")
	writeFileAt(t, env.MachineA.HomeDir, ".config/waybar/style.css", customCSS)
	absCSS := filepath.Join(env.MachineA.HomeDir, ".config/waybar/style.css")
	staged, err := env.MachineA.Syncer.StageFile(absCSS)
	if err != nil {
		t.Fatalf("stage css: %v", err)
	}
	if !staged {
		t.Fatal("expected css to be staged")
	}
	env.MachineA.Git.Add(".")
	if _, err := env.MachineA.Git.Commit("custom waybar"); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if err := env.MachineA.Git.Push(); err != nil {
		t.Fatalf("push: %v", err)
	}

	// When: omarchy-update resets both files
	writeFileAt(t, env.MachineA.HomeDir, ".config/hypr/bindings.conf", "default bindings\n")
	writeFileAt(t, env.MachineA.HomeDir, ".config/waybar/style.css", "default css\n")

	repoPaths := []string{
		"home/.config/hypr/bindings.conf",
		"home/.config/waybar/style.css",
	}
	reapplied, err := env.MachineA.Update.CheckAndReapply(repoPaths)
	if err != nil {
		t.Fatalf("CheckAndReapply: %v", err)
	}

	// Then: both files were reapplied
	if len(reapplied) != 2 {
		t.Fatalf("expected 2 reapplied files, got %d: %v", len(reapplied), reapplied)
	}

	restoredBindings := readFileAt(t, env.MachineA.HomeDir, ".config/hypr/bindings.conf")
	if restoredBindings != customBindings {
		t.Errorf("bindings: got %q, want %q", restoredBindings, customBindings)
	}
	restoredCSS := readFileAt(t, env.MachineA.HomeDir, ".config/waybar/style.css")
	if restoredCSS != customCSS {
		t.Errorf("css: got %q, want %q", restoredCSS, customCSS)
	}
}

func TestSignalFilePath(t *testing.T) {
	got := update.SignalFilePath("/home/testuser")
	want := "/home/testuser/.local/share/omarchy-sync/update-signal"
	if got != want {
		t.Errorf("SignalFilePath: got %q, want %q", got, want)
	}
}
