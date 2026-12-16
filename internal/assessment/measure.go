// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
)

// Ledger reconciles adapter lifetime accounting independently of the general
// timing budget. An invalid population produces an error rather than findings.
func Ledger(env, rows map[string]any) ([]string, error) {
	if rows == nil || len(env) != len(rows) {
		return nil, errors.New("invalid adapter ledger scope")
	}
	failures := make(map[string]bool)
	for name, raw := range env {
		limits, err := fields(raw, []string{"quotaBytes", "peakRSSBytes", "peakCgroupBytes"}, nil)
		if err != nil {
			return nil, err
		}
		row, err := fields(rows[name], []string{"initialBytes", "reservedBytes", "releasedBytes", "peakBytes", "finalBytes", "peakRSSBytes", "peakCgroupBytes", "openBorrows", "uncertainReleases"}, nil)
		if err != nil {
			return nil, err
		}
		for key, v := range row {
			if integer(v) < 0 {
				return nil, fmt.Errorf("invalid ledger value for %s", key)
			}
		}
		initial, final := integer(row["initialBytes"]), integer(row["finalBytes"])
		reserved, released := integer(row["reservedBytes"]), integer(row["releasedBytes"])
		peak := integer(row["peakBytes"])
		// Subtract only after comparing to avoid overflow at the upper bound.
		if integer(row["peakRSSBytes"]) == 0 || integer(row["peakCgroupBytes"]) == 0 || reserved == 0 || peak < max(initial, final, 1) || peak-initial > reserved {
			return nil, errors.New("invalid adapter measurement")
		}
		if integer(row["openBorrows"]) != 0 || integer(row["uncertainReleases"]) != 0 || initial != final || reserved != released {
			failures["MEM-12"] = true
		}
		for key, limit := range limits {
			if integer(limit) < 1 {
				return nil, errors.New("invalid adapter limit")
			}
			field := key
			if key == "quotaBytes" {
				field = "peakBytes"
			}
			if integer(row[field]) > integer(limit) {
				failures["MEM-13"] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(failures)), nil
}

func percentile(histogram any, count int64) (int64, error) {
	rows, ok := histogram.([]any)
	if !ok {
		return 0, errors.New("missing latency histogram")
	}
	var seen int64
	prev, threshold := int64(-1), int64(-1)
	for _, row := range rows {
		pair, valid := row.([]any)
		if !valid || len(pair) != 2 {
			return 0, errors.New("expected latency and count")
		}
		upper, n := integer(pair[0]), integer(pair[1])
		if upper <= prev || n < 1 || n > count-seen {
			return 0, errors.New("invalid latency bounds or counts")
		}
		prev = upper
		seen += n
		// ceil(99*n/100) = n - floor(n/100), without overflowing.
		if threshold < 0 && seen >= count-count/100 {
			threshold = upper
		}
	}
	if seen != count {
		return 0, errors.New("incomplete latency histogram")
	}
	return threshold, nil
}

var phaseNames = []string{"startup", "steady", "burst", "recovery", "drain"}

// Measure computes worst service-phase metrics and full-lifetime peaks for
// one launch. Values above the exact integer range cannot enter comparisons.
func Measure(phases map[string]any, minimum int) (map[string]float64, error) {
	if len(phases) != len(phaseNames) || minimum <= 0 {
		return nil, errors.New("invalid phase population or sample floor")
	}
	values := map[string]float64{"minOpsPerSecond": math.MaxFloat64}
	for _, name := range phaseNames {
		row, err := fields(phases[name], []string{"durationNs", "operations", "errors", "timeouts", "latencyNs", "allocatedBytes", "allocations", "liveBytes", "scannableBytes", "gcCycles", "gcCPUSeconds", "runtimeBytes", "rssBytes", "cgroupBytes", "peakRSSBytes", "peakCgroupBytes", "peakExternalBytes"}, nil)
		if err != nil {
			return nil, fmt.Errorf("phase %s: %w", name, err)
		}
		if err = accumulate(values, row, name, minimum); err != nil {
			return nil, fmt.Errorf("phase %s: %w", name, err)
		}
	}
	for k, n := range values {
		if n < 0 || math.IsInf(n, 0) || math.IsNaN(n) {
			return nil, fmt.Errorf("invalid aggregate %s", k)
		}
	}
	return values, nil
}

func accumulate(values map[string]float64, p object, name string, minimum int) error {
	for k, v := range p {
		switch k {
		case "latencyNs":
			continue
		case "gcCPUSeconds":
			if number(v) < 0 {
				return errors.New("invalid GC CPU time")
			}
		default:
			if n := integer(v); n < 0 || n > (1<<53)-1 {
				return fmt.Errorf("invalid phase counter %q", k)
			}
		}
	}
	duration := integer(p["durationNs"])
	if duration == 0 || integer(p["rssBytes"]) == 0 || integer(p["rssBytes"]) > integer(p["peakRSSBytes"]) ||
		integer(p["cgroupBytes"]) == 0 || integer(p["cgroupBytes"]) > integer(p["peakCgroupBytes"]) {
		return errors.New("missing duration or peak")
	}
	count := integer(p["operations"])
	p99, err := percentile(p["latencyNs"], count)
	if err != nil {
		return err
	}
	if name == "steady" || name == "burst" || name == "recovery" {
		if count < int64(minimum) || p99 < 0 || p99 > (1<<53)-1 {
			return errors.New("insufficient or invalid latency sample")
		}
		values["minOpsPerSecond"] = min(values["minOpsPerSecond"], float64(count)*1e9/float64(duration))
		values["p99Ns"] = max(values["p99Ns"], float64(p99))
		values["allocsPerOp"] = max(values["allocsPerOp"], number(p["allocations"])/float64(count))
		values["bytesPerOp"] = max(values["bytesPerOp"], number(p["allocatedBytes"])/float64(count))
	}
	for _, k := range []string{"peakRSSBytes", "peakCgroupBytes", "peakExternalBytes", "liveBytes", "scannableBytes"} {
		values[k] = max(values[k], number(p[k]))
	}
	for _, k := range []string{"gcCPUSeconds", "gcCycles"} {
		values[k] += number(p[k])
	}
	values["failedOps"] += number(p["errors"]) + number(p["timeouts"])
	return nil
}
