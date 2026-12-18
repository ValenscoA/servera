package agent

import (
	"slices"
	"testing"
)

func TestOffsiteWALToPrune(t *testing.T) {
	const p = "wal/env/svc"
	keys := []string{
		p + "/000000010000000000000001.gz",
		p + "/000000010000000000000002.gz",
		p + "/000000010000000000000002.00000028.backup",
		p + "/000000010000000000000003",
		p + "/000000010000000000000004.gz",
		p + "/000000010000000000000004.00000060.backup.gz",
		p + "/000000010000000000000005.gz",
		p + "/00000002.history",
		p + "/1a2b3c/000000010000000000000001.gz",  // a rebuilt cluster's WAL
		"wal/env/svc2/000000010000000000000001.gz", // another database
		p + "/000000010000000000000001.partial-x",
	}
	got := offsiteWALToPrune(keys, p, "000000010000000000000004")
	want := []string{
		p + "/000000010000000000000001.gz",
		p + "/000000010000000000000002.00000028.backup",
		p + "/000000010000000000000002.gz",
		p + "/000000010000000000000003",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
	if got := offsiteWALToPrune(keys, p+"/", "000000010000000000000004"); !slices.Equal(got, want) {
		t.Fatalf("a trailing slash changed the result: %v", got)
	}
}

func TestDirectChildren(t *testing.T) {
	keys := []string{"wal/e/s/A", "wal/e/s/r1/B", "wal/e/s2/C", "wal/e/sX"}
	if got := directChildren(keys, "wal/e/s"); !slices.Equal(got, []string{"wal/e/s/A"}) {
		t.Fatalf("got %v", got)
	}
	if got := directChildren(keys, "wal/e/s/r1"); !slices.Equal(got, []string{"wal/e/s/r1/B"}) {
		t.Fatalf("got %v", got)
	}
}
