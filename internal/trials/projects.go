// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type projectCases struct {
	Probe      string
	Racy       string
	Restricted string
	Mutations  [][5]string
}

func (r *run) versions(ctx context.Context) {
	var cases projectCases
	if !r.fixture("projects", &cases) {
		return
	}
	const mod = "module example.org/probe\n\ngo 1.26.0\n"
	r.write("go.mod", mod)
	r.write("probe.go", cases.Probe)
	r.command(ctx, ".", "go", "test", "./...")
	r.write("probe.go", strings.ReplaceAll(cases.Probe, "bytes.Cut(", "bytes.CutLast("))
	if r.minor == "1.26" {
		r.expect(ctx, ".", invocation{status: 1, want: "undefined: bytes.CutLast"}, "go", "build", "./...")
		return
	}
	r.command(ctx, ".", "go", "build", "./...")
	r.expect(ctx, ".", invocation{status: 1, want: "bytes.CutLast requires go1.27"}, "go", "test", "./...")
	r.write("go.mod", strings.ReplaceAll(mod, "1.26.0", "1.27.0"))
	r.command(ctx, ".", "go", "test", "./...")
}

func (r *run) workspace(ctx context.Context, minor string) string {
	dir := "workspace-" + minor
	r.copyDir("tests/projects/testdata", dir)
	if minor == "1.27" {
		for _, name := range []string{"go.work", "cli/go.mod", "count/go.mod", "service/go.mod", "pipeline/go.mod"} {
			rel := dir + "/" + name
			r.mutate(rel, "go 1.26.0", "go 1.27.0")
		}
	}
	r.repository(ctx, dir)
	return dir
}

func (r *run) mutate(name, old, replacement string) string {
	original := r.read(r.tmp, name)
	if r.verify(old != "" && strings.Count(original, old) == 1, "stale fixture mutation %q in %s", old, name) {
		r.write(name, strings.Replace(original, old, replacement, 1))
	}
	return original
}

type lintIssue struct {
	FromLinter   string
	Text         string
	DirectiveIDs []string `json:"DirectiveIds"`
	Pos          struct {
		Line, Column int
		Filename     string
	}
}

func (r *run) lint(name string) []lintIssue {
	var report struct{ Issues []lintIssue }
	r.readReport(name, &report)
	return report.Issues
}

func (r *run) contrast(ctx context.Context) {
	project := r.workspace(ctx, r.minor)
	r.integrated(ctx, project, 0, "", "test", "-count=1")
	r.interventions(ctx, project, true)
}

func (r *run) integrated(ctx context.Context, project string, status int, want string, args ...string) {
	args = append(args, "./cli/...", "./count/...", "./pipeline/...", "./service/...")
	spec := invocation{status: status, want: want, env: []string{"GOWORK=auto"}}
	r.expect(ctx, project, spec, append([]string{"go"}, args...)...)
}

func (r *run) contrastLint(ctx context.Context, project, pkg, name string, expect int) {
	spec := invocation{env: []string{"GOWORK=auto"}, status: expect}
	r.expect(ctx, project, spec, "golangci-lint", "run", "-c", ".golangci.yml", "--output.json.path="+r.path(name), pkg)
	issues := r.lint(name)
	if r.verify(len(issues) == expect, "unexpected %s diagnostics %v", pkg, issues) && expect == 1 {
		r.verify(issues[0].FromLinter == "gosec" && strings.Contains(issues[0].Text, "G115"), "expected G115 for %s, got %v", pkg, issues)
	}
}

func (r *run) interventions(ctx context.Context, project string, compare bool) {
	var cases projectCases
	if !r.fixture("projects", &cases) || !r.verify(len(cases.Mutations) == 4, "expected four project mutations") {
		return
	}
	for _, change := range cases.Mutations {
		path, before, after, test, reason := change[0], change[1], change[2], change[3], change[4]
		rel := project + "/" + path
		pkg := "./" + filepath.Dir(path) + "/..."
		if compare {
			r.contrastLint(ctx, project, pkg, test+"-before.json", 0)
		}
		original := r.mutate(rel, before, after)
		if test == "TestLookup" {
			r.mutate(rel, "\t\"slices\"\n", "")
		}
		if compare {
			r.expect(ctx, project, invocation{env: []string{"GOWORK=auto"}}, "go", "build", "-o", os.DevNull, pkg)
			count := 0
			if test == "TestCount" {
				count = 1
			}
			r.contrastLint(ctx, project, pkg, test+"-after.json", count)
		}
		r.expect(ctx, filepath.Dir(rel), invocation{env: []string{"GOWORK=auto"}, status: 1, want: reason},
			"go", "test", "-count=1", "-run", "^"+test+"$")
		r.write(rel, original)
	}
	if !compare {
		r.restrictions(ctx, project+"/pipeline", cases)
	}
}

