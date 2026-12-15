package server

import (
	"testing"

	"github.com/google/uuid"
)

func TestServiceReferences(t *testing.T) {
	api, web, worker, db := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	svcs := []Service{
		{ID: api, Name: "API", Slug: "api"},
		{ID: web, Name: "web", Slug: "web"},
		{ID: worker, Name: "worker", Slug: "worker"},
		{ID: db, Name: "Postgres", Slug: "postgres"},
	}
	vars := []Variable{
		{ServiceID: &web, Key: "API_URL", Value: "http://${{api.RAILWAY_PRIVATE_DOMAIN}}:8080"},
		{ServiceID: &api, Key: "DATABASE_URL", Value: "${{ Postgres.DATABASE_URL }}"},
		{ServiceID: &api, Key: "QUEUE", Value: "${{worker.URL}}"},
		{ServiceID: &worker, Key: "CALLBACK", Value: "${{API.URL}}"},
		{ServiceID: nil, Key: "SHARED", Value: "${{web.URL}}"}, // shared: nobody's own
		{ServiceID: &web, Key: "OTHER", Value: "${{gone.URL}}"},
	}
	refs := serviceReferences(vars, svcs)
	if !refs[web][api] || len(refs[web]) != 1 {
		t.Errorf("web refs %v", refs[web])
	}
	if !refs[api][db] || !refs[api][worker] {
		t.Errorf("api refs %v", refs[api])
	}
	if !reaches(refs, web, db) {
		t.Error("web reaches the database through api")
	}
	if reaches(refs, api, web) {
		t.Error("api does not reach web")
	}
	// api and worker reference each other: neither waits for the other.
	if !reaches(refs, worker, api) || !reaches(refs, api, worker) {
		t.Error("a cycle is not seen")
	}
}
