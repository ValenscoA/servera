package server

import (
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tayfunerbilen/servera/internal/model"
)

// A preview's app with a domain falls asleep once nobody asked for it for its project's while;
// the planner then runs no containers for it and its domain wakes it; a request, the dashboard or a
// new deployment wakes it (ADR 0066).
func TestPreviewSleep(t *testing.T) {
	store := newTestStore(t)
	ctx := t.Context()
	_, workspace, err := store.CreateOwner(ctx, "owner@example.com", "Owner", "x")
	if err != nil {
		t.Fatal(err)
	}
	p, prod, err := store.CreateProject(ctx, workspace.ID, "Shop", "")
	if err != nil {
		t.Fatal(err)
	}
	sv, err := store.CreateService(ctx, NewService{ProjectID: p.ID, Name: "web", Kind: "app"})
	if err != nil {
		t.Fatal(err)
	}
	worker, err := store.CreateService(ctx, NewService{ProjectID: p.ID, Name: "worker", Kind: "app"})
	if err != nil {
		t.Fatal(err)
	}
	preview, err := store.CreateEnvironment(ctx, p.ID, "pr-7", &prod.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.savePreview(ctx, p.ID, &Preview{Repo: "acme/shop", Number: 7, State: "active", EnvironmentID: &preview.ID}); err != nil {
		t.Fatal(err)
	}
	live := func(svc uuid.UUID, env uuid.UUID) Deployment {
		d := Deployment{ServiceID: svc, EnvironmentID: env, Trigger: "push", Config: model.ServiceConfig{}}
		if err := store.CreateDeployment(ctx, &d); err != nil {
			t.Fatal(err)
		}
		if _, err := store.db.Exec(ctx, `UPDATE deployments SET status='active', updated_at=now()-interval '2 hours' WHERE id=$1`, d.ID); err != nil {
			t.Fatal(err)
		}
		return d
	}
	live(sv.ID, preview.ID)
	live(worker.ID, preview.ID)
	live(sv.ID, prod.ID)
	for i, env := range []uuid.UUID{preview.ID, prod.ID} {
		if _, err := store.CreateDomain(ctx, sv.ID, env, []string{"pr-7", "shop"}[i]+".example.com", "generated", nil); err != nil {
			t.Fatal(err)
		}
	}

	// Only the preview's app with a domain: not production, not the worker without one.
	cands, err := store.sleepCandidates(ctx)
	if err != nil || len(cands) != 1 || cands[0].ServiceID != sv.ID || cands[0].EnvironmentID != preview.ID {
		t.Fatalf("candidates: %+v %v", cands, err)
	}

	s := &Server{store: store, log: slog.New(slog.DiscardHandler)}
	s.hub = newHub(s)
	key := [2]uuid.UUID{sv.ID, preview.ID}
	// A request ten minutes ago keeps it awake (the default is 30 minutes).
	s.lastReqs.note(map[string]int64{sv.ID.String() + "/" + preview.ID.String(): time.Now().Add(-10 * time.Minute).Unix()})
	s.sleepIdle(ctx, time.Now())
	if asleep, _ := store.AsleepInstances(ctx); len(asleep) != 0 {
		t.Fatalf("asleep after a recent request: %v", asleep)
	}
	// Forty minutes later it sleeps.
	s.sleepIdle(ctx, time.Now().Add(40*time.Minute))
	asleep, _ := store.AsleepInstances(ctx)
	if _, ok := asleep[key]; !ok || len(asleep) != 1 {
		t.Fatalf("not asleep: %v", asleep)
	}

	// Asleep: no containers for it anywhere, and its domain is a route that wakes it.
	snap, err := s.loadClusterSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := snap.asleep[key]; !ok {
		t.Fatal("the planner does not know it sleeps")
	}

	// A wake (a request or the dashboard) brings it back, and it is not put to sleep again at once.
	s.onWakeEvent(sv.ID.String() + "/" + preview.ID.String())
	if asleep, _ := store.AsleepInstances(ctx); len(asleep) != 0 {
		t.Fatalf("still asleep: %v", asleep)
	}
	s.sleepIdle(ctx, time.Now().Add(5*time.Minute))
	if asleep, _ := store.AsleepInstances(ctx); len(asleep) != 0 {
		t.Fatalf("asleep right after waking: %v", asleep)
	}

	// A project may keep its previews awake.
	if err := store.setPreviewSettings(ctx, p.ID, PreviewSettings{Enabled: true, SleepMinutes: -1}); err != nil {
		t.Fatal(err)
	}
	s.sleepIdle(ctx, time.Now().Add(48*time.Hour))
	if asleep, _ := store.AsleepInstances(ctx); len(asleep) != 0 {
		t.Fatalf("asleep with sleep off: %v", asleep)
	}

	// A new deployment wakes it.
	if _, err := store.SetAsleep(ctx, sv.ID, preview.ID, true); err != nil {
		t.Fatal(err)
	}
	d := Deployment{ServiceID: sv.ID, EnvironmentID: preview.ID, Trigger: "push"}
	if err := store.CreateDeployment(ctx, &d); err != nil {
		t.Fatal(err)
	}
	if asleep, _ := store.AsleepInstances(ctx); len(asleep) != 0 {
		t.Fatalf("a deployment left it asleep: %v", asleep)
	}
}
