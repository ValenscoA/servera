package server

import (
	"log/slog"
	"testing"
)

// A first start is not an upgrade; a start on a new version records the one before (ADR 0069).
func TestRecordVersion(t *testing.T) {
	t.Parallel()
	store := newTestStore(t)
	ctx := t.Context()
	start := func(v string) VersionInfo {
		s := &Server{store: store, log: slog.New(slog.DiscardHandler), cfg: Config{Version: v}}
		s.recordVersion(ctx)
		return s.versionInfoFor(ctx, "u1")
	}
	if v := start("v0.1.0-rc.17"); v.UpgradedAt != nil {
		t.Errorf("a first install counts as an upgrade: %v", v.UpgradedAt)
	}
	if v := start("v0.1.0-rc.17"); v.UpgradedAt != nil {
		t.Errorf("a restart counts as an upgrade: %v", v.UpgradedAt)
	}
	v := start("v0.1.0-rc.18")
	if v.UpgradedAt == nil {
		t.Fatal("the upgrade was not recorded")
	}
	var h versionHistory
	if err := store.GetSetting(ctx, versionHistoryKey, &h); err != nil || h.Previous != "v0.1.0-rc.17" || h.Version != "v0.1.0-rc.18" {
		t.Errorf("history %+v %v", h, err)
	}
	if v := start("dev"); v.UpgradedAt != nil {
		t.Error("a development build is recorded")
	}
}
