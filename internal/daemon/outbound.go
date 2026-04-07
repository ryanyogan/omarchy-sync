package daemon

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/basecamp/omarchy-sync/internal/gitops"
)

var execCommand = exec.Command

const maxPushRetries = 3

func (d *Daemon) processOutbound(changedPaths []string) error {
	d.gitMu.Lock()
	defer d.gitMu.Unlock()

	staged, err := d.syncer.StageAll(changedPaths)
	if err != nil {
		return fmt.Errorf("staging files: %w", err)
	}
	if len(staged) == 0 {
		return nil
	}

	if err := d.git.Add("."); err != nil {
		return fmt.Errorf("git add: %w", err)
	}

	if !d.git.HasChanges() {
		return nil
	}

	hostname, _ := os.Hostname()
	components := d.componentList(changedPaths)
	message := fmt.Sprintf("sync: %s from %s", components, hostname)

	if _, err := d.git.Commit(message); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	for attempt := 1; attempt <= maxPushRetries; attempt++ {
		err := d.git.Push()
		if err == nil {
			slog.Info("pushed changes", "message", message)
			return nil
		}

		if !gitops.IsNotFastForward(err) {
			return fmt.Errorf("push: %w", err)
		}

		slog.Warn("push rejected, pulling and retrying", "attempt", attempt, "maxRetries", maxPushRetries)

		result, pullErr := d.merger.Pull()
		if pullErr != nil {
			return fmt.Errorf("pull after rejected push: %w", pullErr)
		}

		if result.Conflicts != nil {
			d.notifyConflict(result.Conflicts.ConflictedFiles)
			return nil
		}
	}

	return errors.New("push failed after max retries")
}

func (d *Daemon) startOutboundLoop() {
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		bo := newBackoff(5*time.Second, 2*time.Minute)
		for {
			select {
			case <-d.stop:
				return
			case batch, ok := <-d.watcher.Events():
				if !ok {
					return
				}
				if err := d.processOutbound(batch.Paths); err != nil {
					slog.Error("outbound sync failed", "error", err)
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

func (d *Daemon) componentList(paths []string) string {
	seen := make(map[string]bool)
	var components []string
	for _, p := range paths {
		name := d.manifest.CategoryForPath(p)
		if name == "" {
			name = "unknown"
		}
		if !seen[name] {
			seen[name] = true
			components = append(components, name)
		}
	}
	if len(components) == 0 {
		return "config"
	}
	return strings.Join(components, ",")
}
