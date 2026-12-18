// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package proof checks rendered content, navigation and accessibility offline.
package proof

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
)

const (
	review  = "build/review/"
	gallery = review + "screens/"
	base    = "/go-defensive-coding-standard/"
)

type model struct {
	chrome     string
	Version    string
	Path       string
	Chapters   map[string]struct{ IDs []string }
	Directives []directive
}

type directive struct {
	ID, Requirement, Gloss, Evidence, Limitations string
	Examples                                      []example
}

type example struct {
	Caption, Language, Note, Tone string
	Rows                          []struct {
		N      int
		Marked bool
		Tokens [][2]string
	}
}

func (ex *example) source(numbered bool) string {
	var lines []string
	for _, row := range ex.Rows {
		var line []string
		if numbered {
			line = append(line, fmt.Sprint(row.N))
		}
		for _, t := range row.Tokens {
			line = append(line, t[1])
		}
		lines = append(lines, strings.Join(line, ""))
	}
	return strings.Join(lines, "\n")
}

// Run validates the two publications and assembles the downloadable review
// directory from a fresh set of outputs. Only public artifacts enter the proof.
func Run(ctx context.Context) (err error) {
	raw, err := host.Read("build/hugo/data/rules.json")
	if err != nil {
		return err
	}
	var data model
	if err = json.Unmarshal(raw, &data); err != nil {
		return err
	}
	if data.Path != "v"+data.Version || !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$`).MatchString(data.Version) || len(data.Directives) == 0 {
		return fmt.Errorf("invalid handbook model")
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	coverage, err := root.ReadFile(review + "coverage.md")
	if err != nil {
		return err
	}
	if !strings.Contains(string(coverage), "GDCS "+data.Version+" editorial coverage") {
		return fmt.Errorf("stale coverage")
	}
	if err = root.RemoveAll("build/review"); err != nil {
		return err
	}
	if err = host.Write(review+"coverage.md", coverage); err != nil {
		return err
	}
	if err = data.browser(ctx); err != nil {
		return err
	}
	if err = data.documents(ctx); err != nil {
		return err
	}
	return pack(root)
}

func pack(root *os.Root) error {
	for _, name := range []string{"SourceCodePro-LICENSE.md", "SourceSans3-LICENSE.md"} {
		body, err := root.ReadFile("build/fonts/" + name)
		if err != nil {
			return err
		}
		if err = host.Write(review+name, body); err != nil {
			return err
		}
	}
	err := fs.WalkDir(root.FS(), "public", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("invalid site file %s", name)
		}
		raw, err := root.ReadFile(name)
		if err != nil {
			return err
		}
		return host.Write(review+"site"+base+strings.TrimPrefix(name, "public/"), raw)
	})
	if err != nil {
		return err
	}
	var sums []string
	err = fs.WalkDir(root.FS(), path.Clean(review), func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		sum, err := host.FileSum(root, name)
		if err != nil {
			return err
		}
		sums = append(sums, sum+"  ./"+strings.TrimPrefix(name, review)+"\n")
		return nil
	})
	if err != nil {
		return err
	}
	return host.Write(review+"SHA256SUMS", []byte(strings.Join(sums, "")))
}
