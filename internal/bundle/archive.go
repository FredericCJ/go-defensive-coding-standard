// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package bundle

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/teaching"
)

func volumes() []string {
	return []string{"", "-validation", "-mistakes"}
}

func valid(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.ContainsAny(name, "\r\n\t\\\x00") && !strings.Contains("/"+name+"/", "/.references/")
}

func (r *release) group(name string) members {
	key := "dist/gdcs-" + r.version + "-" + name + ".tar.gz"
	if r.archives[key] == nil {
		r.archives[key] = members{}
	}
	return r.archives[key]
}

func (r *release) stage(ctx context.Context) error {
	if err := teaching.Generate(true); err != nil {
		return fmt.Errorf("classroom catalogue: %w", err)
	}
	// Select the source first, before any derived files enter the inventory.
	for name := range r.files {
		r.group("source")[name] = name
	}
	common := []string{"LICENSE", "LICENSES/MPL-2.0.txt", "REUSE.toml", "README.md", "assets/gigagopher/gigagopher.png", "assets/gigagopher/gigagopher.svg"}
	config := []string{".editorconfig", ".gitattributes", ".golangci.yml"}
	contracts := []string{"docs/assurance.md", "docs/resilience.md", "docs/operations.md", "docs/resilience-study.md", "docs/memory.md", "docs/continuous.md", "docs/aggregation.md", "docs/migration.md", "docs/changes-v5.json", "docs/plan.example.json", "docs/project.schema.json", "docs/evidence.schema.json", "docs/project.example.json", "docs/conformity.md", "docs/enforcement.csv"}
	groups := map[string][]string{
		"gigagopher":  {"assets/gigagopher/"},
		"config":      slices.Concat(config, contracts, []string{"docs/deviations.csv", "docs/review.md"}),
		"ci":          {"ci/github-go.yml", "ci/gitlab-go.yml"},
		"conformity":  {},
		"classroom":   {"classroom/", "docs/mistakes.json"},
		"directives":  slices.Concat(contracts, []string{"docs/mistakes.json", "docs/example-checks.json", "standard/illustrations/", "publishing/illustration.yaml", "standard/lineage.json", "standard/controls.json", "docs/lineage.md", "docs/security.md", "evidence/lineage/audit.json", "evidence/lineage/review.json", "docs/directives.json", "docs/schema.json", "docs/rules.csv", "docs/standard.md"}),
		"experiments": slices.Concat(config, []string{"go.mod", "go.sum", "cmd/", "internal/", "tools/toolchain.json", "Dockerfile", ".dockerignore", "ci/", "docs/", "evidence/", "tests/", "classroom/", "standard/", "publishing/"}),
	}
	for name, patterns := range groups {
		for _, pattern := range slices.Concat(common, patterns) {
			if err := r.selectFiles(name, pattern); err != nil {
				return err
			}
		}
	}
	for _, suffix := range volumes() {
		name := "gdcs-" + r.version + suffix + ".pdf"
		data, err := host.Read("build/" + name)
		if err != nil {
			return err
		}
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			return fmt.Errorf("invalid PDF %s", name)
		}
		r.files["dist/"+name] = file{data: data}
	}
	return r.kit(ctx)
}

func (r *release) selectFiles(group, pattern string) error {
	list := r.group(group)
	if !strings.HasSuffix(pattern, "/") {
		if _, ok := r.files[pattern]; !ok {
			return fmt.Errorf("missing input %s", pattern)
		}
		list[pattern] = pattern
		return nil
	}
	found := false
	for name := range r.files {
		if strings.HasPrefix(name, pattern) {
			list[name] = name
			found = true
		}
	}
	if !found {
		return fmt.Errorf("no inputs under %s", pattern)
	}
	return nil
}

func (r *release) kit(ctx context.Context) error {
	kit := r.group("conformity")
	for _, path := range []string{".dockerignore", "Dockerfile", "tools/toolchain.json", "docs/directives.json", "standard/controls.json"} {
		data, err := host.Read("build/kit/" + path)
		if err != nil {
			return err
		}
		if len(data) == 0 || !bytes.Equal(data, r.files[path].data) {
			return fmt.Errorf("stale kit file %s", path)
		}
		kit[path] = path
	}
	for _, name := range []string{"gdcs", "gdcscheck"} {
		data, err := host.Read("build/kit/bin/" + name)
		if err != nil {
			return err
		}
		deps, err := r.checkExecutable(name, data)
		if err != nil {
			return err
		}
		key := "dist/" + name + "-" + r.version + "-linux-amd64"
		r.files[key] = file{data: data, executable: true}
		r.linked[key] = deps
		kit["bin/"+name] = key
	}
	return r.notices(ctx)
}

func (r *release) compress() error {
	for _, name := range sorted(r.archives) {
		data, err := r.tarball(r.archives[name])
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		r.files[name] = file{data: data}
	}
	return nil
}

func (r *release) tarball(list members) (data []byte, err error) {
	var buf bytes.Buffer
	zipped := gzip.NewWriter(&buf)
	tarball := tar.NewWriter(zipped)
	defer func() {
		err = errors.Join(err, tarball.Close(), zipped.Close())
		if err == nil {
			data = buf.Bytes()
		}
	}()
	for _, name := range sorted(list) {
		entry, ok := r.files[list[name]]
		if !ok || !valid(name) {
			return nil, fmt.Errorf("invalid member %q", name)
		}
		header := tar.Header{Name: name, Size: int64(len(entry.data)), Mode: 0o644, ModTime: r.stamp, Typeflag: tar.TypeReg, Format: tar.FormatPAX}
		if entry.executable {
			header.Mode = 0o755
		}
		if err = tarball.WriteHeader(&header); err != nil {
			return nil, err
		}
		if _, err = tarball.Write(entry.data); err != nil {
			return nil, err
		}
	}
	return nil, nil
}
