// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

const contracts = "tests/rc2/testdata"

type fixtureModule struct {
	dir   string
	files []string
}

// Enumerate nested modules independently of ./... in the root module.
// Keep this list and the precise diagnostic expectations in sync with
// docs/fixture-review.md when adding or changing an experiment.
func fixtureModules() []fixtureModule {
	return []fixtureModule{
		{"tests/projects/testdata/count", []string{"count.go", "count_test.go"}},
		{"tests/projects/testdata/cli", []string{"main.go", "main_test.go"}},
		{"tests/projects/testdata/pipeline", []string{"pipeline.go", "pipeline_test.go"}},
		{"tests/projects/testdata/service", []string{"service.go", "service_test.go"}},
		{"tests/security/testdata", []string{"release_test.go", "service_test.go"}},
		{"tests/memory/continuous", []string{"main_linux.go", "main_linux_test.go"}},
		{"tests/memory/testdata", []string{"main_linux.go", "work_linux.go", "work_linux_test.go"}},
		{contracts, []string{
			"boundaries_test.go", "concurrency_test.go", "io_test.go", "language_test.go",
			"ledger_linux_test.go", "native.go", "native_test.go",
		}},
	}
}

func fixtureInventory(tree fs.FS, modules []fixtureModule) error {
	want := []string{"tests/projects/testdata/go.work"}
	for _, m := range modules {
		want = append(want, m.dir+"/go.mod")
		for _, file := range m.files {
			want = append(want, m.dir+"/"+file)
		}
	}
	slices.Sort(want)
	var got []string
	err := fs.WalkDir(tree, "tests", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("unexpected fixture file type %s", name)
		}
		switch path.Ext(name) {
		case ".go", ".mod", ".sum", ".work", ".c", ".h", ".cc", ".cpp", ".cxx", ".s", ".S", ".syso":
			got = append(got, name)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if !slices.Equal(got, want) {
		return fmt.Errorf("fixture inventory mismatch: got %v, expected %v", got, want)
	}
	return nil
}

func expectedBoundary(dir string) []position {
	switch dir {
	case contracts:
		return []position{
			{"MEM-11", "ledger_linux_test.go", 113, "Munmap"},
			{"MEM-11", "ledger_linux_test.go", 120, "Mmap"},
		}
	case "tests/memory/testdata":
		// The analyzer sees the package once alone and once with its tests.
		production := []position{
			{"MEM-14", "main_linux.go", 124, "GC"},
			{"MEM-11", "work_linux.go", 35, "Mmap"},
			{"MEM-11", "work_linux.go", 131, "Munmap"},
		}
		return slices.Concat(production, production, []position{
			{"MEM-11", "work_linux_test.go", 42, "Munmap"},
			{"MEM-11", "work_linux_test.go", 47, "Munmap"},
			{"MEM-11", "work_linux_test.go", 56, "Munmap"},
			{"MEM-11", "work_linux_test.go", 100, "Munmap"},
		})
	default:
		return nil
	}
}

func fixtureLint(dir string, issues []lintIssue) error {
	if issues == nil {
		return fmt.Errorf("missing lint issue list for %s", dir)
	}
	var want, got []string
	if dir == contracts {
		const denied = "import 'unsafe' is not allowed from list 'direct-imports': Direct use of unsafe requires a reviewed boundary."
		want = []string{
			"depguard language_test.go:16:2 " + denied,
			"depguard native.go:5:27 " + denied,
			"depguard native.go:18:8 " + denied,
			"govet language_test.go:43:12 nilness: nil dereference in load",
			"predeclared language_test.go:50:2 len: shadows predeclared identifier",
		}
	}
	for _, issue := range issues {
		p := issue.Pos
		file, ok := strings.CutPrefix(p.Filename, dir+"/")
		if !ok {
			return fmt.Errorf("unexpected lint source %s for %s", p.Filename, dir)
		}
		got = append(got, fmt.Sprintf("%s %s:%d:%d %s", issue.FromLinter, file, p.Line, p.Column, issue.Text))
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		return fmt.Errorf("%s: unexpected fixture lint results %v, expected %v", dir, got, want)
	}
	return nil
}

func (r *run) checkFixtures(ctx context.Context) {
	modules := fixtureModules()
	r.record(fixtureInventory(r.src.FS(), modules))
	r.write(".golangci.yml", r.read(r.src, ".golangci.yml"))
	// Copy all local replacement targets before running any module in isolation.
	for _, m := range modules {
		r.copyDir(m.dir, m.dir)
	}
	for i, m := range modules {
		if r.err != nil {
			return
		}
		r.formatted(ctx, m.dir)
		imports := r.command(ctx, m.dir, "goimports1.26", "-l", ".")
		r.verify(imports == "", "%s: import formatting differs: %s", m.dir, imports)
		r.command(ctx, m.dir, "go", "mod", "tidy", "-diff")
		r.command(ctx, m.dir, "go", "vet", "./...")
		file := fmt.Sprintf("lint-fixture-%d.json", i)
		spec := invocation{}
		if m.dir == contracts {
			spec.status = 1
		}
		r.expect(ctx, m.dir, spec, "golangci-lint", "run", "-c", r.path(".golangci.yml"), "--output.json.path="+r.path(file), "./...")
		r.record(fixtureLint(m.dir, r.lint(file)))
		r.positions(ctx, m.dir, nil, expectedBoundary(m.dir))
	}
}
