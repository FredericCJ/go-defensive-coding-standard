// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package trials

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/assessment"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
)

const runnerID = "dedicated-amd64"

type proof struct {
	config                             assessment.Config
	trust                              assessment.Trust
	subject, records, work, trace, raw object
	launches                           []object
	burst, drain                       object
	output                             string
}

func (r *run) conformity(ctx context.Context) {
	r.upgrade(ctx)
	if r.err != nil {
		return
	}
	r.adapter()
	r.rawPhases()
	if r.err != nil {
		return
	}
	p := r.proof(ctx)
	if r.err != nil {
		return
	}
	r.proofCases(ctx, p)
	r.protocolCases(ctx, p)
	r.binding(ctx, p)
	r.budget(ctx, p)
}

func (r *run) key(ctx context.Context, name string) string {
	r.command(ctx, ".", "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", name)
	parts := strings.Fields(r.read(r.tmp, name+".pub"))
	if !r.verify(len(parts) >= 2, "invalid test key %s", name) {
		return ""
	}
	return strings.Join(parts[:2], " ")
}

func (r *run) sign(ctx context.Context, name, key, namespace, signature string) {
	data := r.read(r.tmp, name)
	signed := r.expect(ctx, ".", invocation{input: data, env: []string{"SSH_AUTH_SOCK="}}, "ssh-keygen", "-Y", "sign", "-q", "-f", key, "-n", namespace)
	r.write(signature, signed)
}

func (r *run) bind(ctx context.Context, p *proof, sign bool) {
	const file = "measurements.json"
	r.save(file, p.raw)
	p.work["file"] = file
	p.work["sha256"] = checksum(r.read(r.tmp, file))
	if sign {
		r.sign(ctx, file, "runner", "gdcs-workload", file+".sig")
	}
}

func phase() object {
	return object{
		"durationNs": 1000000000, "operations": 1000, "errors": 0, "timeouts": 0, "latencyNs": [][]int{{150, 1000}},
		"allocatedBytes": 2048, "allocations": 8, "liveBytes": 10, "scannableBytes": 4, "gcCycles": 0, "gcCPUSeconds": 0,
		"runtimeBytes": 80, "rssBytes": 90, "cgroupBytes": 140, "peakRSSBytes": 100, "peakCgroupBytes": 160, "peakExternalBytes": 0,
	}
}

func phases() object {
	return object{"startup": phase(), "steady": timedPhase(60), "burst": timedPhase(10), "recovery": timedPhase(30), "drain": phase()}
}

func timedPhase(seconds int) object {
	count := 1000 * seconds
	return modified(phase(), object{"durationNs": int64(seconds) * 1_000_000_000, "operations": count, "latencyNs": [][]int{{150, count}}})
}

