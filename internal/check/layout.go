// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package check coordinates the full Git tree scan and per-module jobs.
package check

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/checkio"
)

type module struct {
	language  string
	formatter string
	files     []string
}

func sources(ctx context.Context, root string) ([]string, error) {
	r := checkio.Runner{Dir: root}
	raw, err := r.Output(ctx, "git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for name := range strings.SplitSeq(raw, "\x00") {
		base := filepath.Base(name)
		if !strings.HasSuffix(name, ".go") && !slices.Contains([]string{"go.mod", "go.work", "go.sum", "go.work.sum"}, base) {
			continue
		}
		parts := strings.Split(filepath.Dir(name), "/")
		if slices.Contains(parts, "testdata") || slices.Contains(parts, "vendor") {
			continue
		}
		full := filepath.Join(root, name)
		info, statErr := os.Lstat(full)
		if errors.Is(statErr, os.ErrNotExist) {
			continue
		}
		if statErr != nil {
			return nil, statErr
		}
		resolved, resolveErr := filepath.EvalSymlinks(full)
		if resolveErr != nil || resolved != full || !filepath.IsLocal(name) {
			return nil, fmt.Errorf("symlinked Go input %s", name)
		}
		if info.Mode().IsRegular() {
			set[full] = true
		}
	}
	if len(set) == 0 {
		return nil, errors.New("no Go inputs found")
	}
	return slices.Sorted(maps.Keys(set)), nil
}

func textErrors(data []byte, name string) []string {
	var bad []string
	if bytes.HasPrefix(data, []byte{0xef, 0xbb, 0xbf}) {
		bad = append(bad, "SRC-01 byte order mark")
	}
	if !utf8.Valid(data) {
		bad = append(bad, "SRC-01 invalid UTF-8")
	}
	if bytes.IndexAny(data, "\r\x00") >= 0 {
		bad = append(bad, "SRC-01 CR or NUL byte")
	}
	if len(data) > 0 && (data[len(data)-1] != '\n' || bytes.HasSuffix(data, []byte("\n\n"))) {
		bad = append(bad, "SRC-02 expected one final LF")
	}
	if len(data) == 0 && !strings.HasSuffix(name, ".sum") {
		bad = append(bad, "SRC-02 empty source or manifest")
	}
	return bad
}

func generated(data []byte) bool {
	for line := range bytes.SplitSeq(data, []byte("\n")) {
		if bytes.HasPrefix(line, []byte("// Code generated ")) && bytes.HasSuffix(line, []byte(" DO NOT EDIT.")) {
			return true
		}
		fields := bytes.Fields(line)
		if len(fields) > 0 && string(fields[0]) == "package" {
			return false
		}
	}
	return false
}

func (j *job) moduleInfo(ctx context.Context, dir string) (*module, error) {
	r := checkio.Runner{Dir: dir}
	text, err := r.Output(ctx, "go", "mod", "edit", "-json")
	if err != nil {
		return nil, err
	}
	var manifest struct{ Go string }
	if err = json.Unmarshal([]byte(text), &manifest); err != nil {
		return nil, err
	}
	version := manifest.Go
	if version == "" {
		version = "1.16"
	}
	match := regexp.MustCompile(`^1\.(\d+)(?:\.\d+|(?:beta|rc)\d+)?$`).FindStringSubmatch(version)
	if match == nil {
		return nil, fmt.Errorf("unsupported Go language %q in %s", version, dir)
	}
	minor, err := strconv.Atoi(match[1])
	if err != nil || minor > 27 || (minor == 27 && j.compiler == j.pins.Go[0]) {
		return nil, fmt.Errorf("unsupported Go language %s in %s", version, dir)
	}
	format := j.pins.Go[0]
	if minor == 27 {
		format = j.compiler
	}
	return &module{language: version, formatter: format}, nil
}

func (j *job) layout(ctx context.Context, paths []string) (map[string]*module, error) {
	mods := make(map[string]*module)
	problems := make([]string, 0)
	var files []string
	for _, path := range paths {
		data, err := checkio.Read(path)
		if err != nil {
			return nil, err
		}
		if issues := textErrors(data, path); len(issues) != 0 {
			for _, issue := range issues {
				problems = append(problems, issue+" in "+path)
			}
			continue
		}
		if strings.HasSuffix(path, ".go") {
			files = append(files, path)
			continue
		}
		name := filepath.Base(path)
		if name != "go.mod" && name != "go.work" {
			continue
		}
		r := checkio.Runner{Dir: filepath.Dir(path)}
		text, err := r.Output(ctx, "go", strings.TrimPrefix(name, "go."), "edit", "-print", path)
		if err != nil {
			return nil, err
		}
		if text != string(data) {
			problems = append(problems, "IMP-05 run go "+strings.TrimPrefix(name, "go.")+" edit -fmt in "+path)
		}
		if name == "go.mod" {
			mods[r.Dir] = nil
		}
	}
	if len(problems) != 0 {
		var ids []string
		for _, p := range problems {
			ids = append(ids, strings.Fields(p)[0])
		}
		return nil, newFinding(strings.Join(problems, "\n"), ids...)
	}
	for _, dir := range slices.Sorted(maps.Keys(mods)) {
		m, err := j.moduleInfo(ctx, dir)
		if err != nil {
			return nil, err
		}
		mods[dir] = m
	}
	var orphan []string
	for _, path := range files {
		dir := filepath.Dir(path)
		for mods[dir] == nil && dir != j.root && dir != filepath.Dir(dir) {
			dir = filepath.Dir(dir)
		}
		if m := mods[dir]; m != nil {
			m.files = append(m.files, path)
		} else {
			orphan = append(orphan, path)
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(mods)) {
		m := mods[dir]
		if err := j.format(ctx, dir, m.files, m.formatter, false); err != nil {
			return nil, err
		}
	}
	if err := j.format(ctx, j.root, orphan, j.compiler, false); err != nil {
		return nil, err
	}
	_, err := fmt.Printf("Layout passed for %d files, including %d Go sources.\n", len(paths), len(files))
	return mods, err
}
