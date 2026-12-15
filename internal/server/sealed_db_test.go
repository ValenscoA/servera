package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// A sealed value reaches deployments and nothing else: not the variables, not a resolved value that
// references it, from this service or another, not a copy of the environment (ADR 0051).
func TestSealedVariables(t *testing.T) {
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
	web, err := store.CreateService(ctx, NewService{ProjectID: p.ID, Name: "web", Kind: "app"})
	if err != nil {
		t.Fatal(err)
	}
	token, hash := newToken(tokenPrefix)
	if _, err := store.CreateAPIToken(ctx, owner.ID, "test", hash, token[:8]); err != nil {
		t.Fatal(err)
	}
	srv := &Server{store: store}
	mux := srv.routes()
	call := func(method, path string, body any) (int, string) {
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
		return rec.Code, rec.Body.String()
	}
	const secret = "sk_live_very-secret-value"
	q := "?environment=" + env.ID.String()
	apiVars := "/services/" + api.ID.String() + "/variables" + q

	code, body := call(http.MethodPatch, apiVars, map[string]any{
		"set":  map[string]string{"API_KEY": secret, "URL": "https://user:${{API_KEY}}@pay.example.com", "PLAIN": "hello"},
		"seal": []string{"API_KEY"},
	})
	if code != http.StatusNoContent {
		t.Fatalf("set and seal: %d %s", code, body)
	}
	if code, body := call(http.MethodPatch, "/services/"+web.ID.String()+"/variables"+q, map[string]any{
		"set": map[string]string{"PAY_KEY": "${{api.API_KEY}}"},
	}); code != http.StatusNoContent {
		t.Fatalf("reference: %d %s", code, body)
	}

	var got serviceVariables
	code, body = call(http.MethodGet, apiVars, nil)
	_ = json.Unmarshal([]byte(body), &got)
	if code != http.StatusOK || strings.Contains(body, secret) {
		t.Fatalf("the service's variables show the secret: %d %s", code, body)
	}
	if !slices.Equal(got.Sealed, []string{"API_KEY", "URL"}) || got.Resolved["PLAIN"] != "hello" {
		t.Errorf("sealed %v, resolved %v", got.Sealed, got.Resolved)
	}
	for _, v := range got.Variables {
		if v.Key == "API_KEY" && (!v.Sealed || v.Value != "") {
			t.Errorf("API_KEY returned as %+v", v)
		}
	}
	code, body = call(http.MethodGet, "/services/"+web.ID.String()+"/variables"+q, nil)
	if code != http.StatusOK || strings.Contains(body, secret) || !strings.Contains(body, `"sealed":["PAY_KEY"]`) {
		t.Fatalf("another service's reference shows the secret: %d %s", code, body)
	}

	// Deployments get it.
	env1, _, err := srv.ResolvedEnv(ctx, p.ID, env.ID, web.ID, nil)
	if err != nil || env1["PAY_KEY"] != secret {
		t.Fatalf("a deployment would get %q, %v", env1["PAY_KEY"], err)
	}

	// Setting it again keeps it sealed; sealing what is not there is refused.
	if code, _ := call(http.MethodPatch, apiVars, map[string]any{"set": map[string]string{"API_KEY": "rotated"}}); code != http.StatusNoContent {
		t.Fatal("update of a sealed variable refused")
	}
	if vars, _ := store.ListVariables(ctx, env.ID, &api.ID, false); !slices.ContainsFunc(vars, func(v Variable) bool { return v.Key == "API_KEY" && v.Sealed && v.Value == "rotated" }) {
		t.Errorf("after an update: %+v", vars)
	}
	if code, _ := call(http.MethodPatch, apiVars, map[string]any{"seal": []string{"NOT_THERE"}}); code != http.StatusUnprocessableEntity {
		t.Errorf("sealing a missing variable: %d", code)
	}

	// Shared variables seal too.
	shared := "/projects/" + p.ID.String() + "/shared-variables" + q
	if code, body := call(http.MethodPatch, shared, map[string]any{"set": map[string]string{"WEBHOOK_SECRET": secret}, "seal": []string{"WEBHOOK_SECRET"}}); code != http.StatusNoContent {
		t.Fatalf("shared: %d %s", code, body)
	}
	if code, body := call(http.MethodGet, shared, nil); code != http.StatusOK || strings.Contains(body, secret) {
		t.Fatalf("shared variables show the secret: %d %s", code, body)
	}

	// A copy of the environment, as a preview is made, leaves sealed variables behind.
	copied, err := store.CreateEnvironment(ctx, p.ID, "pr-1", &env.ID)
	if err != nil {
		t.Fatal(err)
	}
	all, err := store.ListVariables(ctx, copied.ID, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	keys := []string{}
	for _, v := range all {
		keys = append(keys, v.Key)
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"PAY_KEY", "PLAIN", "URL"}) {
		t.Errorf("the copy has %v", keys)
	}
}
