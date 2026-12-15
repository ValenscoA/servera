package server

import (
	"os"
	"strings"
	"testing"

	"github.com/tayfunerbilen/servera/internal/codebundle"
)

// The runtimes this release offers are the images it publishes: images/functions/*/VERSION.
func TestFunctionRuntimeVersions(t *testing.T) {
	for _, r := range functionRuntimes {
		raw, err := os.ReadFile("../../images/functions/" + r.Key + "/VERSION")
		if err != nil {
			t.Fatal(err)
		}
		if v := strings.TrimSpace(string(raw)); v != r.Version {
			t.Errorf("%s: the server offers %s, the image is %s", r.Key, r.Version, v)
		}
		for _, st := range r.Starters {
			if _, _, err := codebundle.Pack(st.Files); err != nil {
				t.Errorf("%s %s: %v", r.Key, st.Key, err)
			}
			if st.Files[0].Path != r.Entry {
				t.Errorf("%s %s starts from %s, not %s", r.Key, st.Key, st.Files[0].Path, r.Entry)
			}
		}
	}
}
