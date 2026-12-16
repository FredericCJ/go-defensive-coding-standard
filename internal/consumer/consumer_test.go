// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package consumer

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"strings"
	"testing"
)

func packed(t *testing.T, names ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	stream := tar.NewWriter(gz)
	for _, name := range names {
		if err := stream.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644}); err != nil {
			t.Fatal(err)
		}
	}
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExtract(t *testing.T) {
	dir, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := dir.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	for _, paths := range [][]string{{"../outside"}, {"file", "file"}, {"/absolute"}, {}} {
		if extract(dir, packed(t, paths...)) == nil {
			t.Errorf("accepted %v", paths)
		}
	}
	if err = extract(dir, packed(t, "docs/project.example.json")); err != nil {
		t.Fatal(err)
	}
	if err = member(dir, "docs/project.example.json", []byte("different"), false); err == nil {
		t.Fatal("overwrote an inconsistent shared file")
	}
}

func TestMatrix(t *testing.T) {
	lab := `go-standard:
  parallel:
    matrix:
      - GO_VERSION: ["1.26.12", "1.27.5"]
  script:
    - '"$GDCS_HOME/bin/gdcs" adopt'
  artifacts:
    when: always
    paths: ["gdcs-reports/"]
`
	hub := `jobs:
  conformity:
    strategy:
      matrix:
        go: ["1.26.12", "1.27.5"]
    steps:
      - run: '"$GDCS_HOME/bin/gdcs" adopt'
        env:
          GO_VERSION: $` + `{{ matrix.go }}
`
	if _, err := matrix([]byte(lab), []byte(hub)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{strings.Replace(lab, "adopt", "version", 1), strings.Replace(lab, "1.26.12", "1.26.0", 1)} {
		if _, err := matrix([]byte(bad), []byte(hub)); err == nil {
			t.Fatal("accepted inconsistent GitLab job")
		}
	}
	if _, err := matrix([]byte(lab), []byte(strings.Replace(hub, "adopt", "version", 1))); err == nil {
		t.Fatal("accepted inconsistent GitHub job")
	}
}
