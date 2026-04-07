package cmd

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/basecamp/omarchy-sync/internal/daemon"
	"github.com/basecamp/omarchy-sync/internal/domain"
	"github.com/basecamp/omarchy-sync/internal/gitops"
	"github.com/basecamp/omarchy-sync/internal/manifest"
	"github.com/basecamp/omarchy-sync/internal/merge"
	"github.com/basecamp/omarchy-sync/internal/reload"
	syncp "github.com/basecamp/omarchy-sync/internal/sync"
	"github.com/basecamp/omarchy-sync/internal/watcher"
	"github.com/spf13/cobra"
)

var daemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Run sync daemon (foreground)",
	RunE:  runDaemon,
}

func runDaemon(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	homeDir := resolveHome()
	repoPath := resolveRepoPath(cfg)
	manifestPath := resolveManifestPath(cfg)

	lock := &daemon.Lockfile{Path: filepath.Join(homeDir, domain.LockfilePath)}
	if err := lock.Acquire(); err != nil {
		return fmt.Errorf("another instance is running: %w", err)
	}
	defer lock.Release()

	m, err := manifest.Load(manifestPath)
	if err != nil {
		return fmt.Errorf("loading manifest: %w", err)
	}

	git := gitops.New(repoPath)
	if cfg.AuthToken != "" {
		if err := git.SetTokenAuth(cfg.AuthToken); err != nil {
			return fmt.Errorf("setting auth: %w", err)
		}
		defer git.ClearTokenAuth()
	}

	syncer := syncp.NewSyncer(homeDir, repoPath, int64(m.Settings.MaxFileSizeMB)*1024*1024)
	merger := merge.New(repoPath)
	dispatcher := reload.New(homeDir)

	pollInterval := time.Duration(m.Settings.PollIntervalMinutes) * time.Minute
	if pollInterval == 0 {
		pollInterval = domain.DefaultPollInterval
	}

	debounceMs := m.Settings.DebounceMs
	if debounceMs == 0 {
		debounceMs = int(domain.DefaultDebounceInterval / time.Millisecond)
	}

	allPaths := m.AllPaths()
	w, err := watcher.New(allPaths, syncer.HashTracker, debounceMs)
	if err != nil {
		return fmt.Errorf("creating watcher: %w", err)
	}
	if err := w.Start(); err != nil {
		return fmt.Errorf("starting watcher: %w", err)
	}
	defer w.Stop()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("daemon: started, watching %d paths, polling every %s", len(allPaths), pollInterval)

	pollTicker := time.NewTicker(pollInterval)
	defer pollTicker.Stop()

	handleLocalChanges := func() {
		staged, err := syncer.StageAll(allPaths)
		if err != nil {
			log.Printf("daemon: stage error: %v", err)
			return
		}
		if err := git.Add("."); err != nil {
			log.Printf("daemon: git add error: %v", err)
			return
		}
		if !git.HasChanges() {
			return
		}
		hostname, _ := os.Hostname()
		msg := fmt.Sprintf("sync: auto from %s", hostname)
		if _, err := git.Commit(msg); err != nil {
			log.Printf("daemon: commit error: %v", err)
			return
		}
		if err := git.Push(); err != nil {
			if gitops.IsNotFastForward(err) {
				log.Printf("daemon: push rejected, will pull and retry")
			} else {
				log.Printf("daemon: push error: %v", err)
			}
			return
		}
		log.Printf("daemon: pushed %d files", len(staged))
	}

	handleRemoteChanges := func() {
		result, err := merger.Pull()
		if err != nil {
			log.Printf("daemon: pull error: %v", err)
			return
		}
		if result.Conflicts != nil {
			log.Printf("daemon: conflicts saved to %s", result.Conflicts.BranchName)
		}
		if len(result.ChangedFiles) > 0 {
			if err := syncer.ApplyAll(result.ChangedFiles); err != nil {
				log.Printf("daemon: apply error: %v", err)
				return
			}
			var homePaths []string
			for _, rf := range result.ChangedFiles {
				if hp, err := syncer.HomePathFor(rf); err == nil {
					homePaths = append(homePaths, hp)
				}
			}
			if errs := dispatcher.ReloadForPaths(homePaths); len(errs) > 0 {
				for _, e := range errs {
					log.Printf("daemon: reload error: %v", e)
				}
			}
			log.Printf("daemon: applied %d files", len(result.ChangedFiles))
		}
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("daemon: shutting down")
			return nil
		case sig := <-sigCh:
			log.Printf("daemon: received %s, shutting down", sig)
			return nil
		case paths := <-w.Events():
			_ = paths
			handleLocalChanges()
		case <-pollTicker.C:
			handleRemoteChanges()
		}
	}
}
