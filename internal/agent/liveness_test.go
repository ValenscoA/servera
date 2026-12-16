package agent

import (
	"testing"

	"github.com/servera-build/servera/internal/protocol"
)

func TestLivenessMayRestart(t *testing.T) {
	cases := []struct {
		policy string
		max    int
		made   int
		want   bool
	}{
		{"on-failure", 3, 2, true},
		{"on-failure", 3, 3, false},
		{"on-failure", 0, 9, true}, // the default maximum is 10
		{"on-failure", 0, 10, false},
		{"always", 0, 5, true},
		{"never", 10, 0, false},
		{"supervised", 10, 0, false}, // a database under automatic takeover: its supervisor decides
	}
	for _, tc := range cases {
		w := protocol.Workload{Restart: tc.policy, MaxRestarts: tc.max}
		if got := livenessMayRestart(w, tc.made); got != tc.want {
			t.Errorf("%s max %d after %d: got %v", tc.policy, tc.max, tc.made, got)
		}
	}
}

// The watcher restarts when what it checks changes, and not otherwise.
func TestLivenessSpec(t *testing.T) {
	w := protocol.Workload{Port: 8080, Restart: "on-failure", Healthcheck: &protocol.Healthcheck{Path: "/health"}}
	if livenessSpec(w) != "" {
		t.Error("a watcher without liveness on")
	}
	w.Healthcheck.Liveness = true
	a := livenessSpec(w)
	w.Healthcheck.Timeout = 60 // the startup timeout is not the watcher's
	if livenessSpec(w) != a {
		t.Error("the startup timeout restarted the watcher")
	}
	w.Healthcheck.Path = "/ready"
	if livenessSpec(w) == a {
		t.Error("a new path kept the old watcher")
	}
}
