// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/assessment"
)

type location struct {
	PhysicalLocation struct {
		ArtifactLocation struct{ URI string }
		Region           struct{ StartLine, StartColumn int }
	}
}

type boundaryReport struct {
	Runs []struct {
		Results []struct {
			RuleID    string
			Locations []location
		}
	}
}

type position struct {
	rule, name string
	line       int
	token      string
}

// Verify both the verdict and exact location. An unrelated diagnostic cannot
// satisfy a negative control, even when the overall command fails.
func (r *run) positions(ctx context.Context, dir string, flags []string, want []position) {
	if r.err != nil {
		return
	}
	prefix := fmt.Sprintf("boundary-%d", r.report.Checks)
	ids, err := assessment.Boundary(ctx, r.path(dir), nil, nil, flags, r.path(prefix))
	r.record(err)
	var report boundaryReport
	if !r.readReport(prefix+".sarif", &report) || !r.verify(len(report.Runs) == 1, "expected one SARIF run") {
		return
	}
	var got, expected, expectedIDs []string
	for _, row := range report.Runs[0].Results {
		if !r.verify(len(row.Locations) == 1, "expected one position for %s", row.RuleID) {
			return
		}
		loc := row.Locations[0].PhysicalLocation
		got = append(got, fmt.Sprintf("%s %s:%d:%d", row.RuleID, loc.ArtifactLocation.URI, loc.Region.StartLine, loc.Region.StartColumn))
	}
	for _, entry := range want {
		path := dir + "/" + entry.name
		lines := strings.Split(r.read(r.tmp, path), "\n")
		if !r.verify(entry.line > 0 && entry.line <= len(lines), "missing fixture line %s:%d", path, entry.line) {
			return
		}
		col := strings.Index(lines[entry.line-1], entry.token) + 1
		if !r.verify(col > 0, "token %s absent from %s:%d", entry.token, path, entry.line) {
			return
		}
		uri := url.URL{Scheme: "file", Path: r.path(path)}
		expected = append(expected, fmt.Sprintf("%s %s:%d:%d", entry.rule, uri.String(), entry.line, col))
		expectedIDs = append(expectedIDs, entry.rule)
	}
	slices.Sort(got)
	slices.Sort(expected)
	slices.Sort(expectedIDs)
	r.verify(slices.Equal(got, expected) && slices.Equal(ids, slices.Compact(expectedIDs)), "expected positions %v, got %v with IDs %v", expected, got, ids)
}

func (r *run) analyzer(ctx context.Context) {
	var cases struct{ Clean, Negative, Generated string }
	if !r.fixture("analyzer", &cases) {
		return
	}
	r.write("analyzer/go.mod", "module example.org/check\n\ngo 1.26.0\n")
	r.write("analyzer/clean.go", cases.Clean)
	r.write("analyzer/cases.go", cases.Negative)
	r.positions(ctx, "analyzer", nil, nil)
	r.positions(ctx, "analyzer", []string{"-tags=examine"}, []position{
		{"NUM-07", "cases.go", 5, "00"}, {"NUM-07", "cases.go", 5, "010"},
		{"NUM-07", "cases.go", 5, "0640"}, {"NUM-07", "cases.go", 5, "0_640"},
		{"API-07", "cases.go", 6, "limit"}, {"API-07", "cases.go", 7, "input"},
		{"API-07", "cases.go", 8, "unused"},
	})
	r.write("analyzer/generated.go", cases.Generated)
	r.positions(ctx, "analyzer", nil, []position{
		{"MEM-14", "generated.go", 7, "GC"}, {"MEM-11", "generated.go", 8, "Mmap"},
	})
	r.write("study/go.mod", "module example.org/study\n\ngo 1.26.0\n")
	r.write("study/x.go", "package study\nimport (rt \"runtime\"; \"syscall\")\nvar g = rt.GC\nvar m = syscall.Mmap\n")
	r.positions(ctx, "study", nil, []position{{"MEM-14", "x.go", 3, "GC"}, {"MEM-11", "x.go", 4, "Mmap"}})
	if r.err != nil {
		return
	}
	allowed := []string{"example.org/study"}
	ids, err := assessment.Boundary(ctx, r.path("study"), allowed, allowed, nil, "")
	r.record(err)
	r.verify(len(ids) == 0, "unexpected scoped diagnostics %v", ids)
	r.write("study/x.go", "package study\nfunc GC() {}\nvar use = GC\n")
	r.positions(ctx, "study", nil, nil)
}
