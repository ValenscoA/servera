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