func (r *run) proof(ctx context.Context) *proof {
	reviewer := r.key(ctx, "reviewer")
	runner := r.key(ctx, "runner")
	r.save("policy.json", object{"owners": []string{"Ada"}, "reviewers": object{"Bob": reviewer}, "runners": object{runnerID: runner}})
	trust, digest, err := assessment.Policy(r.path("policy.json"))
	r.record(err)
	r.write("scope.json", r.read(r.src, "docs/project.example.json"))
	cfg, err := assessment.Manifest(r.path("scope.json"), nil, true)
	r.record(err)
	var register struct{ Version string }
	r.record(json.Unmarshal([]byte(r.read(r.src, "docs/directives.json")), &register))
	subject := object{
		"revision": strings.Repeat("a", 40), "manifest": cfg.Digest, "policy": digest, "target": "linux/amd64", "standard": register.Version,
		"subject": strings.Repeat("c", 64), "go": r.report.Compiler, "tags": "", "cgo": "1", "modules": cfg.Modules,
		"tools": object{"go": strings.Repeat("d", 64)}, "inputs": object{"docs/directives.json": strings.Repeat("b", 64)},
	}
	var normalized object
	r.normalize(subject, &normalized)
	p := &proof{config: cfg, trust: trust, subject: normalized, records: object{}, work: object{"runner": runnerID},
		trace: object{"module": ".", "symbol": "Read", "owner": "Ada", "verification": "TestLimit", "evidence": "GOV-09"}}
	const note = "Synthetic decision for testing only."
	r.write("fixture.txt", note)
	today := time.Now().UTC()
	for _, d := range r.directives() {
		if !slices.ContainsFunc(d.Profiles, func(s string) bool { return slices.Contains(cfg.Profiles, s) }) {
			continue
		}
		p.records[d.ID] = object{
			"file": "fixture.txt", "sha256": checksum(note), "reviewer": "Bob", "owner": "Ada", "date": today.Format(time.DateOnly),
			"expires": today.AddDate(0, 0, 2).Format(time.DateOnly), "reason": "Test only", "decision": "verified",
		}
	}
	for i := range 10 {
		sections := phases()
		if i == 0 {
			p.burst, p.drain = timedPhase(10), phase()
			sections["burst"], sections["drain"] = p.burst, p.drain
		}
		p.launches = append(p.launches, object{
			"id": strconv.Itoa(i), "job": "j1", "started": fmt.Sprintf("2026-01-01T00:%02d:00Z", 2*i), "outcome": "completed",
			"input": strings.Repeat("0", 64), "ledger": object{}, "phases": sections,
		})
	}
	spec, ok := cfg.Workloads["ingest"].(object)
	if !r.verify(ok, "missing ingest example") {
		return p
	}
	p.raw = object{"runner": runnerID, "load": spec["load"], "context": maps.Clone(normalized), "workload": "ingest", "trials": p.launches,
		"environment": object{"hardware": "probe", "runtime": "Go", "isolation": "mock", "sampling": "phase", "arrival": "closed", "concurrency": 4}}
	r.bind(ctx, p, true)
	return p
}

func (r *run) normalize(input, target any) {
	data, err := json.Marshal(input)
	r.record(err)
	r.record(contract.Decode(data, target))
}

func (p *proof) packet() object {
	return object{"version": 5, "context": maps.Clone(p.subject), "records": maps.Clone(p.records),
		"workloads": object{"ingest": p.work}, "trace": object{"REQ-17": []object{p.trace}}, "ledger": object{}}
}

func (r *run) evaluate(ctx context.Context, p *proof, packet object, sign bool, wantError string, wantIDs ...string) {
	if r.err != nil {
		return
	}
	const file = "evidence.json"
	r.save(file, packet)
	if sign {
		r.sign(ctx, file, "reviewer", "gdcs-review", "approval-Bob.sig")
	}
	p.output = fmt.Sprintf("results-%d", r.report.Checks)
	r.record(r.tmp.Mkdir(p.output, 0o700))
	digest := checksum(r.read(r.tmp, file))
	if r.err != nil {
		return
	}
	ids, err := assessment.Evaluate(ctx, p.config, p.subject, r.path("."), r.path(p.output), p.trust, digest)
	if ctx.Err() != nil {
		r.record(ctx.Err())
		return
	}
	if wantError != "" {
		r.verify(slices.Equal(ids, wantIDs) && err != nil && (wantError == "*" || strings.Contains(strings.ToLower(err.Error()), strings.ToLower(wantError))), "expected assessment error %q, got IDs %v and error %v", wantError, ids, err)
		return
	}
	r.record(err)
	r.verify(slices.Equal(ids, wantIDs), "expected findings %v, got %v", wantIDs, ids)
}

type decisionReport struct {
	Status       string
	Missing      []string
	Complete     bool
	Gaps         []string
	ReverseTrace map[string]map[string][]string
	Workloads    map[string]struct {
		Limits map[string]struct{ Observed float64 }
	}
}

func (r *run) decisionsReport(p *proof) decisionReport {
	var result decisionReport
	r.readReport(p.output+"/conformity.json", &result)
	return result
}

