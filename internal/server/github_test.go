package server

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"strings"
	"testing"
)

func TestAppJWT(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pemKey := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
	tok, err := appJWT(&githubApp{ID: 42, PEM: pemKey})
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		t.Fatalf("not a JWT: %s", tok)
	}
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, sum[:], sig); err != nil {
		t.Fatalf("signature: %v", err)
	}
	raw, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var claims map[string]any
	_ = json.Unmarshal(raw, &claims)
	if claims["iss"].(float64) != 42 || claims["exp"].(float64)-claims["iat"].(float64) > 600 {
		t.Fatalf("claims: %v", claims)
	}
}

func TestWatchPaths(t *testing.T) {
	patterns := []string{"/apps/api/**", "/packages/**", "/Dockerfile"}
	cases := map[string]bool{
		"apps/api/src/index.ts":  true,
		"packages/db/schema.sql": true,
		"Dockerfile":             true,
		"apps/web/page.tsx":      false,
		"Dockerfile.web":         false,
	}
	for f, want := range cases {
		if got := watchPathsMatch(patterns, "", []string{f}); got != want {
			t.Errorf("%s: got %v want %v", f, got, want)
		}
	}
	if !watchPathsMatch(nil, "", []string{"anything"}) {
		t.Error("no patterns must match everything")
	}
}

// ADR 0078: with a root directory and no watch paths, only changes under the root directory deploy.
func TestRootDirectoryScopesPushes(t *testing.T) {
	for _, root := range []string{"www", "/www", "www/", "./www", " www "} {
		if watchPathsMatch(nil, root, []string{"internal/server/github.go", "docs/ROADMAP.md"}) {
			t.Errorf("root %q: a push outside it must not deploy", root)
		}
		if !watchPathsMatch(nil, root, []string{"docs/x.md", "www/build.py"}) {
			t.Errorf("root %q: a push that changes a file in it must deploy", root)
		}
	}
	// "www" must not also cover a sibling that only starts with the same letters.
	if watchPathsMatch(nil, "www", []string{"www-old/index.html", "wwwroot/a"}) {
		t.Error("the root directory scope matched a sibling directory")
	}
	// Nested roots.
	if !watchPathsMatch(nil, "apps/api", []string{"apps/api/src/main.go"}) || watchPathsMatch(nil, "apps/api", []string{"apps/web/page.tsx"}) {
		t.Error("nested root directory scope is wrong")
	}
	// The whole repository: every push deploys.
	for _, root := range []string{"", ".", "/", "./"} {
		if !watchPathsMatch(nil, root, []string{"anything/at/all"}) {
			t.Errorf("root %q is the whole repository and must deploy on any change", root)
		}
	}
	// Watch paths win over the root directory, and may reach outside it.
	if !watchPathsMatch([]string{"/packages/shared/**"}, "apps/api", []string{"packages/shared/x.ts"}) {
		t.Error("watch paths must be used as they are")
	}
	if watchPathsMatch([]string{"/packages/shared/**"}, "apps/api", []string{"apps/api/main.go"}) {
		t.Error("set watch paths replace the root directory scope")
	}
	// Changes that could not be listed deploy.
	if !watchPathsMatch(nil, "www", nil) {
		t.Error("an unknown change list must deploy")
	}
	// "/**" keeps the old behaviour of deploying on every push.
	if !watchPathsMatch([]string{"/**"}, "www", []string{"README.md"}) {
		t.Error("/** must match every file")
	}
}

func TestRepoOwner(t *testing.T) {
	for in, want := range map[string]string{
		"acme/website": "acme/website",
		"https://github.com/railwayapp/railpack.git": "railwayapp/railpack",
		"github.com/owner/repo":                      "owner/repo",
	} {
		o, n, ok := repoOwner(in)
		if !ok || o+"/"+n != want {
			t.Errorf("%s: got %s/%s %v", in, o, n, ok)
		}
	}
	if _, _, ok := repoOwner("https://gitlab.com/a/b.git"); ok {
		t.Error("non-GitHub repositories must not match")
	}
}
