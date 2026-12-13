package solution

import (
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestStartsFull(t *testing.T) {
	b := NewBucket(1, 3, t0)
	for i := 0; i < 3; i++ {
		if !b.Allow(t0) {
			t.Fatalf("call %d should be allowed", i)
		}
	}
	if b.Allow(t0) {
		t.Fatal("4th call at same instant should be denied")
	}
}

func TestRefill(t *testing.T) {
	b := NewBucket(2, 2, t0) // 2 tokens/s
	b.Allow(t0)
	b.Allow(t0)
	if b.Allow(t0.Add(400 * time.Millisecond)) {
		t.Fatal("0.8 tokens should not be enough")
	}
	if !b.Allow(t0.Add(500 * time.Millisecond)) {
		t.Fatal("1.0 token should be enough at 500ms")
	}
	if b.Allow(t0.Add(500 * time.Millisecond)) {
		t.Fatal("bucket should be empty again")
	}
}

func TestCappedAtBurst(t *testing.T) {
	b := NewBucket(10, 2, t0)
	b.Allow(t0)
	b.Allow(t0)
	later := t0.Add(time.Hour)
	n := 0
	for b.Allow(later) {
		n++
		if n > 10 {
			break
		}
	}
	if n != 2 {
		t.Fatalf("after long idle got %d tokens, want burst=2", n)
	}
}

func TestFractionalRate(t *testing.T) {
	b := NewBucket(0.5, 1, t0) // one token every 2 s
	if !b.Allow(t0) {
		t.Fatal("first should pass")
	}
	if b.Allow(t0.Add(1500 * time.Millisecond)) {
		t.Fatal("too early")
	}
	if !b.Allow(t0.Add(2 * time.Second)) {
		t.Fatal("should pass at 2s")
	}
}

func TestClockGoingBackwards(t *testing.T) {
	b := NewBucket(1, 1, t0)
	b.Allow(t0)
	if b.Allow(t0.Add(-time.Hour)) {
		t.Fatal("going back in time must not add tokens")
	}
	// and must not leave a debt: one second after t0 a token is available
	if !b.Allow(t0.Add(time.Second)) {
		t.Fatal("token should be available 1s after t0")
	}
}

func TestDeniedCallsDoNotConsume(t *testing.T) {
	b := NewBucket(1, 1, t0)
	b.Allow(t0)
	for i := 0; i < 5; i++ {
		b.Allow(t0.Add(100 * time.Millisecond))
	}
	if !b.Allow(t0.Add(time.Second)) {
		t.Fatal("denied calls must not consume tokens")
	}
}
