package server

import (
	"bufio"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/servera-build/servera/internal/protocol"
)

func TestRuntimeLogsEndToEndWriterToSSE(t *testing.T) {
	store := newTestStore(t)
	ctx := t.Context()
	owner, ws, err := store.CreateOwner(ctx, "logstream@example.com", "Owner", hashPassword("secret-pass-123"))
	if err != nil {
		t.Fatal(err)
	}
	proj, env, err := store.CreateProject(ctx, ws.ID, "demo", "")
	if err != nil {
		t.Fatal(err)
	}
	svc, err := store.CreateService(ctx, NewService{ProjectID: proj.ID, Name: "api", Kind: "app"})
	if err != nil {
		t.Fatal(err)
	}
	sess := "logstream-sess-" + uuid.NewString()
	if err := store.CreateSession(ctx, hashToken(sess), owner.ID, time.Now().Add(time.Hour), "test", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}

	s := &Server{
		store:          store,
		log:            slog.New(slog.DiscardHandler),
		logQueue:       make(chan []protocol.ShippedLog, 64),
		logFlush:       50 * time.Millisecond,
		logFallback:    time.Hour, // prove delivery is driven by logFeed, not fallback polling
		loginLimiter:   newLimiter(100, time.Minute),
		accountLimiter: newLimiter(100, time.Minute),
		cfg:            Config{Version: "v-test", PanelDomain: "servera.test"},
	}
	writerCtx, cancelWriter := context.WithCancel(ctx)
	defer cancelWriter()
	go s.runLogWriter(writerCtx)

	// Add a slow subscriber that never reads its channel; runLogWriter must never stall on it.
	_, slowUnsub := s.logsSignal().subscribe(logKey{serviceID: svc.ID, environmentID: env.ID})
	defer slowUnsub()

	ts := httptest.NewServer(s.routes())
	defer ts.Close()

	streamCtx, cancelStream := context.WithCancel(ctx)
	defer cancelStream()
	req, err := http.NewRequestWithContext(streamCtx, http.MethodGet,
		fmt.Sprintf("%s/api/v1/services/%s/logs?environment=%s&tail=10", ts.URL, svc.ID, env.ID), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: sess})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	got := make(chan string, 16)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			if line := sc.Text(); strings.HasPrefix(line, "data: ") {
				got <- line
			}
		}
	}()

	// Initial empty tail event.
	select {
	case <-got:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for initial tail event")
	}

	// Ship multiple batches; slow subscriber never drains, active SSE stream receives every line promptly.
	for i := range 3 {
		marker := fmt.Sprintf("e2e-line-%d", i)
		start := time.Now()
		s.ingestLogs([]protocol.ShippedLog{{
			TS:            time.Now().UTC(),
			EnvironmentID: env.ID.String(),
			ServiceID:     svc.ID.String(),
			Stream:        "stdout",
			Line:          marker,
		}})
		found := false
		deadline := time.After(2 * time.Second)
		for !found {
			select {
			case msg := <-got:
				if strings.Contains(msg, marker) {
					found = true
					if d := time.Since(start); d > 500*time.Millisecond {
						t.Fatalf("line %q took %v (expected prompt delivery after 50ms flush)", marker, d)
					}
				}
			case <-deadline:
				t.Fatalf("timed out waiting for %q on SSE stream", marker)
			}
		}
	}

	// Verify idle stream executes zero follow-up queries against Postgres while open.
	readScans := func() int64 {
		_, _ = store.db.Exec(ctx, `SELECT pg_stat_force_next_flush()`)
		time.Sleep(40 * time.Millisecond)
		var v int64
		_ = store.db.QueryRow(ctx, `SELECT pg_stat_clear_snapshot()`).Scan(new(any))
		_ = store.db.QueryRow(ctx, `SELECT COALESCE(seq_scan+idx_scan,0) FROM pg_stat_user_tables WHERE relname='service_logs'`).Scan(&v)
		return v
	}
	before := readScans()
	time.Sleep(1500 * time.Millisecond)
	after := readScans()
	if after != before {
		t.Fatalf("expected 0 Postgres scans while stream is idle, got %d", after-before)
	}

	// Unrelated service writes must not spuriously wake or emit into this stream.
	otherSvc, err := store.CreateService(ctx, NewService{ProjectID: proj.ID, Name: "worker", Kind: "app"})
	if err != nil {
		t.Fatal(err)
	}
	s.ingestLogs([]protocol.ShippedLog{{
		TS:            time.Now().UTC(),
		EnvironmentID: env.ID.String(),
		ServiceID:     otherSvc.ID.String(),
		Stream:        "stdout",
		Line:          "other-service-line",
	}})
	time.Sleep(250 * time.Millisecond)
	select {
	case msg := <-got:
		t.Fatalf("unexpected SSE message from unrelated service: %s", msg)
	default:
	}
}
