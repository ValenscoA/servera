package codebundle

import (
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

func TestPackIsCanonical(t *testing.T) {
	a := []File{{Path: "index.ts", Content: "export default {}"}, {Path: "lib/db.ts", Content: "x"}}
	b := []File{a[1], a[0]}
	h1, z1, err := Pack(a)
	if err != nil {
		t.Fatal(err)
	}
	h2, _, _ := Pack(b)
	if h1 != h2 {
		t.Fatal("the order of files changed the hash")
	}
	h3, _, _ := Pack([]File{{Path: "index.ts", Content: "export default {} "}, a[1]})
	if h3 == h1 {
		t.Fatal("different content, same hash")
	}
	got, err := Unpack(z1, h1)
	if err != nil || len(got) != 2 || got[0].Path != "index.ts" || got[1].Content != "x" {
		t.Fatalf("unpack: %+v %v", got, err)
	}
	if _, err := Unpack(z1, h3); err == nil {
		t.Fatal("an archive passed for another hash")
	}
}

func TestCheck(t *testing.T) {
	bad := map[string][]File{
		"none":        nil,
		"dot dot":     {{Path: "../x", Content: ""}},
		"absolute":    {{Path: "/x", Content: ""}},
		"hidden":      {{Path: ".env", Content: ""}},
		"deep":        {{Path: "a/b/c/d/e", Content: ""}},
		"twice":       {{Path: "a.ts"}, {Path: "A.ts"}},
		"binary":      {{Path: "a.bin", Content: "\x00\x01"}},
		"file+folder": {{Path: "lib"}, {Path: "lib/a.ts"}},
		"too big":     {{Path: "a", Content: strings.Repeat("x", MaxFileSize+1)}},
	}
	for name, files := range bad {
		if err := Check(files); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := Check([]File{{Path: "main.py"}, {Path: "requirements.txt", Content: "httpx==0.28"}}); err != nil {
		t.Fatal(err)
	}
}

func TestUnpackRefusesABomb(t *testing.T) {
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	_, _ = zw.Write(bytes.Repeat([]byte{0}, 50<<20))
	_ = zw.Close()
	if _, err := Unpack(gz.Bytes(), ""); err == nil {
		t.Fatal("a 50 MiB archive was read")
	}
}
