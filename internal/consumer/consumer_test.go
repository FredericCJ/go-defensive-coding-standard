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

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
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

func TestClassroomArchive(t *testing.T) {
	t.Chdir(t.TempDir())
	dir, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := dir.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	for _, path := range []string{"docs", "classroom", "dist"} {
		if err = os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	const name = "gdcs-5.0.0-classroom.tar.gz"
	const lab = "classroom/exercises_test.go"
	const catalogue = "docs/mistakes.json"
	data := packed(t, lab, catalogue)
	for path, content := range map[string][]byte{"dist/" + name: data, lab: nil, catalogue: nil} {
		if err = os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if unpack(dir, "5.0.0", "classroom", nil) == nil {
		t.Fatal("accepted missing checksum")
	}
	if err = unpack(dir, "5.0.0", "classroom", []byte(checkio.Sum(data)+"  "+name+"\n")); err != nil {
		t.Fatal(err)
	}
	if err = verifyLessons(dir); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(catalogue, []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	if verifyLessons(dir) == nil {
		t.Fatal("accepted stale catalogue")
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
