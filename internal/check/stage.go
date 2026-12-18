// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package check

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

// Package-only skips (no test files) do not establish test execution.
// Explicit skips identify cases that still need evidence at release time.
type stage struct {
	Module     string   `json:"module"`
	Name       string   `json:"name"`
	Status     string   `json:"status"`
	Passed     int      `json:"passedTests"`
	Skipped    []string `json:"skippedTests,omitempty"`
	Failed     []string `json:"failedTests,omitempty"`
	Rejected   []string `json:"buildFailures,omitempty"`
	Empty      []string `json:"packagesWithoutTests,omitempty"`
	Unresolved []string `json:"unresolvedPackages,omitempty"`
	Timeout    bool     `json:"timeout,omitempty"`
}

type event struct {
	Action, Package, Test, Output, ImportPath, FailedBuild string
}

func (s *stage) events(text string) error {
	dec := json.NewDecoder(strings.NewReader(text))
	active := make(map[string]bool)
	failed := make(map[string]bool)
	finished := 0
	for {
		var e event
		err := dec.Decode(&e)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if e.Action == "build-output" {
			continue
		}
		if e.Action == "build-fail" && e.ImportPath != "" {
			s.Rejected = append(s.Rejected, e.ImportPath)
			continue
		}
		if e.Package == "" || s.Name == "build" {
			return errors.New("invalid Go event")
		}
		if e.Action == "start" {
			active[e.Package] = true
			continue
		}
		if !active[e.Package] {
			return errors.New("event outside package execution")
		}
		switch e.Action {
		case "output":
			if strings.HasPrefix(e.Output, "panic: test timed out after ") {
				s.Timeout = true
			}
		case "run", "pause", "cont", "bench":
		case "pass", "skip", "fail":
			if e.Test != "" {
				id := e.Package + " " + e.Test
				switch e.Action {
				case "pass":
					s.Passed++
				case "skip":
					s.Skipped = append(s.Skipped, id)
				case "fail":
					s.Failed = append(s.Failed, id)
					failed[e.Package] = true
				}
				continue
			}
			delete(active, e.Package)
			finished++
			if e.Action == "skip" {
				s.Empty = append(s.Empty, e.Package)
			}
			if e.Action == "fail" && !failed[e.Package] && e.FailedBuild == "" {
				s.Unresolved = append(s.Unresolved, e.Package)
			}
		default:
			return fmt.Errorf("unknown test event %q", e.Action)
		}
	}
	if len(active) != 0 || s.Name != "build" && finished == 0 {
		return errors.New("incomplete test event stream")
	}
	return nil
}

// Require structured failure evidence. A status of one alone is also used
// for environmental and setup failures. Preserve observed failures even
// if another package could not complete.
func (s *stage) outcome(runErr, parseErr error, full bool) (bool, error) {
	for _, list := range [][]string{s.Rejected, s.Skipped, s.Failed, s.Empty, s.Unresolved} {
		slices.Sort(list)
	}
	missing := parseErr != nil || len(s.Unresolved) != 0 || full && len(s.Skipped) > 0
	switch {
	case errors.Is(runErr, context.DeadlineExceeded) || s.Timeout:
		s.Status = "timeout"
		missing = true
	case errors.Is(runErr, context.Canceled) || runErr != nil && !checkio.Exit(runErr, 1):
		s.Status = "interrupted"
		missing = true
	case len(s.Rejected) > 0:
		s.Status = "build-rejected"
	case len(s.Failed) > 0:
		s.Status = "failed-test"
	case parseErr != nil || runErr != nil || len(s.Unresolved) > 0:
		s.Status = "unattributed"
		missing = true
	case len(s.Skipped) > 0:
		s.Status = "skipped"
	case s.Name != "build" && s.Passed == 0:
		s.Status = "no-tests"
	default:
		s.Status = "passed"
	}
	if len(s.Rejected) > 0 || len(s.Failed) > 0 {
		id := "TST-01"
		if s.Name == "race" && len(s.Failed) > 0 {
			id = "TST-04"
		}
		return missing || runErr == nil, errors.Join(newFinding("Go "+s.Name+" failed", id), parseErr, runErr)
	}
	if missing {
		return true, errors.Join(fmt.Errorf("incomplete Go %s stage (%s)", s.Name, s.Status), parseErr, runErr)
	}
	return false, nil
}

func (j *job) stage(ctx context.Context, r checkio.Runner, args []string) error {
	rel, err := filepath.Rel(j.root, r.Dir)
	if err != nil {
		return err
	}
	s := stage{Module: rel, Name: args[0]}
	if slices.Contains(args, "-race") {
		s.Name = "race"
	}
	if _, err = fmt.Fprintln(os.Stdout, "+", r.Dir, "go", strings.Join(args, " ")); err != nil {
		return err
	}
	raw, runErr := r.Output(ctx, "go", args...)
	parseErr := s.events(raw)
	missing, result := s.outcome(runErr, parseErr, j.opts.full)
	j.stages = append(j.stages, s)
	if missing {
		j.summary["incomplete"] = true
	}
	if result != nil || len(s.Skipped) > 0 {
		if _, err = fmt.Fprint(os.Stderr, raw); err != nil {
			j.summary["incomplete"] = true
			return errors.Join(result, err)
		}
	}
	return result
}
