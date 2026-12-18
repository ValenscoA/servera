package server

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

type memLogStore struct {
	mu      sync.Mutex
	lines   []storedLine
	nextID  int64
	queries atomic.Int64
	onTail  func() // optional hook invoked during initial tail read
}

func (m *memLogStore) append(line string) storedLine {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	l := storedLine{
		ID:     m.nextID,
		TS:     time.Now().UTC(),
		Stream: "stdout",
		Level:  "info",
		Line:   line,
	}
	m.lines = append(m.lines, l)
	return l
}

func (m *memLogStore) query(_ context.Context, _, _ uuid.UUID, afterTS time.Time, afterID int64, limit int, newest bool) ([]storedLine, error) {
	m.queries.Add(1)
	if newest && m.onTail != nil {
		m.onTail()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if newest {
		start := len(m.lines) - limit
		if start < 0 {
			start = 0
		}
		out := make([]storedLine, len(m.lines)-start)
		copy(out, m.lines[start:])
		return out, nil
	}
	var out []storedLine
	for _, l := range m.lines {
		if l.TS.After(afterTS) || (l.TS.Equal(afterTS) && l.ID > afterID) {
			out = append(out, l)
			if len(out) == limit {
				break
			}
		}
	}
	return out, nil
}

func openStreamTestServer(t *testing.T, s *Server, svID, envID uuid.UUID) (<-chan []storedLine, func()) {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "no flusher", http.StatusInternalServerError)
			return
		}
		s.streamRuntimeLogs(w, r, fl, svID, envID, 200)
	}))
	ctx, cancel := context.WithCancel(t.Context())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL, nil)
	if err != nil {
		ts.Close()
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		cancel()
		ts.Close()
		t.Fatal(err)
	}
	batches := make(chan []storedLine, 64)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer resp.Body.Close()
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for sc.Scan() {
			line := sc.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			var ls []storedLine
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ls); err == nil {
				batches <- ls
			}
		}
	}()
	cleanup := func() {
		cancel()
		<-done
		ts.Close()
	}
	return batches, cleanup
}

func waitBatch(t *testing.T, ch <-chan []storedLine, timeout time.Duration) []storedLine {
	t.Helper()
	select {
	case b := <-ch:
		return b
	case <-time.After(timeout):
		t.Fatalf("timed out after %v waiting for SSE batch", timeout)
		return nil
	}
}

func TestLogFeedCoalesceAndNonBlocking(t *testing.T) {
	var feed logFeed
	keyA := logKey{serviceID: uuid.New(), environmentID: uuid.New()}
	keyB := logKey{serviceID: uuid.New(), environmentID: keyA.environmentID}

	// Slow subscriber that never drains its channel must never block notify.
	slowCh, slowUnsub := feed.subscribe(keyA)
	defer slowUnsub()
	otherCh, otherUnsub := feed.subscribe(keyB)
	defer otherUnsub()

	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 200 {
					feed.notify(keyA)
				}
			}()
		}
		wg.Wait()
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("notify blocked on slow subscriber")
	}

	// Repeated signals coalesce into a single buffered wake-up.
	select {
	case <-slowCh:
	default:
		t.Fatal("expected coalesced signal")
	}
	select {
	case <-slowCh:
		t.Fatal("expected only one coalesced signal in buffer")
	default:
	}

	// Unrelated key must not receive signals.
	select {
	case <-otherCh:
		t.Fatal("unrelated (service, environment) key was woken")
	default:
	}

	// Unsubscribe is idempotent and cleans up empty map buckets.
	slowUnsub()
	slowUnsub()
	otherUnsub()
	feed.mu.Lock()
	remaining := len(feed.subs)
	feed.mu.Unlock()
	if remaining != 0 {
		t.Fatalf("expected 0 remaining buckets after unsubscribe, got %d", remaining)
	}
}

func TestRuntimeLogsWakesImmediatelyWithoutFallback(t *testing.T) {
	mem := &memLogStore{}
	svID, envID := uuid.New(), uuid.New()
	s := &Server{
		logFallback:    time.Hour, // fallback must not fire during this test
		serviceLinesFn: mem.query,
	}
	batches, cleanup := openStreamTestServer(t, s, svID, envID)
	defer cleanup()

	if init := waitBatch(t, batches, time.Second); len(init) != 0 {
		t.Fatalf("expected empty initial tail, got %d lines", len(init))
	}

	mem.append("hello after write")
	start := time.Now()
	s.logsSignal().notify(logKey{serviceID: svID, environmentID: envID})

	got := waitBatch(t, batches, 500*time.Millisecond)
	if len(got) != 1 || got[0].Line != "hello after write" {
		t.Fatalf("unexpected batch: %+v", got)
	}
	if elapsed := time.Since(start); elapsed > 250*time.Millisecond {
		t.Fatalf("expected prompt delivery on signal, took %v", elapsed)
	}
}

