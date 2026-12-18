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
	"reflect"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/assessment"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/security"
)

func (j *job) gaps() error {
	if j.opts.report == "" || j.cfg.Digest == "" && len(j.opts.profiles) == 0 {
		return nil
	}
	var digest any
	if j.cfg.Digest != "" {
		digest = j.cfg.Digest
	}
	scope := map[string]any{"revision": j.summary["revision"], "manifest": digest, "target": j.target, "go": j.compiler, "tags": j.opts.tags}
	report, err := security.Report(j.cfg.Profiles, nil, "", scope)
	if err != nil {
		return err
	}
	return checkio.Save(filepath.Join(j.opts.report, "security-gaps.json"), report)
}

func (j *job) assess(ctx context.Context, modules map[string]*module) error {
	if err := j.distinct(); err != nil {
		return err
	}
	subject, trust, err := j.binding(ctx)
	if err != nil {
		return err
	}
	j.summary["context"] = subject
	if err = checkio.Save(filepath.Join(j.opts.report, "context.json"), subject); err != nil {
		return err
	}
	packet, err := assessment.Snapshot(j.opts.proof)
	if err != nil {
		return err
	}
	if err = j.runModules(ctx, modules); err != nil {
		return err
	}
	after, _, err := j.binding(ctx)
	if err != nil {
		return err
	}
	digest, err := assessment.Snapshot(j.opts.proof)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(subject, after) || packet != digest {
		return errors.New("changed release inputs")
	}
	j.summary["packet"] = packet
	failed, err := assessment.Evaluate(ctx, j.cfg, subject, j.opts.proof, j.opts.report, trust, packet)
	if len(failed) > 0 {
		j.summary["incomplete"] = err != nil
		return errors.Join(newFinding("evidence or workload budget failed", failed...), err)
	}
	return err
}

// Keep all mutable destinations external, resolving aliases before comparing.
func (j *job) distinct() error {
	paths := []string{j.root}
	for _, name := range []string{j.opts.policy, j.opts.subject, j.opts.proof} {
		abs, err := filepath.Abs(name)
		if err != nil {
			return err
		}
		path, err := filepath.EvalSymlinks(abs)
		if err != nil {
			return err
		}
		for _, prev := range paths {
			if path == prev || strings.HasPrefix(path, prev+"/") || strings.HasPrefix(prev, path+"/") {
				return errors.New("assessment inputs and results must be distinct and outside the checkout")
			}
		}
		paths = append(paths, path)
	}
	return outsideInputs(j.opts.report, paths)
}

// Inspect the closest existing ancestor before MkdirAll. Comparing directory
// identities also covers separate mount points backed by the same directory.
func outsideInputs(report string, paths []string) error {
	for {
		_, err := os.Lstat(report)
		if err == nil {
			break
		}
		if !errors.Is(err, os.ErrNotExist) || filepath.Dir(report) == report {
			return err
		}
		report = filepath.Dir(report)
	}
	dir, err := filepath.EvalSymlinks(report)
	if err != nil {
		return err
	}
	inputs := make([]os.FileInfo, 0, len(paths))
	for _, path := range paths {
		info, statErr := os.Stat(path)
		if statErr != nil {
			return statErr
		}
		inputs = append(inputs, info)
	}
	for {
		info, statErr := os.Stat(dir)
		if statErr != nil {
			return statErr
		}
		for _, input := range inputs {
			if os.SameFile(input, info) {
				return errors.New("assessment reports must be distinct and outside the checkout and evidence directory")
			}
		}
		if filepath.Dir(dir) == dir {
			return nil
		}
		dir = filepath.Dir(dir)
	}
}

