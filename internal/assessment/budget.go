// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

func sameContext(subject object, other any) bool {
	if subject == nil {
		return false
	}
	a, err := json.Marshal(subject)
	if err != nil {
		return false
	}
	b, err := json.Marshal(other)
	return err == nil && bytes.Equal(a, b)
}

type measurement struct {
	Outcomes map[string]string             `json:"outcomes"`
	Gaps     []string                      `json:"gaps"`
	Limits   object                        `json:"limits"`
	Launches map[string]map[string]float64 `json:"launches"`
	Findings []string                      `json:"findings"`
}

type review struct {
	folder  string
	subject object
	trust   Trust
	cfg     Config
}

func (r review) budget(ctx context.Context, name string, record any) (measurement, error) {
	var observed measurement
	ref, err := fields(record, []string{"runner", "file", "sha256"}, nil)
	if err != nil {
		return observed, err
	}
	spec, ok := r.cfg.Workloads[name].(object)
	if !ok || text(ref["runner"]) != text(spec["runner"]) {
		return observed, errors.New("unapproved runner")
	}
	payload, err := artifact(r.folder, ref)
	if err != nil {
		return observed, err
	}
	if err = verify(ctx, r.folder, text(ref["file"])+".sig", payload, text(spec["runner"]), r.trust.Runners, "gdcs-workload"); err != nil {
		return observed, err
	}
	var raw object
	if err = checkio.Decode(payload, &raw); err != nil {
		return observed, err
	}
	if _, err = fields(raw, []string{"runner", "load", "workload", "trials", "context", "environment"}, nil); err != nil {
		return observed, err
	}
	if text(raw["runner"]) != text(spec["runner"]) || text(raw["load"]) != text(spec["load"]) || text(raw["workload"]) != name || !sameContext(r.subject, raw["context"]) {
		return observed, errors.New("invalid packet: Mismatched workload evidence")
	}
	protocolPlan, err := protocol(spec)
	if err != nil {
		return observed, err
	}
	if !sameContext(protocolPlan.environment, raw["environment"]) {
		return observed, errors.New("environment differs from scheduled workload")
	}
	trials, ok := raw["trials"].([]any)
	if !ok || len(trials) > maxLaunches {
		return observed, errors.New("invalid or oversized trial list")
	}
	return compare(spec, r.cfg.Envelopes, protocolPlan, trials)
}

type launch struct {
	job   string
	start time.Time
}

type population struct {
	plan     plan
	observed measurement
	starts   map[launch]bool
	failed   map[string]bool
}

func compare(spec, env object, expected plan, trials []any) (measurement, error) {
	p := population{
		plan:     expected,
		observed: measurement{Limits: object{}, Launches: make(map[string]map[string]float64), Outcomes: map[string]string{}, Gaps: []string{}},
		starts:   map[launch]bool{}, failed: map[string]bool{},
	}
	if len(trials) != len(expected.launches) {
		p.observed.Gaps = append(p.observed.Gaps, "expected declared trial count")
	}
	for i, raw := range trials {
		if err := p.inspect(raw, env, int(integer(spec["minSamples"]))); err != nil {
			p.observed.Gaps = append(p.observed.Gaps, fmt.Sprintf("trial %d: %v", i, err))
		}
	}
	for _, id := range slices.Sorted(maps.Keys(expected.launches)) {
		if p.observed.Outcomes[id] == "" {
			p.observed.Outcomes[id] = "missing"
			p.observed.Gaps = append(p.observed.Gaps, "missing launch "+id)
		}
	}
	if err := p.limits(spec); err != nil {
		return p.observed, err
	}
	p.observed.Findings = slices.Sorted(maps.Keys(p.failed))
	if p.observed.Findings == nil {
		p.observed.Findings = []string{}
	}
	if len(p.observed.Gaps) > 0 {
		return p.observed, errors.New(strings.Join(p.observed.Gaps, "; "))
	}
	return p.observed, nil
}

