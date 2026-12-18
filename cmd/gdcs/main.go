// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Command gdcs runs the defensive coding standard on a Git checkout.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/adopt"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/assessment"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/check"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/profile"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/security"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	code, err := dispatch(ctx, args)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		if _, writeErr := fmt.Fprintln(os.Stderr, "gdcs:", err); writeErr != nil {
			return 2
		}
		if code == 0 {
			return 2
		}
	}
	return code
}

func dispatch(ctx context.Context, args []string) (int, error) {
	const usage = "usage: gdcs {adopt|aggregate|check|test-profile|security|version} [options]"
	if len(args) == 0 {
		return 2, errors.New(usage)
	}
	switch args[0] {
	case "aggregate":
		return assessment.Aggregate(ctx, args[1:])
	case "security":
		return 0, security.Run(args[1:])
	case "adopt":
		return adopt.Run(ctx, args[1:])
	case "check":
		return check.Run(ctx, args[1:])
	case "test-profile":
		return 0, profile.Run(ctx, args[1:])
	case "version":
		var register map[string]any
		if err := checkio.Load(filepath.Join(checkio.Home(), "docs/directives.json"), &register); err != nil {
			return 2, err
		}
		version, ok := register["version"].(string)
		if !ok || version == "" {
			return 2, errors.New("missing edition")
		}
		pins, err := checkio.Lock()
		if err != nil {
			return 2, err
		}
		_, err = fmt.Printf("GDCS %s built with %s %s/%s, supported compilers %v\n", version, runtime.Version(), runtime.GOOS, runtime.GOARCH, pins.Go)
		return 0, err
	case "help", "--help", "-h":
		_, err := fmt.Println(usage)
		return 0, err
	default:
		return 2, errors.New(usage)
	}
}
