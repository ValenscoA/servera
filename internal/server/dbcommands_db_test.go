package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

// A command run in a database's container is a shell on its data, as its superuser: setting one
// is an admin's (ADR 0042), whichever field carries it.
func TestDatabaseCommandsAreAnAdmins(t *testing.T) {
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
	p, env, err := store.CreateProject(ctx, workspace.ID, "Shop", "")
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.CreateService(ctx, NewService{ProjectID: p.ID, Name: "db", Kind: "database", Template: "postgres"})
	if err != nil {
		t.Fatal(err)
	}
	bearer := func(userID uuid.UUID) string {
		token, hash := newToken(tokenPrefix)
		if _, err := store.CreateAPIToken(ctx, userID, "test", hash, token[:8]); err != nil {
			t.Fatal(err)
		}
		return token
	}
	ownerToken, memberToken := bearer(owner.ID), bearer(member.ID)
	mux := (&Server{store: store}).routes()
	path := "/api/v1/services/" + db.ID.String() + "/config?environment=" + env.ID.String()
	put := func(token string, change func(map[string]any)) int {
		t.Helper()
		inst, err := store.GetInstance(ctx, db.ID, env.ID)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(inst.Config)
		var cfg map[string]any
		_ = json.Unmarshal(b, &cfg)
		change(cfg)
		b, _ = json.Marshal(cfg)
		req := httptest.NewRequestWithContext(ctx, http.MethodPut, path, bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec.Code
	}
	deploy := func(key string, v any) func(map[string]any) {
		return func(cfg map[string]any) {
			d, _ := cfg["deploy"].(map[string]any)
			if d == nil {
				d = map[string]any{}
				cfg["deploy"] = d
			}
			d[key] = v
		}
	}
	for _, c := range []struct {
		key string
		v   any
	}{{"healthcheckCommand", "pg_isready && cat /proc/1/environ"}, {"preDeployCommand", "id"}, {"cronSchedule", "* * * * *"}} {
		if code := put(memberToken, deploy(c.key, c.v)); code != http.StatusForbidden {
			t.Errorf("a member set %s: %d", c.key, code)
		}
	}
	// Other settings stay a member's; the admin may set the command.
	if code := put(memberToken, deploy("restartPolicy", "always")); code != http.StatusOK {
		t.Errorf("a member's ordinary change: %d", code)
	}
	if code := put(ownerToken, deploy("healthcheckCommand", "pg_isready")); code != http.StatusOK {
		t.Errorf("the owner's health check: %d", code)
	}
}