func (r *run) proofCases(ctx context.Context, p *proof) {
	r.evaluate(ctx, p, p.packet(), true, "")
	good := r.decisionsReport(p)
	var gaps gapReport
	r.readReport(p.output+"/security-gaps.json", &gaps)
	r.verify(good.Status == "passed" && good.Complete && good.Gaps != nil && len(good.Gaps) == 0 && gaps.Status == "incomplete" && gaps.Counts["missing"] == 284, "conformity and gap reports conflated")
	r.verify(slices.Equal(good.ReverseTrace["."]["Read"], []string{"REQ-17"}), "missing reverse trace")
	r.snapshotTest(ctx, p)
	for _, change := range []object{
		{"reviewer": "ADA"}, {"expires": time.Now().UTC().Format(time.DateOnly)}, {"sha256": strings.Repeat("0", 64)},
		{"file": "../other"}, {"decision": "deviation"}, {"decision": "inapplicable"},
	} {
		r.evaluate(ctx, p, r.changed(p, "GOV-04", change), true, "*")
	}
	packet := p.packet()
	packet["context"] = modified(p.subject, object{"revision": strings.Repeat("b", 40)})
	r.evaluate(ctx, p, packet, true, "context")
	packet = p.packet()
	without := maps.Clone(p.records)
	delete(without, "CON-01")
	packet["records"] = without
	r.evaluate(ctx, p, packet, true, "missing evidence")
	r.verify(r.decisionsReport(p).Status == "incomplete", "missing decision treated as complete")
	packet = r.changed(p, "GOV-04", object{"decision": "failed"})
	partial, ok := packet["records"].(object)
	if !r.verify(ok, "missing records") {
		return
	}
	delete(partial, "CON-01")
	r.evaluate(ctx, p, packet, true, "missing evidence", "GOV-04")
	result := r.decisionsReport(p)
	r.verify(result.Status == "findings" && !result.Complete && len(result.Gaps) > 0 && slices.Equal(result.Missing, []string{"CON-01"}), "failure precedence %v", result)
	dev := object{"id": "DEV-09", "risk": "confusion", "scope": "adapter", "alternatives": "rename", "compensation": "mapping table"}
	r.evaluate(ctx, p, r.changed(p, "NAM-01", object{"decision": "deviation", "deviation": dev}), true, "")
	for _, change := range []object{{"module": "unshipped"}, {"owner": "other"}, {"evidence": "MISSING"}, {"verification": ""}} {
		packet = p.packet()
		packet["trace"] = object{"REQ-17": []object{modified(p.trace, change)}}
		r.evaluate(ctx, p, packet, true, "*")
	}
	packet = p.packet()
	packet["trace"] = object{}
	r.evaluate(ctx, p, packet, true, "*")
}

// Check the same packet mutations as TestPacketSchema with valid signatures
// and independently signed measurements. Each variation changes one property.
func (r *run) shapeCases(ctx context.Context, p *proof) {
	for _, tc := range packetVariants() {
		packet := p.packet()
		if tc.record != nil {
			packet = r.changed(p, "NAM-01", tc.record)
		} else {
			packet["trace"] = object{"REQ-17": tc.links(p.trace)}
		}
		r.evaluate(ctx, p, packet, true, tc.diagnostic)
	}
}

type packetVariant struct {
	diagnostic string
	record     object
	links      func(object) []object
}

func packetVariants() []packetVariant {
	return []packetVariant{
		{diagnostic: "missing trace evidence", links: func(link object) []object { return []object{modified(link, object{"evidence": 42})} }},
		{diagnostic: "duplicate trace link", links: func(link object) []object { return []object{link, link} }},
		{diagnostic: "invalid deviation", record: object{"decision": "deviation"}},
		{diagnostic: "unexpected deviation", record: object{"deviation": object{"id": "DEV-09", "risk": "confusion", "scope": "adapter", "alternatives": "rename", "compensation": "mapping table"}}},
		{diagnostic: "unexpected field", record: object{"unexpected": "value"}},
	}
}

