package watcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	syncp "github.com/basecamp/omarchy-sync/internal/sync"
)

const testDebounceMs = 200

func startTestWatcher(t *testing.T, dir string, ht *syncp.HashTracker) *Watcher {
	t.Helper()
	w, err := New([]string{dir}, ht, testDebounceMs)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.Stop() })
	return w
}

func waitBatch(t *testing.T, w *Watcher, timeout time.Duration) *ChangeBatch {
	t.Helper()
	select {
	case b, ok := <-w.Events():
		if !ok {
			t.Fatal("events channel closed unexpectedly")
		}
		return &b
	case <-time.After(timeout):
		return nil
	}
}

func TestDebounceCollapsesTwoRapidWrites(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.txt")
	os.WriteFile(file, []byte("initial"), 0644)

	w := startTestWatcher(t, dir, nil)

	time.Sleep(50 * time.Millisecond)

	os.WriteFile(file, []byte("write1"), 0644)
	time.Sleep(50 * time.Millisecond)
	os.WriteFile(file, []byte("write2"), 0644)

	batch := waitBatch(t, w, 2*time.Second)
	if batch == nil {
		t.Fatal("expected a batch but got none")
	}

	found := false
	for _, p := range batch.Paths {
		if p == file {
			found = true
		}
	}
	if !found {
		t.Errorf("expected batch to contain %s, got %v", file, batch.Paths)
	}

	extra := waitBatch(t, w, 500*time.Millisecond)
	if extra != nil {
		hasFile := false
		for _, p := range extra.Paths {
			if p == file {
				hasFile = true
			}
		}
		if hasFile {
			t.Error("expected no second batch for the same file")
		}
	}
}

func TestEditorAtomicSave(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "config.conf")
	os.WriteFile(file, []byte("old content"), 0644)

	w := startTestWatcher(t, dir, nil)

	time.Sleep(50 * time.Millisecond)

	tmpFile := filepath.Join(dir, "config.conf.tmp4321")
	os.WriteFile(tmpFile, []byte("new content"), 0644)
	os.Rename(tmpFile, file)

	batch := waitBatch(t, w, 2*time.Second)
	if batch == nil {
		t.Fatal("expected a batch but got none")
	}

	foundConfig := false
	foundTmp := false
	for _, p := range batch.Paths {
		if p == file {
			foundConfig = true
		}
		if p == tmpFile {
			foundTmp = true
		}
	}
	if !foundConfig {
		t.Errorf("expected batch to contain config.conf, got %v", batch.Paths)
	}
	if foundTmp {
		t.Error("batch should not contain .tmp file")
	}
}

func TestLoopSuppression(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "synced.txt")
	content := []byte("daemon wrote this")
	os.WriteFile(file, content, 0644)

	ht := syncp.NewHashTracker()
	ht.SetFromFile(file)

	w := startTestWatcher(t, dir, ht)

	time.Sleep(50 * time.Millisecond)

	os.WriteFile(file, content, 0644)

	batch := waitBatch(t, w, 500*time.Millisecond)
	if batch != nil {
		for _, p := range batch.Paths {
			if p == file {
				t.Error("expected loop suppression to filter daemon's own write")
			}
		}
	}
}

func TestTempFileIgnored(t *testing.T) {
	dir := t.TempDir()

	w := startTestWatcher(t, dir, nil)

	time.Sleep(50 * time.Millisecond)

	swpFile := filepath.Join(dir, "config.conf.swp")
	os.WriteFile(swpFile, []byte("swap data"), 0644)

	batch := waitBatch(t, w, 500*time.Millisecond)
	if batch != nil {
		for _, p := range batch.Paths {
			if p == swpFile {
				t.Error("expected .swp file to be ignored")
			}
		}
	}
}

func TestNewDirectoryWatched(t *testing.T) {
	dir := t.TempDir()

	w := startTestWatcher(t, dir, nil)

	time.Sleep(50 * time.Millisecond)

	subDir := filepath.Join(dir, "subdir")
	os.Mkdir(subDir, 0755)

	time.Sleep(100 * time.Millisecond)

	newFile := filepath.Join(subDir, "newfile.txt")
	os.WriteFile(newFile, []byte("hello"), 0644)

	batch := waitBatch(t, w, 2*time.Second)
	if batch == nil {
		t.Fatal("expected a batch for file in new subdirectory")
	}

	found := false
	for _, p := range batch.Paths {
		if p == newFile {
			found = true
		}
	}
	if !found {
		t.Errorf("expected batch to contain %s, got %v", newFile, batch.Paths)
	}
}

