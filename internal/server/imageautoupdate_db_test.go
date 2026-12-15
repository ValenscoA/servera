package server

import (
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/tayfunerbilen/servera/internal/model"
)

// A known update is applied by itself only inside the service's window, once per newer image, and
// never over a digest pinned in the settings (ADR 0053).
func TestAutomaticImageUpdates(t *testing.T) {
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
	cfg := model.ServiceConfig{Source: model.SourceConfig{Type: model.SourceImage, Image: "nginx:1.29-alpine",
		AutoUpdate: &model.UpdateWindow{StartHour: 2, EndHour: 5}}}
	sv, err := store.CreateService(ctx, NewService{ProjectID: p.ID, Name: "web", Kind: "app", Config: cfg})
	if err != nil {
		t.Fatal(err)
	}
	old, latest := "sha256:"+strings.Repeat("a", 64), "sha256:"+strings.Repeat("b", 64)
	live := Deployment{ServiceID: sv.ID, EnvironmentID: env.ID, Trigger: "manual", Config: cfg}
	if err := store.CreateDeployment(ctx, &live); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(ctx, `UPDATE deployments SET status='active', image=$2 WHERE id=$1`, live.ID, "nginx:1.29-alpine@"+old); err != nil {
		t.Fatal(err)
	}
	if err := store.PutImageUpdate(ctx, ImageUpdate{ServiceID: sv.ID, EnvironmentID: env.ID, Image: "nginx:1.29-alpine", CurrentDigest: old, LatestDigest: latest}); err != nil {
		t.Fatal(err)
	}
	srv := &Server{store: store, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	srv.deployer = newDeployer(srv)
	queued := func() []Deployment {
		t.Helper()
		deps, err := store.ListDeployments(ctx, sv.ID, env.ID, 10)
		if err != nil {
			t.Fatal(err)
		}
		var out []Deployment
		for _, d := range deps {
			if d.Trigger == triggerImageAutoUpdate {
				out = append(out, d)
			}
		}
		return out
	}

	noon := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	if n, err := srv.applyDueImageUpdates(ctx, noon); err != nil || n != 0 || len(queued()) != 0 {
		t.Fatalf("outside the window: %d started, %v", n, err)
	}
	night := time.Date(2026, 12, 16, 3, 0, 0, 0, time.UTC)
	if n, err := srv.applyDueImageUpdates(ctx, night); err != nil || n != 1 || len(queued()) != 1 {
		t.Fatalf("inside the window: %d started, %v", n, err)
	}
	if n, _ := srv.applyDueImageUpdates(ctx, night.Add(10*time.Minute)); n != 0 {
		t.Errorf("the same image was tried again: %d", n)
	}

	// A newer image after that one is tried in its turn; a digest pinned in the settings is not moved.
	newer := "sha256:" + strings.Repeat("c", 64)
	if err := store.PutImageUpdate(ctx, ImageUpdate{ServiceID: sv.ID, EnvironmentID: env.ID, Image: "nginx:1.29-alpine", CurrentDigest: old, LatestDigest: newer}); err != nil {
		t.Fatal(err)
	}
	pinned := cfg
	pinned.Source.Image = "nginx:1.29-alpine@" + old
	if err := store.UpdateInstanceConfig(ctx, sv.ID, env.ID, pinned); err != nil {
		t.Fatal(err)
	}
	if n, _ := srv.applyDueImageUpdates(ctx, night); n != 0 {
		t.Errorf("a pinned digest was updated: %d", n)
	}
}
