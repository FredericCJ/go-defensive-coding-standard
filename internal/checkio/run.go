// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package checkio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Pins stores the approved tools.
type Pins struct {
	Notice     string   `json:"SPDX-FileCopyrightText"`
	License    string   `json:"SPDX-License-Identifier"`
	LintDigest string   `json:"golangci-lint-linux-amd64-sha256"`
	Go         []string `json:"go"`
	Lint       string   `json:"golangci-lint"`
	Imports    string   `json:"goimports"`
	ImportsSum string   `json:"goimports-module-sum"`
	Scanner    string   `json:"govulncheck"`
	ScannerSum string   `json:"govulncheck-module-sum"`
}

// Home resolves the trusted installation directory separately from the target.
func Home() string {
	if s := os.Getenv("GDCS_HOME"); s != "" {
		return s
	}
	return "."
}

// Lock reads the version and digest pins for both supported compilers.
func Lock() (Pins, error) {
	var p Pins
	if err := Load(filepath.Join(Home(), "tools/toolchain.json"), &p); err != nil {
		return p, err
	}
	if len(p.Go) != 2 || p.Lint == "" || p.Imports == "" || p.ImportsSum == "" || p.Scanner == "" || p.ScannerSum == "" {
		return p, errors.New("incomplete tool lock")
	}
	return p, nil
}

// Runner executes fixed tools in a selected directory. Additional environment
// entries must be provided by the checker, never copied from CLI arguments.
type Runner struct {
	Dir   string
	Extra []string
}

type capture struct{ data bytes.Buffer }

func (b *capture) Write(p []byte) (int, error) {
	if len(p) > MaxBytes-b.data.Len() {
		return 0, errors.New("command output exceeds limit")
	}
	return b.data.Write(p)
}

func (r Runner) execute(ctx context.Context, captureOutput bool, tool string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	var cmd *exec.Cmd
	switch tool {
	case "git":
		cmd = exec.CommandContext(ctx, "git")
	case "go":
		cmd = exec.CommandContext(ctx, "go")
	case "gofmt":
		cmd = exec.CommandContext(ctx, "gofmt")
	case "gofmt1.26":
		cmd = exec.CommandContext(ctx, "gofmt1.26")
	case "gofmt1.27":
		cmd = exec.CommandContext(ctx, "gofmt1.27")
	case "goimports1.26":
		cmd = exec.CommandContext(ctx, "goimports1.26")
	case "goimports1.27":
		cmd = exec.CommandContext(ctx, "goimports1.27")
	case "golangci-lint":
		cmd = exec.CommandContext(ctx, "golangci-lint")
	case "govulncheck":
		cmd = exec.CommandContext(ctx, "govulncheck")
	case "gdcscheck":
		cmd = exec.CommandContext(ctx, "gdcscheck")
	default:
		return "", fmt.Errorf("unsupported tool %q", tool)
	}
	cmd.Args = append(cmd.Args, args...)
	cmd.WaitDelay = 10 * time.Second
	cmd.Dir = r.Dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOFLAGS=", "GO111MODULE=on", "GOENV=off")
	cmd.Env = append(cmd.Env, r.Extra...)
	cmd.Stderr = os.Stderr
	var out capture
	if captureOutput {
		cmd.Stdout = &out
	} else {
		if _, err := fmt.Fprintln(os.Stdout, "+", r.Dir, tool, strings.Join(args, " ")); err != nil {
			return "", err
		}
		cmd.Stdout = os.Stdout
	}
	err := cmd.Run()
	if err != nil {
		return out.data.String(), fmt.Errorf("%s: %w", tool, errors.Join(ctx.Err(), err))
	}
	return out.data.String(), nil
}

// Output returns bounded stdout while passing diagnostics to stderr.
func (r Runner) Output(ctx context.Context, tool string, args ...string) (string, error) {
	return r.execute(ctx, true, tool, args...)
}

// Run logs a step and streams the child output.
func (r Runner) Run(ctx context.Context, tool string, args ...string) error {
	_, err := r.execute(ctx, false, tool, args...)
	return err
}

// Exit reports a specific child exit code separately from launch failures.
func Exit(err error, code int) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() == code
}

// Versions validates the active compiler and optionally the linter.
func (r Runner) Versions(ctx context.Context, p Pins, lint bool) (string, error) {
	gov, err := r.Output(ctx, "go", "env", "GOVERSION")
	if err != nil {
		return "", err
	}
	version := strings.TrimPrefix(strings.TrimSpace(gov), "go")
	if !slices.Contains(p.Go, version) {
		return "", fmt.Errorf("pin violation: Unapproved Go toolchain %s", version)
	}
	if lint {
		v, err := r.Output(ctx, "golangci-lint", "version")
		if err != nil {
			return "", err
		}
		found, err := regexp.MatchString(`\bversion v?`+regexp.QuoteMeta(p.Lint)+`(?:\s|$)`, v)
		if err != nil || !found {
			return "", fmt.Errorf("pin violation: Expected golangci-lint %s, found %s", p.Lint, v)
		}
		if _, err = fmt.Println("Go", version, strings.TrimSpace(v)); err != nil {
			return "", err
		}
	}
	return version, nil
}
