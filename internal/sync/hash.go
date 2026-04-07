package sync

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	gosync "sync"
)

// HashTracker tracks SHA-256 hashes of files the daemon last wrote.
// Used by the watcher to suppress loop (don't re-commit daemon's own writes).
type HashTracker struct {
	mu         gosync.RWMutex
	hashes     map[string]string // absPath → hex SHA-256
	maxEntries int
}

// NewHashTracker creates a new HashTracker.
func NewHashTracker() *HashTracker {
	return &HashTracker{
		hashes:     make(map[string]string),
		maxEntries: 10000,
	}
}

// Set records the hash of a file after writing it.
func (h *HashTracker) Set(absPath string, hash string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.hashes) >= h.maxEntries {
		// Simple eviction: delete first key found
		for k := range h.hashes {
			delete(h.hashes, k)
			break
		}
	}
	h.hashes[absPath] = hash
}

// SetFromFile reads the file and records its hash.
func (h *HashTracker) SetFromFile(absPath string) error {
	hash, err := HashFile(absPath)
	if err != nil {
		return err
	}
	h.Set(absPath, hash)
	return nil
}

// Matches returns true if the current file content matches the tracked hash.
// Returns false if path not tracked or content differs.
func (h *HashTracker) Matches(absPath string) bool {
	h.mu.RLock()
	tracked, ok := h.hashes[absPath]
	h.mu.RUnlock()
	if !ok {
		return false
	}

	current, err := HashFile(absPath)
	if err != nil {
		return false
	}
	return tracked == current
}

// Delete removes a path from tracking.
func (h *HashTracker) Delete(absPath string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.hashes, absPath)
}

// HashFile computes the SHA-256 hex hash of a file.
func HashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}