// Deliberately racy code must be rejected by the race detector. The unsafe
// declarations in the second probe are compiled and analyzed, never invoked.
func (r *run) restrictions(ctx context.Context, dir string, cases projectCases) {
	race := dir + "/race_test.go"
	r.write(race, cases.Racy)
	r.expect(ctx, dir, invocation{status: 1, want: "WARNING: DATA RACE"}, "go", "test", "-race", "-count=1", "-run", "^TestRaceControl$")
	r.remove(race)
	forbidden := dir + "/forbidden.go"
	r.write(forbidden, cases.Restricted)
	r.command(ctx, dir, "gofmt", "-w", "forbidden.go")
	r.command(ctx, dir, "go", "build", "./...")
	r.expect(ctx, dir, invocation{status: 1, want: "forbidigo"}, "golangci-lint", "run", "-c", "../.golangci.yml", "--output.json.path="+r.path("restricted.json"), "./...")
	var got []string
	for _, issue := range r.lint("restricted.json") {
		if filepath.Base(issue.Pos.Filename) == "forbidden.go" {
			got = append(got, fmt.Sprintf("%s:%d", issue.FromLinter, issue.Pos.Line))
		}
	}
	slices.Sort(got)
	r.verify(slices.Equal(got, []string{"depguard:3", "forbidigo:11", "forbidigo:14", "forbidigo:17", "gochecknoinits:5"}), "unexpected restricted constructs %v", got)
	r.remove(forbidden)
}

func (r *run) projects(ctx context.Context, release bool) {
	for _, minor := range []string{"1.26", "1.27"} {
		project := r.workspace(ctx, minor)
		if minor > r.minor {
			r.integrated(ctx, project, 1, "requires go >= 1.27.0", "test")
			continue
		}
		r.integrated(ctx, project, 0, "", "test", "-count=1", "-timeout=60s")
		r.integrated(ctx, project, 0, "", "test", "-count=1", "-race", "-timeout=60s")
		output := r.expect(ctx, project, invocation{want: "Passed 4 module(s)"}, "gdcs", "check", "--report-dir", r.path("reports-"+minor))
		r.verify(!strings.Contains(output, "Cross checks only"), "missing native checks")
		if minor != r.minor {
			continue
		}
		r.interventions(ctx, project, false)
		r.stress(ctx, project, release)
		for _, platform := range [][2]string{{"linux", "386"}, {"linux", "arm64"}, {"js", "wasm"}} {
			spec := invocation{env: []string{"GOWORK=auto", "GOOS=" + platform[0], "GOARCH=" + platform[1], "CGO_ENABLED=0"}}
			r.expect(ctx, project, spec, "go", "build", "./cli/...", "./count/...", "./pipeline/...", "./service/...")
		}
	}
}

func (r *run) stress(ctx context.Context, project string, release bool) {
	repeats, duration := "5", "1000x"
	if release {
		repeats, duration = "100", "60s"
	}
	r.command(ctx, project+"/pipeline", "go", "test", "-race", "-count="+repeats, "-timeout=60s", "-run", "^Test(Drain|Cancel)$")
	output := r.command(ctx, project+"/count", "go", "test", "-run", "^$", "-fuzz", "^FuzzParse$", "-fuzztime="+duration, "-parallel=2")
	r.report.FuzzExecutions, r.err = preserveCount(output, r.err)
}

func preserveCount(log string, prior error) (uint64, error) {
	if prior != nil {
		return 0, prior
	}
	matches := regexp.MustCompile(`execs: ([0-9]+)`).FindAllStringSubmatch(log, -1)
	if len(matches) == 0 {
		return 0, errors.New("missing fuzz count")
	}
	count, err := strconv.ParseUint(matches[len(matches)-1][1], 10, 64)
	if err != nil || count == 0 {
		return 0, errors.New("invalid fuzz count")
	}
	return count, nil
}
