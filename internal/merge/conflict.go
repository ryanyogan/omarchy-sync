package merge

import (
	"strings"
	"time"

	"github.com/basecamp/omarchy-sync/internal/gitops"
)

func HandleConflict(g *gitops.Git, conflictedFiles []string) (*ConflictResult, error) {
	now := time.Now()
	branchName := "conflicts/" + now.Format("2006-01-02T15-04-05")

	if err := g.BranchCreate(branchName); err != nil {
		return nil, err
	}

	if err := g.Add("."); err != nil {
		return nil, err
	}

	if _, err := g.Commit("conflict: preserve incoming changes"); err != nil {
		return nil, err
	}

	if err := g.Checkout("main"); err != nil {
		return nil, err
	}

	if err := g.MergeAbort(); err != nil {
		// merge --abort may fail if we already committed on the conflict branch;
		// fall back to reset --hard HEAD
		if resetErr := g.ResetHard("HEAD"); resetErr != nil {
			return nil, resetErr
		}
	}

	if _, err := g.MergeOurs("origin/main"); err != nil {
		return nil, err
	}

	return &ConflictResult{
		BranchName:      branchName,
		ConflictedFiles: conflictedFiles,
		CreatedAt:       now,
	}, nil
}

func ExtractConflictedFiles(statusOutput string) []string {
	var files []string
	for _, line := range strings.Split(statusOutput, "\n") {
		if len(line) < 4 {
			continue
		}
		code := line[:2]
		if code == "UU" || code == "AA" || code == "DD" {
			files = append(files, strings.TrimSpace(line[3:]))
		}
	}
	return files
}
