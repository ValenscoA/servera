package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/moby/moby/client"

	"github.com/tayfunerbilen/servera/internal/protocol"
)

// Liveness checks (ADR 0052). The health check decides when a new deployment takes traffic; once
// it has, nothing noticed a process that hangs or deadlocks while it keeps running. A workload with
// liveness on is checked again every livenessEvery after it is healthy. After livenessFailures
// failures in a row it is restarted, as its restart policy allows: on-failure and always restart it
// up to its maximum, never (and a database under automatic takeover, whose supervisor decides) does
// not. One that is not restarted is reported unresponsive, which the control plane treats as a
// crash, and healthy again once it answers.

var (
	livenessEvery    = 20 * time.Second
	livenessFailures = 3
	// livenessForgive: a workload that has passed for this long is forgiven its earlier restarts, so
	// a rare hang never uses up the policy's maximum for good.
	livenessForgive = 30 * time.Minute
)

// livenessSpec is what a workload's watcher checks: a different one restarts the watcher.
func livenessSpec(w protocol.Workload) string {
	hc := w.Healthcheck
	if hc == nil || !hc.Liveness {
		return ""
	}
	return fmt.Sprintf("%s|%s|%d|%s|%d", hc.Path, hc.Command, w.Port, w.Restart, w.MaxRestarts)
}

// syncLivenessLocked starts, stops or restarts a healthy workload's watcher to match w. r.mu is held.
func (r *Runtime) syncLivenessLocked(h *healthState, w protocol.Workload) {
	spec := livenessSpec(w)
	if spec == h.liveSpec && (spec == "") == (h.liveCancel == nil) {
		return
	}
	if h.liveCancel != nil {
		h.liveCancel()
		h.liveCancel = nil
	}
	h.liveSpec = spec
	if spec == "" {
		if h.unresponsive {
			// Liveness turned off: nothing says it is unresponsive any more.
			h.unresponsive, h.healthy, h.detail = false, true, ""
		}
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.liveCancel = cancel
	go r.watchLiveness(ctx, w, h)
}

func (r *Runtime) watchLiveness(ctx context.Context, w protocol.Workload, h *healthState) {
	failures := 0
	passingSince := time.Now()
	t := time.NewTicker(livenessEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		insp, err := r.docker.ContainerInspect(ctx, w.Name, client.ContainerInspectOptions{})
		if err != nil || insp.Container.State == nil || !insp.Container.State.Running {
			// Stopped or restarting: a crash is Docker's to restart and the status's to report.
			failures = 0
			continue
		}
		_, err = r.probe(ctx, w, w.WaitForPort)
		if ctx.Err() != nil {
			return
		}
		r.mu.Lock()
		if r.health[w.Name] != h {
			r.mu.Unlock()
			return // replaced: a new deployment, or the workload is gone
		}
		if err == nil {
			failures = 0
			if h.unresponsive {
				r.log.Info("liveness check passes again", "name", w.Name)
				h.unresponsive, h.healthy, h.detail = false, true, ""
				passingSince = time.Now()
			}
			if h.liveRestarts > 0 && time.Since(passingSince) > livenessForgive {
				h.liveRestarts = 0
			}
			r.mu.Unlock()
			continue
		}
		failures++
		if failures < livenessFailures || h.unresponsive {
			if h.unresponsive {
				h.detail = "not responding: " + err.Error()
			}
			r.mu.Unlock()
			continue
		}
		restart := livenessMayRestart(w, h.liveRestarts)
		if !restart {
			h.unresponsive, h.healthy = true, false
			h.detail = "not responding: " + err.Error()
			r.log.Warn("workload unresponsive", "name", w.Name, "err", err)
			r.mu.Unlock()
			continue
		}
		h.liveRestarts++
		// Back to starting: the startup check decides when it is healthy, and starts a new
		// watcher then.
		h.healthy, h.detail = false, fmt.Sprintf("restarted: not responding (%v)", err)
		stop := h.liveCancel
		h.liveCancel, h.liveSpec = nil, ""
		r.mu.Unlock()
		if stop != nil {
			stop()
		}
		r.log.Warn("restarting unresponsive workload", "name", w.Name, "err", err)
		timeout := max(w.StopTimeout, 10)
		if _, rerr := r.docker.ContainerRestart(context.Background(), w.Name, client.ContainerRestartOptions{Timeout: &timeout}); rerr != nil {
			r.log.Warn("restart unresponsive workload", "name", w.Name, "err", rerr)
		}
		r.ensureHealthCheck(context.Background(), w)
		return
	}
}

// livenessMayRestart says whether the restart policy lets the watcher restart a workload that
// stopped answering, after made restarts of its own.
func livenessMayRestart(w protocol.Workload, made int) bool {
	switch w.Restart {
	case "never", "supervised":
		return false
	}
	limit := w.MaxRestarts
	if limit <= 0 {
		limit = 10
	}
	return made < limit
}
