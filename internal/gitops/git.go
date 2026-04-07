package gitops

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const defaultTimeout = 30 * time.Second

// StatusEntry represents a single entry from git status --porcelain.
type StatusEntry struct {
	Status string // "M", "A", "D", "??" etc.
	Path   string
}

// LogEntry represents a single commit from git log.
type LogEntry struct {
	Hash    string
	Message string
	Date    time.Time
}

// Git wraps git CLI operations for a repository at a given path.
type Git struct {
	RepoPath string
	Timeout  time.Duration
	env      []string // extra env vars for commands (e.g. GIT_ASKPASS)
}

// New creates a Git wrapper for the given repo path.
func New(repoPath string) *Git {
	return &Git{
		RepoPath: repoPath,
		Timeout:  defaultTimeout,
	}
}

func (g *Git) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.RepoPath
	if len(g.env) > 0 {
		cmd.Env = append(cmd.Environ(), g.env...)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", g.classifyError("git "+strings.Join(args, " "), stderr.String(), err)
	}
	return stdout.String(), nil
}

func (g *Git) runWithTimeout(timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = g.RepoPath
	cmd.WaitDelay = time.Second
	if len(g.env) > 0 {
		cmd.Env = append(cmd.Environ(), g.env...)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		op := args[0]
		return "", &ErrTimeout{Operation: op, Duration: timeout}
	}
	if err != nil {
		return "", g.classifyError("git "+strings.Join(args, " "), stderr.String(), err)
	}
	return stdout.String(), nil
}

func (g *Git) classifyError(cmd, stderr string, original error) error {
	lower := strings.ToLower(stderr)

	if strings.Contains(lower, "non-fast-forward") || strings.Contains(lower, "fetch first") {
		return &ErrNotFastForward{Message: strings.TrimSpace(stderr)}
	}
	if strings.Contains(lower, "authentication failed") ||
		strings.Contains(lower, "could not read username") ||
		strings.Contains(lower, "invalid credentials") {
		return &ErrAuthFailed{Message: strings.TrimSpace(stderr)}
	}
	if strings.Contains(lower, "conflict") && strings.Contains(lower, "merge") {
		files := parseConflictFiles(stderr)
		return &ErrMergeConflict{ConflictedFiles: files}
	}

	return fmt.Errorf("%s: %s\n%s", cmd, original, strings.TrimSpace(stderr))
}

func parseConflictFiles(stderr string) []string {
	var files []string
	for _, line := range strings.Split(stderr, "\n") {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "conflict") && strings.Contains(lower, "merge conflict in") {
			parts := strings.SplitN(line, "Merge conflict in ", 2)
			if len(parts) == 2 {
				files = append(files, strings.TrimSpace(parts[1]))
			}
		}
	}
	return files
}

// Init initializes a new git repo at RepoPath.
func (g *Git) Init() error {
	_, err := g.run("init", "--initial-branch=main")
	return err
}

// InitBare initializes a bare git repo (for tests).
func (g *Git) InitBare() error {
	_, err := g.run("init", "--bare", "--initial-branch=main")
	return err
}

// Clone clones a remote URL into RepoPath.
func (g *Git) Clone(url string) error {
	ctx, cancel := context.WithTimeout(context.Background(), g.Timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "git", "clone", url, g.RepoPath)
	cmd.WaitDelay = time.Second
	if len(g.env) > 0 {
		cmd.Env = append(cmd.Environ(), g.env...)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return &ErrTimeout{Operation: "clone", Duration: g.Timeout}
	}
	if err != nil {
		return g.classifyError("git clone", stderr.String(), err)
	}
	return nil
}

// Add stages files (pass "." to add all).
func (g *Git) Add(files ...string) error {
	args := append([]string{"add"}, files...)
	_, err := g.run(args...)
	return err
}

// Commit creates a commit with the given message and returns the commit hash.
func (g *Git) Commit(message string) (string, error) {
	_, err := g.run("commit", "-m", message)
	if err != nil {
		return "", err
	}
	return g.HeadHash()
}

// Push pushes to origin main with timeout.
func (g *Git) Push() error {
	_, err := g.runWithTimeout(g.Timeout, "push", "origin", "main")
	return err
}

// Fetch fetches from origin without merging.
func (g *Git) Fetch() error {
	_, err := g.runWithTimeout(g.Timeout, "fetch", "origin")
	return err
}

// Pull fetches and merges (fast-forward only).
func (g *Git) Pull() error {
	_, err := g.runWithTimeout(g.Timeout, "pull", "--ff-only", "origin", "main")
	return err
}

// Status returns parsed git status --porcelain output.
func (g *Git) Status() ([]StatusEntry, error) {
	out, err := g.run("status", "--porcelain")
	if err != nil {
		return nil, err
	}
	return parseStatus(out), nil
}

