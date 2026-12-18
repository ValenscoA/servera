package server

import (
	"slices"
	"testing"
	"time"
)

func TestFormerClusters(t *testing.T) {
	at := func(d int) *time.Time { v := time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC); return &v }
	const orig, r1, r2 = "wal/e/s", "wal/e/s/r1", "wal/e/s/r2"
	rbs := []Rebuild{
		{Status: "finished", SwitchedAt: at(1), Doc: rebuildDoc{FromPrefix: orig, ToPrefix: r1}},
		{Status: "switched", SwitchedAt: at(10), Doc: rebuildDoc{FromPrefix: r1, ToPrefix: r2}},
	}
	// The window reaches back to the 5th: r1 was in use then, the original cluster was not.
	if got := formerClusters(rbs, r2, r1, *at(5)); !slices.Equal(got, []string{orig}) {
		t.Fatalf("got %v, want the original cluster only", got)
	}
	// Reaching back before the first switch keeps every cluster.
	if got := formerClusters(rbs, r2, orig, time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)); len(got) != 0 {
		t.Fatalf("got %v, want none", got)
	}
	// Later than both switches: the current cluster stays, and r1, which the unfinished second
	// rebuild can still roll back to.
	if got := formerClusters(rbs, r2, r2, *at(12)); !slices.Equal(got, []string{orig}) {
		t.Fatalf("got %v", got)
	}
	rbs[1].Status = "finished"
	if got := formerClusters(rbs, r2, r2, *at(12)); !slices.Equal(got, []string{orig, r1}) {
		t.Fatalf("got %v, once finished", got)
	}
	// A rolled-back rebuild inside the window keeps both its clusters.
	rolled := []Rebuild{{Status: "rolled-back", SwitchedAt: at(1), FinishedAt: at(8), Doc: rebuildDoc{FromPrefix: orig, ToPrefix: r1}}}
	if got := formerClusters(rolled, orig, orig, *at(5)); len(got) != 0 {
		t.Fatalf("got %v, want none", got)
	}
	if got := formerClusters(rolled, orig, orig, *at(9)); !slices.Equal(got, []string{r1}) {
		t.Fatalf("got %v, want the abandoned cluster", got)
	}
}

func TestIsDirectChild(t *testing.T) {
	for k, want := range map[string]bool{"wal/e/s/A": true, "wal/e/s/r1/A": false, "wal/e/sX/A": false, "wal/e/s/": false} {
		if got := isDirectChild(k, "wal/e/s"); got != want {
			t.Errorf("isDirectChild(%q) = %v", k, got)
		}
	}
}
