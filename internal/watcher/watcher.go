package watcher

import (
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"

	syncp "github.com/basecamp/omarchy-sync/internal/sync"
)

// ChangeBatch is a batch of changed absolute paths after debounce.
type ChangeBatch struct {
	Paths []string
}

// Watcher wraps fsnotify with recursive watching, debouncing, and filtering.
type Watcher struct {
	fsw         *fsnotify.Watcher
	hashTracker *syncp.HashTracker
	debouncer   *Debouncer
	out         chan ChangeBatch
	done        chan struct{}
}

// New creates a Watcher.
func New(watchPaths []string, hashTracker *syncp.HashTracker, debounceMs int) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	for _, p := range watchPaths {
		if err := addRecursive(fsw, p); err != nil {
			fsw.Close()
			return nil, err
		}
	}

	dur := time.Duration(debounceMs) * time.Millisecond
	return &Watcher{
		fsw:         fsw,
		hashTracker: hashTracker,
		debouncer:   NewDebouncer(dur),
		out:         make(chan ChangeBatch, 16),
		done:        make(chan struct{}),
	}, nil
}

// Events returns a read-only channel that emits batched change events.
func (w *Watcher) Events() <-chan ChangeBatch {
	return w.out
}

// Start begins watching in background goroutines.
func (w *Watcher) Start() error {
	go w.readLoop()
	go w.batchLoop()
	return nil
}

// Stop shuts down the watcher and closes the Events channel.
func (w *Watcher) Stop() {
	w.fsw.Close()
	w.debouncer.Stop()
	select {
	case <-w.done:
	default:
		close(w.done)
	}
}

// AddPath adds a new path to watch.
func (w *Watcher) AddPath(absPath string) error {
	return addRecursive(w.fsw, absPath)
}

func (w *Watcher) readLoop() {
	for {
		select {
		case ev, ok := <-w.fsw.Events:
			if !ok {
				return
			}
			w.handleEvent(ev)
		case _, ok := <-w.fsw.Errors:
			if !ok {
				return
			}
		}
	}
}

func (w *Watcher) handleEvent(ev fsnotify.Event) {
	absPath := ev.Name

	if ShouldIgnore(absPath) {
		return
	}

	isCreate := ev.Op&fsnotify.Create != 0
	isWrite := ev.Op&fsnotify.Write != 0
	isRename := ev.Op&fsnotify.Rename != 0

	if !(isCreate || isWrite || isRename) {
		return
	}

	if isCreate && IsDir(absPath) {
		w.fsw.Add(absPath)
		return
	}

	if w.hashTracker != nil && fileExists(absPath) && w.hashTracker.Matches(absPath) {
		return
	}

	w.debouncer.Add(absPath)
}

func (w *Watcher) batchLoop() {
	defer close(w.out)
	for paths := range w.debouncer.Out() {
		if len(paths) > 0 {
			w.out <- ChangeBatch{Paths: paths}
		}
	}
}

func addRecursive(fsw *fsnotify.Watcher, root string) error {
	info, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fsw.Add(filepath.Dir(root))
	}
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if ShouldIgnore(path) {
				return filepath.SkipDir
			}
			return fsw.Add(path)
		}
		return nil
	})
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
