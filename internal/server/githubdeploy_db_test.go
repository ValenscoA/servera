package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/servera-build/servera/internal/model"
)

// A deployment from GitHub is a check run named like its old commit status and, for a service with
// an address, a GitHub deployment whose success links the site; without the permissions, GitHub's
// refusal sends it back to commit statuses (ADR 0064).
func TestGitHubDeploymentReports(t *testing.T) {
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
	if _, err := store.CreateDomain(ctx, sv.ID, env.ID, "*.example.com", "custom", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateDomain(ctx, sv.ID, env.ID, "shop.example.com", "custom", nil); err != nil {
		t.Fatal(err)
	}
	cfg := model.ServiceConfig{Source: model.SourceConfig{Type: model.SourceRepo, Repo: "acme/shop"}}
	dep := Deployment{ServiceID: sv.ID, EnvironmentID: env.ID, Status: StatusQueued, Trigger: "push", Config: cfg,
		Source: DeploymentSource{Repo: "acme/shop", Commit: "abc123"}}
	if err := store.CreateDeployment(ctx, &dep); err != nil {
		t.Fatal(err)
	}

	type call struct {
		Method, Path string
		Body         map[string]any
	}
	var mu sync.Mutex
	var calls []call
	refuse := false
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		mu.Lock()
		calls = append(calls, call{r.Method, r.URL.Path, body})
		mu.Unlock()
		if refuse {
			http.Error(w, `{"message":"Resource not accessible by integration"}`, http.StatusForbidden)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/repos/acme/shop/check-runs":
			_, _ = w.Write([]byte(`{"id":77}`))
		case r.Method == http.MethodPost && r.URL.Path == "/repos/acme/shop/deployments":
			_, _ = w.Write([]byte(`{"id":88}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer gh.Close()
	old := githubAPI
	githubAPI = gh.URL
	defer func() { githubAPI = old }()

	srv := &Server{store: store, log: slog.New(slog.DiscardHandler), cfg: Config{PanelDomain: "servera.example.com"}}
	srv.github = newGHClient(srv)
	repo := githubRepoRef{owner: "acme", name: "shop", auth: "Bearer t"}
	report := func(state, description string) bool {
		r := hostReport{dep: dep, sv: sv, env: env, state: state, description: description, context: "servera/web (production)",
			target: "https://servera.example.com/projects/x?service=y", address: srv.serviceAddress(ctx, sv.ID, env.ID)}
		ok := srv.reportCheckRun(ctx, repo, r)
		srv.reportGitHubDeployment(ctx, repo, r)
		return ok
	}

	if !report("pending", "Building") {
		t.Fatal("the check run was refused")
	}
	if !report("success", "Deployed") {
		t.Fatal("the check run was refused")
	}
	want := []string{
		"POST /repos/acme/shop/check-runs",
		"POST /repos/acme/shop/deployments",
		"POST /repos/acme/shop/deployments/88/statuses",
		"PATCH /repos/acme/shop/check-runs/77",
		"POST /repos/acme/shop/deployments/88/statuses",
	}
	var got []string
	for _, c := range calls {
		got = append(got, c.Method+" "+c.Path)
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("calls:\n%s", strings.Join(got, "\n"))
	}
	if c := calls[0].Body; c["name"] != "servera/web (production)" || c["head_sha"] != "abc123" || c["status"] != "in_progress" {
		t.Errorf("check run: %v", c)
	}
	if d := calls[1].Body; d["environment"] != "production – web" || d["ref"] != "abc123" || d["production_environment"] != true ||
		len(d["required_contexts"].([]any)) != 0 {
		t.Errorf("deployment: %v", d)
	}
	if st := calls[2].Body; st["state"] != "in_progress" {
		t.Errorf("first state: %v", st)
	}
	if c := calls[3].Body; c["status"] != "completed" || c["conclusion"] != "success" {
		t.Errorf("completed check: %v", c)
	}
	// The site is the domain that is one name, not the wildcard.
	if st := calls[4].Body; st["state"] != "success" || st["environment_url"] != "https://shop.example.com" {
		t.Errorf("live state: %v", st)
	}
	if d, c, _ := store.DeploymentGitHub(ctx, dep.ID); d != 88 || c != 77 {
		t.Errorf("stored ids: %d %d", d, c)
	}

	// Without the permissions: the check run is refused (the caller posts a commit status), and the
	// refusal is remembered rather than asked again for every deployment.
	other := githubRepoRef{owner: "acme", name: "other", auth: "Bearer t"}
	refuse = true
	r := hostReport{dep: Deployment{ID: dep.ID, Source: dep.Source}, sv: sv, env: env, state: "pending", context: "c", target: "x"}
	if srv.reportCheckRun(ctx, other, r) {
		t.Fatal("a refused check run counted as reported")
	}
	n := len(calls)
	if srv.reportCheckRun(ctx, other, r) || len(calls) != n {
		t.Fatal("asked again after a refusal")
	}
}

// A failed build's log reaches GitHub only when the project shows it and the repository is
// private, with sealed values masked (ADR 0064).
func TestFailedBuildLogOnGitHub(t *testing.T) {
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
	if err := store.UpsertVariablesSealing(ctx, p.ID, env.ID, &sv.ID, map[string]string{"API_KEY": "sk-live-secret-value", "MODE": "production",
		"DATABASE_URL": "postgresql://app:db-pass-1@db:5432/app", "STRIPE_SECRET": "whsec_plain"}, nil, []string{"API_KEY"}); err != nil {
		t.Fatal(err)
	}
	dep := Deployment{ServiceID: sv.ID, EnvironmentID: env.ID, Status: StatusQueued, Trigger: "push",
		Config: model.ServiceConfig{Source: model.SourceConfig{Type: model.SourceRepo, Repo: "acme/shop"}}, Source: DeploymentSource{Commit: "abc"}}
	if err := store.CreateDeployment(ctx, &dep); err != nil {
		t.Fatal(err)
	}
	var lines []LogLine
	for i := range 60 {
		lines = append(lines, LogLine{Line: "step " + string(rune('A'+i%26))})
	}
	lines = append(lines, LogLine{Line: "connecting to postgresql://app:db-pass-1@db:5432/app with whsec_plain"},
		LogLine{Line: "\x1b[31merror:\x1b[0m bad key sk-live-secret-value in production"})
	if err := store.AppendLogs(ctx, dep.ID, "build", lines); err != nil {
		t.Fatal(err)
	}

	private := false
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]bool{"private": private})
	}))
	defer gh.Close()
	old := githubAPI
	githubAPI = gh.URL
	defer func() { githubAPI = old }()
	srv := &Server{store: store, log: slog.New(slog.DiscardHandler)}
	srv.github = newGHClient(srv)
	repo := githubRepoRef{owner: "acme", name: "shop", auth: "Bearer t"}
	r := hostReport{dep: dep, sv: sv, env: env, state: "failure"}

	if got := srv.failedBuildLog(ctx, repo, r); got != "" {
		t.Fatalf("shown while the project does not show it: %q", got)
	}
	if err := store.SetProjectGitHubBuildLogs(ctx, p.ID, true); err != nil {
		t.Fatal(err)
	}
	if got := srv.failedBuildLog(ctx, repo, r); got != "" {
		t.Fatalf("shown for a public repository: %q", got)
	}
	private = true
	got := srv.failedBuildLog(ctx, repo, r)
	if !strings.Contains(got, "error: bad key •••• in production") || !strings.Contains(got, "connecting to •••• with ••••") ||
		strings.Contains(got, "sk-live") || strings.Contains(got, "db-pass") || strings.Contains(got, "whsec") || strings.Contains(got, "\x1b") {
		t.Fatalf("log: %q", got)
	}
	if n := strings.Count(got, "\n") - 4; n != failedBuildLogLines-1 || !strings.HasPrefix(got, "The last 50 lines") {
		t.Fatalf("%d lines: %q", n, got)
	}
}
