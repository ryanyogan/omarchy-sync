package daemon

import (
	"log"
	"os"
	"time"

	"github.com/basecamp/omarchy-sync/internal/update"
)

func (d *Daemon) pollAndApply() error {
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
			log.Printf("reload error: %v", e)
		}

		log.Printf("inbound: applied %d changed files", len(result.ChangedFiles))
	}

	return nil
}

func (d *Daemon) startInboundLoop() {
	go func() {
		ticker := time.NewTicker(d.config.PollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-d.stop:
				return
			case <-ticker.C:
				if err := d.pollAndApply(); err != nil {
					log.Printf("inbound poll error: %v", err)
				}
			}
		}
	}()
}

func (d *Daemon) startUpdateSignalWatcher() {
	go func() {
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

				log.Printf("update signal detected, re-applying configs")

				allPaths := d.manifest.AllPaths()
				repoPaths := make([]string, 0, len(allPaths))
				for _, p := range allPaths {
					rp, err := d.syncer.RepoPathFor(p)
					if err == nil {
						repoPaths = append(repoPaths, rp)
					}
				}

				reapplied, err := d.updater.CheckAndReapply(repoPaths)
				if err != nil {
					log.Printf("update re-apply error: %v", err)
				}

				if len(reapplied) > 0 {
					homePaths := d.changedHomePaths(reapplied)
					errs := d.reloader.ReloadForPaths(homePaths)
					for _, e := range errs {
						log.Printf("reload error after update: %v", e)
					}
					log.Printf("update: re-applied %d files", len(reapplied))
				}

				os.Remove(signalPath)
			}
		}
	}()
}
