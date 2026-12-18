// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package consumer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

const command = `"$GDCS_HOME/bin/gdcs" adopt`

type gitLab struct {
	Job struct {
		Parallel struct {
			Matrix []struct {
				Go []string `yaml:"GO_VERSION"`
			}
		}
		Script    []string
		Artifacts struct {
			When  string
			Paths []string
		}
	} `yaml:"go-standard"`
}

type gitHub struct {
	Jobs struct {
		Conformity struct {
			Strategy struct{ Matrix struct{ Go []string } }
			Steps    []struct {
				Run string
				Env map[string]string
			}
		}
	}
}

func matrix(lab, hub []byte) ([]string, error) {
	var gl gitLab
	var gh gitHub
	if err := yaml.Unmarshal(lab, &gl); err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(hub, &gh); err != nil {
		return nil, err
	}
	rows := gl.Job.Parallel.Matrix
	if len(rows) != 1 || !slices.Equal(rows[0].Go, []string{"1.26.12", "1.27.5"}) ||
		!slices.Equal(gl.Job.Script, []string{command}) || gl.Job.Artifacts.When != "always" ||
		!slices.Contains(gl.Job.Artifacts.Paths, "gdcs-reports/") {
		return nil, errors.New("invalid GitLab adopter job")
	}
	job := gh.Jobs.Conformity
	if !slices.Equal(job.Strategy.Matrix.Go, rows[0].Go) {
		return nil, errors.New("inconsistent GitHub and GitLab matrix")
	}
	checks := 0
	for _, step := range job.Steps {
		if strings.TrimSpace(step.Run) == command {
			if step.Env["GO_VERSION"] != "$"+"{{ matrix.go }}" {
				return nil, errors.New("invalid GitHub compiler selection")
			}
			checks++
		}
	}
	if checks != 1 {
		return nil, errors.New("expected one GitHub adopter check")
	}
	return rows[0].Go, nil
}

func jobs(kit string) ([]string, error) {
	docs := make([][]byte, 0, 2)
	for _, name := range []string{"gitlab-go.yml", "github-go.yml"} {
		data, err := checkio.Read(filepath.Join(kit, "ci", name))
		if err != nil {
			return nil, err
		}
		expected, err := checkio.Read(filepath.Join("ci", name))
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(data, expected) {
			return nil, fmt.Errorf("stale template %s", name)
		}
		docs = append(docs, data)
	}
	return matrix(docs[0], docs[1])
}

// Run installs the adopter archives and classroom in separate directories
// outside the sample project. The local GitLab matrix executes no YAML text.
func Run(ctx context.Context) (result error) {
	tmp, err := os.MkdirTemp("", "gdcs-adoption-")
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, os.RemoveAll(tmp)) }()
	base, err := filepath.Abs(tmp)
	if err != nil {
		return err
	}
	kit, root := filepath.Join(base, "kit"), filepath.Join(base, "sample")
	lessons := filepath.Join(base, "lessons")
	for _, dir := range []string{kit, root, lessons} {
		if err = os.Mkdir(dir, 0o700); err != nil {
			return err
		}
	}
	if err = install(kit, lessons); err != nil {
		return err
	}
	versions, err := jobs(kit)
	if err != nil {
		return err
	}
	if err = sample(ctx, kit, root); err != nil {
		return err
	}
	for _, version := range versions {
		if err = adopt(ctx, kit, root, version); err != nil {
			return fmt.Errorf("local GitLab job %s: %w", version, err)
		}
		if _, err = fmt.Println("PASS clean adopter", version); err != nil {
			return err
		}
	}
	return nil
}

func sample(ctx context.Context, kit, root string) error {
	inputs := map[string]string{".gdcs.json": filepath.Join(kit, "docs/project.example.json")}
	for _, name := range []string{".golangci.yml", ".gitattributes", ".editorconfig"} {
		inputs[name] = filepath.Join(kit, name)
	}
	for _, name := range []string{"go.mod", "count.go", "count_test.go"} {
		inputs[name] = filepath.Join("tests/projects/testdata/count", name)
	}
	for name, path := range inputs {
		data, err := checkio.Read(path)
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(root, name), data, 0o600); err != nil {
			return err
		}
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "."}} {
		cmd := exec.CommandContext(ctx, "git")
		cmd.Args = append(cmd.Args, args...)
		cmd.Dir = root
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return err
		}
	}
	return nil
}

func adopt(ctx context.Context, kit, root, version string) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	// Both directories are fresh siblings, so the child never searches PATH for this binary.
	if filepath.Join(filepath.Dir(root), "kit") != kit {
		return errors.New("invalid kit location")
	}
	cmd := exec.CommandContext(ctx, "../kit/bin/gdcs", "adopt")
	cmd.Dir = root
	cmd.Env = append(cmd.Environ(), "GDCS_HOME="+kit, "GO_VERSION="+version)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.WaitDelay = 10 * time.Second
	if err := cmd.Run(); err != nil {
		return err
	}
	path := filepath.Join(root, "gdcs-reports", version)
	var summary, gaps map[string]any
	if err := checkio.Load(filepath.Join(path, "summary.json"), &summary); err != nil {
		return err
	}
	modules, ok := summary["modules"].([]any)
	if !ok || len(modules) != 1 || summary["go"] != version || summary["status"] != "passed" || summary["assessment"] != "checks" {
		return errors.New("unexpected check result")
	}
	module, ok := modules[0].(map[string]any)
	if !ok || module["module"] != "." || module["status"] != "passed" {
		return errors.New("wrong module checked")
	}
	if err := checkio.Load(filepath.Join(path, "security-gaps.json"), &gaps); err != nil {
		return err
	}
	counts, ok := gaps["counts"].(map[string]any)
	if !ok || counts["missing"] != json.Number("284") || gaps["status"] != "incomplete" {
		return errors.New("conformity checks and external gaps must remain independent")
	}
	return nil
}
