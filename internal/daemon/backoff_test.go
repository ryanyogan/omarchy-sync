package daemon

import (
	"testing"
	"time"
)

func TestBackoffInitialValue(t *testing.T) {
	b := newBackoff(10*time.Second, 5*time.Minute)
	got := b.next()
	if got != 10*time.Second {
		t.Fatalf("expected 10s, got %v", got)
	}
}

func TestBackoffDoubles(t *testing.T) {
	b := newBackoff(10*time.Second, 5*time.Minute)

	expected := []time.Duration{
		10 * time.Second,
		20 * time.Second,
		40 * time.Second,
		80 * time.Second,
		160 * time.Second,
	}
	for i, want := range expected {
		got := b.next()
		if got != want {
			t.Fatalf("call %d: expected %v, got %v", i, want, got)
		}
	}
}

func TestBackoffCapsAtMax(t *testing.T) {
	b := newBackoff(10*time.Second, 5*time.Minute)

	for i := 0; i < 10; i++ {
		b.next()
	}

	for i := 0; i < 5; i++ {
		got := b.next()
		if got != 5*time.Minute {
			t.Fatalf("call %d after cap: expected %v, got %v", i, 5*time.Minute, got)
		}
	}
}

func TestBackoffReset(t *testing.T) {
	b := newBackoff(10*time.Second, 5*time.Minute)

	b.next()
	b.next()
	b.next()

	b.reset()

	got := b.next()
	if got != 10*time.Second {
		t.Fatalf("after reset: expected 10s, got %v", got)
	}
}

func TestBackoffResetAfterMax(t *testing.T) {
	b := newBackoff(10*time.Second, 5*time.Minute)

	for i := 0; i < 20; i++ {
		b.next()
	}
	if got := b.next(); got != 5*time.Minute {
		t.Fatalf("expected max %v before reset, got %v", 5*time.Minute, got)
	}

	b.reset()

	got := b.next()
	if got != 10*time.Second {
		t.Fatalf("after reset from max: expected 10s, got %v", got)
	}
}

func TestBackoffSmallValues(t *testing.T) {
	b := newBackoff(1*time.Millisecond, 8*time.Millisecond)

	expected := []time.Duration{
		1 * time.Millisecond,
		2 * time.Millisecond,
		4 * time.Millisecond,
		8 * time.Millisecond,
		8 * time.Millisecond,
		8 * time.Millisecond,
	}
	for i, want := range expected {
		got := b.next()
		if got != want {
			t.Fatalf("call %d: expected %v, got %v", i, want, got)
		}
	}
}

func TestBackoffBaseEqualsMax(t *testing.T) {
	b := newBackoff(5*time.Second, 5*time.Second)

	for i := 0; i < 5; i++ {
		got := b.next()
		if got != 5*time.Second {
			t.Fatalf("call %d: expected 5s, got %v", i, got)
		}
	}
}
