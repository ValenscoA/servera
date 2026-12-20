package server

import (
	"errors"
	"strings"
	"testing"
)

// A person's picture (ADR 0084): stored, served, named wherever the person is, and removed.
func TestUserAvatar(t *testing.T) {
	store := newTestStore(t)
	ctx := t.Context()
	user, workspace, err := store.CreateOwner(ctx, "owner@example.com", "Owner", "unused-password-hash")
	if err != nil {
		t.Fatal(err)
	}
	if user.Avatar != "" {
		t.Fatalf("a new account has a picture: %q", user.Avatar)
	}
	if _, _, err := store.UserAvatar(ctx, user.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("picture of an account without one: %v, want not found", err)
	}

	png := []byte("\x89PNG test bytes")
	if err := store.SetUserAvatar(ctx, user.ID, png, "image/png"); err != nil {
		t.Fatal(err)
	}
	data, ct, err := store.UserAvatar(ctx, user.ID)
	if err != nil || string(data) != string(png) || ct != "image/png" {
		t.Fatalf("picture = %q %q %v", data, ct, err)
	}
	me, err := store.UserByID(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(me.Avatar, "/api/v1/users/"+user.ID.String()+"/avatar?v=") {
		t.Fatalf("the account's picture address = %q", me.Avatar)
	}
	members, err := store.ListMembers(ctx, workspace.ID)
	if err != nil || len(members) != 1 || members[0].Avatar != me.Avatar {
		t.Fatalf("members = %+v %v, want the picture %q", members, err, me.Avatar)
	}

	if err := store.SetUserAvatar(ctx, user.ID, nil, ""); err != nil {
		t.Fatal(err)
	}
	if me, _ := store.UserByID(ctx, user.ID); me.Avatar != "" {
		t.Fatalf("a removed picture is still named: %q", me.Avatar)
	}
	if _, _, err := store.UserAvatar(ctx, user.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a removed picture: %v, want not found", err)
	}
}
