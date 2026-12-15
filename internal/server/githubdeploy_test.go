package server

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

// A deployment's reports reach its Git host in the order they were made, while two deployments'
// go at the same time (ADR 0064).
func TestKeyedQueueKeepsOrder(t *testing.T) {
	q := &keyedQueue{tails: map[uuid.UUID]chan struct{}{}}
	a, b := uuid.New(), uuid.New()
	var mu sync.Mutex
	var got []string
	var wg sync.WaitGroup
	for i := range 20 {
		for _, k := range []uuid.UUID{a, b} {
			wg.Add(1)
			q.run(k, func() {
				defer wg.Done()
				time.Sleep(time.Duration((20-i)%3) * time.Millisecond) // later ones would finish first
				mu.Lock()
				got = append(got, fmt.Sprintf("%s%d", map[uuid.UUID]string{a: "a", b: "b"}[k], i))
				mu.Unlock()
			})
		}
	}
	wg.Wait()
	for _, k := range []string{"a", "b"} {
		var seq []string
		for _, g := range got {
			if strings.HasPrefix(g, k) {
				seq = append(seq, g)
			}
		}
		for i, g := range seq {
			if g != fmt.Sprintf("%s%d", k, i) {
				t.Fatalf("%s out of order: %v", k, seq)
			}
		}
	}
	// A lane is forgotten just after its last function returns: give it a moment, under the lock.
	left := func() int {
		q.mu.Lock()
		defer q.mu.Unlock()
		return len(q.tails)
	}
	for deadline := time.Now().Add(2 * time.Second); left() != 0 && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	if n := left(); n != 0 {
		t.Fatalf("finished keys kept: %d", n)
	}
}

func TestGitHubRefused(t *testing.T) {
	for _, c := range []struct {
		err  error
		want bool
	}{
		{&githubError{Status: 403}, true},
		{fmt.Errorf("wrapped: %w", &githubError{Status: 404}), true},
		{&githubError{Status: 422}, false},
		{errors.New("timeout"), false},
		{nil, false},
	} {
		if got := githubRefused(c.err); got != c.want {
			t.Errorf("%v: %v", c.err, got)
		}
	}
	if githubEnvironment("production", "web") != "production – web" {
		t.Fatal(githubEnvironment("production", "web"))
	}
}

// Wait for CI leaves out Servera's own check runs and statuses: a service must not wait for
// another service's deployment of the same commit (ADR 0064).
func TestGitHubCommitChecksLeaveOutServera(t *testing.T) {
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/check-runs") {
			_, _ = w.Write([]byte(`{"check_runs":[{"name":"test","status":"completed","conclusion":"success"},
				{"name":"servera/api (production)","status":"completed","conclusion":"failure"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"statuses":[{"context":"servera/web (production)","state":"pending"},{"context":"lint","state":"success"}]}`))
	}))
	defer gh.Close()
	old := githubAPI
	githubAPI = gh.URL
	defer func() { githubAPI = old }()
	srv := &Server{}
	srv.github = newGHClient(srv)
	checks, err := (&githubHost{s: srv, repo: "acme/shop"}).commitChecks(t.Context(), "abc")
	if err != nil || len(checks) != 2 || checks[0].Name != "test" || checks[1].Name != "lint" {
		t.Fatalf("checks: %+v %v", checks, err)
	}
}

// A private app is hidden from anonymous lookups: GitHub's 404 says it installs only on its
// owner's account; a failure says nothing.
func TestGitHubAppPublic(t *testing.T) {
	status := http.StatusOK
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("the lookup must be anonymous")
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer gh.Close()
	old := githubAPI
	githubAPI = gh.URL
	defer func() { githubAPI = old }()
	for _, c := range []struct {
		status int
		want   string
	}{{http.StatusOK, "true"}, {http.StatusNotFound, "false"}, {http.StatusBadGateway, "unknown"}} {
		srv := &Server{}
		srv.github = newGHClient(srv)
		status = c.status
		got := "unknown"
		if p := srv.github.appPublic(t.Context(), "my-app"); p != nil {
			got = fmt.Sprint(*p)
		}
		if got != c.want {
			t.Errorf("%d: %s, want %s", c.status, got, c.want)
		}
	}
}

// "All accounts" covers the accounts the administrator approved; an account that installed a
// public app by itself is in no workspace until then, unless a workspace was given it by name.
func TestGitHubGrantApproval(t *testing.T) {
	all := githubGrant{githubAll: true, approvedKey("Acme"): true}
	if !all.account("acme") || all.account("stranger") {
		t.Fatal("all accounts")
	}
	named := githubGrant{"stranger": true}
	if !named.account("Stranger") || named.account("acme") {
		t.Fatal("named accounts")
	}
	if !all.token() {
		t.Fatal("the static token is still every account's")
	}
}
