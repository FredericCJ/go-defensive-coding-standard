// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package trials runs the reference batteries in disposable, offline workspaces.
// Run inside an isolated Linux amd64 reference container without credentials.
package trials

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
)

type report struct {
	Counts         map[string]int      `json:"counts,omitempty"`
	Group          string              `json:"group"`
	Checks         int                 `json:"checks"`
	Compiler       string              `json:"compiler"`
	FuzzExecutions uint64              `json:"fuzzExecutions,omitempty"`
	Cases          map[string][]string `json:"cases,omitempty"`
}

// A run owns its disposable tree and first failure. After a failure all
// subsequent commands and mutations become no-ops. Cleanup always runs.
type run struct {
	src, tmp *os.Root
	err      error
	minor    string
	report   report
}

func (r *run) record(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *run) verify(ok bool, format string, args ...any) bool {
	if !ok {
		r.record(fmt.Errorf(format, args...))
	}
	if r.err != nil {
		return false
	}
	r.report.Checks++
	return true
}

// Run executes one named battery in a checkout and writes its successful
// result as a single JSON record. An error invalidates any partial result.
func Run(ctx context.Context, group string, release bool) error {
	src, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	result, runErr := isolated(ctx, src, group, release)
	if err = errors.Join(runErr, src.Close()); err != nil {
		return fmt.Errorf("%s: %w", group, err)
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}

func isolated(ctx context.Context, src *os.Root, group string, release bool) (report, error) {
	dir, err := os.MkdirTemp("", "gdcs-trial-")
	if err != nil {
		return report{}, err
	}
	tmp, err := os.OpenRoot(dir)
	if err != nil {
		return report{}, errors.Join(err, os.RemoveAll(dir))
	}
	r := &run{src: src, tmp: tmp, report: report{Group: group}}
	r.dispatch(ctx, group, release)
	return r.report, errors.Join(r.err, ctx.Err(), tmp.Close(), os.RemoveAll(dir))
}

func (r *run) dispatch(ctx context.Context, group string, release bool) {
	if group == "inventory" {
		r.inventory()
		return
	}
	compiler := strings.TrimSpace(r.command(ctx, ".", "go", "env", "GOVERSION"))
	switch compiler {
	case "go1.26.12":
		r.minor = "1.26"
	case "go1.27.5":
		r.minor = "1.27"
	default:
		r.record(fmt.Errorf("unexpected compiler %q", compiler))
		return
	}
	r.report.Compiler = strings.TrimPrefix(compiler, "go")
	switch group {
	case "profile":
		r.profile(ctx)
	case "examples":
		r.examples(ctx)
	case "versions":
		r.versions(ctx)
	case "contrast":
		r.contrast(ctx)
	case "projects":
		r.projects(ctx, release)
	case "security":
		r.security(ctx)
	case "conformity":
		r.conformity(ctx)
	case "analyzer":
		r.analyzer(ctx)
	case "rc2":
		r.mutations(ctx)
	case "illustrations":
		r.illustrations(ctx)
	default:
		r.record(fmt.Errorf("unknown trial group %q", group))
	}
}

func (r *run) path(name string) string { return filepath.Join(r.tmp.Name(), name) }

func (r *run) write(name, body string) {
	if r.err != nil {
		return
	}
	if err := r.tmp.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		r.record(err)
		return
	}
	r.record(r.tmp.WriteFile(name, []byte(body), 0o600))
}

func (r *run) save(name string, v any) {
	data, err := json.Marshal(v)
	r.record(err)
	r.write(name, string(data))
}

func (r *run) remove(name string) {
	if r.err == nil {
		r.record(r.tmp.Remove(name))
	}
}

func (r *run) read(root *os.Root, name string) string {
	if r.err != nil {
		return ""
	}
	data, err := root.ReadFile(name)
	r.record(err)
	return string(data)
}

func (r *run) fixture(name string, target any) bool {
	data := r.read(r.src, "internal/trials/testdata/"+name+".json")
	r.record(contract.Decode([]byte(data), target))
	return r.err == nil
}

// readReport accepts the additional fields emitted by external tools.
func (r *run) readReport(name string, target any) bool {
	data := r.read(r.tmp, name)
	if r.err == nil {
		if err := json.Unmarshal([]byte(data), target); err != nil {
			r.record(fmt.Errorf("%s: %w", name, err))
		}
	}
	return r.err == nil
}

