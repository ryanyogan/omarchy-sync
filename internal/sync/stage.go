package sync

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/basecamp/omarchy-sync/internal/domain"
)

// Syncer handles file synchronization between $HOME and the git repo.
type Syncer struct {
	HomeDir     string
	RepoDir     string
	MaxSize     int64
	HashTracker *HashTracker
}

// NewSyncer creates a Syncer.
func NewSyncer(homeDir, repoDir string, maxSize int64, hashTracker ...*HashTracker) *Syncer {
	var ht *HashTracker
	if len(hashTracker) > 0 && hashTracker[0] != nil {
		ht = hashTracker[0]
	} else {
		ht = NewHashTracker()
	}
	return &Syncer{
		HomeDir:     homeDir,
		RepoDir:     repoDir,
		MaxSize:     maxSize,
		HashTracker: ht,
	}
}

// StageFile copies a file from homeDir to the corresponding path in repoDir.
// Returns staged=false (no error) if the file is a symlink to excluded targets,
// matches temp patterns, exceeds maxSize, or doesn't exist.
func (s *Syncer) StageFile(absPath string) (bool, error) {
	info, err := os.Lstat(absPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}

	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(absPath)
		if err != nil {
			return false, err
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(absPath), target)
		}
		relTarget, err := filepath.Rel(s.HomeDir, target)
		if err == nil {
			for _, prefix := range domain.ExcludedSymlinkTargetPrefixes {
				if strings.HasPrefix(relTarget, prefix) {
					return false, nil
				}
			}
		}
	}

	baseName := filepath.Base(absPath)
	for _, pattern := range domain.TempFilePatterns {
		if matched, _ := filepath.Match(pattern, baseName); matched {
			return false, nil
		}
	}

	if info.Size() > s.MaxSize {
		return false, nil
	}

	repoRel, err := s.RepoPathFor(absPath)
	if err != nil {
		return false, err
	}
	destPath := filepath.Join(s.RepoDir, repoRel)

	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return false, fmt.Errorf("creating parent dirs: %w", err)
	}

	if err := copyFile(absPath, destPath, info.Mode().Perm()); err != nil {
		return false, fmt.Errorf("copying %s: %w", absPath, err)
	}

	return true, nil
}

// StageAll stages all files in the given list. Returns list of actually staged paths.
func (s *Syncer) StageAll(paths []string) ([]string, error) {
	var staged []string
	for _, p := range paths {
		ok, err := s.StageFile(p)
		if err != nil {
			return staged, err
		}
		if ok {
			staged = append(staged, p)
		}
	}
	return staged, nil
}

// RepoPathFor returns the repo-relative path for a $HOME path.
// e.g., /home/ryan/.config/hypr/bindings.conf → home/.config/hypr/bindings.conf
func (s *Syncer) RepoPathFor(absPath string) (string, error) {
	rel, err := filepath.Rel(s.HomeDir, absPath)
	if err != nil {
		return "", fmt.Errorf("path %s is not under home %s: %w", absPath, s.HomeDir, err)
	}
	if strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path %s is not under home %s", absPath, s.HomeDir)
	}
	return filepath.Join("home", rel), nil
}

func copyFile(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
