package server

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestProjectLogo(t *testing.T) {
	store := newTestStore(t)
	ctx := t.Context()
	user, workspace, err := store.CreateOwner(ctx, "owner@example.com", "Owner", "unused-password-hash")
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := store.CreateProject(ctx, workspace.ID, "Shop", "")
	if err != nil {
		t.Fatal(err)
	}
	if p.Logo != "" {
		t.Fatalf("a new project has a logo: %q", p.Logo)
	}
	if _, _, err := store.ProjectLogo(ctx, p.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("logo of a project without one: %v, want not found", err)
	}

	png := []byte("\x89PNG test bytes")
	if err := store.SetProjectLogo(ctx, p.ID, png, "image/png"); err != nil {
		t.Fatal(err)
	}
	data, ct, err := store.ProjectLogo(ctx, p.ID)
	if err != nil || ct != "image/png" || !bytes.Equal(data, png) {
		t.Fatalf("stored logo = %q %q %v", data, ct, err)
	}
	got, err := store.GetProject(ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got.Logo, "/api/v1/projects/"+p.ID.String()+"/logo?v=") {
		t.Errorf("project logo address = %q", got.Logo)
	}
	list, err := store.ListProjects(ctx, user.ID)
	if err != nil || len(list) != 1 || list[0].Logo != got.Logo {
		t.Errorf("listed project logo = %+v, %v; want %q", list, err, got.Logo)
	}

	if err := store.SetProjectLogo(ctx, p.ID, nil, ""); err != nil {
		t.Fatal(err)
	}
	if got, _ := store.GetProject(ctx, p.ID); got.Logo != "" {
		t.Errorf("logo still set after removing it: %q", got.Logo)
	}
}
