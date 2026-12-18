// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

const (
	maxCounter  = (1 << 53) - 1
	maxLaunches = 4096
)

type criterion struct {
	unit              string
	target, tolerance int64
}

type plan struct {
	input       string
	environment object
	phases      map[string]criterion
	launches    map[string]bool
}

// A plan belongs to the reviewed manifest. A runner records observations
// against it, never the thresholds used to evaluate those observations.
func protocol(spec object) (plan, error) {
	var p plan
	ids, err := list(spec["launches"])
	if err != nil || len(ids) < 10 || len(ids) > maxLaunches || int64(len(ids)) != integer(spec["trials"]) {
		return p, errors.New("expected unique predeclared launch IDs matching trial count")
	}
	p.launches = make(map[string]bool, len(ids))
	for _, id := range ids {
		if !account(id) {
			return p, errors.New("invalid launch ID")
		}
		p.launches[id] = true
	}
	row, err := fields(spec["schedule"], []string{"input", "environment", "phases"}, nil)
	if err != nil {
		return p, fmt.Errorf("invalid schedule: %w", err)
	}
	p.input = text(row["input"])
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(p.input) {
		return p, errors.New("invalid scheduled input digest")
	}
	p.environment, err = fields(row["environment"], []string{"hardware", "runtime", "isolation", "sampling", "arrival", "concurrency"}, nil)
	if err != nil {
		return p, err
	}
	for key, v := range p.environment {
		if key == "concurrency" {
			if count := integer(v); count < 1 || count > maxCounter {
				return p, errors.New("invalid scheduled concurrency")
			}
		} else if text(v) == "" {
			return p, fmt.Errorf("invalid scheduled %s", key)
		}
	}
	if !slices.Contains([]string{"open", "closed"}, text(p.environment["arrival"])) {
		return p, errors.New("invalid arrival model")
	}
	phases, err := fields(row["phases"], phaseNames, nil)
	if err != nil {
		return p, err
	}
	p.phases = make(map[string]criterion, len(phases))
	for _, name := range phaseNames {
		phase, fieldErr := fields(phases[name], []string{"unit", "target", "tolerance"}, nil)
		if fieldErr != nil {
			return p, fieldErr
		}
		c := criterion{text(phase["unit"]), integer(phase["target"]), integer(phase["tolerance"])}
		if (c.unit != "durationNs" && c.unit != "operations") || c.target < 1 || c.target > maxCounter || c.tolerance < 0 || c.tolerance >= c.target || c.target > maxCounter-c.tolerance {
			return p, fmt.Errorf("invalid %s phase criterion", name)
		}
		p.phases[name] = c
	}
	return p, nil
}

func (p plan) checkSchedule(phases object) error {
	for _, name := range phaseNames {
		c := p.phases[name]
		row, ok := phases[name].(object)
		if !ok {
			return fmt.Errorf("missing %s phase", name)
		}
		got := integer(row[c.unit])
		if got < c.target-c.tolerance || got > c.target+c.tolerance {
			return fmt.Errorf("%s %s outside scheduled range", name, c.unit)
		}
	}
	return nil
}
