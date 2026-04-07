package watcher

import (
	"sync"
	"time"
)

// Debouncer collects paths and emits them as a batch after a quiet period.
type Debouncer struct {
	duration time.Duration
	pending  map[string]struct{}
	mu       sync.Mutex
	timer    *time.Timer
	out      chan []string
	stopped  bool
}

// NewDebouncer creates a Debouncer that waits for duration of silence before flushing.
func NewDebouncer(duration time.Duration) *Debouncer {
	return &Debouncer{
		duration: duration,
		pending:  make(map[string]struct{}),
		out:      make(chan []string, 16),
	}
}

// Add inserts a path into the pending set and resets the debounce timer.
func (d *Debouncer) Add(path string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.stopped {
		return
	}

	d.pending[path] = struct{}{}

	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.duration, d.flush)
}

// Out returns the channel that receives batched path slices.
func (d *Debouncer) Out() <-chan []string {
	return d.out
}

// Stop cancels any pending timer and closes the output channel.
func (d *Debouncer) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.stopped {
		return
	}
	d.stopped = true
	if d.timer != nil {
		d.timer.Stop()
	}
	close(d.out)
}

func (d *Debouncer) flush() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.stopped || len(d.pending) == 0 {
		return
	}

	paths := make([]string, 0, len(d.pending))
	for p := range d.pending {
		paths = append(paths, p)
	}
	d.pending = make(map[string]struct{})
	d.out <- paths
}
