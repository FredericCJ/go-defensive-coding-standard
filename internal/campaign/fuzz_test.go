// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package campaign

import (
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

func finalLine(n uint64) string {
	return "fuzz: elapsed: 5m0s, execs: " + strconv.FormatUint(n, 10) + " (0/sec), new interesting: 2 (total: 10)"
}

func TestCounter(t *testing.T) {
	for _, n := range []uint64{0, 1, 1000, 1<<53 + 1, math.MaxUint64} {
		got, err := count(finalLine(n))
		if err != nil || got != n {
			t.Errorf("counter %d returned %d, %v", n, got, err)
		}
	}
	for _, broken := range []string{
		"", "PASS", "fuzz: elapsed: 0s, gathering baseline coverage: 0/4 completed",
		"log: " + finalLine(1234), "fuzz: elapsed: 5m0s, execs: 12.5 (0/sec)",
		"fuzz: elapsed: 5m0s, execs: -1 (0/sec)", "fuzz: elapsed: 5m0s, execs: 18446744073709551616 (0/sec)",
	} {
		if _, err := count(broken); err == nil {
			t.Errorf("accepted counter %q", broken)
		}
	}
}

// Use a dedicated Git index even when called by a hook. No real study
// records are necessary and an untracked input must participate in the hash.
func sampleRun(t *testing.T) data {
	t.Helper()
	root := t.TempDir()
	t.Chdir(root)
	dir := filepath.Join(root, ".git")
	t.Setenv("GIT_DIR", dir)
	t.Setenv("GIT_WORK_TREE", root)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(dir, "index"))
	if _, err := host.Capture(t.Context(), "git", "init", "--quiet"); err != nil {
		t.Fatal(err)
	}
	const path = "internal/lessons/property_test.go"
	if err := host.Write(path, []byte("package lessons\n")); err != nil {
		t.Fatal(err)
	}
	sums, err := inputs(t.Context(), "")
	if err != nil || sums[path] == "" {
		t.Fatalf("missing B35 input: %v", err)
	}
	start := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	r := data{Compiler: "1.26.12", Budget: "5m", Workers: 2, Source: sums}
	expected := map[string]string{
		"Arithmetic": "lessons", "Equality": "lessons", "Framing": "lessons", "Decoding": "lessons",
		"ShortIO": "lessons", "Ownership": "lessons", "Cancellation": "lessons", "Replay": "lessons",
		"Evidence": "contract", "Review": "assessment", "Workload": "assessment", "Release": "assessment",
	}
	for _, f := range targets() {
		if expected[f.Name] != f.Package || f.Package == "" {
			t.Fatalf("unexpected target %+v", f)
		}
		delete(expected, f.Name)
		r.Results = append(r.Results, observation{Target: f, Start: start, End: start.Add(5 * time.Minute), Executions: 1000, Last: finalLine(1000), Status: "passed"})
	}
	if len(expected) != 0 {
		t.Fatalf("missing targets %v", expected)
	}
	return r
}

func TestEvidenceBinding(t *testing.T) {
	r := sampleRun(t)
	if err := r.validate(t.Context(), r.Compiler, true); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name   string
		change func(*data)
	}{
		{"compiler", func(d *data) { d.Compiler = "1.27.5" }},
		{"smoke substituted", func(d *data) { d.Budget = "1000x" }},
		{"worker count", func(d *data) { d.Workers = 1 }},
		{"missing target", func(d *data) { d.Results = d.Results[1:] }},
		{"repeated target", func(d *data) { d.Results[1] = d.Results[0] }},
		{"wrong package", func(d *data) { d.Results[0].Target.Package = "contract" }},
		{"counter mismatch", func(d *data) { d.Results[0].Executions++ }},
		{"empty run", func(d *data) { d.Results[0].Executions = 0; d.Results[0].Last = finalLine(0) }},
		{"truncated", func(d *data) { d.Results[0].End = d.Results[0].End.Add(-time.Nanosecond) }},
		{"incomplete", func(d *data) { d.Results[0].Status = "incomplete" }},
		{"omitted input", func(d *data) { clear(d.Source) }},
		{"unexpected input", func(d *data) { d.Source["ghost"] = host.Sum(nil) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			d := r
			d.Results = slices.Clone(r.Results)
			d.Source = maps.Clone(r.Source)
			test.change(&d)
			if d.validate(t.Context(), r.Compiler, true) == nil {
				t.Fatal("accepted changed campaign")
			}
		})
	}
	if err := host.Write("internal/lessons/property_test.go", []byte("package lessons\n// changed\n")); err != nil {
		t.Fatal(err)
	}
	if r.validate(t.Context(), r.Compiler, true) == nil {
		t.Fatal("accepted changed input bytes")
	}
}

func TestSmokeAndRead(t *testing.T) {
	r := sampleRun(t)
	r.Budget = "1000x"
	if err := r.validate(t.Context(), r.Compiler, false); err != nil {
		t.Fatal(err)
	}
	r.Results[0].Executions = 999
	r.Results[0].Last = finalLine(999)
	if r.validate(t.Context(), r.Compiler, false) == nil {
		t.Fatal("short smoke run accepted")
	}
	for _, raw := range []string{`{"results":[{"status":"passed","status":"incomplete"}]}`, `{"workers":1,"w\u006frkers":2}`, `{}{}`} {
		if err := host.Write("replay.json", []byte(raw)); err != nil {
			t.Fatal(err)
		}
		if _, err := read("replay.json"); err == nil {
			t.Fatal("ambiguous evidence accepted")
		}
	}
}
