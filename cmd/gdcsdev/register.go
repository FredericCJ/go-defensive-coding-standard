// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"errors"
	"flag"
	"fmt"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/lineage"
	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/register"
)

func generate(args []string) error {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	check := flags.Bool("check", false, "reject stale generated files")
	deviations := flags.String("deviations", "docs/deviations.csv", "decision register")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected generation argument")
	}
	return register.GenerateWithDeviations(*check, *deviations)
}
func crosswalk(args []string) error {
	flags := flag.NewFlagSet("lineage", flag.ContinueOnError)
	check := flags.Bool("check", false, "reject stale cross-reference data")
	digest := flags.Bool("review-digest", false, "print the reviewed-content digest for comparison")
	baseline := flags.String("baseline", "", "validate an exported v2.0.1 register")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *digest && (*check || *baseline != "") {
		return errors.New("invalid cross-reference arguments")
	}
	if *digest {
		value, err := lineage.ReviewedDigest()
		if err != nil {
			return err
		}
		_, err = fmt.Println(value)
		return err
	}
	if *baseline != "" {
		if err := lineage.CheckBaseline(*baseline); err != nil {
			return err
		}
	}
	return lineage.Generate(*check)
}
