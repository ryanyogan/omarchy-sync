package gitops

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setupTestConfig(t *testing.T, g *Git) {
	t.Helper()
	if err := g.ConfigSet("user.name", "test"); err != nil {
		t.Fatalf("config user.name: %v", err)
	}
	if err := g.ConfigSet("user.email", "test@test.com"); err != nil {
		t.Fatalf("config user.email: %v", err)
	}
}

func createBareRemote(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	remote := New(dir)
	if err := remote.InitBare(); err != nil {
		t.Fatalf("init bare: %v", err)
	}
	return dir
}

func cloneFrom(t *testing.T, remoteURL string) *Git {
	t.Helper()
	dir := t.TempDir()
	g := New(dir)
	if err := g.Clone(remoteURL); err != nil {
		t.Fatalf("clone: %v", err)
	}
	setupTestConfig(t, g)
	return g
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func commitFile(t *testing.T, g *Git, name, content, msg string) string {
	t.Helper()
	writeFile(t, g.RepoPath, name, content)
	if err := g.Add(name); err != nil {
		t.Fatalf("add: %v", err)
	}
	hash, err := g.Commit(msg)
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	return hash
}

func TestGitLifecycle(t *testing.T) {
	remoteDir := createBareRemote(t)

	repoA := cloneFrom(t, remoteDir)

	commitFile(t, repoA, "hello.txt", "hello world", "initial commit")

	if err := repoA.Push(); err != nil {
		t.Fatalf("push: %v", err)
	}

	repoB := cloneFrom(t, remoteDir)

	content, err := os.ReadFile(filepath.Join(repoB.RepoPath, "hello.txt"))
	if err != nil {
		t.Fatalf("read cloned file: %v", err)
	}
	if string(content) != "hello world" {
		t.Fatalf("expected 'hello world', got %q", string(content))
	}
}

func TestPushRejectionNonFastForward(t *testing.T) {
	remoteDir := createBareRemote(t)

	repoA := cloneFrom(t, remoteDir)
	repoB := cloneFrom(t, remoteDir)

	commitFile(t, repoA, "file-a.txt", "from A", "commit from A")
	if err := repoA.Push(); err != nil {
		t.Fatalf("push A: %v", err)
	}

	commitFile(t, repoB, "file-b.txt", "from B", "commit from B")
	err := repoB.Push()
	if err == nil {
		t.Fatal("expected push B to fail, but it succeeded")
	}
	if !IsNotFastForward(err) {
		t.Fatalf("expected ErrNotFastForward, got: %T: %v", err, err)
	}
}

func TestTimeout(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			// Hold connection open, never respond — forces git to hang
			time.Sleep(time.Minute)
			conn.Close()
		}
	}()

	port := ln.Addr().(*net.TCPAddr).Port
	dir := t.TempDir()
	g := New(dir)
	g.Timeout = 500 * time.Millisecond

	cloneErr := g.Clone(fmt.Sprintf("http://127.0.0.1:%d/test.git", port))
	if cloneErr == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if !IsTimeout(cloneErr) {
		t.Fatalf("expected ErrTimeout, got: %T: %v", cloneErr, cloneErr)
	}
}

func TestStatusParsing(t *testing.T) {
	dir := t.TempDir()
	g := New(dir)
	if err := g.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	setupTestConfig(t, g)

	writeFile(t, dir, "tracked.txt", "tracked")
	if err := g.Add("tracked.txt"); err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, err := g.Commit("initial"); err != nil {
		t.Fatalf("commit: %v", err)
	}

	writeFile(t, dir, "tracked.txt", "modified")
	writeFile(t, dir, "untracked.txt", "new file")

	entries, err := g.Status()
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 status entries, got %d: %+v", len(entries), entries)
	}

	found := map[string]string{}
	for _, e := range entries {
		found[e.Path] = e.Status
	}

	if found["tracked.txt"] != "M" {
		t.Errorf("expected tracked.txt status 'M', got %q", found["tracked.txt"])
	}
	if found["untracked.txt"] != "??" {
		t.Errorf("expected untracked.txt status '??', got %q", found["untracked.txt"])
	}

	if !g.HasChanges() {
		t.Error("expected HasChanges() to return true")
	}
}

func TestRevListCount(t *testing.T) {
	remoteDir := createBareRemote(t)
	repo := cloneFrom(t, remoteDir)

	commitFile(t, repo, "file1.txt", "v1", "first commit")
	if err := repo.Push(); err != nil {
		t.Fatalf("push: %v", err)
	}

	commitFile(t, repo, "file2.txt", "v2", "second commit")
	if err := repo.Push(); err != nil {
		t.Fatalf("push: %v", err)
	}

	if err := repo.Fetch(); err != nil {
		t.Fatalf("fetch: %v", err)
	}

	count, err := repo.RevListCount("origin/main..HEAD")
	if err != nil {
		t.Fatalf("rev-list count: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 commits ahead, got %d", count)
	}

	commitFile(t, repo, "file3.txt", "v3", "third commit")

	count, err = repo.RevListCount("origin/main..HEAD")
	if err != nil {
		t.Fatalf("rev-list count: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 commit ahead, got %d", count)
	}
}