func (r *run) copyDir(src, dst string) {
	if r.err != nil {
		return
	}
	err := fs.WalkDir(r.src.FS(), src, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("unexpected file type %s", path)
		}
		r.write(filepath.Join(dst, strings.TrimPrefix(path, src+"/")), r.read(r.src, path))
		return r.err
	})
	r.record(err)
}

func (r *run) repository(ctx context.Context, dir string) {
	r.write(dir+"/.golangci.yml", r.read(r.src, ".golangci.yml"))
	r.command(ctx, dir, "git", "init", "-q", "-b", "main")
	r.command(ctx, dir, "git", "add", ".")
}

// Bound both stdout and stderr even when a child malfunctions.
type capture struct {
	buffer   bytes.Buffer
	overflow bool
}

func (c *capture) Write(p []byte) (int, error) {
	if len(p) > 16<<20-c.buffer.Len() {
		c.overflow = true
		return 0, errors.New("trial output exceeds 16 MiB")
	}
	return c.buffer.Write(p)
}

type invocation struct {
	env    []string
	input  string
	status int
	want   string
}

func (r *run) command(ctx context.Context, dir string, args ...string) string {
	return r.expect(ctx, dir, invocation{}, args...)
}

func (r *run) expect(ctx context.Context, dir string, spec invocation, args ...string) string {
	if r.err != nil {
		return ""
	}
	if len(args) == 0 || !filepath.IsLocal(dir) {
		r.record(errors.New("missing executable or unsafe working directory"))
		return ""
	}
	bounded, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	var cmd *exec.Cmd
	switch args[0] {
	case "go":
		cmd = exec.CommandContext(bounded, "go")
	case "git":
		cmd = exec.CommandContext(bounded, "git")
	case "gdcs":
		cmd = exec.CommandContext(bounded, "gdcs")
	case "gofmt":
		cmd = exec.CommandContext(bounded, "gofmt")
	case "goimports1.26":
		cmd = exec.CommandContext(bounded, "goimports1.26")
	case "gofmt1.26":
		cmd = exec.CommandContext(bounded, "gofmt1.26")
	case "golangci-lint":
		cmd = exec.CommandContext(bounded, "golangci-lint")
	case "ssh-keygen":
		cmd = exec.CommandContext(bounded, "ssh-keygen")
	default:
		r.record(fmt.Errorf("unsupported executable %q", args[0]))
		return ""
	}
	for _, arg := range args[1:] {
		if strings.ContainsAny(arg, "\x00\r\n") {
			r.record(errors.New("unexpected control character in command argument"))
			return ""
		}
		cmd.Args = append(cmd.Args, arg)
	}
	cmd.Dir = r.path(dir)
	cmd.WaitDelay = 2 * time.Second
	clean := []string{"GOWORK=off", "GOPROXY=off", "GOFLAGS=", "GOENV=off", "GOTOOLCHAIN=local", "CGO_ENABLED=1", "GOMAXPROCS=4"}
	if args[0] == "gdcs" && os.Getenv("GDCS_HOME") == "" {
		home, homeErr := os.Getwd()
		if homeErr != nil {
			r.record(homeErr)
			return ""
		}
		clean = append(clean, "GDCS_HOME="+home)
	}
	cmd.Env = append(append(cmd.Environ(), clean...), spec.env...)
	var output capture
	cmd.Stdin = strings.NewReader(spec.input)
	cmd.Stdout = &output
	cmd.Stderr = &output
	err := cmd.Run()
	if bounded.Err() != nil {
		r.record(bounded.Err())
		return ""
	}
	var exit *exec.ExitError
	status := 0
	if err != nil {
		if !errors.As(err, &exit) {
			r.record(fmt.Errorf("%s: %w", args[0], err))
			return ""
		}
		status = exit.ExitCode()
	}
	if output.overflow {
		r.record(errors.New("output limit reached"))
		return ""
	}
	text := output.buffer.String()
	r.verify(status == spec.status && strings.Contains(text, spec.want), "%q: expected exit %d containing %q, got %d\n%s", args, spec.status, spec.want, status, text)
	return text
}
