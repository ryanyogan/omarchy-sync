package merge

import (
	"errors"
	"strings"
	"time"

	"github.com/basecamp/omarchy-sync/internal/gitops"
)

func conflictedFilesFromError(err error) []string {
	var conflictErr *gitops.ErrMergeConflict
	if errors.As(err, &conflictErr) {
		return conflictErr.ConflictedFiles
	}
	return nil
}

type MergeResult struct {
	Success      bool
	FastForward  bool
	ChangedFiles []string
	Conflicts    *ConflictResult
}

type ConflictResult struct {
	BranchName      string
	ConflictedFiles []string
	CreatedAt       time.Time
}

type Merger struct {
	git *gitops.Git
}

func New(repoPath string) *Merger {
	return &Merger{git: gitops.New(repoPath)}
}

func (m *Merger) Pull() (*MergeResult, error) {
	if err := m.git.Fetch(); err != nil {
		return nil, err
	}

	ahead, behind, err := m.Diverged()
	if err != nil {
		return nil, err
	}

	if behind == 0 {
		return &MergeResult{Success: true, FastForward: ahead == 0}, nil
	}

	headBefore, err := m.git.HeadHash()
	if err != nil {
		return nil, err
	}

	isFastForward := ahead == 0

	_, mergeErr := m.git.Merge("origin/main")
	if mergeErr != nil {
		files := conflictedFilesFromError(mergeErr)
		if len(files) == 0 {
			raw, _ := m.git.StatusRaw()
			files = ExtractConflictedFiles(raw)
		}
		if len(files) > 0 {
			cr, err := HandleConflict(m.git, files)
			if err != nil {
				return nil, err
			}
			return &MergeResult{Success: true, Conflicts: cr}, nil
		}
		return nil, mergeErr
	}

	changed, _ := m.git.DiffNameOnly(headBefore, "HEAD")

	return &MergeResult{
		Success:      true,
		FastForward:  isFastForward,
		ChangedFiles: changed,
	}, nil
}

func (m *Merger) Diverged() (ahead, behind int, err error) {
	ahead, err = m.git.RevListCount("origin/main..HEAD")
	if err != nil {
		return 0, 0, err
	}
	behind, err = m.git.RevListCount("HEAD..origin/main")
	if err != nil {
		return 0, 0, err
	}
	return ahead, behind, nil
}

func (m *Merger) ListConflictBranches() ([]string, error) {
	branches, err := m.git.BranchList()
	if err != nil {
		return nil, err
	}
	var conflicts []string
	for _, b := range branches {
		if strings.HasPrefix(b, "conflicts/") {
			conflicts = append(conflicts, b)
		}
	}
	return conflicts, nil
}

func (m *Merger) PruneConflictBranches(maxAge time.Duration) ([]string, error) {
	branches, err := m.ListConflictBranches()
	if err != nil {
		return nil, err
	}

	var pruned []string
	now := time.Now()

	for _, branch := range branches {
		parts := strings.SplitN(branch, "/", 2)
		if len(parts) != 2 {
			continue
		}
		timestamp := parts[1]

		branchTime, err := time.Parse("20060102-150405", timestamp)
		if err != nil {
			continue
		}

		if now.Sub(branchTime) > maxAge {
			if err := m.git.BranchDelete(branch); err == nil {
				pruned = append(pruned, branch)
			}
		}
	}

	return pruned, nil
}
