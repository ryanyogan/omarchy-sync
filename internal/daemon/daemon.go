package daemon

import (
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/basecamp/omarchy-sync/internal/domain"
	"github.com/basecamp/omarchy-sync/internal/gitops"
	"github.com/basecamp/omarchy-sync/internal/manifest"
	"github.com/basecamp/omarchy-sync/internal/merge"
	"github.com/basecamp/omarchy-sync/internal/reload"
	"github.com/basecamp/omarchy-sync/internal/service"
	syncp "github.com/basecamp/omarchy-sync/internal/sync"
	"github.com/basecamp/omarchy-sync/internal/update"
	"github.com/basecamp/omarchy-sync/internal/watcher"
)

type Config struct {
	ManifestPath string
	HomeDir      string
	RepoDir      string
	RemoteURL    string
	AuthToken    string
	PollInterval time.Duration
}

type Daemon struct {
	config       Config
	git          *gitops.Git
	syncer       *syncp.Syncer
	merger       *merge.Merger
	watcher      *watcher.Watcher
	reloader     *reload.Dispatcher
	updater      *update.Handler
	manifest     *manifest.Manifest
	hashTracker  *syncp.HashTracker
	lockfile     *Lockfile
	updateSignal chan struct{}
	stop         chan struct{}
	wg           sync.WaitGroup
	gitMu        sync.Mutex
}

func New(cfg Config) (*Daemon, error) {
	if cfg.PollInterval == 0 {
		cfg.PollInterval = domain.DefaultPollInterval
	}

	g := gitops.New(cfg.RepoDir)
	hashTracker := syncp.NewHashTracker()
	syncer := syncp.NewSyncer(cfg.HomeDir, cfg.RepoDir, domain.DefaultMaxFileSize, hashTracker)

	lockPath := filepath.Join(cfg.HomeDir, domain.LockfilePath)

	d := &Daemon{
		config:       cfg,
		git:          g,
		syncer:       syncer,
		merger:       merge.New(cfg.RepoDir),
		reloader:     reload.New(cfg.HomeDir),
		hashTracker:  hashTracker,
		lockfile:     &Lockfile{Path: lockPath},
		updateSignal: make(chan struct{}, 1),
		stop:         make(chan struct{}),
	}

	d.updater = update.New(cfg.HomeDir, cfg.RepoDir, syncer, g)

	return d, nil
}

func (d *Daemon) Run() error {
	if err := d.lockfile.Acquire(); err != nil {
		return err
	}
	defer d.lockfile.Release()

	if err := d.git.CleanStaleAskpass(); err != nil {
		slog.Warn("failed to clean stale askpass", "error", err)
	}

	if d.config.AuthToken != "" {
		if err := d.git.SetTokenAuth(d.config.AuthToken); err != nil {
			return err
		}
		defer d.git.ClearTokenAuth()
	}

	m, err := manifest.Load(d.config.ManifestPath)
	if err != nil {
		return err
	}
	d.manifest = m

	debounceMs := m.Settings.DebounceMs
	if debounceMs == 0 {
		debounceMs = int(domain.DefaultDebounceInterval / time.Millisecond)
	}

	slog.Info("initial pull to catch up with remote")
	if err := d.initialSync(); err != nil {
		slog.Warn("initial sync failed, continuing", "error", err)
	}

	watchPaths := m.AllPaths()
	w, err := watcher.New(watchPaths, d.hashTracker, debounceMs)
	if err != nil {
		return err
	}
	d.watcher = w

	if err := w.Start(); err != nil {
		return err
	}
	defer w.Stop()

	d.startOutboundLoop()
	d.startInboundLoop()
	d.startUpdateSignalWatcher()
	d.startWatchdogLoop()

	service.NotifyReady()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)

	select {
	case sig := <-sigCh:
		slog.Info("received signal, shutting down", "signal", sig)
		close(d.stop)
	case <-d.stop:
		slog.Info("stop requested, shutting down")
	}

	service.NotifyStopping()
	d.wg.Wait()

	return nil
}

func (d *Daemon) Stop() {
	select {
	case <-d.stop:
	default:
		close(d.stop)
	}
}

func (d *Daemon) startWatchdogLoop() {
	if !service.WatchdogEnabled() {
		return
	}
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-d.stop:
				return
			case <-ticker.C:
				service.NotifyWatchdog()
			}
		}
	}()
}

func (d *Daemon) initialSync() error {
	d.gitMu.Lock()
	defer d.gitMu.Unlock()

	result, err := d.merger.Pull()
	if err != nil {
		return err
	}

	if len(result.ChangedFiles) > 0 {
		if err := d.syncer.ApplyAll(result.ChangedFiles); err != nil {
			return err
		}
		errs := d.reloader.ReloadForPaths(d.changedHomePaths(result.ChangedFiles))
		for _, e := range errs {
			slog.Error("reload failed", "error", e)
		}
	}

	if result.Conflicts != nil {
		d.notifyConflict(result.Conflicts.ConflictedFiles)
	}

	return nil
}

func (d *Daemon) changedHomePaths(repoRelPaths []string) []string {
	var homePaths []string
	for _, rp := range repoRelPaths {
		hp, err := d.syncer.HomePathFor(rp)
		if err != nil {
			continue
		}
		homePaths = append(homePaths, hp)
	}
	return homePaths
}

func (d *Daemon) notifyConflict(files []string) {
	msg := "Merge conflict in: " + filepath.Base(files[0])
	if len(files) > 1 {
		msg += " (and others)"
	}
	slog.Warn("merge conflict detected", "detail", msg)

	cmd := execCommand("notify-send", "Omarchy Sync", msg, "--icon=dialog-warning")
	_ = cmd.Run()
}
