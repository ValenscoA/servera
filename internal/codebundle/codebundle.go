// Package codebundle is the file set of a function (ADR 0067): a few text files, packed into a
// canonical archive whose hash names them everywhere (the config, a change set, a deployment, the
// agent's prepared copy). The same files always give the same hash.
package codebundle

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Limits: a function is a few files; something bigger is a repository.
const (
	MaxFiles     = 100
	MaxTotalSize = 1 << 20   // 1 MiB of files, uncompressed
	MaxFileSize  = 512 << 10 // per file
	maxDepth     = 4
)

// File is one file of a function: a relative path and UTF-8 text.
type File struct {
	Path    string `json:"path" description:"Relative to the function's root, with / between folders."`
	Content string `json:"content"`
}

var segment = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]*$`)

// ValidPath reports why a path cannot name a function's file, or nil.
func ValidPath(p string) error {
	parts := strings.Split(p, "/")
	if p == "" || len(parts) > maxDepth {
		return fmt.Errorf("%q: a path has 1 to %d parts", p, maxDepth)
	}
	for _, s := range parts {
		if !segment.MatchString(s) || len(s) > 100 {
			return fmt.Errorf("%q: use letters, digits, '.', '_' and '-' in each part, not starting with '.' or '-'", p)
		}
	}
	return nil
}

// Check reports what makes files unusable as a function's, or nil.
func Check(files []File) error {
	if len(files) == 0 {
		return errors.New("a function needs at least one file")
	}
	if len(files) > MaxFiles {
		return fmt.Errorf("a function has at most %d files", MaxFiles)
	}
	seen := map[string]bool{}
	total := 0
	for _, f := range files {
		if err := ValidPath(f.Path); err != nil {
			return err
		}
		if seen[strings.ToLower(f.Path)] {
			return fmt.Errorf("%q appears twice", f.Path)
		}
		seen[strings.ToLower(f.Path)] = true
		if len(f.Content) > MaxFileSize {
			return fmt.Errorf("%q is larger than %d KiB", f.Path, MaxFileSize>>10)
		}
		if !utf8.ValidString(f.Content) || strings.ContainsRune(f.Content, 0) {
			return fmt.Errorf("%q is not text", f.Path)
		}
		total += len(f.Content)
	}
	if total > MaxTotalSize {
		return fmt.Errorf("a function's files add up to at most %d KiB", MaxTotalSize>>10)
	}
	// A folder and a file of the same name cannot both exist.
	for p := range seen {
		for dir := p; strings.Contains(dir, "/"); {
			dir = dir[:strings.LastIndexByte(dir, '/')]
			if seen[dir] {
				return fmt.Errorf("%q is both a file and a folder", dir)
			}
		}
	}
	return nil
}

// Pack checks files and returns their hash and the gzipped canonical archive. The hash is of the
// uncompressed archive, so it does not depend on how gzip compresses.
func Pack(files []File) (hash string, archive []byte, err error) {
	if err := Check(files); err != nil {
		return "", nil, err
	}
	sorted := slices.Clone(files)
	slices.SortFunc(sorted, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	var raw bytes.Buffer
	tw := tar.NewWriter(&raw)
	for _, f := range sorted {
		hdr := &tar.Header{Name: f.Path, Mode: 0o644, Size: int64(len(f.Content)), ModTime: time.Unix(0, 0).UTC(),
			Typeflag: tar.TypeReg, Format: tar.FormatPAX}
		if err := tw.WriteHeader(hdr); err != nil {
			return "", nil, err
		}
		if _, err := io.WriteString(tw, f.Content); err != nil {
			return "", nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return "", nil, err
	}
	sum := sha256.Sum256(raw.Bytes())
	var gz bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	if _, err := zw.Write(raw.Bytes()); err != nil {
		return "", nil, err
	}
	if err := zw.Close(); err != nil {
		return "", nil, err
	}
	return hex.EncodeToString(sum[:]), gz.Bytes(), nil
}

// Unpack reads a gzipped archive made by Pack, refusing anything Pack would not have made. With
// wantHash set, the archive must be the one that hash names.
func Unpack(archive []byte, wantHash string) ([]File, error) {
	zr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	// Never more than a full bundle and its headers: a small archive cannot inflate the reader.
	raw, err := io.ReadAll(io.LimitReader(zr, MaxTotalSize+int64(MaxFiles+1)*3*512+1024))
	if err != nil {
		return nil, err
	}
	if wantHash != "" {
		if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != wantHash {
			return nil, errors.New("the archive is not the one its hash names")
		}
	}
	tr := tar.NewReader(bytes.NewReader(raw))
	var files []File
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if hdr.Typeflag != tar.TypeReg || hdr.Size > MaxFileSize {
			return nil, fmt.Errorf("%q is not a function's file", hdr.Name)
		}
		b, err := io.ReadAll(io.LimitReader(tr, MaxFileSize+1))
		if err != nil {
			return nil, err
		}
		files = append(files, File{Path: hdr.Name, Content: string(b)})
	}
	if err := Check(files); err != nil {
		return nil, err
	}
	return files, nil
}

// Size is the files' total size.
func Size(files []File) int {
	n := 0
	for _, f := range files {
		n += len(f.Content)
	}
	return n
}
