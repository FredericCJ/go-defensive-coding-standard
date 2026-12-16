// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package check

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/assessment"
	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/diagnostics"
)

func (j *job) verify(ctx context.Context, tool, version, dep string) error {
	path, err := exec.LookPath(tool)
	if err != nil {
		return fmt.Errorf("configuration: Missing %s: %w", tool, err)
	}
	meta, err := j.run.Output(ctx, "go", "version", "-m", path)
	if err != nil {
		return err
	}
	first, rest, _ := strings.Cut(meta, "\n")
	if version != "" && !strings.HasSuffix(first, " go"+version) {
		return fmt.Errorf("expected %s built with go%s", tool, version)
	}
	if dep == "" {
		return nil
	}
	for line := range strings.SplitSeq(rest, "\n") {
		if strings.Join(strings.Fields(line), " ") == dep {
			return nil
		}
	}
	return fmt.Errorf("expected %s built with %s", tool, dep)
}

func (j *job) format(ctx context.Context, dir string, files []string, version string, imports bool) error {
	if len(files) == 0 {
		return nil
	}
	tool, id, dep := "gofmt", "FMT-01", ""
	_, _, found := strings.Cut(version, ".")
	if !found {
		return errors.New("invalid pinned formatter")
	}
	minor := version[:strings.LastIndexByte(version, '.')]
	if imports {
		tool, id, dep = "goimports"+minor, "IMP-03", "mod golang.org/x/tools "+j.pins.Imports+" "+j.pins.ImportsSum
	} else {
		if version != j.compiler {
			tool = "gofmt" + minor
		}
		if _, err := fmt.Printf("%s: gofmt %s\n", dir, version); err != nil {
			return err
		}
	}
	if err := j.verify(ctx, tool, version, dep); err != nil {
		return err
	}
	r := checkio.Runner{Dir: dir}
	for chunk := range slices.Chunk(files, 32) {
		changed, err := r.Output(ctx, tool, append([]string{"-l"}, chunk...)...)
		if err != nil {
			return err
		}
		if changed != "" {
			return newFinding("run "+tool+" on\n"+changed, id)
		}
	}
	return nil
}

func snapshot(dir string) ([2]string, error) {
	var sums [2]string
	for i, name := range []string{"go.mod", "go.sum"} {
		digest, err := checkio.Digest(filepath.Join(dir, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return sums, err
		}
		sums[i] = digest
	}
	return sums, nil
}

func (j *job) module(ctx context.Context, dir string, m *module, prefix string) error {
	r := checkio.Runner{Dir: dir}
	before, err := snapshot(dir)
	if err != nil {
		return err
	}
	if err = r.Run(ctx, "go", "env", "GOOS", "GOARCH", "CGO_ENABLED"); err != nil {
		return err
	}
	diff, err := r.Output(ctx, "go", "mod", "tidy", "-diff")
	if checkio.Exit(err, 1) && strings.HasPrefix(diff, "diff current/") {
		return newFinding("module tidy diff\n"+diff, "IMP-05", "DEP-02")
	}
	if err != nil {
		return err
	}
	if err = r.Run(ctx, "go", "mod", "verify"); err != nil {
		return err
	}
	config := filepath.Join(j.root, ".golangci.yml")
	if err = r.Run(ctx, "golangci-lint", "config", "verify", "-c", config); err != nil {
		return err
	}
	var files []string
	for _, path := range m.files {
		data, readErr := checkio.Read(path)
		if readErr != nil {
			return readErr
		}
		if !generated(data) {
			files = append(files, path)
		}
	}
	if err = j.format(ctx, dir, files, m.formatter, true); err != nil {
		return err
	}
	if err = j.lint(ctx, r, config, prefix); err != nil {
		return err
	}
	var tags []string
	if j.opts.tags != "" {
		tags = []string{"-tags=" + j.opts.tags}
	}
	boundary := ""
	if prefix != "" {
		boundary = filepath.Join(filepath.Dir(prefix), strings.Replace(filepath.Base(prefix), "lint-", "boundary-", 1))
	}
	ids, err := assessment.Boundary(ctx, dir, j.cfg.Adapters, j.cfg.Tuning, tags, boundary)
	if err != nil {
		return err
	}
	if len(ids) > 0 {
		return newFinding("typed Go findings", ids...)
	}
	if err = build(ctx, r, tags, j.opts.cross); err != nil {
		return err
	}
	after, err := snapshot(dir)
	if err != nil {
		return err
	}
	if before != after {
		return fmt.Errorf("module metadata changed in %s", dir)
	}
	return nil
}

func build(ctx context.Context, r checkio.Runner, tags []string, cross bool) error {
	args := slices.Concat([]string{"build", "-mod=readonly"}, tags, []string{"-o", os.DevNull, "./..."})
	if err := r.Run(ctx, "go", args...); err != nil {
		return err
	}
	if !cross {
		for _, start := range [][]string{{"test"}, {"test", "-race"}} {
			cmd := slices.Concat(start, []string{"-count=1", "-mod=readonly"}, tags, []string{"./..."})
			if err := r.Run(ctx, "go", cmd...); err != nil {
				return err
			}
		}
	}
	db := os.Getenv("GOVULNDB")
	if db == "" {
		db = "https://vuln.go.dev"
	}
	scan := slices.Concat([]string{"-show", "version", "-db", db, "-test"}, tags, []string{"./..."})
	err := r.Run(ctx, "govulncheck", scan...)
	if checkio.Exit(err, 3) {
		return newFinding("reachable vulnerability", "DEP-05")
	}
	return err
}

func (j *job) lint(ctx context.Context, r checkio.Runner, config, prefix string) (result error) {
	scratch, err := os.MkdirTemp("", "gdcs-lint-")
	if err != nil {
		return err
	}
	defer func() {
		if e := os.RemoveAll(scratch); e != nil {
			result = e
		}
	}()
	raw := filepath.Join(scratch, "lint")
	args := []string{"run", "-c", config}
	if j.opts.tags != "" {
		args = append(args, "--build-tags="+j.opts.tags)
	}
	args = append(args, "--output.json.path="+raw+".json", "--output.sarif.path="+raw+".sarif", "--output.text.path=stdout", "./...")
	status := r.Run(ctx, "golangci-lint", args...)
	if status != nil && !checkio.Exit(status, 1) {
		return status
	}
	ids, err := diagnostics.Enrich(scratch, prefix)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return status
	}
	if status == nil {
		return errors.New("lint reported findings but returned success")
	}
	return newFinding("analyzer findings in "+r.Dir, ids...)
}
