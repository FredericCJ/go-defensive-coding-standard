// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package benchmark compares the signed GDCS 3.1 checker and the current kit.
package benchmark

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/check"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

const (
	reference = "v3.1.0"
	current   = "kit"
	project   = "/tmp/count"
	fixture   = "tests/projects/testdata/count/"
)

type artifact struct {
	Bytes int64  `json:"bytes"`
	SHA   string `json:"sha256"`
}

func identify(name string) (result artifact, err error) {
	root, err := os.OpenRoot(filepath.Dir(name))
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	file := filepath.Base(name)
	info, err := root.Stat(file)
	if err != nil {
		return result, err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 {
		return result, fmt.Errorf("unexpected artifact %s", name)
	}
	result.Bytes = info.Size()
	result.SHA, err = host.FileSum(root, file)
	return result, err
}

type installation struct {
	Compiler    string              `json:"compiler"`
	Toolchain   map[string]artifact `json:"toolchain"`
	Driver      artifact            `json:"driver"`
	Analyzer    artifact            `json:"analyzer"`
	Interpreter *artifact           `json:"interpreter,omitempty"`
}

func prepare(ctx context.Context, edition string) (setup installation, err error) {
	if err = os.Mkdir(project, 0o700); err != nil {
		return setup, err
	}
	root, err := os.OpenRoot("/reference")
	if err != nil {
		return setup, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	for _, file := range []string{".golangci.yml", fixture + "go.mod", fixture + "count.go", fixture + "count_test.go"} {
		data, e := root.ReadFile(file)
		if e != nil {
			return setup, e
		}
		if e = host.Write("count/"+filepath.Base(file), data); e != nil {
			return setup, e
		}
	}
	if _, err = host.Capture(ctx, "git", "-C", project, "init", "-q", "-b", "main"); err != nil {
		return setup, err
	}
	if _, err = host.Capture(ctx, "git", "-C", project, "add", "."); err != nil {
		return setup, err
	}
	compiler, err := host.Capture(ctx, "go", "env", "GOVERSION")
	if err != nil {
		return setup, err
	}
	setup.Compiler = strings.TrimSpace(string(compiler))
	setup.Toolchain = map[string]artifact{}
	for _, name := range []string{"/usr/local/go/bin/go", "/opt/bin/gofmt1.26", "/opt/bin/goimports1.26", "/opt/bin/govulncheck", "/opt/bin/golangci-lint"} {
		item, inspectErr := identify(name)
		if inspectErr != nil {
			return setup, inspectErr
		}
		setup.Toolchain[filepath.Base(name)] = item
	}
	setup.Analyzer, err = identify("/opt/bin/gdcscheck")
	if err != nil {
		return setup, err
	}
	driver := "/opt/bin/gdcs"
	if edition == reference {
		driver = "/reference/tools/check-go.py"
		interpreter, e := identify("/usr/bin/python3")
		if e != nil {
			return setup, e
		}
		setup.Interpreter = &interpreter
	}
	setup.Driver, err = identify(driver)
	return setup, err
}

type observation struct {
	Edition string `json:"edition"`
	Mode    string `json:"mode"`
	Round   int    `json:"round"`
	Elapsed int64  `json:"elapsedNs"`
	CPU     int64  `json:"cpuNs"`
	PeakRSS int64  `json:"peakRSSBytes"`
	Digest  string `json:"reportsSHA256"`
}

func normalized(folder, mode string) (digest string, err error) {
	files, err := os.ReadDir(folder)
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	reports := map[string]map[string]any{}
	for _, f := range files {
		data, e := root.ReadFile(f.Name())
		if e != nil {
			return "", e
		}
		var doc map[string]any
		if e = json.Unmarshal(data, &doc); e != nil {
			return "", e
		}
		reports[f.Name()] = doc
	}
	summary := reports["summary.json"]
	if summary["status"] != "passed" || summary["mode"] != mode {
		return "", errors.New("missing successful summary")
	}
	delete(summary, "started")
	delete(summary, "finished")
	if mode == "native" {
		for _, name := range []string{"lint-0.json", "lint-0.sarif", "boundary-0.json", "boundary-0.sarif"} {
			if reports[name] == nil {
				return "", fmt.Errorf("missing native report %s", name)
			}
		}
	}
	data, err := json.Marshal(reports)
	if err != nil {
		return "", err
	}
	return host.Sum(data), nil
}

func measure(ctx context.Context, edition, mode string) (obs observation, err error) {
	dir, err := os.MkdirTemp("", "measurement-")
	if err != nil {
		return obs, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	cmd := exec.CommandContext(ctx, "/opt/bin/gdcs", "check")
	if edition == reference {
		cmd = exec.CommandContext(ctx, "/usr/bin/python3", "/reference/tools/check-go.py")
	}
	cmd.Dir = project
	cmd.Args = append(cmd.Args, "--report-dir", dir)
	if mode == "layout" {
		cmd.Args = append(cmd.Args, "--layout")
	}
	cmd.Stderr = os.Stderr
	cmd.WaitDelay = 3 * time.Second
	start := time.Now()
	err = cmd.Run()
	obs.Elapsed = time.Since(start).Nanoseconds()
	if err != nil {
		return obs, fmt.Errorf("%s %s: %w", edition, mode, err)
	}
	obs.CPU = (cmd.ProcessState.SystemTime() + cmd.ProcessState.UserTime()).Nanoseconds()
	usage, ok := cmd.ProcessState.SysUsage().(*syscall.Rusage)
	if !ok || usage.Maxrss <= 0 || usage.Maxrss > 1<<34 {
		return obs, errors.New("invalid Linux ru_maxrss")
	}
	obs.PeakRSS = usage.Maxrss * 1024
	obs.Edition, obs.Mode = edition, mode
	obs.Digest, err = normalized(dir, mode)
	return obs, err
}

type allocations struct {
	Mode    string `json:"mode"`
	Objects uint64 `json:"objects"`
	Bytes   uint64 `json:"bytes"`
}

// Measure a separate call in this process. Reading the Go counters around
// the CLI child would only measure the supervisor's command plumbing.
func countAllocations(ctx context.Context, mode string) (a allocations, err error) {
	dir, err := os.MkdirTemp("", "allocation-")
	if err != nil {
		return a, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	args := []string{"--report-dir", dir}
	if mode == "layout" {
		args = append(args, "--layout")
	}
	var prev, next runtime.MemStats
	runtime.ReadMemStats(&prev)
	status, runErr := check.Run(ctx, args)
	runtime.ReadMemStats(&next)
	if runErr != nil || status != 0 {
		return a, fmt.Errorf("in-process check exited %d: %w", status, runErr)
	}
	if next.Mallocs <= prev.Mallocs || next.TotalAlloc <= prev.TotalAlloc {
		return a, errors.New("invalid allocation counters")
	}
	return allocations{mode, next.Mallocs - prev.Mallocs, next.TotalAlloc - prev.TotalAlloc}, nil
}

func worker(ctx context.Context, task string) error {
	edition, mode, ok := strings.Cut(task, "/")
	if !ok || edition != reference && edition != current {
		return errors.New("unknown study edition")
	}
	var value any
	var err error
	switch mode {
	case "prepare":
		value, err = prepare(ctx, edition)
	case "layout", "native":
		value, err = measure(ctx, edition, mode)
	case "alloc-layout", "alloc-native":
		if edition != current {
			return errors.New("allocation counters require the Go implementation")
		}
		value, err = countAllocations(ctx, strings.TrimPrefix(mode, "alloc-"))
	default:
		return errors.New("unknown study operation")
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(value)
}
