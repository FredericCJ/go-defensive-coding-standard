// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/security"
)

type object = map[string]any

type control struct {
	ID, Framework, Profile, Rationale  string
	Assessment                         string `json:"assessment_rationale"`
	Level                              int
	Risks, Directives, OutsideProfiles []string
}

type gapReport struct {
	Status     string
	Counts     map[string]int
	Controls   []control
	Frameworks object
}

func (r *run) gap(profiles []string, evidence object) gapReport {
	var result gapReport
	report, err := security.Report(profiles, evidence, "", nil)
	r.record(err)
	data, err := json.Marshal(report)
	r.record(err)
	r.record(json.Unmarshal(data, &result))
	return result
}

func (r *run) security(ctx context.Context) {
	profiles := []string{"service", "open-source", "distribution"}
	counts := map[string]int{"ASVS": 253, "OSPS": 24, "SLSA": 7}
	all := r.gap(profiles, nil)
	if !r.verify(all.Status == "incomplete" && len(all.Controls) == 284 && all.Counts["missing"] == 284, "unexpected gap coverage %v", all.Counts) {
		return
	}
	r.coverage(all.Controls, counts)
	r.selectProfiles(counts)
	r.decisions(profiles, all.Controls)
	r.invalidEvidence(profiles)
	r.invalidRegister(profiles)
	if r.err != nil {
		return
	}
	r.copyDir("tests/security/testdata", "checks")
	r.formatted(ctx, "checks")
	tests := r.raceTests(ctx, "checks", 0)
	r.report.Cases = make(map[string][]string)
	total := 0
	for name, outcome := range tests.outcomes {
		if !r.verify(outcome == "pass", "security test %s: %s", name, outcome) {
			return
		}
		parent := false
		for other := range tests.outcomes {
			if strings.HasPrefix(other, name+"/") {
				parent = true
				break
			}
		}
		if parent {
			continue
		}
		total++
		for _, id := range []string{"B14", "B15", "B16"} {
			if strings.HasPrefix(name, "Test"+id) {
				r.report.Cases[id] = append(r.report.Cases[id], name)
			}
		}
	}
	for id, n := range map[string]int{"B14": 9, "B15": 17, "B16": 10} {
		rows := r.report.Cases[id]
		slices.Sort(rows)
		r.verify(len(rows) == n, "unexpected %s cases %v", id, rows)
	}
	r.verify(total == 36, "unexpected security case count %d", total)
	r.report.Counts = counts
	r.report.Counts["registerTests"] = 5
}

func (r *run) coverage(rows []control, counts map[string]int) {
	rules := map[string][]string{}
	for _, d := range r.directives() {
		rules[d.ID] = d.Profiles
	}
	actual := map[string]int{}
	levels := map[int]int{}
	risks := map[string]bool{}
	for _, row := range rows {
		actual[row.Framework]++
		if row.Framework == "ASVS" {
			levels[row.Level]++
		}
		r.verify(len(row.Directives) > 0, "missing links for %s", row.ID)
		for _, code := range row.Directives {
			scopes := rules[code]
			if row.ID == "v5.0.0-1.4.3" && code == "MEM-12" {
				r.verify(slices.Equal(scopes, []string{"external-memory"}), "unexpected external adapter scope")
			} else {
				r.verify(slices.Contains(scopes, "baseline") || slices.Contains(scopes, row.Profile), "missing role for %s %s", row.ID, code)
			}
		}
		for _, risk := range row.Risks {
			risks[risk] = true
		}
	}
	r.verify(maps.Equal(actual, counts) && maps.Equal(levels, map[int]int{1: 70, 2: 183}), "unexpected framework distribution %v %v", actual, levels)
	r.verify(len(risks) == 20, "unexpected risk population")
	for i := 1; i <= 10; i++ {
		r.verify(risks[fmt.Sprintf("A%02d:2025", i)] && risks[fmt.Sprintf("API%d:2023", i)], "missing risk %d", i)
	}
}

