// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package novice compares isolated student mistakes with matched corrections.
// The executable catalogue is trusted source code. Run it only in a disposable,
// networkless test container using the reviewed corpus from this revision.
package novice

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Case describes a single decision. Setup substitutes one excerpt at @.
// Imports lists standard packages. Check is the independent postcondition
// or the required diagnostic. Review cases have no executable recipe.
type Case struct {
	ID       string `json:"id"`
	Rule     string `json:"rule"`
	Title    string `json:"title"`
	Mistake  string `json:"mistake"`
	Fix      string `json:"fix"`
	Mode     string `json:"mode"`
	Bad      string `json:"bad"`
	Good     string `json:"good"`
	Reason   string `json:"reason"`
	Holdout  bool   `json:"holdout"`
	Language string `json:"language,omitempty"`
	Setup    string `json:"setup,omitempty"`
	Imports  string `json:"imports,omitempty"`
	Check    string `json:"check,omitempty"`
}

// Outcome distinguishes a named rejection from incomplete testing.
type Outcome struct {
	ID      string `json:"id"`
	Control string `json:"control"`
	Mutant  string `json:"mutant"`
	Witness string `json:"witness"`
}

func validate(cases []Case) error {
	if len(cases) == 0 || len(cases) > 512 {
		return errors.New("invalid B34 population")
	}
	seen := map[string]bool{}
	for _, c := range cases {
		if seen[c.ID] || c.ID == "" || c.Rule == "" || c.Good == c.Bad || c.Good == "" || c.Bad == "" {
			return fmt.Errorf("invalid or duplicate B34 pair %q", c.ID)
		}
		seen[c.ID] = true
		switch c.Mode {
		case "review":
			continue
		case "behavior":
			if c.ID != "API-05" && strings.Count(c.Setup, "@") != 1 {
				return fmt.Errorf("missing unique insertion point for %s", c.ID)
			}
		case "syntax", "checker":
			// The on-disk source is prepared by the diagnostic runner.
		default:
			return fmt.Errorf("unknown B34 mode %q", c.Mode)
		}
		if c.Check == "" {
			return fmt.Errorf("no B34 expectation for %s", c.ID)
		}
	}
	return nil
}

// Run processes each submitted case and returns observations even on failure.
// A matching witness is necessary for a kill. Compiler and execution failures
// are separate from confirmed behavioral failures.
func Run(ctx context.Context, cases []Case) (results []Outcome, err error) {
	if err = validate(cases); err != nil {
		return nil, err
	}
	path, err := os.MkdirTemp("", "gdcs-students-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(path)) }()
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	results = make([]Outcome, len(cases))
	for i, c := range cases {
		results[i] = Outcome{ID: c.ID, Control: "inconclusive", Mutant: "inconclusive"}
		switch c.Mode {
		case "review":
			results[i] = Outcome{ID: c.ID, Control: "review", Mutant: "review", Witness: c.Reason}
		case "checker", "syntax":
			result, diagErr := diagnose(ctx, root, i, c)
			results[i] = result
			err = errors.Join(err, diagErr)
		}
	}
	err = errors.Join(err, behavior(ctx, root, cases, results), ctx.Err())
	for _, v := range results {
		if v.Control == "review" && v.Mutant == "review" {
			continue
		}
		if v.Control != "passed" || v.Mutant != "killed" || v.Witness == "" {
			err = errors.Join(err, fmt.Errorf("%s control %s mutant %s (%s)", v.ID, v.Control, v.Mutant, v.Witness))
		}
	}
	return results, err
}