func TestRuntimeLogsIdleStreamMakesNoQueries(t *testing.T) {
	mem := &memLogStore{}
	svID, envID := uuid.New(), uuid.New()
	s := &Server{
		serviceLinesFn: mem.query, // default 15s fallback
	}
	batches, cleanup := openStreamTestServer(t, s, svID, envID)
	defer cleanup()

	_ = waitBatch(t, batches, time.Second)
	if q := mem.queries.Load(); q != 1 {
		t.Fatalf("expected 1 initial tail query, got %d", q)
	}

	// Wait longer than the old 1-second polling interval; idle stream must make zero queries.
	time.Sleep(2200 * time.Millisecond)
	if q := mem.queries.Load(); q != 1 {
		t.Fatalf("idle stream ran %d extra queries (expected 0)", q-1)
	}
}

func TestRuntimeLogsSubscribeBeforeTailNoGap(t *testing.T) {
	mem := &memLogStore{}
	svID, envID := uuid.New(), uuid.New()
	s := &Server{
		logFallback:    time.Hour,
		serviceLinesFn: mem.query,
	}
	// Simulate a write + signal landing after subscribe() while the initial tail query is in flight.
	var once sync.Once
	mem.onTail = func() {
		once.Do(func() {
			go func() {
				time.Sleep(15 * time.Millisecond)
				mem.append("written during tail")
				s.logsSignal().notify(logKey{serviceID: svID, environmentID: envID})
			}()
		})
	}

	batches, cleanup := openStreamTestServer(t, s, svID, envID)
	defer cleanup()

	deadline := time.After(time.Second)
	for {
		select {
		case b := <-batches:
			for _, l := range b {
				if l.Line == "written during tail" {
					return
				}
			}
		case <-deadline:
			t.Fatal("line written between subscribe and tail was missed")
		}
	}
}

func TestRuntimeLogsFallbackRecoversMissedSignal(t *testing.T) {
	mem := &memLogStore{}
	svID, envID := uuid.New(), uuid.New()
	s := &Server{
		logFallback:    40 * time.Millisecond,
		serviceLinesFn: mem.query,
	}
	batches, cleanup := openStreamTestServer(t, s, svID, envID)
	defer cleanup()

	_ = waitBatch(t, batches, time.Second)
	// Append directly without calling notify to simulate a missed signal.
	mem.append("recovered by fallback")

	got := waitBatch(t, batches, 500*time.Millisecond)
	if len(got) != 1 || got[0].Line != "recovered by fallback" {
		t.Fatalf("unexpected fallback batch: %+v", got)
	}
}

func TestRuntimeLogsDrainsMultiPageFlushOnSingleSignal(t *testing.T) {
	mem := &memLogStore{}
	svID, envID := uuid.New(), uuid.New()
	s := &Server{
		logFallback:    time.Hour,
		serviceLinesFn: mem.query,
	}
	batches, cleanup := openStreamTestServer(t, s, svID, envID)
	defer cleanup()

	_ = waitBatch(t, batches, time.Second)
	const total = 1250
	for i := range total {
		mem.append(fmt.Sprintf("line-%d", i))
	}
	s.logsSignal().notify(logKey{serviceID: svID, environmentID: envID})

	var received int
	deadline := time.After(time.Second)
	for received < total {
		select {
		case b := <-batches:
			received += len(b)
		case <-deadline:
			t.Fatalf("received %d of %d lines before timeout", received, total)
		}
	}
}

func BenchmarkLogFeedNotify(b *testing.B) {
	var feed logFeed
	key := logKey{serviceID: uuid.New(), environmentID: uuid.New()}
	ch, unsub := feed.subscribe(key)
	defer unsub()
	// Keep one signal buffered to measure the coalescing fast path (zero allocs).
	feed.notify(key)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		feed.notify(key)
	}
	select {
	case <-ch:
	default:
	}
}
