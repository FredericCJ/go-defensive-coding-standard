// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package novice

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// Limit combined stdout and stderr even on a broken fixture.
type transcript struct {
	data     bytes.Buffer
	overflow bool
}

func (log *transcript) Write(p []byte) (int, error) {
	if len(p) > (8<<20)-log.data.Len() {
		log.overflow = true
		return 0, errors.New("B34 output exceeded 8 MiB")
	}
	return log.data.Write(p)
}

func invoke(ctx context.Context, dir, home, tool string, args ...string) (string, int, error) {
	run, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	var cmd *exec.Cmd
	switch tool {
	case "go":
		cmd = exec.CommandContext(run, "go")
	case "git":
		cmd = exec.CommandContext(run, "git")
	case "gdcs":
		cmd = exec.CommandContext(run, "gdcs")
	case "gofmt":
		cmd = exec.CommandContext(run, "gofmt")
	case "gdcscheck":
		cmd = exec.CommandContext(run, "gdcscheck")
	default:
		return "", -1, fmt.Errorf("unexpected teaching tool %s", tool)
	}
	cmd.Args = append(cmd.Args, args...)
	cmd.WaitDelay = 2 * time.Second
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOWORK=off", "GOPROXY=off", "GOFLAGS=", "GOENV=off", "GOTOOLCHAIN=local", "GOMAXPROCS=4", "GORACE=atexit_sleep_ms=0")
	if home != "" {
		cmd.Env = append(cmd.Env, "GDCS_HOME="+home)
	}
	var log transcript
	cmd.Stdout = &log
	cmd.Stderr = &log
	err := cmd.Run()
	var exit *exec.ExitError
	if log.overflow {
		return "", -1, errors.New("truncated B34 transcript")
	}
	if run.Err() != nil {
		return "", -1, run.Err()
	}
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		return log.data.String(), exit.ExitCode(), nil
	}
	return log.data.String(), 0, err
}
