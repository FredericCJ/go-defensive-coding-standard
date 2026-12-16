// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package profile calibrates the analyzer inventory against paired controls.
package profile

import (
	"context"
	_ "embed" // fixed input for the offline profile self-test
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/diagnostics"
)

//go:embed controls.json
var fixtures string

type control struct {
	Name, Rule, Tool, Code string
	Source, Before, After  string
}

// Run calibrates in a disposable module with dependency downloading disabled.
func Run(ctx context.Context, args []string) (result error) {
	config := ".golangci.yml"
	switch len(args) {
	case 0:
	case 1:
		config = args[0]
	default:
		return errors.New("usage: gdcs test-profile [config.yml]")
	}
	p, err := checkio.Lock()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "gdcs-profile-")
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, os.RemoveAll(dir)) }()
	runner := checkio.Runner{Dir: dir, Extra: []string{"GOPROXY=off"}}
	version, err := runner.Versions(ctx, p, true)
	if err != nil {
		return err
	}
	minor := version[:strings.LastIndexByte(version, '.')]
	data, err := checkio.Read(config)
	if err != nil {
		return err
	}
	for name, src := range map[string]string{
		"profile.yml": string(data), "sample.go": "// Package sample holds test controls.\npackage sample\n",
		"go.mod": "module example.org/profiletest\n\ngo " + minor + ".0\n",
	} {
		if err = os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			return err
		}
	}
	if err = runner.Run(ctx, "golangci-lint", "config", "verify", "-c", "profile.yml"); err != nil {
		return err
	}
	var cases []control
	if err = checkio.Decode([]byte(fixtures), &cases); err != nil {
		return err
	}
	if len(cases) != 30 {
		return errors.New("incomplete profile fixtures")
	}
	for _, broken := range []bool{false, true} {
		if err = exercise(ctx, runner, cases, broken); err != nil {
			return err
		}
	}
	return imports(ctx, runner, minor)
}

func exercise(ctx context.Context, r checkio.Runner, cases []control, broken bool) error {
	for _, c := range cases {
		if strings.Count(c.Source, c.Before) != 1 || !filepath.IsLocal(c.Name) {
			return fmt.Errorf("invalid mutation %s", c.Name)
		}
		body := c.Source
		if broken {
			body = strings.Replace(body, c.Before, c.After, 1)
		}
		if err := os.WriteFile(filepath.Join(r.Dir, c.Name+".go"), []byte("package sample\n"+body), 0o600); err != nil {
			return err
		}
	}
	if err := r.Run(ctx, "gofmt", "-w", "."); err != nil {
		return err
	}
	if err := r.Run(ctx, "go", "build", "./..."); err != nil {
		return err
	}
	name := fmt.Sprintf("result-%t.json", broken)
	_, err := r.Output(ctx, "golangci-lint", "run", "-c", "profile.yml", "--output.json.path="+name, "--output.text.path=stdout", "./...")
	if (!broken && err != nil) || (broken && !checkio.Exit(err, 1)) {
		return fmt.Errorf("unexpected linter result for broken=%t: %v", broken, err)
	}
	data, err := checkio.Read(filepath.Join(r.Dir, name))
	if err != nil {
		return err
	}
	var report struct{ Issues []issue }
	if err = json.Unmarshal(data, &report); err != nil {
		return err
	}
	if broken {
		return verify(cases, report.Issues)
	}
	if len(report.Issues) != 0 {
		return fmt.Errorf("unexpected clean findings: %v", report.Issues)
	}
	_, err = fmt.Printf("PASS  %d corrected controls\n", len(cases))
	return err
}

type issue struct {
	FromLinter, Text string
	Pos              struct{ Filename string }
}

func verify(cases []control, issues []issue) error {
	expected := map[string]bool{"bidi/gosec": true, "nilmap/govet": true}
	for _, c := range cases {
		expected[c.Name+"/"+c.Tool] = true
	}
	for _, row := range issues {
		name := strings.TrimSuffix(filepath.Base(row.Pos.Filename), ".go")
		key := name + "/" + row.FromLinter
		if !expected[key] {
			return fmt.Errorf("unexpected diagnostic %s", key)
		}
		delete(expected, key)
		for _, c := range cases {
			if c.Name != name || c.Tool != row.FromLinter {
				continue
			}
			if !strings.Contains(strings.ToLower(row.Text), strings.ToLower(c.Code)) || !slices.Contains(diagnostics.IDs(c.Tool, row.Text), c.Rule) {
				return fmt.Errorf("unexpected %s in %s", row.Text, name)
			}
		}
	}
	if len(expected) != 0 {
		return fmt.Errorf("missing profile findings %v", expected)
	}
	for _, c := range cases {
		if _, err := fmt.Println(strings.TrimSpace("PASS  " + c.Name + ".go " + c.Tool + " " + c.Rule + " " + c.Code)); err != nil {
			return err
		}
	}
	return nil
}

func imports(ctx context.Context, r checkio.Runner, minor string) error {
	for _, want := range []string{"", "layout.go"} {
		src := "package sample\n\nimport \"fmt\"\n"
		if want == "" {
			src += "\nvar _ = fmt.Sprint\n"
		}
		if err := os.WriteFile(filepath.Join(r.Dir, "layout.go"), []byte(src), 0o600); err != nil {
			return err
		}
		out, err := r.Output(ctx, "goimports"+minor, "-l", "layout.go")
		if err != nil {
			return err
		}
		if strings.TrimSpace(out) != want {
			return errors.New("unexpected goimports result")
		}
	}
	_, err := fmt.Println("PASS  layout.go goimports IMP-03")
	return err
}
