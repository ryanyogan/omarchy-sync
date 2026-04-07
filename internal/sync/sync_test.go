package sync

import (
	"fmt"
	"os"
	"path/filepath"
	gosync "sync"
	"testing"
)

func TestAtomicWrite(t *testing.T) {
	homeDir := t.TempDir()
	repoDir := t.TempDir()

	srcFile := filepath.Join(homeDir, ".config", "hypr", "bindings.conf")
	os.MkdirAll(filepath.Dir(srcFile), 0755)
	os.WriteFile(srcFile, []byte("original content"), 0644)

	s := NewSyncer(homeDir, repoDir, 1<<20)

	staged, err := s.StageFile(srcFile)
	if err != nil {
		t.Fatalf("StageFile: %v", err)
	}
	if !staged {
		t.Fatal("expected file to be staged")
	}

	repoRel, _ := s.RepoPathFor(srcFile)
	repoFile := filepath.Join(repoDir, repoRel)
	os.WriteFile(repoFile, []byte("modified content"), 0644)

	if err := s.ApplyFile(repoRel); err != nil {
		t.Fatalf("ApplyFile: %v", err)
	}

	got, err := os.ReadFile(srcFile)
	if err != nil {
		t.Fatalf("reading applied file: %v", err)
	}
	if string(got) != "modified content" {
		t.Errorf("content = %q, want %q", got, "modified content")
	}

	tmpPath := srcFile + tmpSuffix
	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Error("tmp file should not exist after apply")
	}

	info, _ := os.Stat(srcFile)
	if info.Mode().Perm() != 0644 {
		t.Errorf("perm = %o, want 0644", info.Mode().Perm())
	}
}

func TestSymlinkSkipped(t *testing.T) {
	homeDir := t.TempDir()
	repoDir := t.TempDir()

	themeDir := filepath.Join(homeDir, ".config", "omarchy", "current", "theme", "mako")
	os.MkdirAll(themeDir, 0755)
	themeFile := filepath.Join(themeDir, "config")
	os.WriteFile(themeFile, []byte("theme config"), 0644)

	linkDir := filepath.Join(homeDir, ".config", "mako")
	os.MkdirAll(linkDir, 0755)
	linkPath := filepath.Join(linkDir, "config")
	os.Symlink(themeFile, linkPath)

	s := NewSyncer(homeDir, repoDir, 1<<20)

	staged, err := s.StageFile(linkPath)
	if err != nil {
		t.Fatalf("StageFile: %v", err)
	}
	if staged {
		t.Error("symlink to theme dir should not be staged")
	}
}

func TestOversizeRejected(t *testing.T) {
	homeDir := t.TempDir()
	repoDir := t.TempDir()

	bigFile := filepath.Join(homeDir, "bigfile")
	data := make([]byte, 2*1024*1024) // 2MB
	os.WriteFile(bigFile, data, 0644)

	s := NewSyncer(homeDir, repoDir, 1*1024*1024) // 1MB limit

	staged, err := s.StageFile(bigFile)
	if err != nil {
		t.Fatalf("StageFile: %v", err)
	}
	if staged {
		t.Error("oversize file should not be staged")
	}
}

func TestHashTrackerLoopSuppression(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "test.conf")
	os.WriteFile(f, []byte("hello"), 0644)

	ht := NewHashTracker()
	if err := ht.SetFromFile(f); err != nil {
		t.Fatalf("SetFromFile: %v", err)
	}

	if !ht.Matches(f) {
		t.Error("expected Matches=true for unchanged file")
	}

	os.WriteFile(f, []byte("changed"), 0644)

	if ht.Matches(f) {
		t.Error("expected Matches=false after file modification")
	}
}

func TestRepoPathMapping(t *testing.T) {
	s := NewSyncer("/home/ryan", "/tmp/repo", 1<<20)

	repoRel, err := s.RepoPathFor("/home/ryan/.config/hypr/bindings.conf")
	if err != nil {
		t.Fatalf("RepoPathFor: %v", err)
	}
	want := "home/.config/hypr/bindings.conf"
	if repoRel != want {
		t.Errorf("RepoPathFor = %q, want %q", repoRel, want)
	}

	homePath, err := s.HomePathFor(repoRel)
	if err != nil {
		t.Fatalf("HomePathFor: %v", err)
	}
	wantHome := "/home/ryan/.config/hypr/bindings.conf"
	if homePath != wantHome {
		t.Errorf("HomePathFor = %q, want %q", homePath, wantHome)
	}
}

func TestMissingParentDirsCreated(t *testing.T) {
	homeDir := t.TempDir()
	repoDir := t.TempDir()

	repoRelPath := "home/.config/deep/nested/dir/file.conf"
	repoFullPath := filepath.Join(repoDir, repoRelPath)
	os.MkdirAll(filepath.Dir(repoFullPath), 0755)
	os.WriteFile(repoFullPath, []byte("nested content"), 0644)

	s := NewSyncer(homeDir, repoDir, 1<<20)

	if err := s.ApplyFile(repoRelPath); err != nil {
		t.Fatalf("ApplyFile: %v", err)
	}

	destPath := filepath.Join(homeDir, ".config", "deep", "nested", "dir", "file.conf")
	got, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatalf("reading applied file: %v", err)
	}
	if string(got) != "nested content" {
		t.Errorf("content = %q, want %q", got, "nested content")
	}
}

