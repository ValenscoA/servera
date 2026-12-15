package agent

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/tayfunerbilen/servera/internal/protocol"
)

// ---- waking a service that sleeps (ADR 0066) ---------------------------------------------------
//
// The edge sends a sleeping service's requests here, with the service in wakeHeader. The agent
// asks the control plane to wake it, waits until the edge serves it again and its containers on
// this server are healthy, then sends the client back to the same address (307 keeps the method
// and the body), which now reaches the service. A browser shows the page loading meanwhile.

// wakeHeader carries "<service id>/<environment id>" from the edge to the agent.
const wakeHeader = "X-Servera-Wake"

// wakeTimeout is how long a request waits for its service; then it gets a page that reloads.
const wakeTimeout = 90 * time.Second

// wakeLimiter asks the control plane at most every few seconds per service.
type wakeLimiter struct {
	mu   sync.Mutex
	last map[string]time.Time
}

func (l *wakeLimiter) allow(target string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.last == nil {
		l.last = map[string]time.Time{}
	}
	if time.Since(l.last[target]) < 3*time.Second {
		return false
	}
	l.last[target] = time.Now()
	return true
}

func (a *Agent) serveWake(w http.ResponseWriter, r *http.Request) {
	// The agent joins every environment network: only the edge may ask, or a container could reach
	// a protected service around the edge's sign-in.
	if !fromEdge(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	target := r.Header.Get(wakeHeader)
	service, env, ok := strings.Cut(target, "/")
	if !ok || service == "" || env == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	host := strings.ToLower(r.Host)
	if h, _, found := strings.Cut(host, ":"); found {
		host = h
	}
	ctx, cancel := context.WithTimeout(r.Context(), wakeTimeout)
	defer cancel()
	for {
		if a.wakes.allow(target) {
			if conn := a.currentConn(); conn != nil {
				_ = conn.Send(ctx, protocol.TypeEvent, "", protocol.Event{Kind: protocol.EventWake, Name: target, At: time.Now()})
			}
		}
		if a.awake(ctx, host, service, env) {
			scheme := r.Header.Get("X-Forwarded-Proto")
			if scheme != "https" {
				scheme = "http"
			}
			w.Header().Set("Cache-Control", "no-store")
			http.Redirect(w, r, scheme+"://"+r.Host+r.URL.RequestURI(), http.StatusTemporaryRedirect)
			return
		}
		select {
		case <-ctx.Done():
			w.Header().Set("Retry-After", "5")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><meta http-equiv="refresh" content="5"><title>Waking up</title>`+
				`<body style="font-family:system-ui;margin:20vh auto;max-width:28rem;text-align:center;color:#555">`+
				`<p>%s is waking up. This page reloads in a moment.</p>`, html.EscapeString(host))
			return
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// awake reports whether the edge serves host again and the service's containers on this server
// are healthy (those on other servers are in the route only once they run).
func (a *Agent) awake(ctx context.Context, host, service, env string) bool {
	routes := a.edgeRoutes.Load()
	if routes == nil {
		return false
	}
	served := false
	for _, rt := range *routes {
		if hostMatches(rt.Host, host) && rt.ServiceID == service {
			served = !rt.Asleep && len(rt.Upstreams) > 0
			break
		}
	}
	if !served {
		return false
	}
	a.desiredMu.Lock()
	ds := a.desired
	a.desiredMu.Unlock()
	if ds == nil {
		return false
	}
	deps := map[string]bool{}
	for _, wl := range ds.Workloads {
		if wl.ServiceID == service && wl.EnvironmentID == env {
			deps[wl.DeploymentID] = true
		}
	}
	if len(deps) == 0 {
		return true // it runs on another server
	}
	sts, err := a.runtime.Status(ctx)
	if err != nil {
		return false
	}
	for _, st := range sts {
		if deps[st.DeploymentID] && st.State == protocol.StateHealthy {
			return true
		}
	}
	return false
}