func parseStatus(raw string) []StatusEntry {
	var entries []StatusEntry
	for _, line := range strings.Split(raw, "\n") {
		if len(line) < 4 {
			continue
		}
		status := strings.TrimSpace(line[:2])
		path := strings.TrimSpace(line[3:])
		entries = append(entries, StatusEntry{Status: status, Path: path})
	}
	return entries
}

// HasChanges returns true if there are uncommitted changes.
func (g *Git) HasChanges() bool {
	entries, err := g.Status()
	if err != nil {
		return false
	}
	return len(entries) > 0
}

// Diff returns the diff (pass --cached for staged).
func (g *Git) Diff(args ...string) (string, error) {
	cmdArgs := append([]string{"diff"}, args...)
	return g.run(cmdArgs...)
}

// Log returns last n commit entries.
func (g *Git) Log(n int) ([]LogEntry, error) {
	out, err := g.run("log", fmt.Sprintf("-%d", n), "--format=%H\x1f%s\x1f%aI")
	if err != nil {
		return nil, err
	}
	return parseLog(out)
}

func parseLog(raw string) ([]LogEntry, error) {
	var entries []LogEntry
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\x1f", 3)
		if len(parts) < 3 {
			continue
		}
		t, err := time.Parse(time.RFC3339, parts[2])
		if err != nil {
			return nil, fmt.Errorf("parsing date %q: %w", parts[2], err)
		}
		entries = append(entries, LogEntry{
			Hash:    parts[0],
			Message: parts[1],
			Date:    t,
		})
	}
	return entries, nil
}

// RemoteAdd adds a remote named "origin".
func (g *Git) RemoteAdd(url string) error {
	_, err := g.run("remote", "add", "origin", url)
	return err
}

// RemoteGetURL returns the URL of origin.
func (g *Git) RemoteGetURL() (string, error) {
	out, err := g.run("remote", "get-url", "origin")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// BranchCreate creates and checks out a new branch.
func (g *Git) BranchCreate(name string) error {
	_, err := g.run("checkout", "-b", name)
	return err
}

// BranchList returns list of branch names.
func (g *Git) BranchList() ([]string, error) {
	out, err := g.run("branch", "--list", "--format=%(refname:short)")
	if err != nil {
		return nil, err
	}
	var branches []string
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if name != "" {
			branches = append(branches, name)
		}
	}
	return branches, nil
}

// BranchExists returns true if the branch exists.
func (g *Git) BranchExists(name string) bool {
	_, err := g.run("rev-parse", "--verify", name)
	return err == nil
}

// BranchDelete deletes a branch.
func (g *Git) BranchDelete(name string) error {
	_, err := g.run("branch", "-D", name)
	return err
}

// Checkout switches to the given branch.
func (g *Git) Checkout(branch string) error {
	_, err := g.run("checkout", branch)
	return err
}

// ConfigSet sets a git config value for this repo.
func (g *Git) ConfigSet(key, value string) error {
	_, err := g.run("config", key, value)
	return err
}

// RevListCount returns the count of commits in range (e.g. "HEAD..origin/main").
func (g *Git) RevListCount(rangeSpec string) (int, error) {
	out, err := g.run("rev-list", "--count", rangeSpec)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(out))
}

// IsRepo returns true if the path is a git repository.
func (g *Git) IsRepo() bool {
	_, err := g.run("rev-parse", "--git-dir")
	return err == nil
}

// HeadHash returns the current HEAD commit hash.
func (g *Git) HeadHash() (string, error) {
	out, err := g.run("rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// Merge attempts to merge the given ref into the current branch.
// Returns the merge output (useful for parsing changed files).
func (g *Git) Merge(ref string) (string, error) {
	return g.run("merge", ref)
}

// MergeOurs merges with -X ours strategy (take our version for conflicts).
func (g *Git) MergeOurs(ref string) (string, error) {
	return g.run("merge", "-X", "ours", ref)
}

// MergeAbort aborts an in-progress merge.
func (g *Git) MergeAbort() error {
	_, err := g.run("merge", "--abort")
	return err
}

// ResetHard resets the working tree and index to the given ref.
func (g *Git) ResetHard(ref string) error {
	_, err := g.run("reset", "--hard", ref)
	return err
}

// DiffNameOnly returns the list of files changed between two refs.
func (g *Git) DiffNameOnly(from, to string) ([]string, error) {
	out, err := g.run("diff", "--name-only", from, to)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if name != "" {
			files = append(files, name)
		}
	}
	return files, nil
}

// StatusRaw returns the raw output of git status --porcelain.
func (g *Git) StatusRaw() (string, error) {
	return g.run("status", "--porcelain")
}

// RmCached removes a file from the index without deleting it from the working tree.
func (g *Git) RmCached(path string) (string, error) {
	return g.run("rm", "--cached", path)
}

// ResetHead resets the index to HEAD (unstages all).
func (g *Git) ResetHead() error {
	_, err := g.run("reset", "HEAD")
	return err
}

// RevParse returns the commit hash for the given ref.
func (g *Git) RevParse(ref string) (string, error) {
	out, err := g.run("rev-parse", ref)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}