func TestTempFileSkipped(t *testing.T) {
	homeDir := t.TempDir()
	repoDir := t.TempDir()

	for _, name := range []string{"file.swp", "file.swo", "file~", "file.tmp", ".git", ".DS_Store"} {
		f := filepath.Join(homeDir, name)
		os.WriteFile(f, []byte("temp"), 0644)

		s := NewSyncer(homeDir, repoDir, 1<<20)
		staged, err := s.StageFile(f)
		if err != nil {
			t.Fatalf("StageFile(%s): %v", name, err)
		}
		if staged {
			t.Errorf("temp file %s should not be staged", name)
		}
	}
}

func TestMissingFileSkipped(t *testing.T) {
	homeDir := t.TempDir()
	repoDir := t.TempDir()

	s := NewSyncer(homeDir, repoDir, 1<<20)
	staged, err := s.StageFile(filepath.Join(homeDir, "nonexistent"))
	if err != nil {
		t.Fatalf("StageFile: %v", err)
	}
	if staged {
		t.Error("nonexistent file should not be staged")
	}
}

func TestStageAll(t *testing.T) {
	homeDir := t.TempDir()
	repoDir := t.TempDir()

	f1 := filepath.Join(homeDir, "a.conf")
	f2 := filepath.Join(homeDir, "b.conf")
	f3 := filepath.Join(homeDir, "c.swp")
	os.WriteFile(f1, []byte("a"), 0644)
	os.WriteFile(f2, []byte("b"), 0644)
	os.WriteFile(f3, []byte("c"), 0644)

	s := NewSyncer(homeDir, repoDir, 1<<20)
	staged, err := s.StageAll([]string{f1, f2, f3})
	if err != nil {
		t.Fatalf("StageAll: %v", err)
	}
	if len(staged) != 2 {
		t.Errorf("staged %d files, want 2", len(staged))
	}
}

func TestApplyPreservesExistingPermissions(t *testing.T) {
	homeDir := t.TempDir()
	repoDir := t.TempDir()

	destFile := filepath.Join(homeDir, "script.sh")
	os.WriteFile(destFile, []byte("old"), 0755)

	repoRelPath := "home/script.sh"
	repoFullPath := filepath.Join(repoDir, repoRelPath)
	os.MkdirAll(filepath.Dir(repoFullPath), 0755)
	os.WriteFile(repoFullPath, []byte("new"), 0644)

	s := NewSyncer(homeDir, repoDir, 1<<20)
	if err := s.ApplyFile(repoRelPath); err != nil {
		t.Fatalf("ApplyFile: %v", err)
	}

	info, _ := os.Stat(destFile)
	if info.Mode().Perm() != 0755 {
		t.Errorf("perm = %o, want 0755 (preserved from existing)", info.Mode().Perm())
	}

	got, _ := os.ReadFile(destFile)
	if string(got) != "new" {
		t.Errorf("content = %q, want %q", got, "new")
	}
}

func TestApplyUpdatesHashTracker(t *testing.T) {
	homeDir := t.TempDir()
	repoDir := t.TempDir()

	repoRelPath := "home/tracked.conf"
	repoFullPath := filepath.Join(repoDir, repoRelPath)
	os.MkdirAll(filepath.Dir(repoFullPath), 0755)
	os.WriteFile(repoFullPath, []byte("daemon wrote this"), 0644)

	s := NewSyncer(homeDir, repoDir, 1<<20)
	if err := s.ApplyFile(repoRelPath); err != nil {
		t.Fatalf("ApplyFile: %v", err)
	}

	destPath := filepath.Join(homeDir, "tracked.conf")
	if !s.HashTracker.Matches(destPath) {
		t.Error("HashTracker should match file written by ApplyFile")
	}
}

func TestHashTrackerEvictionAtMax(t *testing.T) {
	ht := NewHashTracker()
	dir := t.TempDir()

	for i := 0; i < 10001; i++ {
		p := filepath.Join(dir, fmt.Sprintf("file-%d.conf", i))
		os.WriteFile(p, []byte(fmt.Sprintf("content-%d", i)), 0644)
		if err := ht.SetFromFile(p); err != nil {
			t.Fatalf("SetFromFile(%d): %v", i, err)
		}
	}

	evicted := 0
	for i := 0; i < 10001; i++ {
		p := filepath.Join(dir, fmt.Sprintf("file-%d.conf", i))
		if !ht.Matches(p) {
			evicted++
		}
	}

	if evicted == 0 {
		t.Error("expected at least one entry to be evicted after exceeding maxEntries")
	}
	if evicted > 10 {
		t.Errorf("expected ~1 eviction, got %d (too many evictions)", evicted)
	}
}

func TestHashTrackerDelete(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "deleteme.conf")
	os.WriteFile(f, []byte("data"), 0644)

	ht := NewHashTracker()
	if err := ht.SetFromFile(f); err != nil {
		t.Fatalf("SetFromFile: %v", err)
	}

	if !ht.Matches(f) {
		t.Fatal("expected Matches=true after Set")
	}

	ht.Delete(f)

	if ht.Matches(f) {
		t.Error("expected Matches=false after Delete")
	}
}

func TestHashTrackerConcurrentAccess(t *testing.T) {
	ht := NewHashTracker()
	dir := t.TempDir()

	const goroutines = 50
	const opsPerGoroutine = 100

	for i := 0; i < goroutines; i++ {
		p := filepath.Join(dir, fmt.Sprintf("concurrent-%d.conf", i))
		os.WriteFile(p, []byte(fmt.Sprintf("data-%d", i)), 0644)
	}

	var wg gosync.WaitGroup

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			p := filepath.Join(dir, fmt.Sprintf("concurrent-%d.conf", id))
			for j := 0; j < opsPerGoroutine; j++ {
				ht.Set(p, fmt.Sprintf("hash-%d-%d", id, j))
				ht.Matches(p)
			}
		}(i)
	}

	wg.Wait()
}
