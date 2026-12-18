// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package resilience

import (
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

func TestStudyRecords(t *testing.T) {
	t.Chdir("../..")
	if err := Verify(); err != nil {
		t.Fatal(err)
	}
	raw, err := host.Read("evidence/resilience-1.26.12.json")
	if err != nil {
		t.Fatal(err)
	}
	var original record
	if err = contract.Decode(raw, &original); err != nil {
		t.Fatal(err)
	}
	for _, edit := range []struct {
		name  string
		apply func(*record)
	}{
		{"wrong edition", func(r *record) { r.Edition = "old" }},
		{"compiler", func(r *record) { r.Compiler = "go1.27.5 linux/amd64" }},
		{"database", func(r *record) { r.Database = "unbound" }},
		{"clock", func(r *record) { r.End = r.Start.Add(-time.Second) }},
		{"source", func(r *record) { delete(r.Sources, "go.mod") }},
		{"skip", func(r *record) { r.Race = strings.Replace(r.Race, "--- PASS:", "--- SKIP:", 1) }},
		{"substitution", func(r *record) { r.Race = strings.ReplaceAll(r.Race, "/stale-commit", "/other") }},
		{"duplicate", func(r *record) { r.Race = strings.ReplaceAll(r.Race, "TestLeaseCycle", "TestReloadAdmission") }},
		{"no terminal", func(r *record) { r.SQL = strings.TrimSuffix(r.SQL, "PASS\n") }},
		{"wrong conflict", func(r *record) { r.SQL = strings.ReplaceAll(r.SQL, "40001", "23505") }},
	} {
		r := original
		r.Sources = maps.Clone(original.Sources)
		edit.apply(&r)
		if r.validate("1.26.12") == nil {
			t.Errorf("%s accepted", edit.name)
		}
	}
}
