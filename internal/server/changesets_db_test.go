package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/servera-build/servera/internal/model"
)

// Changes are listed one by one with who made them, put back one at a time (a removed sealed
// variable sealed again), and deployed together with a note the history keeps (ADR 0056).
func TestChangeSets(t *testing.T) {
	t.Parallel()
	store := newTestStore(t)
	ctx := t.Context()
	owner, workspace, err := store.CreateOwner(ctx, "owner@example.com", "Owner", "unused-password-hash")
	if err != nil {
		t.Fatal(err)
	}
	p, env, err := store.CreateProject(ctx, workspace.ID, "Shop", "")
	if err != nil {
		t.Fatal(err)
	}
	api, err := store.CreateService(ctx, NewService{ProjectID: p.ID, Name: "api", Kind: "app"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := model.ServiceConfig{}
	cfg.Source.Type, cfg.Source.Image = model.SourceImage, "nginx:1"
	cfg.Deploy.Replicas = 1
	if err := store.UpdateInstanceConfig(ctx, api.ID, env.ID, cfg); err != nil {
		t.Fatal(err)
	}
	if err := store.UpsertVariablesSealing(ctx, p.ID, env.ID, &api.ID, map[string]string{"A": "1", "KEY": "secret"}, nil, []string{"KEY"}); err != nil {
		t.Fatal(err)
	}
	token, hash := newToken(tokenPrefix)
	if _, err := store.CreateAPIToken(ctx, owner.ID, "test", hash, token[:8]); err != nil {
		t.Fatal(err)
	}
	srv := &Server{store: store}
	srv.deployer = &deployer{srv: srv, wake: make(chan struct{}, 1)}
	mux := srv.routes()
	call := func(method, path string, body any, out any) int {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1"+path, &buf)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if out != nil {
			if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
				t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
			}
		}
		return rec.Code
	}
	q := "?environment=" + env.ID.String()
	changesURL := "/projects/" + p.ID.String() + "/changes" + q

	// Running: the first deployment, with its settings and variables kept.
	dep := Deployment{ServiceID: api.ID, EnvironmentID: env.ID, Trigger: "manual", Config: cfg}
	if err := store.CreateDeployment(ctx, &dep); err != nil {
		t.Fatal(err)
	}
	if err := srv.recordVariables(ctx, dep); err != nil {
		t.Fatal(err)
	}
	if err := store.SetDeploymentStatus(ctx, dep.ID, StatusActive, ""); err != nil {
		t.Fatal(err)
	}
	var none environmentChanges
	if code := call(http.MethodGet, changesURL, nil, &none); code != http.StatusOK || len(none.Services) != 0 {
		t.Fatalf("changes before any edit: %d %+v", code, none)
	}
	if code := call(http.MethodPost, "/projects/"+p.ID.String()+"/changes/deploy"+q, map[string]any{}, nil); code != http.StatusConflict {
		t.Errorf("deploying nothing: %d", code)
	}

	// Edits.
	edited := cfg
	edited.Deploy.Replicas = 3
	if code := call(http.MethodPut, "/services/"+api.ID.String()+"/config"+q, edited, nil); code != http.StatusOK {
		t.Fatalf("settings: %d", code)
	}
	if code := call(http.MethodPatch, "/services/"+api.ID.String()+"/variables"+q, map[string]any{
		"set": map[string]string{"A": "one", "C": "3"}, "remove": []string{"KEY"},
	}, nil); code != http.StatusNoContent {
		t.Fatalf("variables: %d", code)
	}
	var got environmentChanges
	call(http.MethodGet, changesURL, nil, &got)
	if len(got.Services) != 1 {
		t.Fatalf("services with changes: %+v", got.Services)
	}
	c := got.Services[0].Changes
	if len(c.Fields) != 1 || c.Fields[0].Path != "deploy.replicas" || string(c.Fields[0].From) != "1" || string(c.Fields[0].To) != "3" || c.Fields[0].By != "Owner" {
		t.Errorf("fields: %+v", c.Fields)
	}
	keys := []string{}
	for _, v := range c.Variables {
		keys = append(keys, v.Key+" "+v.Change+" "+v.By)
	}
	if !slices.Equal(keys, []string{"A edited Owner", "C added Owner", "KEY removed Owner"}) {
		t.Errorf("variables: %v", keys)
	}

	// One at a time.
	discardURL := "/services/" + api.ID.String() + "/changes/discard" + q
	if code := call(http.MethodPost, discardURL, map[string]any{"keys": []string{"KEY"}, "paths": []string{"deploy.replicas"}}, nil); code != http.StatusOK {
		t.Fatalf("discard: %d", code)
	}
	if code := call(http.MethodPost, discardURL, map[string]any{"keys": []string{"NOPE"}}, nil); code != http.StatusUnprocessableEntity {
		t.Errorf("discarding an unchanged variable: %d", code)
	}
	vars, err := store.ListVariables(ctx, env.ID, &api.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vars {
		switch v.Key {
		case "KEY":
			if !v.Sealed {
				t.Error("KEY came back unsealed")
			}
		case "A":
			if v.Value != "one" {
				t.Errorf("A was put back too: %q", v.Value)
			}
		}
	}
	inst, err := store.GetInstance(ctx, api.ID, env.ID)
	if err != nil || inst.Config.Deploy.Replicas != 1 {
		t.Errorf("replicas %d, %v", inst.Config.Deploy.Replicas, err)
	}

	// Deployed together, with a note.
	var res deployChangesResponse
	if code := call(http.MethodPost, "/projects/"+p.ID.String()+"/changes/deploy"+q, map[string]any{"message": "  New pricing  "}, &res); code != http.StatusCreated {
		t.Fatalf("deploy: %d %+v", code, res)
	}
	if len(res.Deployments) != 1 || res.Deployments[0].ChangeMessage != "New pricing" || res.ChangeSet.Message != "New pricing" {
		t.Errorf("deploy: %+v", res)
	}
	if len(res.ChangeSet.Summary) != 1 || len(res.ChangeSet.Summary[0].Variables) != 2 || res.ChangeSet.Summary[0].Variables[0].By != "" {
		t.Errorf("summary: %+v", res.ChangeSet.Summary)
	}
	d, err := store.GetDeployment(ctx, res.Deployments[0].ID)
	if err != nil || d.ChangeSetID == nil || *d.ChangeSetID != res.ChangeSet.ID {
		t.Errorf("deployment's set: %+v %v", d.ChangeSetID, err)
	}
	var sets changeSetsResponse
	call(http.MethodGet, "/projects/"+p.ID.String()+"/change-sets"+q, nil, &sets)
	if len(sets.ChangeSets) != 1 || sets.ChangeSets[0].Author != "Owner" || sets.ChangeSets[0].Message != "New pricing" || len(sets.ChangeSets[0].Deployments) != 1 {
		t.Errorf("history: %+v", sets.ChangeSets)
	}
	// The changes stop waiting while their deployment is on its way, and wait again if it fails.
	var after environmentChanges
	call(http.MethodGet, changesURL, nil, &after)
	if len(after.Services) != 0 {
		t.Errorf("changes still waiting while their deployment is queued: %+v", after.Services)
	}
	if err := store.SetDeploymentStatus(ctx, res.Deployments[0].ID, StatusFailed, "test"); err != nil {
		t.Fatal(err)
	}
	call(http.MethodGet, changesURL, nil, &after)
	if len(after.Services) != 1 {
		t.Errorf("changes of a failed deployment do not wait again: %+v", after.Services)
	}

	long := make([]byte, 501)
	for i := range long {
		long[i] = 'x'
	}
	if code := call(http.MethodPost, "/projects/"+p.ID.String()+"/changes/deploy"+q, map[string]any{"message": string(long), "services": []string{api.ID.String()}}, nil); code != http.StatusUnprocessableEntity {
		t.Errorf("a long note: %d", code)
	}
}
