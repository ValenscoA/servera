package server

import (
	"strings"
	"testing"
)

// A run's output keeps its last lines, whole, within the limit.
func TestTailBuffer(t *testing.T) {
	b := newTailBuffer(20)
	for _, l := range []string{"one", "two", "three", "four", "five", "six"} {
		b.WriteLine(l)
	}
	got := b.String()
	if !strings.HasPrefix(got, "…\n") || !strings.HasSuffix(got, "five\nsix") || len(got) > 20+len("…\n") {
		t.Fatalf("got %q", got)
	}
	short := newTailBuffer(100)
	short.WriteLine("done")
	if short.String() != "done" {
		t.Fatalf("got %q", short.String())
	}
}
