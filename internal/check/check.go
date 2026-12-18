// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package check

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"go/version"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/assessment"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

type options struct {
	modules, profiles                              []string
	tags, report, manifest, proof, policy, subject string
	layout, cross, full                            bool
}

func (o *options) parse(args []string) error {
	fs := flag.NewFlagSet("gdcs check", flag.ContinueOnError)
	fs.Func("module", "relative module directory (repeatable)", func(v string) error { o.modules = append(o.modules, v); return nil })
	fs.Func("profile", "enable a project profile (repeatable)", func(v string) error { o.profiles = append(o.profiles, v); return nil })
	fs.StringVar(&o.tags, "tags", "", "comma-separated build tags")
	fs.StringVar(&o.report, "report-dir", "", "empty output directory")
	fs.StringVar(&o.manifest, "manifest", "", "manifest path (default .gdcs.json when present)")
	fs.BoolVar(&o.layout, "layout", false, "check layout only")
	fs.BoolVar(&o.cross, "cross", false, "cross build without native test execution")
	fs.BoolVar(&o.full, "conformity", false, "require complete native evidence assessment")
	fs.StringVar(&o.proof, "evidence-dir", "", "signed packet and attachments")
	fs.StringVar(&o.policy, "trust-policy", "", "protected policy file")
	fs.StringVar(&o.subject, "subject", "", "assessed artifact")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 || o.layout && (o.cross || o.tags != "" || len(o.modules) > 0) {
		return errors.New("invalid options for check")
	}
	if strings.ContainsAny(o.tags, " \t\r\n\"'") {
		return errors.New("expected comma-separated tags")
	}
	if o.full {
		if o.layout || o.cross || len(o.modules) > 0 || o.report == "" || o.proof == "" || o.policy == "" || o.subject == "" {
			return errors.New("conformity requires native full scope, report, evidence, policy and subject")
		}
	} else if o.proof != "" || o.policy != "" || o.subject != "" {
		return errors.New("assessment inputs require --conformity")
	}
	return nil
}

type job struct {
	opts                   options
	root, compiler, target string
	cfg                    assessment.Config
	run                    checkio.Runner
	pins                   checkio.Pins
	summary                map[string]any
	stages                 []stage
}

type finding struct {
	ids    []string
	detail string
}

func newFinding(msg string, ids ...string) error {
	slices.Sort(ids)
	return &finding{ids: slices.Compact(ids), detail: msg}
}

func (f *finding) Error() string { return "Go findings " + strings.Join(f.ids, ", ") + ": " + f.detail }

// Run performs one isolated invocation. Exit codes distinguish findings from
// failures of validation itself, including publication of mandatory reports.
func Run(ctx context.Context, args []string) (int, error) {
	j := job{}
	if err := j.opts.parse(args); err != nil {
		return 2, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return 2, err
	}
	j.root, err = filepath.EvalSymlinks(cwd)
	if err != nil {
		return 2, err
	}
	if err = j.prepareReports(); err != nil {
		return 2, err
	}
	mode := "native"
	if j.opts.layout {
		mode = "layout"
	} else if j.opts.cross {
		mode = "cross"
	}
	kind := "checks"
	if j.opts.full {
		kind = "conformity"
	}
	j.summary = map[string]any{"status": "incomplete", "assessment": kind, "mode": mode, "modules": []map[string]string{}, "tags": j.opts.tags, "started": time.Now().UTC().Format(time.RFC3339Nano)}
	result := j.check(ctx)
	code := 2
	var f *finding
	switch {
	case result == nil:
		code = 0
		j.summary["status"] = "passed"
	case errors.As(result, &f):
		code = 1
		j.summary["status"] = "findings"
		j.summary["directiveIds"] = f.ids
	}
	j.summary["hasFindings"] = f != nil
	j.summary["incomplete"] = code == 2 || j.summary["incomplete"] == true
	if len(j.stages) != 0 {
		j.summary["stages"] = j.stages
	}
	if result != nil {
		j.summary["failure"] = result.Error()
	}
	if j.opts.report != "" {
		if j.opts.full {
			if err = j.distinct(); err != nil {
				return 2, errors.Join(result, err)
			}
		}
		j.summary["finished"] = time.Now().UTC().Format(time.RFC3339Nano)
		if err = checkio.Save(filepath.Join(j.opts.report, "summary.json"), j.summary); err != nil {
			return 2, errors.Join(result, err)
		}
	}
	return code, result
}

func (j *job) prepareReports() error {
	if j.opts.report == "" {
		return nil
	}
	path, err := filepath.Abs(j.opts.report)
	if err != nil {
		return err
	}
	j.opts.report = path
	if j.opts.full {
		// Even an incomplete run must leave the proof and source trees untouched.
		if err = j.distinct(); err != nil {
			return err
		}
	}
	if err = os.MkdirAll(path, 0o700); err != nil {
		return err
	}
	files, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return errors.New("--report-dir must be empty")
	}
	return nil
}

