// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package bundle

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

func TestTarball(t *testing.T) {
	r := release{stamp: time.Unix(1800000000, 0).UTC(), files: map[string]file{
		"readme":  {data: []byte("readme")},
		"release": {data: []byte("kit"), executable: true},
	}}
	a, err := r.tarball(members{"bin/gdcs": "release", "README.md": "readme"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.tarball(members{"README.md": "readme", "bin/gdcs": "release"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("rebuild changed")
	}
	gz, err := gzip.NewReader(bytes.NewReader(a))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	for _, want := range []struct {
		name string
		mode int64
		text string
	}{{"README.md", 0o644, "readme"}, {"bin/gdcs", 0o755, "kit"}} {
		h, readErr := tr.Next()
		if readErr != nil {
			t.Fatal(readErr)
		}
		if h.Name != want.name || h.Mode != want.mode || h.Typeflag != tar.TypeReg || !h.ModTime.Equal(r.stamp) {
			t.Fatalf("unexpected tar header %v", h)
		}
		got, readErr := io.ReadAll(tr)
		if readErr != nil || string(got) != want.text {
			t.Fatalf("invalid contents %q: %v", got, readErr)
		}
	}
	if _, err = tr.Next(); !errors.Is(err, io.EOF) {
		t.Errorf("expected EOF, got %v", err)
	}
	if err = gz.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRejectPrivateAndMalformed(t *testing.T) {
	r := release{files: map[string]file{"source": {}}}
	for _, name := range []string{"../doc", "./a", "/abs", "a/.references/hidden", ".references/protected", "bad\\name", "a\nb", "."} {
		if _, err := r.tarball(members{name: "source"}); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if _, err := r.tarball(members{"doc": "missing"}); err == nil {
		t.Fatal("accepted missing file")
	}
	if _, err := r.checkExecutable("gdcs", []byte("invalid")); err == nil {
		t.Fatal("accepted invalid executable")
	}
}

func TestVersionAndChangelog(t *testing.T) {
	r := release{files: map[string]file{"docs/directives.json": {data: []byte(`{"version":"4.0.0-rc.1"}`)}}}
	if err := r.checkVersion(); err == nil {
		t.Fatal("accepted missing changelog")
	}
	r.files["CHANGELOG.md"] = file{data: []byte("\n## [4.0.0-rc.1] - 2026-12-16\n")}
	if err := r.checkVersion(); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{"4.0.0-rc.0", "04.0.0-rc.1", "4.0.0-rc.1/dir"} {
		r.files["docs/directives.json"] = file{data: []byte(`{"version":"` + invalid + `"}`)}
		r.files["CHANGELOG.md"] = file{data: []byte("\n## [" + invalid + "] - 2026-12-16\n")}
		if err := r.checkVersion(); err == nil {
			t.Fatalf("accepted %s", invalid)
		}
	}
}

func TestDependencyInventory(t *testing.T) {
	const sum = "h1:1EYB5IzjZawrrnELUi78f9fPu57HuXjmddZPjrls/28="
	const entry = `"version":"v1.2.3","sum":"` + sum + `"`
	const lock = `{"modules":{"example.org/module":{` + entry + `,"license":"MIT","files":{"LICENSE":"` + `d578cbcba13b2455db7ae601bb13701a1157f4ab01193a0a58dc79a34a650b01` + `"}}}}`
	r := release{files: map[string]file{"publishing/modules.json": {data: []byte(lock)}}}
	const main = `{"Main":true,"Path":"` + project + `"}`
	const dep = `{"path":"example.org/module",` + entry + `}`
	if err := r.matchModules([]byte(main + dep)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{main, dep, main + dep + dep, main + strings.Replace(dep, "v1.2.3", "v1.2.4", 1), main + strings.Replace(dep, sum, "h1:different", 1), main + strings.Replace(dep, "{", `{"Replace":{},`, 1)} {
		if err := r.matchModules([]byte(bad)); err == nil {
			t.Errorf("accepted invalid graph %s", bad)
		}
	}
}

func TestNoticeHash(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := host.Write("LICENSE", []byte("wrong notice")); err != nil {
		t.Fatal(err)
	}
	r := release{}
	if err := r.include("example.org/module", ".", map[string]string{"LICENSE": host.Sum([]byte("reviewed"))}); err == nil {
		t.Fatal("accepted modified notice")
	}
}

func TestClassroomInventory(t *testing.T) {
	r := release{files: map[string]file{}}
	g := graph{licenses: map[string]string{}, files: map[string]string{}}
	for _, lab := range []string{"grades", "reservations", "assignments", "telemetry", "files"} {
		name := "classroom/testdata/" + lab + "/go.mod"
		data := []byte("module example.org/gdcs/classroom/" + lab + "\n\ngo 1.26.0\n")
		r.files[name] = file{data: data}
		g.files[name] = g.addFile(name, data)
	}
	if err := r.classroomGraph(&g, "gdcs"); err != nil {
		t.Fatal(err)
	}
	const name = "classroom/testdata/files/go.mod"
	original := string(r.files[name].data)
	for _, suffix := range []string{"require example.org/unknown v1.2.3", "replace example.org/unknown => ./unreviewed", "toolchain go1.28.0"} {
		r.files[name] = file{data: []byte(original + suffix + "\n")}
		if err := r.classroomGraph(&g, "gdcs"); err == nil {
			t.Errorf("accepted %q", suffix)
		}
	}
	delete(r.files, name)
	if err := r.classroomGraph(&g, "gdcs"); err == nil {
		t.Error("accepted a missing exercise module")
	}
}
