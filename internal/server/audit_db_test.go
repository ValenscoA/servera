package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

// The audit log reads back a workspace's entries to its admins, newest first and a page at a time,
// with the names of what they touched, and never another workspace's (ADR 0054).
func TestAuditLog(t *testing.T) {
	t.Parallel()
	store := newTestStore(t)
	ctx := t.Context()
	owner, workspace, err := store.CreateOwner(ctx, "owner@example.com", "Owner", "unused-password-hash")
	if err != nil {
		t.Fatal(err)
	}
	invite, err := store.CreateInvite(ctx, workspace.ID, "member@example.com", "member", owner.ID, hashToken("member@example.com"))
	if err != nil {
		t.Fatal(err)
	}
	member, err := store.CreateInvitedUser(ctx, invite, "member", "unused-password-hash")
	if err != nil {
		t.Fatal(err)
	}
	other := uuid.New() // another workspace's entries
	p, _, err := store.CreateProject(ctx, workspace.ID, "Shop", "")
	if err != nil {
		t.Fatal(err)
	}
	sv, err := store.CreateService(ctx, NewService{ProjectID: p.ID, Name: "api", Kind: "app"})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 60; i++ {
		store.Audit(ctx, &workspace.ID, &owner.ID, "user", "service.update", "service", &sv.ID, map[string]any{"i": i})
	}
	store.Audit(ctx, &workspace.ID, &member.ID, "user", "domain.create", "domain", nil, map[string]string{"hostname": "shop.example.com"})
	store.Audit(ctx, &other, &owner.ID, "user", "service.delete", "service", nil, nil)
	store.Audit(ctx, nil, &owner.ID, "user", "node.update", "node", nil, nil)

	bearer := func(id uuid.UUID) string {
		token, hash := newToken(tokenPrefix)
		if _, err := store.CreateAPIToken(ctx, id, "test", hash, token[:8]); err != nil {
			t.Fatal(err)
		}
		return token
	}
	ownerToken, memberToken := bearer(owner.ID), bearer(member.ID)
	mux := (&Server{store: store}).routes()
	get := func(token, query string) (int, auditLogResponse) {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/workspaces/"+workspace.ID.String()+"/audit-log"+query, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		var out auditLogResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}

	if code, _ := get(memberToken, ""); code != http.StatusForbidden {
		t.Fatalf("a member read the audit log: %d", code)
	}
	code, first := get(ownerToken, "")
	if code != http.StatusOK || len(first.Entries) != auditPage || first.Next == "" || len(first.Actors) != 2 {
		t.Fatalf("first page: %d, %d entries, next %q, %d actors", code, len(first.Entries), first.Next, len(first.Actors))
	}
	if e := first.Entries[0]; e.Action != "domain.create" || e.TargetName != "shop.example.com" || e.Actor.Email != "member@example.com" {
		t.Errorf("newest entry: %+v", e)
	}
	if e := first.Entries[1]; e.TargetName != "api" || e.Project != "Shop" {
		t.Errorf("a service's entry: %+v", e)
	}
	_, second := get(ownerToken, "?before="+first.Next)
	if len(second.Entries) != 11 || second.Next != "" || second.Actors != nil {
		t.Fatalf("second page: %d entries, next %q", len(second.Entries), second.Next)
	}
	seen := map[uuid.UUID]bool{}
	for _, e := range append(first.Entries, second.Entries...) {
		if seen[e.ID] || e.Action == "service.delete" || e.Action == "node.update" {
			t.Fatalf("entry %s (%s) twice, or not this workspace's", e.ID, e.Action)
		}
		seen[e.ID] = true
	}
	if _, f := get(ownerToken, "?category=domain"); len(f.Entries) != 1 {
		t.Errorf("category domain: %d entries", len(f.Entries))
	}
	if _, f := get(ownerToken, fmt.Sprintf("?actor=%s", member.ID)); len(f.Entries) != 1 {
		t.Errorf("by the member: %d entries", len(f.Entries))
	}
	// The installation's own entries are its administrator's to read.
	if _, f := get(ownerToken, "?installation=true&category=node"); len(f.Entries) != 1 {
		t.Errorf("installation entries for its administrator: %d", len(f.Entries))
	}
}