func (r *run) selectProfiles(counts map[string]int) {
	for role, framework := range map[string]string{"service": "ASVS", "open-source": "OSPS", "distribution": "SLSA"} {
		report := r.gap([]string{role}, nil)
		r.verify(len(report.Frameworks) == 1 && report.Frameworks[framework] != nil && report.Status == "incomplete" &&
			report.Counts["missing"] == counts[framework], "profile mismatch %s", role)
	}
	for _, p := range []struct{ profiles, excluded []string }{
		{[]string{"service"}, []string{"MEM-12"}},
		{[]string{"service", "external-memory"}, nil},
	} {
		report := r.gap(p.profiles, nil)
		i := slices.IndexFunc(report.Controls, func(c control) bool { return c.ID == "v5.0.0-1.4.3" })
		r.verify(i >= 0 && slices.Equal(report.Controls[i].OutsideProfiles, p.excluded), "missing outside-profile warning")
	}
	empty := r.gap([]string{"baseline", "memory-sensitive", "external-memory"}, nil)
	r.verify(len(empty.Controls) == 0 && empty.Status == "incomplete", "unexpected empty-scope status")
}

func decision(status string) object {
	return object{"status": status, "evidence": "mock/record", "rationale": "Synthetic review case."}
}

func (r *run) decisions(profiles []string, rows []control) {
	evidence := object{}
	excluded := object{}
	for _, row := range rows {
		evidence[row.ID] = decision("verified")
		excluded[row.ID] = decision("verified")
		if row.Framework == "OSPS" {
			excluded[row.ID] = decision("inapplicable")
		}
	}
	r.verify(r.gap(profiles, evidence).Status == "reported", "complete self report")
	evidence[rows[0].ID] = decision("inapplicable")
	evidence[rows[1].ID] = decision("partial")
	r.verify(r.gap(profiles, evidence).Status == "incomplete", "partial report")
	evidence[rows[2].ID] = decision("failed")
	delete(evidence, rows[3].ID)
	changed := r.gap(profiles, evidence)
	r.verify(changed.Status == "findings" && maps.Equal(changed.Counts, map[string]int{
		"verified": 280, "inapplicable": 1, "partial": 1, "failed": 1, "missing": 1,
	}), "unexpected decision counts %v", changed.Counts)
	r.verify(len(changed.Controls) > 0 && changed.Controls[0].Rationale == rows[0].Rationale &&
		changed.Controls[0].Assessment == "Synthetic review case.", "rationale overwritten")
	r.verify(r.gap(profiles, nil).Counts["missing"] == 284, "decision state leaked")
	r.verify(r.gap(profiles, excluded).Status == "incomplete", "unverified framework")
}

func (r *run) invalidEvidence(profiles []string) {
	const key = "v5.0.0-8.4.1"
	for _, bad := range []object{{"unknown": decision("verified")}, {key: decision("unknown")}, {key: object{"status": "verified"}}} {
		_, err := security.Report(profiles, bad, "", nil)
		r.verify(err != nil, "invalid decision accepted")
	}
	for _, change := range []object{{"evidence": " two words "}, {"rationale": " "}, {"unexpected": true}} {
		d := decision("verified")
		maps.Copy(d, change)
		_, err := security.Report(profiles, object{key: d}, "", nil)
		r.verify(err != nil, "malformed decision accepted")
	}
	_, err := security.Report([]string{"distribution"}, object{key: decision("verified")}, "", nil)
	r.verify(err != nil, "out-of-scope decision accepted")
	_, err = security.Report([]string{"services"}, nil, "", nil)
	r.verify(err != nil, "unknown profile accepted")
}

func (r *run) invalidRegister(profiles []string) {
	var data object
	r.record(json.Unmarshal([]byte(r.read(r.src, "standard/controls.json")), &data))
	rows, ok := data["controls"].([]any)
	if !r.verify(ok && len(rows) > 0, "missing controls") {
		return
	}
	first, ok := rows[0].(object)
	if !r.verify(ok, "invalid control") {
		return
	}
	const name = "invalid.json"
	for _, change := range []object{
		{"id": "v5.0.0-1.1.2"}, {"id": "v5.0.0-99.9.9"}, {"level": 3}, {"rationale": ""}, {"directives": []string{}},
		{"risks": []string{"API11:2023"}}, {"profile": "baseline"},
	} {
		broken := maps.Clone(first)
		maps.Copy(broken, change)
		rows[0] = broken
		r.save(name, data)
		_, err := security.Report(profiles, nil, r.path(name), nil)
		r.verify(err != nil, "invalid control accepted %v", change)
	}
	r.write(name, `{"key":1,"key":2}`)
	_, err := security.Report(profiles, nil, r.path(name), nil)
	r.verify(err != nil && strings.Contains(strings.ToLower(err.Error()), "duplicate"), "duplicate key not detected: %v", err)
}
