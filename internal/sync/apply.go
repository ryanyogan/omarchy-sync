package sync

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const tmpSuffix = ".omarchy-sync.tmp"

// ApplyFile copies a file from repoDir to its target in homeDir using atomic write:
//  1. Write content to <target>.omarchy-sync.tmp
//  2. os.Chmod to match original permissions (or 0644)
//  3. os.Rename (atomic on same filesystem)
//
// Updates the HashTracker after successful rename to suppress watcher loops.
func (s *Syncer) ApplyFile(repoRelPath string) error {
	srcPath := filepath.Join(s.RepoDir, repoRelPath)
	destPath, err := s.HomePathFor(repoRelPath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return fmt.Errorf("creating parent dirs for %s: %w", destPath, err)
	}

	srcInfo, err := os.Stat(srcPath)
	if err != nil {
		return fmt.Errorf("stat source %s: %w", srcPath, err)
	}

	perm := srcInfo.Mode().Perm()
	if existing, err := os.Stat(destPath); err == nil {
		perm = existing.Mode().Perm()
	}

	tmpPath := destPath + tmpSuffix
	if err := writeToTmp(srcPath, tmpPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("writing tmp for %s: %w", destPath, err)
	}

	if err := os.Chmod(tmpPath, perm); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("chmod tmp %s: %w", tmpPath, err)
	}

	if err := os.Rename(tmpPath, destPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("atomic rename %s → %s: %w", tmpPath, destPath, err)
	}

	if s.HashTracker != nil {
		_ = s.HashTracker.SetFromFile(destPath)
	}

	return nil
}

// ApplyAll applies all files in the repo to $HOME. Creates parent directories as needed.
func (s *Syncer) ApplyAll(repoPaths []string) error {
	for _, rp := range repoPaths {
		if err := s.ApplyFile(rp); err != nil {
			return err
		}
	}
	return nil
}

// HomePathFor returns the $HOME path for a repo-relative path.
// e.g., home/.config/hypr/bindings.conf → /home/ryan/.config/hypr/bindings.conf
func (s *Syncer) HomePathFor(repoRelPath string) (string, error) {
	if !strings.HasPrefix(repoRelPath, "home/") && repoRelPath != "home" {
		return "", fmt.Errorf("repo path %q does not start with home/", repoRelPath)
	}
	rel := strings.TrimPrefix(repoRelPath, "home/")
	return filepath.Join(s.HomeDir, rel), nil
}

func writeToTmp(src, tmp string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}
