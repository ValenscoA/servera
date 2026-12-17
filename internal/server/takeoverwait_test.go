package server

import (
	"context"
	"testing"
	"time"

	"github.com/servera-build/servera/internal/ids"
)

// An operator's change waits for the watcher's routine read instead of being refused for it
// (the 72-hour soak turned automatic takeover off during one and got "a takeover is under way").
func TestWaitTakeoverOutlastsARoutineRead(t *testing.T) {
	s := &Server{}
	id := ids.New()
	if !s.claimTakeover(id) {
		t.Fatal("first claim refused")
	}
	go func() {
		time.Sleep(300 * time.Millisecond) // the watcher's read
		s.releaseTakeover(id)
	}()
	start := time.Now()
	if !s.waitTakeover(context.Background(), id) {
		t.Fatal("waitTakeover gave up while the watcher only read the register")
	}
	if took := time.Since(start); took < 250*time.Millisecond {
		t.Fatalf("claimed after %v, while the register was still held", took)
	}
	s.releaseTakeover(id)
}

// A takeover that goes on holds the register: the wait ends with the request, and the change is
// refused.
func TestWaitTakeoverGivesUpWithTheRequest(t *testing.T) {
	s := &Server{}
	id := ids.New()
	s.claimTakeover(id)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if s.waitTakeover(ctx, id) {
		t.Fatal("claimed a register another takeover holds")
	}
}

// The lease counts from when the register answers through a majority without a break: from the
// control plane's start, and again after a stretch with no majority (takeover.LeaseRanOut).
func TestRegisterAnsweringRestartsAfterNoMajority(t *testing.T) {
	s := &Server{}
	id, other := ids.New(), ids.New()
	t0 := time.Now()
	if got := s.registerAnswered(id, t0); !got.Equal(t0) {
		t.Fatalf("first read: answering since %v, want %v", got, t0)
	}
	if got := s.registerAnswered(id, t0.Add(10*time.Second)); !got.Equal(t0) {
		t.Fatalf("answering again: since %v, want %v", got, t0)
	}
	s.registerAnswered(other, t0)
	s.registerSilent(id)
	t1 := t0.Add(20 * time.Second)
	if got := s.registerAnswered(id, t1); !got.Equal(t1) {
		t.Fatalf("after no majority: answering since %v, want %v", got, t1)
	}
	if got := s.registerAnswered(other, t1); !got.Equal(t0) {
		t.Fatalf("another register's majority restarted with this one's: since %v", got)
	}
}