func TestShouldIgnorePatterns(t *testing.T) {
	cases := []struct {
		path   string
		ignore bool
	}{
		{"/home/user/.config/test.swp", true},
		{"/home/user/.config/test.swo", true},
		{"/home/user/.config/test~", true},
		{"/home/user/.config/test.tmp", true},
		{"/home/user/.config/test.bak.20240101", true},
		{"/home/user/.config/.git/config", true},
		{"/home/user/.config/test.omarchy-sync.tmp", true},
		{"/home/user/.config/.#lockfile", true},
		{"/home/user/.config/.DS_Store", true},
		{"/home/user/.config/real-file.conf", false},
		{"/home/user/.config/subdir/file.toml", false},
	}
	for _, tc := range cases {
		got := ShouldIgnore(tc.path)
		if got != tc.ignore {
			t.Errorf("ShouldIgnore(%q) = %v, want %v", tc.path, got, tc.ignore)
		}
	}
}

func TestShouldIgnoreComprehensive(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		expect bool
	}{
		// .git path variations
		{"GitInPathMiddle", "/home/user/.git/config", true},
		{"GitAtEnd", "/home/user/repo/.git", true},
		{"GitInDirName_NotDotGit", "/home/user/my-git-project/file.txt", false},
		{"DotGitInFileName", "/home/user/.gitignore", false},
		{"DotGitAsFolderOnly", "/home/user/.github/workflows/ci.yml", false},
		{"DeepNestedGit", "/a/b/c/d/.git/objects/pack/data", true},

		// Temp/editor file patterns
		{"SwpFile", "/home/user/.config/file.swp", true},
		{"SwoFile", "/home/user/.config/file.swo", true},
		{"TildeBackup", "/home/user/.config/file~", true},
		{"DSStore", "/home/user/.DS_Store", true},
		{"OmarchySyncTmp", "/home/user/.config/test.omarchy-sync.tmp", true},
		{"EmacsTempFile", "/home/user/.#lockfile", true},
		{"BakFile", "/home/user/config.bak.2024", true},

		// Legitimate files that must NOT be ignored
		{"NormalConfigFile", "/home/user/.config/hypr/bindings.conf", false},
		{"NormalDotfile", "/home/user/.bashrc", false},

		// Edge: empty path
		{"EmptyPath", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ShouldIgnore(tt.path)
			if got != tt.expect {
				t.Errorf("ShouldIgnore(%q) = %v, want %v", tt.path, got, tt.expect)
			}
		})
	}
}

func TestIsDir_NonExistent(t *testing.T) {
	if IsDir("/nonexistent/path/that/does/not/exist") {
		t.Error("IsDir should return false for non-existent path")
	}
}

func TestIsDir_RegularFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "regular.txt")
	os.WriteFile(f, []byte("data"), 0644)
	if IsDir(f) {
		t.Error("IsDir should return false for a regular file")
	}
}

func TestIsDir_Directory(t *testing.T) {
	d := t.TempDir()
	if !IsDir(d) {
		t.Error("IsDir should return true for a directory")
	}
}

func TestWatcher_StopIdempotent(t *testing.T) {
	dir := t.TempDir()
	w, err := New([]string{dir}, nil, testDebounceMs)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Start(); err != nil {
		t.Fatal(err)
	}

	w.Stop()

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("second Stop() panicked: %v", r)
		}
	}()
	w.Stop()
}

func TestWatcher_EmptyPaths(t *testing.T) {
	w, err := New([]string{}, nil, testDebounceMs)
	if err != nil {
		t.Fatalf("New with empty paths should succeed, got: %v", err)
	}
	if err := w.Start(); err != nil {
		t.Fatalf("Start with empty paths should succeed, got: %v", err)
	}
	w.Stop()
}
