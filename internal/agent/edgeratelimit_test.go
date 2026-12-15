package agent

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tayfunerbilen/servera/internal/protocol"
)

func TestEdgeRateLimit(t *testing.T) {
	e := &Edge{}
	routes := []protocol.Route{
		{Host: "api.example.com", Upstreams: []string{"a:80"}, TLS: "acme", AuthURL: "http://servera-server:8080/api/edge/check",
			RateLimit: &protocol.RateLimit{Requests: 100, WindowSeconds: 60}},
		{Host: "web.example.com", Upstreams: []string{"b:80"}, TLS: "acme"},
	}
	cfg := e.render(routes)
	srv := cfg["apps"].(obj)["http"].(obj)["servers"].(obj)["https"].(obj)
	var api, web []obj
	for _, r := range srv["routes"].([]obj) {
		m, _ := r["match"].([]obj)
		if len(m) == 0 {
			continue
		}
		switch m[0]["host"].([]string)[0] {
		case "api.example.com":
			api = r["handle"].([]obj)
		case "web.example.com":
			web = r["handle"].([]obj)
		}
	}
	// The limit comes first, before sign-in and the service.
	if len(api) != 3 || api[0]["handler"] != "rate_limit" || api[1]["handler"] != "reverse_proxy" {
		t.Fatalf("api handlers: %v", api)
	}
	zone := api[0]["rate_limits"].(obj)["api.example.com"].(obj)
	if zone["key"] != "{http.vars.client_ip}" || zone["window"] != "60s" || zone["max_events"] != 100 {
		t.Fatalf("zone %v", zone)
	}
	if len(web) != 1 {
		t.Fatalf("an unlimited route got %d handlers", len(web))
	}
	// Cloudflare's word for the client is taken only from Cloudflare.
	if srv["client_ip_headers"].([]string)[0] != "Cf-Connecting-Ip" || len(srv["trusted_proxies"].(obj)["ranges"].([]string)) != 22 {
		t.Fatalf("trusted proxies: %v %v", srv["client_ip_headers"], srv["trusted_proxies"])
	}
	plain, _ := json.Marshal(e.renderWith(routes, false))
	if strings.Contains(string(plain), "rate_limit") || !strings.Contains(string(plain), "api.example.com") {
		t.Fatal("without limits: the routes stay, the limits go")
	}
}

// Stock Caddy refuses a configuration with a rate limit: the edge loads the routes without their
// limits, and says so on every apply until the configuration changes.
func TestEdgeWithoutRateLimitModule(t *testing.T) {
	var loaded []string
	admin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), `"rate_limit"`) {
			http.Error(w, `{"error":"loading new config: http.handlers.rate_limit: unknown module"}`, http.StatusBadRequest)
			return
		}
		loaded = append(loaded, string(body))
	}))
	defer admin.Close()
	e := NewEdge(admin.URL, "", "")
	routes := []protocol.Route{{Host: "api.example.com", Upstreams: []string{"a:80"}, TLS: "none", RateLimit: &protocol.RateLimit{Requests: 5, WindowSeconds: 1}}}
	err := e.Apply(context.Background(), routes)
	if err == nil || !strings.Contains(err.Error(), "no rate limit module") || len(loaded) != 1 || !strings.Contains(loaded[0], "api.example.com") {
		t.Fatalf("err %v, loaded %d", err, len(loaded))
	}
	if err := e.Apply(context.Background(), routes); err == nil || len(loaded) != 1 {
		t.Fatalf("again: err %v, loaded %d", err, len(loaded))
	}
	// Without limits, nothing is degraded.
	if err := e.Apply(context.Background(), []protocol.Route{{Host: "api.example.com", Upstreams: []string{"a:80"}, TLS: "none"}}); err != nil || len(loaded) != 2 {
		t.Fatalf("plain: err %v, loaded %d", err, len(loaded))
	}
}
