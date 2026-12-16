// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/assessment"
)

func (r *run) budget(ctx context.Context, p *proof) {
	if r.err != nil {
		return
	}
	p.drain["peakRSSBytes"] = 10000000000
	r.bind(ctx, p, true)
	r.evaluate(ctx, p, p.packet(), true, "", "MEM-09")
	p.drain["peakRSSBytes"] = 100
	p.work["runner"] = "untrusted"
	r.evaluate(ctx, p, p.packet(), true, "runner")
	p.work["runner"] = runnerID
	p.raw["trials"] = p.launches[:9]
	r.bind(ctx, p, true)
	r.evaluate(ctx, p, p.packet(), true, "declared trial count")
	p.raw["trials"] = p.launches
	p.launches[9]["id"] = "0"
	r.bind(ctx, p, true)
	r.evaluate(ctx, p, p.packet(), true, "duplicate launch")
	p.launches[9]["id"] = "other"
	missing := phases()
	delete(missing, "startup")
	p.launches[9]["phases"] = missing
	r.bind(ctx, p, true)
	r.evaluate(ctx, p, p.packet(), true, "*")
	p.launches[9]["phases"] = phases()
	p.burst["durationNs"] = 5000000000
	p.burst["latencyNs"] = [][]int{{150, 989}, {6000000, 11}}
	r.bind(ctx, p, true)
	r.evaluate(ctx, p, p.packet(), true, "", "MEM-09")
	result := r.decisionsReport(p)
	limits := result.Workloads["ingest"].Limits
	r.verify(limits["p99Ns"].Observed == 6000000 && limits["minOpsPerSecond"].Observed == 200, "hard trial limits %v", limits)
	spec, ok := p.config.Workloads["ingest"].(object)
	if !r.verify(ok, "missing workload") {
		return
	}
	spec["median"] = []any{"p99Ns", "minOpsPerSecond"}
	r.evaluate(ctx, p, p.packet(), true, "")
	p.burst["timeouts"] = 1
	r.bind(ctx, p, true)
	r.evaluate(ctx, p, p.packet(), true, "", "MEM-09")
}

func (r *run) rawPhases() {
	for _, change := range []object{
		{"durationNs": 0}, {"peakRSSBytes": 0}, {"gcCPUSeconds": -1},
		{"operations": 10, "latencyNs": [][]int{{1, 10}}}, {"latencyNs": [][]int{{1, 999}}}, {"latencyNs": [][]int{{1, 300}, {1, 700}}},
	} {
		rows := phases()
		rows["steady"] = modified(phase(), change)
		r.rejectPhase(rows)
	}
	rows := phases()
	burst := phase()
	delete(burst, "scannableBytes")
	rows["burst"] = burst
	r.rejectPhase(rows)
}

func (r *run) rejectPhase(rows object) {
	var normalized object
	r.normalize(rows, &normalized)
	_, err := assessment.Measure(normalized, 1000)
	r.verify(err != nil, "invalid raw phase accepted")
}

func (r *run) scope() object {
	var source object
	r.record(json.Unmarshal([]byte(r.read(r.src, "docs/project.example.json")), &source))
	return source
}

func (r *run) adapter() {
	const key = "example/adapter"
	manifest := modified(r.scope(), object{"profiles": []string{"baseline", "external-memory"}, "workloads": object{}, "adapters": []string{key}})
	r.save("external.json", manifest)
	_, err := assessment.Manifest(r.path("external.json"), nil, true)
	r.verify(err != nil, "missing envelope accepted")
	manifest["envelopes"] = object{key: object{"quotaBytes": 20, "peakRSSBytes": 100, "peakCgroupBytes": 160}}
	r.save("external.json", manifest)
	cfg, err := assessment.Manifest(r.path("external.json"), nil, true)
	r.record(err)
	base := object{"initialBytes": 0, "finalBytes": 0, "reservedBytes": 40, "releasedBytes": 40, "peakBytes": 20,
		"peakRSSBytes": 90, "peakCgroupBytes": 130, "openBorrows": 0, "uncertainReleases": 0}
	for _, field := range []string{"", "openBorrows", "uncertainReleases", "finalBytes", "releasedBytes", "peakBytes"} {
		row := modified(base, object{})
		var want []string
		if field == "peakBytes" {
			row[field] = 21
			want = []string{"MEM-13"}
		} else if field != "" {
			row[field] = 1
			want = []string{"MEM-12"}
		}
		var rows object
		r.normalize(object{key: row}, &rows)
		ids, ledgerErr := assessment.Ledger(cfg.Envelopes, rows)
		r.record(ledgerErr)
		r.verify(slices.Equal(ids, want), "ledger field %s, got %v, expected %v", field, ids, want)
	}
	_, err = assessment.Ledger(cfg.Envelopes, object{})
	r.verify(err != nil, "missing ledger accepted")
}

func (r *run) upgrade(ctx context.Context) {
	r.copyDir("tests/projects/testdata/count", "sample")
	r.repository(ctx, "sample")
	path := "sample/.gdcs.json"
	source := r.scope()
	r.save(path, source)
	r.check(ctx, invocation{}, "--layout")
	r.check(ctx, invocation{status: 2}, "--conformity", "--layout")
	r.check(ctx, invocation{status: 2}, "--conformity", "--cross")
	r.check(ctx, invocation{}, "--report-dir", "reports")
	var result summary
	var gaps gapReport
	r.readReport("sample/reports/summary.json", &result)
	r.readReport("sample/reports/security-gaps.json", &gaps)
	r.verify(result.Assessment == "checks" && gaps.Counts["missing"] == 284, "preliminary assessment scope")
	r.save(path, modified(source, object{"version": 3}))
	cfg, err := assessment.Manifest(r.path(path), nil, false)
	r.record(err)
	r.verify(cfg.Version == 3, "legacy preliminary assessment")
	_, err = assessment.Manifest(r.path(path), nil, true)
	r.verify(err != nil && strings.Contains(err.Error(), "version 4"), "legacy version accepted")
	r.write(path, `{"version":3,"version":2}`)
	_, err = assessment.Manifest(r.path(path), nil, true)
	r.verify(err != nil && strings.Contains(strings.ToLower(err.Error()), "duplicate"), "duplicate manifest keys accepted")
	for _, change := range []object{
		{"profiles": []string{}}, {"profiles": []string{"baseline", "typo"}}, {"bogus": true},
		{"exclusions": object{"ID-00": "unknown"}}, {"profiles": []string{"baseline"}},
	} {
		r.save(path, modified(source, change))
		_, err = assessment.Manifest(r.path(path), nil, true)
		r.verify(err != nil, "ambiguous scope accepted %v", change)
	}
	reasons, ok := source["profileReasons"].(object)
	if !r.verify(ok, "missing example profile reasons") {
		return
	}
	delete(reasons, "external-memory")
	r.save(path, source)
	_, err = assessment.Manifest(r.path(path), nil, true)
	r.verify(err != nil, "missing scope rationale accepted")
}