func (p *population) inspect(raw any, env object, minimum int) error {
	row, err := fields(raw, []string{"id", "job", "started", "input", "outcome"}, []string{"phases", "ledger", "reason"})
	if err != nil {
		return err
	}
	id, job := text(row["id"]), text(row["job"])
	start, err := time.Parse(time.RFC3339Nano, text(row["started"]))
	if err != nil || start.After(time.Now()) || !p.plan.launches[id] || job == "" || text(row["input"]) != p.plan.input {
		return errors.New("invalid or unplanned launch identity, timestamp or input digest")
	}
	key := launch{job: job, start: start.UTC()}
	if p.starts[key] || p.observed.Outcomes[id] != "" {
		return errors.New("duplicate launch ID or job start")
	}
	p.starts[key] = true
	status := text(row["outcome"])
	if status != "completed" {
		reason := text(row["reason"])
		if !slices.Contains([]string{"aborted", "invalidated", "failed"}, status) || reason == "" || row["phases"] != nil || row["ledger"] != nil || len(row) != 6 {
			return fmt.Errorf("launch %s has invalid disposition", id)
		}
		p.observed.Outcomes[id] = status
		if status == "failed" {
			p.failed["MEM-09"] = true
		}
		return fmt.Errorf("launch %s %s: %s", id, status, reason)
	}
	p.observed.Outcomes[id] = "incomplete"
	phases, ok := row["phases"].(object)
	if _, exists := row["reason"]; exists || !ok {
		return fmt.Errorf("invalid phase record for %s", id)
	}
	// The runner signature, context and launch identity have been checked.
	// A valid error count is independent of an insufficient latency sample.
	for _, phase := range phaseNames {
		if section, valid := phases[phase].(object); valid {
			for _, counter := range []string{"errors", "timeouts"} {
				if n := integer(section[counter]); n > 0 && n <= maxCounter {
					p.failed["MEM-09"] = true
				}
			}
		}
	}
	rows, ok := row["ledger"].(object)
	if !ok {
		rows = nil
	}
	ids, ledgerErr := Ledger(env, rows)
	for _, code := range ids {
		p.failed[code] = true
	}
	values, measureErr := Measure(phases, minimum)
	if err = errors.Join(p.plan.checkSchedule(phases), measureErr); err != nil {
		return fmt.Errorf("launch %s: %w", id, errors.Join(err, ledgerErr))
	}
	p.observed.Launches[id] = values
	if ledgerErr != nil {
		return fmt.Errorf("launch %s: %w", id, ledgerErr)
	}
	if err = peaksMatch(rows, values); err != nil {
		return fmt.Errorf("launch %s: %w", id, err)
	}
	p.observed.Outcomes[id] = "completed"
	return nil
}

func (p *population) limits(spec object) error {
	limits, ok := spec["limits"].(object)
	if !ok {
		return errors.New("missing workload limits")
	}
	median, err := list(spec["median"])
	if err != nil {
		return err
	}
	if len(p.observed.Launches) == 0 {
		return nil
	}
	for k, limit := range limits {
		statistical := slices.Contains(median, k)
		// Hard limits apply to every valid trial. Never credit a median
		// over a surviving subset of the registered population.
		if statistical && len(p.observed.Gaps) > 0 {
			continue
		}
		samples := make([]float64, 0, len(p.observed.Launches))
		for _, trial := range p.observed.Launches {
			samples = append(samples, trial[k])
		}
		lower := k == "minOpsPerSecond"
		value, method := aggregate(samples, statistical, lower)
		passed := value <= number(limit)
		if lower {
			passed = value >= number(limit)
		}
		p.observed.Limits[k] = object{"observed": value, "limit": limit, "passed": passed, "aggregate": method}
		if !passed {
			p.failed["MEM-09"] = true
		}
	}
	return nil
}

func peaksMatch(rows object, values map[string]float64) error {
	var largest, total float64
	for _, v := range rows {
		row, ok := v.(object)
		if !ok {
			return errors.New("invalid adapter record")
		}
		for _, key := range []string{"peakRSSBytes", "peakCgroupBytes"} {
			if number(row[key]) != values[key] {
				return fmt.Errorf("adapter process peak mismatch for %s", key)
			}
		}
		largest = max(largest, number(row["peakBytes"]))
		total += number(row["peakBytes"])
	}
	if external := values["peakExternalBytes"]; external < largest || external > total {
		return errors.New("external memory peak mismatch")
	}
	return nil
}

func aggregate(samples []float64, median, lower bool) (float64, string) {
	if !median {
		if lower {
			return slices.Min(samples), "min"
		}
		return slices.Max(samples), "max"
	}
	slices.Sort(samples)
	i := len(samples) / 2
	if len(samples)%2 != 0 {
		return samples[i], "median"
	}
	return samples[i-1]/2 + samples[i]/2, "median"
}
