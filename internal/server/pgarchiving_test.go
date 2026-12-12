package server

import (
	"strings"
	"testing"
)

// Point-in-time recovery's archiving follows the setting (ADR 0047) on a command started through
// the official entrypoint, and leaves the person's own commands alone.
func TestPGArchiving(t *testing.T) {
	tpl, _ := templateByKey("postgres")
	on := tpl.command
	if !strings.Contains(on, "archive_mode=on") || !strings.Contains(on, "wal_level=replica") {
		t.Fatalf("the template archives: %s", on)
	}
	off := pgArchiving(on, false)
	if archiving.MatchString(off) || strings.Contains(off, "archive_command") || strings.Contains(off, "archive_timeout") {
		t.Errorf("off still archives: %s", off)
	}
	if !strings.Contains(off, "wal_level=replica") {
		t.Errorf("off dropped wal_level, which a standby needs: %s", off)
	}
	if got := pgArchiving(on, true); got != on {
		t.Errorf("on changed a command that archives:\n%s\n%s", on, got)
	}
	if back := pgArchiving(off, true); !archiving.MatchString(back) || strings.Count(back, "archive_command") != 1 {
		t.Errorf("on again: %s", back)
	}
	standby := strings.Replace(on, "-c archive_mode=on", "-c archive_mode=always", 1)
	if got := pgArchiving(standby, true); got != standby {
		t.Errorf("a standby's archive_mode=always is on: %s", got)
	}
	own := "postgres -c archive_mode=on"
	if pgArchiving(own, false) != own {
		t.Error("a command of the person's own was changed")
	}
}
