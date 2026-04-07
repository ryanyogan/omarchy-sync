package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/basecamp/omarchy-sync/internal/daemon"
	"github.com/basecamp/omarchy-sync/internal/domain"
	"github.com/basecamp/omarchy-sync/internal/gitops"
	"github.com/basecamp/omarchy-sync/internal/manifest"
	"github.com/basecamp/omarchy-sync/internal/merge"
	syncp "github.com/basecamp/omarchy-sync/internal/sync"
)

type FileStatus struct {
	Path   string
	Status string
}

type StatusData struct {
	DaemonRunning bool
	RemoteURL     string
	LastSync      string
	SyncState     string
	ModifiedFiles []FileStatus
	Conflicts     []string
	LogEntries    []string
	Err           error
}

type statusMsg StatusData

func collectStatusCmd(homeDir, repoPath string) tea.Cmd {
	return func() tea.Msg {
		return statusMsg(collectStatus(homeDir, repoPath))
	}
}

func collectStatus(homeDir, repoPath string) StatusData {
	var data StatusData

	lock := &daemon.Lockfile{Path: filepath.Join(homeDir, domain.LockfilePath)}
	data.DaemonRunning = lock.IsLocked()

	git := gitops.New(repoPath)
	if !git.IsRepo() {
		data.SyncState = "no repo"
		data.Err = fmt.Errorf("repo not initialized at %s", repoPath)
		return data
	}

	if remote, err := git.RemoteGetURL(); err == nil {
		data.RemoteURL = remote
	}

	if logs, err := git.Log(1); err == nil && len(logs) > 0 {
		data.LastSync = logs[0].Date.Format("2006-01-02 15:04:05")
	}

	data.SyncState = "idle"
	if git.HasChanges() {
		data.SyncState = "pending changes"
	}

	manifestPath := filepath.Join(homeDir, ".config", "omarchy-sync", "manifest.toml")
	if m, err := manifest.Load(manifestPath); err == nil {
		syncer := syncp.NewSyncer(homeDir, repoPath, int64(m.Settings.MaxFileSizeMB)*1024*1024)
		for _, absPath := range m.AllPaths() {
			repoRel, err := syncer.RepoPathFor(absPath)
			if err != nil {
				continue
			}
			repoFile := filepath.Join(repoPath, repoRel)

			homeHash, err1 := syncp.HashFile(absPath)
			repoHash, err2 := syncp.HashFile(repoFile)
			if err1 != nil && err2 != nil {
				continue
			}

			if err2 != nil {
				relPath, _ := filepath.Rel(homeDir, absPath)
				data.ModifiedFiles = append(data.ModifiedFiles, FileStatus{Path: relPath, Status: "A"})
			} else if err1 != nil {
				relPath, _ := filepath.Rel(homeDir, absPath)
				data.ModifiedFiles = append(data.ModifiedFiles, FileStatus{Path: relPath, Status: "D"})
			} else if homeHash != repoHash {
				relPath, _ := filepath.Rel(homeDir, absPath)
				data.ModifiedFiles = append(data.ModifiedFiles, FileStatus{Path: relPath, Status: "M"})
			}
		}
	}

	merger := merge.New(repoPath)
	if branches, err := merger.ListConflictBranches(); err == nil {
		data.Conflicts = branches
	}

	if logs, err := git.Log(20); err == nil {
		for _, entry := range logs {
			hash := entry.Hash
			if len(hash) > 7 {
				hash = hash[:7]
			}
			data.LogEntries = append(data.LogEntries, fmt.Sprintf("%s %s", hash, entry.Message))
		}
	}

	return data
}

func fileStatusIndicator(status string) string {
	switch strings.ToUpper(status) {
	case "M":
		return fileModified.Render("M")
	case "A":
		return fileAdded.Render("A")
	case "D":
		return fileDeleted.Render("D")
	default:
		return status
	}
}
