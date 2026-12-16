// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package repository checks staged files, verifies signed history and
// integrates reviewed commits through the protected GitHub repository.
package repository

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
)

const (
	project     = "FredericCJ/go-defensive-coding-standard"
	identity    = "FredericCJ <frederic.ferragne@outlook.com>"
	fingerprint = "SHA256:QfYK5W18EDph+1mhZP5vhZacvIpxmcel6rIZbNuE8HQ"
)

var objectID = regexp.MustCompile(`^(?:[a-f0-9]{40}|[a-f0-9]{64})$`)
var conventional = regexp.MustCompile(`^(?:feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(?:\([a-z0-9._/-]+\))?!?: [^[:space:]].*$`)

type runner func(ctx context.Context, stdin []byte, tool string, args ...string) (string, error)

type output struct{ data bytes.Buffer }

func (o *output) Write(p []byte) (int, error) {
	if len(p) > checkio.MaxBytes-o.data.Len() {
		return 0, errors.New("repository command output too large")
	}
	return o.data.Write(p)
}

func execute(ctx context.Context, stdin []byte, tool string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Minute)
	defer cancel()
	var cmd *exec.Cmd
	switch tool {
	case "git":
		cmd = exec.CommandContext(ctx, "git")
	case "gh":
		cmd = exec.CommandContext(ctx, "gh")
	default:
		return "", errors.New("unsupported repository tool")
	}
	cmd.Args = append(cmd.Args, args...)
	cmd.WaitDelay = 10 * time.Second
	cmd.Env = append(cmd.Environ(), "GIT_NO_REPLACE_OBJECTS=1", "GH_PROMPT_DISABLED=1")
	cmd.Stdin = bytes.NewReader(stdin)
	cmd.Stderr = os.Stderr
	var out output
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s: %w", tool, errors.Join(ctx.Err(), err))
	}
	return out.data.String(), nil
}

// Run executes one maintenance command. Only integrate and governance --apply
// can change remote state. Run from the root of a complete checkout.
func Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("missing repository command")
	}
	return dispatch(ctx, execute, args[0], args[1:])
}

func dispatch(ctx context.Context, run runner, command string, args []string) error {
	switch command {
	case "release-check", "pages-check":
		if len(args) == 0 {
			return publication(ctx, run, command == "pages-check")
		}
	case "branch":
		if len(args) == 1 {
			return validateBranch(args[0])
		}
	case "message":
		if len(args) == 1 {
			data, err := checkio.Read(args[0])
			if err != nil {
				return err
			}
			title, _, _ := strings.Cut(string(data), "\n")
			return validateTitle(title)
		}
	case "private":
		if len(args) == 0 {
			return private(ctx, run)
		}
	case "history":
		if len(args) == 0 {
			return history(ctx, run, "HEAD")
		}
		if len(args) == 1 {
			return history(ctx, run, args[0])
		}
	case "integrate":
		if len(args) == 1 {
			return integrate(ctx, run, args[0])
		}
	case "governance":
		if len(args) == 0 || len(args) == 1 && args[0] == "--apply" {
			return governance(ctx, run, len(args) > 0)
		}
	}
	return fmt.Errorf("invalid repository command or arguments for %q", command)
}

func validateTitle(title string) error {
	if !conventional.MatchString(title) {
		return errors.New("expected a Conventional Commit")
	}
	return nil
}

func history(ctx context.Context, run runner, ref string) error {
	if ref == "" || strings.HasPrefix(ref, "-") {
		return errors.New("expected one commit")
	}
	full, err := run(ctx, nil, "git", "rev-parse", "--is-shallow-repository")
	if err != nil {
		return err
	}
	if strings.TrimSpace(full) != "false" {
		return errors.New("history verification requires a complete checkout")
	}
	tip, err := run(ctx, nil, "git", "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return err
	}
	tip = strings.TrimSpace(tip)
	if !objectID.MatchString(tip) {
		return errors.New("invalid history tip")
	}
	log, err := run(ctx, nil, "git", "rev-list", tip)
	if err != nil {
		return err
	}
	ids := strings.Fields(log)
	if len(ids) == 0 || ids[0] != tip {
		return errors.New("missing history")
	}
	policy, err := filepath.Abs(".github/allowed_signers")
	if err != nil {
		return err
	}
	for _, id := range ids {
		if !objectID.MatchString(id) {
			return errors.New("invalid commit ID")
		}
		config := "gpg.ssh.allowedSignersFile=" + policy
		if _, err = run(ctx, nil, "git", "-c", config, "verify-commit", id); err != nil {
			return fmt.Errorf("signature %s: %w", id, err)
		}
		data, readErr := run(ctx, nil, "git", "-c", config, "show", "-s", "--format=%an <%ae>%x00%cn <%ce>%x00%GF%x00%G?%x00%s", id)
		if readErr != nil {
			return readErr
		}
		fields := strings.Split(strings.TrimSuffix(data, "\n"), "\x00")
		if len(fields) != 5 || fields[0] != identity || fields[1] != identity || fields[2] != fingerprint || fields[3] != "G" {
			return fmt.Errorf("unexpected identity or signer on %s", id)
		}
		if err = validateTitle(fields[4]); err != nil {
			return fmt.Errorf("commit %s: %w", id, err)
		}
	}
	return nil
}
