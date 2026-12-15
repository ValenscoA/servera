package server

import (
	"os"
	"strings"
	"testing"
)

// The compose files run the edge image of images/edge/VERSION (ADR 0063): a new edge version that
// is not in them would never be run, and one in them that is not VERSION would never be published.
func TestEdgeImagePinned(t *testing.T) {
	raw, err := os.ReadFile("../../images/edge/VERSION")
	if err != nil {
		t.Fatal(err)
	}
	want := "servera-edge:" + strings.TrimSpace(string(raw)) + "}"
	for _, f := range []string{"../../deploy/production/compose.yaml", "../../deploy/production/node-compose.yaml"} {
		c, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(c), want) {
			t.Errorf("%s does not run %s", f, strings.TrimSuffix(want, "}"))
		}
	}
}
