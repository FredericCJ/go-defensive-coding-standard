// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package teaching

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/novice"
)

func TestPublishedPopulation(t *testing.T) {
	t.Chdir("../..")
	if err := Generate(true); err != nil {
		t.Fatal(err)
	}
	var c Catalogue
	if err := load("docs/mistakes.json", &c); err != nil {
		t.Fatal(err)
	}
	type population struct{ primary, challenge int }
	byMode := map[string]population{}
	var frozen []novice.Case
	for _, item := range c.Cases {
		group := byMode[item.Mode]
		if item.Holdout {
			frozen = append(frozen, item)
			group.challenge++
		} else {
			group.primary++
		}
		byMode[item.Mode] = group
	}
	want := map[string]population{"behavior": {60, 13}, "syntax": {2, 0}, "checker": {7, 3}, "review": {96, 17}}
	if !maps.Equal(byMode, want) {
		t.Fatalf("unexpected B34 populations %v", byMode)
	}
	raw, err := json.Marshal(frozen)
	if err != nil || c.ChallengeHash != host.Sum(raw) {
		t.Fatalf("challenge fingerprint: %v", err)
	}
}

// Synthetic positive outcomes exercise only the evidence reader. The runner
// must independently execute the actual pairs before publishing the ledger.
func TestDispositionBinding(t *testing.T) {
	t.Chdir("../..")
	src, err := inputs()
	if err != nil {
		t.Fatal(err)
	}
	c := Catalogue{Edition: "5.0.0-rc.2", Cases: []novice.Case{
		{ID: "ERR-01", Mode: "behavior"},
		{ID: "SRC-01", Mode: "checker", Check: "encoding"},
		{ID: "FMT-02", Mode: "syntax", Check: "brace"},
		{ID: "H17", Mode: "review", Reason: "Review the ownership contract."},
	}}
	start := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	r := run{Version: c.Edition, Go: "1.27.5", Start: start, End: start.Add(time.Minute), Inputs: src, Results: []novice.Outcome{
		{ID: "ERR-01", Control: "passed", Mutant: "killed", Witness: "TestStudentAnswer: contract ERR-01"},
		{ID: "SRC-01", Control: "passed", Mutant: "killed", Witness: "encoding"},
		{ID: "FMT-02", Control: "passed", Mutant: "killed", Witness: "brace"},
		{ID: "H17", Control: "review", Mutant: "review", Witness: "Review the ownership contract."},
	}}
	if err = r.validate(c, r.Go, false); err != nil {
		t.Fatal(err)
	}
	prior := r
	prior.Version = "5.0.0-rc.1"
	prior.Results = slices.Clone(r.Results)
	slices.Reverse(prior.Results)
	if err = prior.validate(c, r.Go, true); err != nil {
		t.Fatal(err)
	}
	if prior.validate(c, r.Go, false) == nil || r.validate(c, r.Go, true) == nil {
		t.Fatal("baseline and current edition interchanged")
	}
	for _, test := range []struct {
		name   string
		change func(*run)
	}{
		{"compiler", func(d *run) { d.Go = "1.26.12" }},
		{"timestamp", func(d *run) { d.End = d.Start }},
		{"changed source", func(d *run) { d.Inputs["docs/mistakes.json"] = host.Sum(nil) }},
		{"omitted source", func(d *run) { delete(d.Inputs, "Dockerfile") }},
		{"duplicate", func(d *run) { d.Results[2] = d.Results[1] }},
		{"missing", func(d *run) { d.Results = d.Results[1:] }},
		{"unknown", func(d *run) { d.Results[1].ID = "unknown" }},
		{"false positive", func(d *run) { d.Results[0].Control = "false-positive" }},
		{"survivor", func(d *run) { d.Results[1].Mutant = "survived" }},
		{"empty witness", func(d *run) { d.Results[1].Witness = "" }},
		{"wrong contract", func(d *run) { d.Results[0].Witness = "TestStudentAnswer: contract ERR-02" }},
		{"substituted diagnostic", func(d *run) { d.Results[1].Witness = d.Results[2].Witness }},
		{"unexpected syntax failure", func(d *run) { d.Results[2].Witness = "timeout" }},
		{"changed review rationale", func(d *run) { d.Results[3].Witness = "approved" }},
		{"spurious review kill", func(d *run) { d.Results[3].Control = "passed"; d.Results[3].Mutant = "killed" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			d := r
			d.Inputs = maps.Clone(r.Inputs)
			d.Results = slices.Clone(r.Results)
			test.change(&d)
			if d.validate(c, r.Go, false) == nil {
				t.Fatal("accepted changed teaching result")
			}
		})
	}
}
