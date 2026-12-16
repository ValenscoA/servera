package server

import (
	"testing"

	"github.com/servera-build/servera/internal/model"
)

// A replaced deployment keeps running for the overlap of the deployment that replaced it (ADR 0060).
func TestOverlapWindow(t *testing.T) {
	t.Parallel()
	store := newTestStore(t)
	ctx := t.Context()
	_, workspace, err := store.CreateOwner(ctx, "owner@example.com", "Owner", "unused-password-hash")
	if err != nil {
		t.Fatal(err)
	}
	p, env, err := store.CreateProject(ctx, workspace.ID, "Shop", "")
	if err != nil {
		t.Fatal(err)
	}
	sv, err := store.CreateService(ctx, NewService{ProjectID: p.ID, Name: "web", Kind: "app"})
	if err != nil {
		t.Fatal(err)
	}
	old := Deployment{ServiceID: sv.ID, EnvironmentID: env.ID, Trigger: "manual"}
	if err := store.CreateDeployment(ctx, &old); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(ctx, `UPDATE deployments SET status='removed', finished_at=now() - interval '20 seconds' WHERE id=$1`, old.ID); err != nil {
		t.Fatal(err)
	}
	running := func(overlap int) bool {
		t.Helper()
		cfg := model.ServiceConfig{}
		cfg.Deploy.OverlapSeconds = &overlap
		cur := Deployment{ServiceID: sv.ID, EnvironmentID: env.ID, Trigger: "manual", Config: cfg}
		if err := store.CreateDeployment(ctx, &cur); err != nil {
			t.Fatal(err)
		}
		if _, err := store.db.Exec(ctx, `UPDATE deployments SET status='removed' WHERE service_id=$1 AND status='active'`, sv.ID); err != nil {
			t.Fatal(err)
		}
		if err := store.SetDeploymentStatus(ctx, cur.ID, StatusActive, ""); err != nil {
			t.Fatal(err)
		}
		deps, err := store.RunningDeployments(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range deps {
			if d.ID == old.ID {
				return true
			}
		}
		return false
	}
	if !running(30) {
		t.Error("replaced 20 seconds ago, it stopped before a 30-second overlap")
	}
	if running(5) {
		t.Error("replaced 20 seconds ago, it still runs past a 5-second overlap")
	}
}
