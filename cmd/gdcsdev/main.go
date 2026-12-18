// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Command gdcsdev maintains the standard, its measurements and publication.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/artwork"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/benchmark"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/bundle"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/campaign"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/consumer"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/proof"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/publish"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/repository"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/resilience"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/tables"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/study"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/teaching"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/trials"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/memory"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		if _, writeErr := fmt.Fprintln(os.Stderr, "gdcsdev:", err); writeErr != nil {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

func run(args []string) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if len(args) > 0 {
		switch args[0] {
		case "release-check", "pages-check", "branch", "history", "message", "private", "governance", "integrate":
			if args[0] == "message" {
				if err := repository.Run(ctx, []string{"private"}); err != nil {
					return err
				}
			}
			return repository.Run(ctx, args)
		case "consumer":
			if len(args) == 1 {
				return consumer.Run(ctx)
			}
		case "bundle":
			if len(args) == 1 {
				return bundle.Run(ctx)
			}
		case "benchmark":
			if len(args) == 1 {
				return benchmark.Run(ctx)
			}
		case "artwork":
			if len(args) == 1 {
				return artwork.Run(ctx)
			}
		case "setup":
			if len(args) == 1 || len(args) == 2 && args[1] == "--review" {
				return publish.Setup(ctx, len(args) == 2)
			}
		case "site", "pdf", "fonts":
			if len(args) == 1 {
				return publish.Run(ctx, args[0])
			}
		case "proof":
			if len(args) == 1 {
				return proof.Run(ctx)
			}
		case "generate":
			return generate(args[1:])
		case "lineage":
			return crosswalk(args[1:])
		case "resilience":
			if len(args) == 2 || len(args) == 3 && args[2] == "--release" {
				return resilience.Run(ctx, args[1], len(args) == 3)
			}
		case "verify-resilience":
			if len(args) == 1 {
				return resilience.Verify()
			}
		case "mistakes":
			if len(args) == 2 {
				return teaching.Run(ctx, args[1], "")
			}
			if len(args) == 3 && (args[2] == "--release" || args[2] == "--baseline") {
				return teaching.Run(ctx, args[1], args[2])
			}
		case "inside-mistakes":
			if len(args) == 1 {
				return teaching.Inside(ctx)
			}
		case "catalogue":
			if len(args) == 1 || len(args) == 2 && args[1] == "--check" {
				return teaching.Generate(len(args) == 2)
			}
		case "verify-mistakes":
			if len(args) == 1 {
				return teaching.Verify()
			}
		case "fuzz":
			if len(args) == 2 || len(args) == 3 && args[2] == "--release" {
				return campaign.Run(ctx, args[1], len(args) == 3)
			}
		case "verify-fuzz":
			if len(args) == 1 {
				return campaign.Verify(ctx)
			}
		case "inside-fuzz":
			if len(args) == 1 || len(args) == 2 && args[1] == "--release" {
				return campaign.Inside(ctx, len(args) == 2)
			}
		case "verify-study":
			if len(args) == 1 {
				return study.Verify(ctx)
			}
		case "inside":
			if len(args) == 1 || len(args) == 2 && args[1] == "--release" {
				return study.Inside(ctx, len(args) == 2)
			}
		case "battery":
			if len(args) == 2 || len(args) == 3 && args[2] == "--release" {
				return study.Run(ctx, args[1], len(args) == 3)
			}
		case "self":
			if len(args) == 2 {
				return study.Self(ctx, args[1])
			}
		case "stage":
			if len(args) == 1 {
				return study.Stage()
			}
		case "kit":
			if len(args) == 1 {
				return study.Kit(ctx)
			}
		case "trial":
			if len(args) == 2 || len(args) == 3 && args[2] == "--release" {
				return trials.Run(ctx, args[1], len(args) == 3)
			}
		case "worker":
			if len(args) == 2 {
				return memory.BuildWorker(ctx, args[1])
			}
		case "memory", "continuous":
			if len(args) == 2 || len(args) == 3 && args[2] == "--release" {
				sub := "continuous"
				if args[0] == "memory" {
					sub = "testdata"
				}
				return memory.Collect(ctx, sub, args[1], len(args) == 3)
			}
		case "tables":
			if len(args) == 1 || len(args) == 2 && args[1] == "--check" {
				return tables.Run(len(args) == 2)
			}
		case "verify-memory":
			if len(args) == 1 {
				return memory.Verify()
			}
		default:
			return errors.New("unknown maintenance command")
		}
	}
	return errors.New("invalid command or arguments. See CONTRIBUTING.md for gdcsdev usage")
}
