package daemon

import (
	"log/slog"
	"os"
	"time"

	"github.com/basecamp/omarchy-sync/internal/update"
)

func (d *Daemon) pollAndApply() error {
	d.gitMu.Lock()
	defer d.gitMu.Unlock()

	result, err := d.merger.Pull()
	if err != nil {
		return err
	}

	if len(result.ChangedFiles) == 0 && result.Conflicts == nil {
		return nil
	}

	if result.Conflicts != nil {
		d.notifyConflict(result.Conflicts.ConflictedFiles)
		return nil
	}

	if len(result.ChangedFiles) > 0 {
		if err := d.syncer.ApplyAll(result.ChangedFiles); err != nil {
			return err
		}

		homePaths := d.changedHomePaths(result.ChangedFiles)
		errs := d.reloader.ReloadForPaths(homePaths)
		for _, e := range errs {
			slog.Error("reload failed", "error", e)
		}

		slog.Info("inbound sync applied", "count", len(result.ChangedFiles))
	}

	return nil
}

func (d *Daemon) startInboundLoop() {
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		ticker := time.NewTicker(d.config.PollInterval)
		defer ticker.Stop()
		bo := newBackoff(10*time.Second, 5*time.Minute)

		for {
			select {
			case <-d.stop:
				return
			case <-ticker.C:
				if err := d.pollAndApply(); err != nil {
					slog.Error("inbound poll failed", "error", err)
					select {
					case <-d.stop:
						return
					case <-time.After(bo.next()):
					}
				} else {
					bo.reset()
				}
			}
		}
	}()
}

func (d *Daemon) startUpdateSignalWatcher() {
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		signalPath := update.SignalFilePath(d.config.HomeDir)

		for {
			select {
			case <-d.stop:
				return
			case <-ticker.C:
				if _, err := os.Stat(signalPath); err != nil {
					continue
				}

				slog.Info("update signal detected, re-applying configs")

				d.gitMu.Lock()
				allPaths := d.manifest.AllPaths()
				repoPaths := make([]string, 0, len(allPaths))
				for _, p := range allPaths {
					rp, err := d.syncer.RepoPathFor(p)
					if err == nil {
						repoPaths = append(repoPaths, rp)
					}
				}

				reapplied, err := d.updater.CheckAndReapply(repoPaths)
				d.gitMu.Unlock()
				if err != nil {
					slog.Error("update re-apply failed", "error", err)
				}

				if len(reapplied) > 0 {
					homePaths := d.changedHomePaths(reapplied)
					errs := d.reloader.ReloadForPaths(homePaths)
					for _, e := range errs {
						slog.Error("reload failed after update", "error", e)
					}
					slog.Info("update re-applied files", "count", len(reapplied))
				}

				os.Remove(signalPath)
			}
		}
	}()
}
