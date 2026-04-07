package daemon

import (
	"log"
	"os"
	"os/signal"
	"path/filepath"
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
}

func New(cfg Config) (*Daemon, error) {
	if cfg.PollInterval == 0 {
		cfg.PollInterval = domain.DefaultPollInterval
	}

	g := gitops.New(cfg.RepoDir)
	hashTracker := syncp.NewHashTracker()
	syncer := syncp.NewSyncer(cfg.HomeDir, cfg.RepoDir, domain.DefaultMaxFileSize)
	syncer.HashTracker = hashTracker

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

	m, err := manifest.Load(d.config.ManifestPath)
	if err != nil {
		return err
	}
	d.manifest = m

	debounceMs := m.Settings.DebounceMs
	if debounceMs == 0 {
		debounceMs = int(domain.DefaultDebounceInterval / time.Millisecond)
	}

	log.Printf("initial pull to catch up with remote")
	if err := d.initialSync(); err != nil {
		log.Printf("initial sync failed (continuing): %v", err)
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
		log.Printf("received %s, shutting down", sig)
	case <-d.stop:
		log.Printf("stop requested, shutting down")
	}

	service.NotifyStopping()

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
	go func() {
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
			log.Printf("reload error: %v", e)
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
	log.Printf("CONFLICT: %s", msg)

	cmd := execCommand("notify-send", "Omarchy Sync", msg, "--icon=dialog-warning")
	_ = cmd.Run()
}
