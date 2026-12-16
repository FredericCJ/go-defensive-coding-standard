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
	"regexp"
	"slices"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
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
	env, err := fields(raw["environment"], []string{"hardware", "runtime", "isolation", "sampling"}, nil)
	if err != nil {
		return observed, err
	}
	for _, v := range env {
		if text(v) == "" {
			return observed, errors.New("missing environment evidence")
		}
	}
	trials, ok := raw["trials"].([]any)
	if !ok || len(trials) == 0 || int64(len(trials)) != integer(spec["trials"]) {
		return observed, errors.New("expected declared trial count")
	}
	return compare(spec, r.cfg.Envelopes, trials)
}

type launch struct {
	job   string
	start time.Time
}

func compare(spec, env object, trials []any) (measurement, error) {
	observed := measurement{Limits: object{}, Launches: make(map[string]map[string]float64)}
	starts := make(map[launch]bool)
	failed := make(map[string]bool)
	for _, value := range trials {
		row, err := fields(value, []string{"id", "job", "started", "input", "phases", "ledger"}, nil)
		if err != nil {
			return observed, err
		}
		id, job := text(row["id"]), text(row["job"])
		start, err := time.Parse(time.RFC3339Nano, text(row["started"]))
		if err != nil || start.After(time.Now()) || id == "" || job == "" || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(text(row["input"])) {
			return observed, errors.New("invalid launch identity, timestamp or input digest")
		}
		key := launch{job: job, start: start.UTC()}
		if starts[key] || observed.Launches[id] != nil {
			return observed, errors.New("invalid trial: Duplicate launch ID or job start")
		}
		starts[key] = true
		phases, ok := row["phases"].(object)
		if !ok {
			return observed, errors.New("invalid phases")
		}
		values, err := Measure(phases, int(integer(spec["minSamples"])))
		if err != nil {
			return observed, err
		}
		observed.Launches[id] = values
		if values["failedOps"] > 0 {
			failed["MEM-09"] = true
		}
		rows, ok := row["ledger"].(object)
		if !ok {
			return observed, errors.New("invalid ledger")
		}
		ids, err := Ledger(env, rows)
		if err != nil {
			return observed, err
		}
		for _, code := range ids {
			failed[code] = true
		}
		if err = peaksMatch(rows, values); err != nil {
			return observed, err
		}
	}
	limits, ok := spec["limits"].(object)
	if !ok {
		return observed, errors.New("missing workload limits")
	}
	median, err := list(spec["median"])
	if err != nil {
		return observed, err
	}
	for k, limit := range limits {
		samples := make([]float64, 0, len(trials))
		for _, trial := range observed.Launches {
			samples = append(samples, trial[k])
		}
		lower := k == "minOpsPerSecond"
		value, method := aggregate(samples, slices.Contains(median, k), lower)
		passed := value <= number(limit)
		if lower {
			passed = value >= number(limit)
		}
		observed.Limits[k] = object{"observed": value, "limit": limit, "passed": passed, "aggregate": method}
		if !passed {
			failed["MEM-09"] = true
		}
	}
	observed.Findings = slices.Sorted(maps.Keys(failed))
	if observed.Findings == nil {
		observed.Findings = []string{}
	}
	return observed, nil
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
