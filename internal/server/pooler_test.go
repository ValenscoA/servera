package server

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/tayfunerbilen/servera/internal/model"
)

func TestPoolerFor(t *testing.T) {
	s := &Server{cfg: Config{PostgresImage: "ghcr.io/o/servera-postgres:<major>-<version>", Version: "v1.2.3"}}
	env := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	db := &model.DatabaseConfig{Pooling: &model.PoolingConfig{Enabled: true, PoolSize: 40}}

	p, ok := s.poolerFor("srv-postgres-x-0", "postgres", env, map[string]string{
		"POSTGRES_USER": "postgres", "POSTGRES_PASSWORD": `a"b`, "POSTGRES_DB": "app"}, db)
	if !ok {
		t.Fatal("no pooler")
	}
	if p.Workload != "srv-postgres-x-0" || p.User != "postgres" || p.Image != "ghcr.io/o/servera-postgres:18-v1.2.3" {
		t.Fatalf("pooler %+v", p)
	}
	if p.Name != "srv-pool-postgres-11111111222233334444555555555555" {
		t.Fatalf("name %q", p.Name)
	}
	ini := p.Env["PGBOUNCER_INI"]
	for _, want := range []string{"listen_port = 6432", "auth_user = postgres", "auth_dbname = app",
		"pool_mode = transaction", "default_pool_size = 40", "max_prepared_statements = 200"} {
		if !strings.Contains(ini, want+"\n") {
			t.Errorf("ini lacks %q:\n%s", want, ini)
		}
	}
	// A quote in the password is doubled, as PgBouncer's auth file spells it.
	if got := p.Env["PGBOUNCER_USERS"]; got != `"postgres" "a""b"` {
		t.Errorf("users %q", got)
	}

	// Defaults: the official image's user and database, and a pool of 20.
	p, ok = s.poolerFor("w", "db", env, map[string]string{"POSTGRES_PASSWORD": "pw"}, &model.DatabaseConfig{Pooling: &model.PoolingConfig{Enabled: true}})
	if !ok || !strings.Contains(p.Env["PGBOUNCER_INI"], "auth_dbname = postgres\n") || !strings.Contains(p.Env["PGBOUNCER_INI"], "default_pool_size = 20\n") {
		t.Fatalf("defaults: %v %q", ok, p.Env["PGBOUNCER_INI"])
	}

	// Nothing that could break out of the configuration is written into it.
	for _, bad := range []map[string]string{
		{"POSTGRES_PASSWORD": ""},
		{"POSTGRES_PASSWORD": "pw", "POSTGRES_USER": "a b"},
		{"POSTGRES_PASSWORD": "pw", "POSTGRES_DB": "app\nlisten_port = 1"},
		{"POSTGRES_PASSWORD": "pw\nx"},
	} {
		if _, ok := s.poolerFor("w", "db", env, bad, db); ok {
			t.Errorf("pooler for %q", bad)
		}
	}
}

func TestPoolingConfig(t *testing.T) {
	var none *model.DatabaseConfig
	if none.PoolOn() || none.PoolSize() != 20 {
		t.Fatal("nil database config")
	}
	c := model.ServiceConfig{Database: &model.DatabaseConfig{Pooling: &model.PoolingConfig{Enabled: true, PoolSize: 1001}}}
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "poolSize") {
		t.Fatalf("validate: %v", err)
	}
	if got := poolURL("pg"); got != "postgresql://${{POSTGRES_USER}}:${{POSTGRES_PASSWORD}}@pg.servera.internal:6432/${{POSTGRES_DB}}" {
		t.Fatal(got)
	}
}