func (r *run) protocolCases(ctx context.Context, p *proof) {
	if r.err != nil {
		return
	}
	r.shapeCases(ctx, p)
	p.burst["durationNs"] = 1_000_000_000
	r.bind(ctx, p, true)
	r.evaluate(ctx, p, p.packet(), true, "outside scheduled range")
	p.burst["durationNs"] = 10_100_000_000
	r.bind(ctx, p, true)
	r.evaluate(ctx, p, p.packet(), true, "")
	p.burst["durationNs"] = 10_000_000_000
	p.burst["operations"] = 999
	p.burst["latencyNs"] = [][]int{{150, 999}}
	p.burst["timeouts"] = 1
	r.bind(ctx, p, true)
	r.evaluate(ctx, p, p.packet(), true, "insufficient", "MEM-09")
	mixed := r.decisionsReport(p)
	r.verify(!mixed.Complete && mixed.Status == "findings" && len(mixed.Gaps) > 0, "lost finding or incomplete sample")
	r.evaluate(ctx, p, r.changed(p, "GOV-04", object{"decision": "failed"}), true, "insufficient", "GOV-04", "MEM-09")
	maps.Copy(p.burst, timedPhase(10))
	last := p.launches[9]
	for _, status := range []string{"aborted", "invalidated", "failed"} {
		row := modified(last, object{"outcome": status, "reason": "test supervisor disposition"})
		delete(row, "phases")
		delete(row, "ledger")
		p.launches[9] = row
		r.bind(ctx, p, true)
		var want []string
		if status == "failed" {
			want = []string{"MEM-09"}
		}
		r.evaluate(ctx, p, p.packet(), true, "launch 9 "+status, want...)
	}
	p.launches[9] = modified(last, object{"id": "replacement"})
	r.bind(ctx, p, true)
	r.evaluate(ctx, p, p.packet(), true, "missing launch 9")
	p.launches[9] = last
	r.bind(ctx, p, true)
}

func modified(base, change object) object {
	clone := make(object, len(base)+len(change))
	maps.Copy(clone, base)
	maps.Copy(clone, change)
	return clone
}

func (r *run) changed(p *proof, code string, change object) object {
	row, ok := p.records[code].(object)
	if !r.verify(ok, "missing test record %s", code) {
		return nil
	}
	packet := p.packet()
	packet["records"] = modified(p.records, object{code: modified(row, change)})
	return packet
}

func (r *run) snapshotTest(ctx context.Context, p *proof) {
	if r.err != nil {
		return
	}
	_, err := assessment.Snapshot(r.path("."))
	r.record(err)
	r.write("measurements.json", "{}")
	_, err = assessment.Snapshot(r.path("."))
	r.verify(err != nil && strings.Contains(err.Error(), "altered evidence"), "altered attachment accepted: %v", err)
	r.bind(ctx, p, true)
}

func (r *run) binding(ctx context.Context, p *proof) {
	if r.err != nil {
		return
	}
	r.evaluate(ctx, p, p.packet(), true, "")
	r.evaluate(ctx, p, r.changed(p, "GOV-04", object{"reason": "altered"}), false, "signature")
	bob := p.trust.Reviewers["Bob"]
	runner := p.trust.Runners[runnerID]
	p.trust.Reviewers["Bob"] = runner
	r.evaluate(ctx, p, p.packet(), true, "signature")
	p.trust.Reviewers["Bob"] = bob
	r.save("bad-policy.json", object{"owners": []string{"Ada"}, "reviewers": object{"Bob": runner}, "runners": p.trust.Runners})
	_, _, err := assessment.Policy(r.path("bad-policy.json"))
	r.verify(err != nil && strings.Contains(err.Error(), "Duplicate signing key"), "duplicate key accepted: %v", err)
	p.launches[0]["job"] = "changed-job"
	r.bind(ctx, p, false)
	r.evaluate(ctx, p, p.packet(), true, "signature")
	r.bind(ctx, p, true)
	delete(p.trust.Runners, runnerID)
	r.evaluate(ctx, p, p.packet(), true, "untrusted")
	p.trust.Runners[runnerID] = runner
	p.raw["context"] = modified(p.subject, object{"subject": strings.Repeat("a", 64)})
	r.bind(ctx, p, true)
	r.evaluate(ctx, p, p.packet(), true, "mismatched workload")
	p.raw["context"] = maps.Clone(p.subject)
	r.bind(ctx, p, true)
}