func TestInitAndIsRepo(t *testing.T) {
	dir := t.TempDir()
	g := New(dir)

	if g.IsRepo() {
		t.Error("expected IsRepo() false before init")
	}

	if err := g.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}

	if !g.IsRepo() {
		t.Error("expected IsRepo() true after init")
	}
}

func TestBranches(t *testing.T) {
	dir := t.TempDir()
	g := New(dir)
	if err := g.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	setupTestConfig(t, g)

	commitFile(t, g, "init.txt", "init", "initial")

	if err := g.BranchCreate("feature"); err != nil {
		t.Fatalf("branch create: %v", err)
	}

	if !g.BranchExists("feature") {
		t.Error("expected branch 'feature' to exist")
	}
	if g.BranchExists("nonexistent") {
		t.Error("expected branch 'nonexistent' to not exist")
	}

	branches, err := g.BranchList()
	if err != nil {
		t.Fatalf("branch list: %v", err)
	}
	if len(branches) != 2 {
		t.Fatalf("expected 2 branches, got %d: %v", len(branches), branches)
	}

	if err := g.Checkout("main"); err != nil {
		t.Fatalf("checkout main: %v", err)
	}
}

func TestLog(t *testing.T) {
	dir := t.TempDir()
	g := New(dir)
	if err := g.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	setupTestConfig(t, g)

	commitFile(t, g, "a.txt", "a", "first commit")
	commitFile(t, g, "b.txt", "b", "second commit")

	entries, err := g.Log(2)
	if err != nil {
		t.Fatalf("log: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 log entries, got %d", len(entries))
	}
	if entries[0].Message != "second commit" {
		t.Errorf("expected 'second commit', got %q", entries[0].Message)
	}
	if entries[1].Message != "first commit" {
		t.Errorf("expected 'first commit', got %q", entries[1].Message)
	}
	if entries[0].Hash == "" {
		t.Error("expected non-empty hash")
	}
	if entries[0].Date.IsZero() {
		t.Error("expected non-zero date")
	}
}

func TestRemoteAddAndGetURL(t *testing.T) {
	dir := t.TempDir()
	g := New(dir)
	if err := g.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}

	url := "https://github.com/test/repo.git"
	if err := g.RemoteAdd(url); err != nil {
		t.Fatalf("remote add: %v", err)
	}

	got, err := g.RemoteGetURL()
	if err != nil {
		t.Fatalf("remote get-url: %v", err)
	}
	if got != url {
		t.Fatalf("expected %q, got %q", url, got)
	}
}

func TestDiff(t *testing.T) {
	dir := t.TempDir()
	g := New(dir)
	if err := g.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	setupTestConfig(t, g)

	commitFile(t, g, "file.txt", "original", "initial")

	writeFile(t, dir, "file.txt", "modified")
	diff, err := g.Diff()
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	if diff == "" {
		t.Error("expected non-empty diff for modified file")
	}
}

func TestHeadHash(t *testing.T) {
	dir := t.TempDir()
	g := New(dir)
	if err := g.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	setupTestConfig(t, g)

	hash := commitFile(t, g, "file.txt", "content", "test commit")
	if len(hash) != 40 {
		t.Fatalf("expected 40-char hash, got %d chars: %q", len(hash), hash)
	}

	hash2, err := g.HeadHash()
	if err != nil {
		t.Fatalf("head hash: %v", err)
	}
	if hash != hash2 {
		t.Fatalf("commit returned %q but HeadHash returned %q", hash, hash2)
	}
}

func TestPullFastForward(t *testing.T) {
	remoteDir := createBareRemote(t)

	repoA := cloneFrom(t, remoteDir)
	repoB := cloneFrom(t, remoteDir)

	commitFile(t, repoA, "new.txt", "from A", "push from A")
	if err := repoA.Push(); err != nil {
		t.Fatalf("push: %v", err)
	}

	if err := repoB.Pull(); err != nil {
		t.Fatalf("pull: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(repoB.RepoPath, "new.txt"))
	if err != nil {
		t.Fatalf("read pulled file: %v", err)
	}
	if string(content) != "from A" {
		t.Fatalf("expected 'from A', got %q", string(content))
	}
}

func TestErrorTypes(t *testing.T) {
	t.Run("ErrNotFastForward", func(t *testing.T) {
		err := &ErrNotFastForward{Message: "test"}
		if !IsNotFastForward(err) {
			t.Error("IsNotFastForward should return true")
		}
		if IsAuthFailed(err) {
			t.Error("IsAuthFailed should return false")
		}
	})

	t.Run("ErrAuthFailed", func(t *testing.T) {
		err := &ErrAuthFailed{Message: "test"}
		if !IsAuthFailed(err) {
			t.Error("IsAuthFailed should return true")
		}
	})

	t.Run("ErrMergeConflict", func(t *testing.T) {
		err := &ErrMergeConflict{ConflictedFiles: []string{"a.txt", "b.txt"}}
		if !IsMergeConflict(err) {
			t.Error("IsMergeConflict should return true")
		}
		if err.Error() == "" {
			t.Error("expected non-empty error message")
		}
	})

	t.Run("ErrTimeout", func(t *testing.T) {
		err := &ErrTimeout{Operation: "push", Duration: 30 * time.Second}
		if !IsTimeout(err) {
			t.Error("IsTimeout should return true")
		}
	})
}
