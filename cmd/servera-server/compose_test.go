package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// Every server setting the guides tell people to change must reach the server: the production
// compose file passes the control plane only the variables it names, so one it leaves out is
// silently ignored (SERVERA_VOLUME_GC_GRACE was, and a soak test's disk filled up for it).
func TestComposePassesDocumentedSettings(t *testing.T) {
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	key := regexp.MustCompile(`SERVERA_[A-Z0-9_]+`)
	server := map[string]bool{}
	for _, f := range []string{"main.go", "../../internal/server/logs.go"} {
		for _, k := range regexp.MustCompile(`"(SERVERA_[A-Z0-9_]+)"`).FindAllStringSubmatch(read(f), -1) {
			server[k[1]] = true
		}
	}
	guides, err := filepath.Glob("../../docs/guides/*.md")
	if err != nil || len(guides) == 0 {
		t.Fatalf("no guides: %v", err)
	}
	documented := map[string]bool{}
	for _, g := range guides {
		for _, k := range key.FindAllString(read(g), -1) {
			documented[k] = true
		}
	}
	compose := map[string]bool{}
	for _, k := range key.FindAllString(read("../../deploy/production/compose.yaml"), -1) {
		compose[k] = true
	}
	for k := range server {
		if documented[k] && !compose[k] {
			t.Errorf("%s is read by the server and described in the guides, but deploy/production/compose.yaml does not pass it", k)
		}
	}
}

// BuildKit's own default lets its cache grow to 80% of the disk and cleans it only when less than
// 20% is free, so a server that builds a few Node.js apps holds tens of gigabytes of it. Every stack
// that runs the builder gives it the same limits, which builds.md describes.
func TestBuildKitCacheIsLimited(t *testing.T) {
	const flag = "--oci-worker-gc-keepstorage"
	const want = "${SERVERA_BUILD_CACHE_LIMITS:-2000,10000,20000}"
	for _, f := range []string{
		"../../deploy/production/compose.yaml",
		"../../deploy/production/node-compose.yaml",
		"../../deploy/dev/compose.yaml",
	} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var stack struct {
			Services map[string]struct {
				Command []string `yaml:"command"`
			} `yaml:"services"`
		}
		if err := yaml.Unmarshal(b, &stack); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		cmd := stack.Services["servera-buildkit"].Command
		got := ""
		for i, a := range cmd {
			if a == flag && i+1 < len(cmd) {
				got = cmd[i+1]
			}
		}
		if got != want {
			t.Errorf("%s: servera-buildkit runs %q, want %s %s", f, cmd, flag, want)
		}
	}

	// reserved,free,maximum in MB, as buildkitd reads it: the cache is cleaned down to the maximum,
	// so the reserved size has to be below it.
	def := strings.TrimSuffix(strings.TrimPrefix(want, "${SERVERA_BUILD_CACHE_LIMITS:-"), "}")
	var mb []int
	for _, p := range strings.Split(def, ",") {
		n, err := strconv.Atoi(p)
		if err != nil {
			t.Fatalf("default %q: %v", def, err)
		}
		mb = append(mb, n)
	}
	if len(mb) != 3 || mb[0] >= mb[2] {
		t.Errorf("default %q: want reserved,free,maximum with reserved below maximum", def)
	}
	guide, err := os.ReadFile("../../docs/guides/builds.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []string{
		"| Maximum | " + strconv.Itoa(mb[2]/1000) + " GB |",
		"| Free | " + strconv.Itoa(mb[1]/1000) + " GB |",
		"| Reserved | " + strconv.Itoa(mb[0]/1000) + " GB |",
	} {
		if !strings.Contains(string(guide), row) {
			t.Errorf("docs/guides/builds.md has no row %q for the default %s", row, def)
		}
	}
}