func (j *job) setup(ctx context.Context) error {
	j.run = checkio.Runner{Dir: j.root}
	top, err := j.run.Output(ctx, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	if strings.TrimSuffix(top, "\n") != j.root {
		return errors.New("run at the Git repository root")
	}
	revision, err := j.run.Output(ctx, "git", "rev-parse", "--verify", "--quiet", "HEAD")
	j.summary["revision"] = nil
	if err == nil {
		j.summary["revision"] = strings.TrimSpace(revision)
	} else if !checkio.Exit(err, 1) {
		return err
	}
	j.cfg, err = assessment.Manifest(j.opts.manifest, j.opts.profiles, j.opts.full)
	if err != nil {
		return err
	}
	j.summary["profiles"] = j.cfg.Profiles
	j.pins, err = checkio.Lock()
	if err != nil {
		return err
	}
	j.compiler, err = j.run.Versions(ctx, j.pins, !j.opts.layout)
	if err != nil {
		return err
	}
	j.summary["go"] = j.compiler
	if !j.opts.layout {
		if err = j.verify(ctx, "govulncheck", "", "mod golang.org/x/vuln "+j.pins.Scanner+" "+j.pins.ScannerSum); err != nil {
			return err
		}
		if err = j.verify(ctx, "gdcscheck", j.pins.Go[1], "dep golang.org/x/tools "+j.pins.Imports+" "+j.pins.ImportsSum); err != nil {
			return err
		}
	}
	return nil
}

func (j *job) check(ctx context.Context) error {
	if err := j.setup(ctx); err != nil {
		return err
	}
	paths, err := sources(ctx, j.root)
	if err != nil {
		return err
	}
	modules, err := j.layout(ctx, paths)
	if err != nil {
		return err
	}
	out, err := j.run.Output(ctx, "go", "env", "GOOS", "GOARCH")
	if err != nil {
		return err
	}
	j.target = strings.Join(strings.Fields(out), "/")
	j.summary["target"] = j.target
	scope := make(map[string]string)
	for dir, m := range modules {
		rel, relErr := filepath.Rel(j.root, dir)
		if relErr != nil {
			return relErr
		}
		scope[rel] = m.language
	}
	j.summary["inventory"] = scope
	if j.cfg.Digest != "" {
		if !maps.Equal(scope, j.cfg.Modules) {
			return fmt.Errorf("module or language scope differs from manifest: %v", scope)
		}
		if !slices.Contains(j.cfg.Targets, j.target) {
			return errors.New("active target missing from manifest")
		}
	}
	if j.opts.full {
		return j.assess(ctx, modules)
	}
	if err = j.gaps(); err != nil {
		return err
	}
	if j.opts.layout {
		return nil
	}
	return j.runModules(ctx, modules)
}

func (j *job) selectedModules(mods map[string]*module) (map[string]*module, error) {
	if len(j.opts.modules) > 0 {
		selected := map[string]*module{}
		for _, name := range j.opts.modules {
			dir := filepath.Join(j.root, name)
			if !filepath.IsLocal(name) || mods[dir] == nil {
				return nil, errors.New("expected a discovered go.mod for the requested modules")
			}
			selected[dir] = mods[dir]
		}
		mods = selected
	}
	if len(mods) == 0 {
		return nil, errors.New("expected a discovered go.mod")
	}
	// Eligibility applies only to selected native/cross jobs. The full
	// inventory, byte checks and formatter checks always precede selection.
	for _, dir := range slices.Sorted(maps.Keys(mods)) {
		if version.Compare("go"+mods[dir].language, "go"+j.compiler) > 0 {
			return nil, fmt.Errorf("module %s requires go >= %s, active compiler %s", dir, mods[dir].language, j.compiler)
		}
	}
	return mods, nil
}

func (j *job) runModules(ctx context.Context, inventory map[string]*module) error {
	mods, selectErr := j.selectedModules(inventory)
	if selectErr != nil {
		return selectErr
	}
	supported, listErr := j.run.Output(ctx, "go", "tool", "dist", "list")
	if listErr != nil {
		return listErr
	}
	if !slices.Contains(strings.Fields(supported), j.target) {
		return fmt.Errorf("unsupported target %s", j.target)
	}
	rows := make([]map[string]string, 0, len(mods))
	for i, dir := range slices.Sorted(maps.Keys(mods)) {
		name := fmt.Sprintf("lint-%d", i)
		rel, err := filepath.Rel(j.root, dir)
		if err != nil {
			return err
		}
		row := map[string]string{"module": rel, "report": name, "status": "incomplete"}
		rows = append(rows, row)
		j.summary["modules"] = rows
		prefix := ""
		if j.opts.report != "" {
			prefix = filepath.Join(j.opts.report, name)
		}
		if err = j.module(ctx, dir, mods[dir], prefix); err != nil {
			var f *finding
			if errors.As(err, &f) {
				row["status"] = "findings"
			}
			return err
		}
		row["status"] = "passed"
	}
	jobType := "Native job."
	if j.opts.cross {
		jobType = "Cross checks only. Target tests still required."
	}
	_, err := fmt.Printf("Passed %d module(s). %s\n", len(mods), jobType)
	return err
}
