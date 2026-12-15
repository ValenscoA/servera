package server

import (
	"net/netip"
	"testing"
)

// A wildcard's records name "*" under its zone (ADR 0061).
func TestWildcardRecords(t *testing.T) {
	s := &Server{}
	recs := s.records(Domain{Hostname: "*.shop.example.com", Kind: "custom"}, "", []netip.Addr{netip.MustParseAddr("203.0.113.7")})
	if len(recs) != 1 || recs[0].Name != "*.shop" || recs[0].Type != "A" || recs[0].Value != "203.0.113.7" {
		t.Errorf("records: %+v", recs)
	}
}
