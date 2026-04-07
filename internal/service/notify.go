package service

import (
	"github.com/coreos/go-systemd/v22/daemon"
)

// NotifyReady sends sd_notify READY=1 (called after daemon initialization).
// Safe to call even when not running under systemd (no-op).
func NotifyReady() {
	daemon.SdNotify(false, daemon.SdNotifyReady)
}

// NotifyStopping sends sd_notify STOPPING=1 (called before graceful shutdown).
func NotifyStopping() {
	daemon.SdNotify(false, daemon.SdNotifyStopping)
}

// NotifyWatchdog sends sd_notify WATCHDOG=1 (called periodically to prove liveness).
func NotifyWatchdog() {
	daemon.SdNotify(false, "WATCHDOG=1")
}

// WatchdogEnabled returns true if systemd watchdog is enabled for this service.
func WatchdogEnabled() bool {
	interval, err := daemon.SdWatchdogEnabled(false)
	return err == nil && interval > 0
}
