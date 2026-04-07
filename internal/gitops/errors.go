package gitops

import (
	"errors"
	"fmt"
	"time"
)

// ErrNotFastForward is returned when push is rejected (non-fast-forward).
type ErrNotFastForward struct {
	Message string
}

func (e *ErrNotFastForward) Error() string {
	return fmt.Sprintf("non-fast-forward: %s", e.Message)
}

// ErrAuthFailed is returned when authentication fails.
type ErrAuthFailed struct {
	Message string
}

func (e *ErrAuthFailed) Error() string {
	return fmt.Sprintf("authentication failed: %s", e.Message)
}

// ErrMergeConflict is returned when merge has conflicts.
type ErrMergeConflict struct {
	ConflictedFiles []string
}

func (e *ErrMergeConflict) Error() string {
	return fmt.Sprintf("merge conflict in %d file(s): %v", len(e.ConflictedFiles), e.ConflictedFiles)
}

// ErrTimeout is returned when a git operation times out.
type ErrTimeout struct {
	Operation string
	Duration  time.Duration
}

func (e *ErrTimeout) Error() string {
	return fmt.Sprintf("git %s timed out after %s", e.Operation, e.Duration)
}

// IsNotFastForward returns true if the error is ErrNotFastForward.
func IsNotFastForward(err error) bool {
	var target *ErrNotFastForward
	return errors.As(err, &target)
}

// IsAuthFailed returns true if the error is ErrAuthFailed.
func IsAuthFailed(err error) bool {
	var target *ErrAuthFailed
	return errors.As(err, &target)
}

// IsMergeConflict returns true if the error is ErrMergeConflict.
func IsMergeConflict(err error) bool {
	var target *ErrMergeConflict
	return errors.As(err, &target)
}

// IsTimeout returns true if the error is ErrTimeout.
func IsTimeout(err error) bool {
	var target *ErrTimeout
	return errors.As(err, &target)
}
