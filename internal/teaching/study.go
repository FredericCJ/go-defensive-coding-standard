// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package teaching

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/adopt"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/novice"
)

type run struct {
	Version string            `json:"edition"`
	Go      string            `json:"go"`
	Start   time.Time         `json:"start"`
	End     time.Time         `json:"end"`
	Inputs  map[string]string `json:"inputs"`
	Results []novice.Outcome  `json:"results"`
}

// Inside runs the same driver against each pinned reference installation.
func Inside(ctx context.Context) error {
	var c Catalogue
	if err := load("docs/mistakes.json", &c); err != nil {
		return err
	}
	version, err := host.Capture(ctx, "go", "env", "GOVERSION")
	if err != nil {
		return err
	}
	gdcs, err := host.Capture(ctx, "gdcs", "version")
	if err != nil {
		return err
	}
	parts := strings.Fields(string(gdcs))
	if len(parts) < 2 || parts[0] != "GDCS" {
		return errors.New("missing B34 kit version")
	}
	r := run{Version: parts[1], Go: strings.TrimPrefix(strings.TrimSpace(string(version)), "go"), Start: time.Now().UTC()}
	r.Results, err = novice.Run(ctx, c.Cases)
	r.End = time.Now().UTC()
	return errors.Join(err, json.NewEncoder(os.Stdout).Encode(r))
}

func inputs() (map[string]string, error) {
	src := map[string]string{}
	err := fs.WalkDir(os.DirFS("."), "internal/novice", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, e := host.Read(path)
		if e != nil {
			return e
		}
		src[path] = host.Sum(b)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, file := range []string{"Dockerfile", "tools/toolchain.json", "docs/mistakes.json", "internal/teaching/study.go", "internal/teaching/catalogue.go"} {
		b, e := host.Read(file)
		if e != nil {
			return nil, e
		}
		src[file] = host.Sum(b)
	}
	return src, nil
}

func version(c Catalogue, prior bool) string {
	if prior {
		return "5.0.0-rc.1"
	}
	return c.Edition
}

func fileName(v string, prior bool) string {
	if prior {
		return "mistakes-rc1-" + v + ".json"
	}
	return "mistakes-" + v + ".json"
}

func (r run) validate(c Catalogue, v string, prior bool) error {
	if r.Version != version(c, prior) || r.Go != v || len(r.Results) != len(c.Cases) || !r.End.After(r.Start) {
		return errors.New("unexpected B34 study metadata")
	}
	src, err := inputs()
	if err != nil {
		return err
	}
	if !maps.Equal(r.Inputs, src) {
		return errors.New("changed B34 inputs")
	}
	seen := map[string]novice.Outcome{}
	for _, result := range r.Results {
		if _, ok := seen[result.ID]; ok || result.Witness == "" {
			return fmt.Errorf("bad result %s", result.ID)
		}
		seen[result.ID] = result
	}
	for _, item := range c.Cases {
		result := seen[item.ID]
		if item.Mode == "review" {
			if result.Control != "review" || result.Mutant != "review" || result.Witness != item.Reason {
				return fmt.Errorf("bad review disposition %s", item.ID)
			}
			continue
		}
		want := item.Check
		if item.Mode == "behavior" {
			want = "TestStudentAnswer: contract " + item.ID
		}
		if result.Witness != want {
			return fmt.Errorf("mismatched witness %s", item.ID)
		}
		if result.Control != "passed" || result.Mutant != "killed" {
			return fmt.Errorf("unresolved test %s (%s / %s)", item.ID, result.Control, result.Mutant)
		}
	}
	return nil
}

// Verify checks the signed baseline comparison as well as this edition.
func Verify() error {
	if err := Generate(true); err != nil {
		return err
	}
	c, err := catalogue()
	if err != nil {
		return err
	}
	for _, v := range []string{"1.26.12", "1.27.5"} {
		for _, prior := range []bool{true, false} {
			var r run
			if err = load("evidence/"+fileName(v, prior), &r); err != nil {
				return err
			}
			if err = r.validate(c, v, prior); err != nil {
				return err
			}
		}
	}
	return nil
}

// Run keeps the first output in a fresh working directory. Promotion to a
// measured record requires a successful process and a complete inventory.
func Run(ctx context.Context, v, mode string) error {
	if err := Generate(true); err != nil {
		return err
	}
	c, err := catalogue()
	if err != nil {
		return err
	}
	prior := mode == "--baseline"
	kit := "build/kit"
	if prior {
		kit = "build/rc1-kit"
		for name, want := range map[string]string{
			"bin/gdcs":             "b9e90ba465da760bc82a63e8dda1db751a502000bd18454f60d11f8c2c62d6bb",
			"bin/gdcscheck":        "2df616cc3fb25b5720f9e907053f80f79cad9fe39900c505b9f6ba2df5fa2f99",
			"docs/directives.json": "7c8098bde5d642bb721f8915bed7f5b5044b5673f3b9f0d001fc771bde4bd60e",
		} {
			raw, e := host.Read(kit + "/" + name)
			if e != nil || host.Sum(raw) != want {
				return fmt.Errorf("wrong RC1 input %s", name)
			}
		}
	}
	image, err := adopt.Image(ctx, kit, v)
	if err != nil {
		return err
	}
	src, err := inputs()
	if err != nil {
		return err
	}
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	mounts, err := adopt.Mount(wd)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("build", "attempt-")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 9*time.Minute)
	defer cancel()
	cmd := adopt.Command(ctx)
	cmd.Args = append(cmd.Args, "--cpus=4", "--network=none", "-e", "GOMAXPROCS=4", "-v", exe+":/driver:ro")
	cmd.Args = append(cmd.Args, mounts...)
	cmd.Args = append(cmd.Args, image, "/driver", "inside-mistakes")
	cmd.Stdout = nil
	raw, runErr := cmd.Output()
	file := fileName(v, prior)
	if err = host.Write(filepath.Join(dir, file), raw); err != nil {
		return errors.Join(runErr, err)
	}
	if runErr != nil {
		return fmt.Errorf("see %s: %w", dir, runErr)
	}
	var r run
	if err = contract.Decode(raw, &r); err != nil {
		return err
	}
	r.Inputs = src
	if err = r.validate(c, v, prior); err != nil {
		return err
	}
	output, err := encode(r)
	if err != nil {
		return err
	}
	folder := "build"
	if mode != "" {
		folder = "evidence"
	}
	return host.Write(folder+"/"+file, output)
}
