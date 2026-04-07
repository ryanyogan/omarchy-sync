package daemon

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

type ErrAlreadyLocked struct {
	LockPath string
}

func (e *ErrAlreadyLocked) Error() string {
	return fmt.Sprintf("lockfile already held: %s", e.LockPath)
}

type Lockfile struct {
	Path string
}

func (l *Lockfile) Acquire() error {
	if l.isHeldByLiveProcess() {
		return &ErrAlreadyLocked{LockPath: l.Path}
	}

	if err := os.MkdirAll(filepath.Dir(l.Path), 0755); err != nil {
		return fmt.Errorf("creating lockfile dir: %w", err)
	}

	pid := strconv.Itoa(os.Getpid())
	if err := os.WriteFile(l.Path, []byte(pid), 0644); err != nil {
		return fmt.Errorf("writing lockfile: %w", err)
	}
	return nil
}

func (l *Lockfile) Release() error {
	return os.Remove(l.Path)
}

func (l *Lockfile) IsLocked() bool {
	return l.isHeldByLiveProcess()
}

func (l *Lockfile) isHeldByLiveProcess() bool {
	data, err := os.ReadFile(l.Path)
	if err != nil {
		return false
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return false
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}

	// signal 0 tests process existence without actually signaling
	return proc.Signal(syscall.Signal(0)) == nil
}
