package server

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSessionUserDebounceAndSliding(t *testing.T) {
	store := newTestStore(t)
	ctx := t.Context()
	owner, _, err := store.CreateOwner(ctx, "debounce@example.com", "Owner", hashPassword("secret-pass-123"))
	if err != nil {
		t.Fatal(err)
	}

	hash := hashToken("sess-pw-" + uuid.NewString())
	initialExp := time.Now().Add(2 * time.Hour)
	if err := store.CreateSession(ctx, hash, owner.ID, initialExp, "test-ua", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}

	readSession := func(h []byte) (lastSeen, expiresAt time.Time) {
		t.Helper()
		if err := store.db.QueryRow(ctx, `SELECT last_seen_at, expires_at FROM sessions WHERE id_hash=$1`, h).Scan(&lastSeen, &expiresAt); err != nil {
			t.Fatal(err)
		}
		return lastSeen, expiresAt
	}

	// Within the 1-minute debounce window, SessionUser succeeds without writing.
	seen0, exp0 := readSession(hash)
	for range 5 {
		uid, err := store.SessionUser(ctx, hash, 24*time.Hour, 30*24*time.Hour)
		if err != nil || uid != owner.ID {
			t.Fatalf("SessionUser within debounce = (%v, %v), want (%v, nil)", uid, err, owner.ID)
		}
	}
	seen1, exp1 := readSession(hash)
	if !seen1.Equal(seen0) || !exp1.Equal(exp0) {
		t.Fatalf("expected no write within 1-minute debounce: last_seen_at %v->%v, expires_at %v->%v", seen0, seen1, exp0, exp1)
	}

	// Once last_seen_at is older than 1 minute, SessionUser updates last_seen_at and slides expires_at.
	staleAt := time.Now().Add(-2 * time.Minute)
	if _, err := store.db.Exec(ctx, `UPDATE sessions SET last_seen_at=$2 WHERE id_hash=$1`, hash, staleAt); err != nil {
		t.Fatal(err)
	}
	uid, err := store.SessionUser(ctx, hash, 24*time.Hour, 30*24*time.Hour)
	if err != nil || uid != owner.ID {
		t.Fatalf("SessionUser after debounce = (%v, %v), want (%v, nil)", uid, err, owner.ID)
	}
	seen2, exp2 := readSession(hash)
	if !seen2.After(staleAt.Add(time.Minute)) {
		t.Fatalf("expected last_seen_at to refresh after 1m, got %v (stale was %v)", seen2, staleAt)
	}
	if !exp2.After(exp0.Add(20 * time.Hour)) {
		t.Fatalf("expected password session expires_at to slide toward +24h, got %v (was %v)", exp2, exp0)
	}

	// Immediately after the touch, another call must not write again.
	if _, err := store.SessionUser(ctx, hash, 24*time.Hour, 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	seen3, exp3 := readSession(hash)
	if !seen3.Equal(seen2) || !exp3.Equal(exp2) {
		t.Fatalf("expected second call within 1m to skip write: last_seen_at %v->%v", seen2, seen3)
	}

	// Sliding expiry is still capped at created_at + maxAge.
	oldCreated := time.Now().Add(-29 * 24 * time.Hour)
	if _, err := store.db.Exec(ctx, `UPDATE sessions SET created_at=$2, last_seen_at=$3, expires_at=$4 WHERE id_hash=$1`,
		hash, oldCreated, staleAt, time.Now().Add(6*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SessionUser(ctx, hash, 7*24*time.Hour, 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	_, expCapped := readSession(hash)
	maxAllowed := oldCreated.Add(30 * 24 * time.Hour).Add(time.Second)
	if expCapped.After(maxAllowed) {
		t.Fatalf("expires_at %v exceeded created_at+maxAge (%v)", expCapped, maxAllowed)
	}

	// SSO session (ADR 0065): even when last_seen_at refreshes after >1m, expires_at never slides.
	ssoHash := hashToken("sess-sso-" + uuid.NewString())
	if err := store.CreateSSOSession(ctx, ssoHash, owner.ID, "test-ua", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(ctx, `UPDATE sessions SET last_seen_at=$2 WHERE id_hash=$1`, ssoHash, staleAt); err != nil {
		t.Fatal(err)
	}
	_, ssoExpBefore := readSession(ssoHash)
	if uid, err := store.SessionUser(ctx, ssoHash, 7*24*time.Hour, 30*24*time.Hour); err != nil || uid != owner.ID {
		t.Fatalf("SSO SessionUser = (%v, %v), want (%v, nil)", uid, err, owner.ID)
	}
	ssoSeenAfter, ssoExpAfter := readSession(ssoHash)
	if !ssoSeenAfter.After(staleAt.Add(time.Minute)) {
		t.Fatalf("expected SSO last_seen_at to refresh after >1m, got %v", ssoSeenAfter)
	}
	if !ssoExpAfter.Equal(ssoExpBefore) {
		t.Fatalf("SSO session must not slide: expires_at %v -> %v", ssoExpBefore, ssoExpAfter)
	}

	// Concurrent burst across 16 goroutines when stale succeeds cleanly under -race.
	if _, err := store.db.Exec(ctx, `UPDATE sessions SET last_seen_at=$2 WHERE id_hash=$1`, hash, staleAt); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if got, err := store.SessionUser(ctx, hash, 24*time.Hour, 30*24*time.Hour); err != nil || got != owner.ID {
				t.Errorf("concurrent SessionUser = (%v, %v)", got, err)
			}
		}()
	}
	wg.Wait()
}

func TestSessionUserRefusesDisabledUserImmediately(t *testing.T) {
	store := newTestStore(t)
	ctx := t.Context()
	owner, _, err := store.CreateOwner(ctx, "disabled@example.com", "Owner", hashPassword("secret-pass-123"))
	if err != nil {
		t.Fatal(err)
	}
	tok := "sess-disable-" + uuid.NewString()
	hash := hashToken(tok)
	if err := store.CreateSession(ctx, hash, owner.ID, time.Now().Add(time.Hour), "test-ua", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}

	// Confirm the session works and is well inside the 1-minute debounce window.
	if uid, err := store.SessionUser(ctx, hash, sessionTTL, sessionMaxAge); err != nil || uid != owner.ID {
		t.Fatalf("initial SessionUser = (%v, %v)", uid, err)
	}

	// Disable the user; the very next SessionUser and HTTP request must fail immediately.
	if _, err := store.db.Exec(ctx, `UPDATE users SET disabled_at=now() WHERE id=$1`, owner.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SessionUser(ctx, hash, sessionTTL, sessionMaxAge); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound immediately after disabling user, got %v", err)
	}

	s := &Server{
		store:          store,
		log:            slog.New(slog.DiscardHandler),
		loginLimiter:   newLimiter(100, time.Minute),
		accountLimiter: newLimiter(100, time.Minute),
		cfg:            Config{Version: "v-test", PanelDomain: "servera.test"},
	}
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/me", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: tok})
	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 immediately for disabled user, got %d", rec.Code)
	}
}

func TestSessionUserRefusesExpiredAndRevokedImmediately(t *testing.T) {
	store := newTestStore(t)
	ctx := t.Context()
	owner, _, err := store.CreateOwner(ctx, "expired@example.com", "Owner", hashPassword("secret-pass-123"))
	if err != nil {
		t.Fatal(err)
	}

	// 1. Expired session (expires_at <= now()) refused on the very next request with no debounce wait.
	expHash := hashToken("sess-exp-" + uuid.NewString())
	if err := store.CreateSession(ctx, expHash, owner.ID, time.Now().Add(time.Hour), "test-ua", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SessionUser(ctx, expHash, sessionTTL, sessionMaxAge); err != nil {
		t.Fatalf("initial SessionUser failed: %v", err)
	}
	if _, err := store.db.Exec(ctx, `UPDATE sessions SET expires_at=now() - interval '1 second' WHERE id_hash=$1`, expHash); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SessionUser(ctx, expHash, sessionTTL, sessionMaxAge); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound immediately for expired session, got %v", err)
	}

	// 2. Session past maxAge refused on the very next request even while expires_at is in the future.
	ageHash := hashToken("sess-age-" + uuid.NewString())
	if err := store.CreateSession(ctx, ageHash, owner.ID, time.Now().Add(time.Hour), "test-ua", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SessionUser(ctx, ageHash, sessionTTL, sessionMaxAge); err != nil {
		t.Fatalf("initial SessionUser failed: %v", err)
	}
	if _, err := store.db.Exec(ctx, `UPDATE sessions SET created_at=now() - interval '31 days' WHERE id_hash=$1`, ageHash); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SessionUser(ctx, ageHash, sessionTTL, 30*24*time.Hour); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound immediately for session past maxAge, got %v", err)
	}

	// 3. Revoked session refused on the very next request.
	revHash := hashToken("sess-rev-" + uuid.NewString())
	if err := store.CreateSession(ctx, revHash, owner.ID, time.Now().Add(time.Hour), "test-ua", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SessionUser(ctx, revHash, sessionTTL, sessionMaxAge); err != nil {
		t.Fatalf("initial SessionUser failed: %v", err)
	}
	if err := store.DeleteSession(ctx, revHash); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SessionUser(ctx, revHash, sessionTTL, sessionMaxAge); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound immediately for revoked session, got %v", err)
	}
}