func (j *job) clean(ctx context.Context) (string, error) {
	if err := j.completeIndex(ctx); err != nil {
		return "", err
	}
	status, err := j.run.Output(ctx, "git", "status", "--porcelain", "--untracked-files=all")
	if err != nil {
		return "", err
	}
	if status != "" {
		return "", errors.New("conformity requires a clean committed checkout and external output")
	}
	ignored, err := j.run.Output(ctx, "git", "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--", "*.go", "go.mod", "go.work", "go.sum", "go.work.sum", "**/go.mod", "**/go.work", "**/go.sum", "**/go.work.sum")
	if err != nil {
		return "", err
	}
	if ignored != "" {
		return "", errors.New("ignored Go inputs require a clean release checkout")
	}
	digest, err := checkio.Digest(j.cfg.Filename)
	if err != nil {
		return "", err
	}
	if digest != j.cfg.Digest {
		return "", errors.New("changed manifest")
	}
	rev, err := j.run.Output(ctx, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(rev), nil
}

// A clean status can omit sparse files or changes to assume-unchanged paths.
// In Git's NUL-delimited -v format only "H " denotes a normal tracked entry.
func (j *job) completeIndex(ctx context.Context) error {
	index, err := j.run.Output(ctx, "git", "ls-files", "--cached", "-v", "-z")
	if err != nil {
		return err
	}
	if index == "" {
		return errors.New("conformity requires tracked files")
	}
	for index != "" {
		entry, rest, ok := strings.Cut(index, "\x00")
		if !ok || !strings.HasPrefix(entry, "H ") || len(entry) == 2 {
			return errors.New("conformity requires a complete checkout with no skip-worktree or assume-unchanged entries")
		}
		index = rest
	}
	return nil
}

func (j *job) binding(ctx context.Context) (map[string]any, assessment.Trust, error) {
	var trust assessment.Trust
	rev, err := j.clean(ctx)
	if err != nil {
		return nil, trust, err
	}
	if rev != j.summary["revision"] {
		return nil, trust, errors.New("changed revision")
	}
	info, err := os.Stat(j.opts.subject)
	if err != nil {
		return nil, trust, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return nil, trust, errors.New("expected nonempty release subject")
	}
	digest, err := checkio.Digest(j.opts.subject)
	if err != nil {
		return nil, trust, err
	}
	trust, policy, err := assessment.Policy(j.opts.policy)
	if err != nil {
		return nil, trust, err
	}
	tools, inputs, edition, err := j.digests()
	if err != nil {
		return nil, trust, err
	}
	cgo, err := j.run.Output(ctx, "go", "env", "CGO_ENABLED")
	if err != nil {
		return nil, trust, err
	}
	return map[string]any{"revision": rev, "manifest": j.cfg.Digest, "standard": edition,
		"go": j.compiler, "target": j.target, "tags": j.opts.tags, "modules": j.cfg.Modules,
		"policy": policy, "subject": digest, "tools": tools, "inputs": inputs, "cgo": strings.TrimSpace(cgo)}, trust, nil
}

func (j *job) digests() (map[string]string, map[string]string, string, error) {
	tools := make(map[string]string)
	names := []string{"go", "gdcscheck", "golangci-lint", "govulncheck", "ssh-keygen", "goimports1.26", "goimports1.27", "gofmt"}
	if j.compiler == j.pins.Go[0] {
		names = append(names, "gofmt1.27")
	} else {
		names = append(names, "gofmt1.26")
	}
	for _, name := range names {
		path, err := exec.LookPath(name)
		if err != nil {
			return nil, nil, "", err
		}
		tools[name], err = checkio.Digest(path)
		if err != nil {
			return nil, nil, "", err
		}
	}
	binary, err := os.Executable()
	if err != nil {
		return nil, nil, "", err
	}
	tools["gdcs"], err = checkio.Digest(binary)
	if err != nil {
		return nil, nil, "", err
	}
	inputs := make(map[string]string)
	var edition string
	for _, name := range []string{"tools/toolchain.json", "docs/directives.json", "standard/controls.json", ".golangci.yml"} {
		dir := checkio.Home()
		if name == ".golangci.yml" {
			dir = j.root
		}
		data, readErr := checkio.Read(filepath.Join(dir, name))
		if readErr != nil {
			return nil, nil, "", readErr
		}
		inputs[name] = checkio.Sum(data)
		if name == "docs/directives.json" {
			var doc map[string]any
			if err = checkio.Decode(data, &doc); err != nil {
				return nil, nil, "", err
			}
			v, ok := doc["version"].(string)
			if !ok || v == "" {
				return nil, nil, "", fmt.Errorf("missing edition in %s", name)
			}
			edition = v
		}
	}
	return tools, inputs, edition, nil
}
