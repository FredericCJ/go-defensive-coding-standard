// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package register

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"golang.org/x/mod/semver"
)

type chapter struct{ Title, Introduction, Example string }

type reference struct{ Title, URL string }

type directive struct {
	ID, Section, Title, Level, Verification, Requirement, Evidence string
	Applicability, Rationale, Compliant, Noncompliant, Limitations string
	Deviations, Revision, Kind, Analysis, Scope                    string
	References, Checks, Tests, Replacements, Profiles              []string
	Risk                                                           struct{ Severity, Likelihood, Remediation string }
}

type register struct {
	Version, License string
	Chapters         map[string]chapter
	References       map[string]reference
	Batteries        map[string]string
	Directives       []directive
}

type index map[string]directive

func (reg register) validate(linters []string) (index, error) {
	byID := make(index)
	retired := map[string]bool{}
	chapters, batteries, refs, checks := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, d := range reg.Directives {
		if _, seen := byID[d.ID]; seen {
			return nil, fmt.Errorf("duplicate directive %s", d.ID)
		}
		byID[d.ID] = d
		key, _, _ := strings.Cut(d.ID, "-")
		if reg.Chapters[key].Title != d.Section {
			return nil, fmt.Errorf("unmatched chapter for %s", d.ID)
		}
		if semver.Compare("v"+d.Revision, "v"+reg.Version) > 0 {
			return nil, fmt.Errorf("future revision for %s", d.ID)
		}
		if strings.TrimSpace(d.Compliant) == strings.TrimSpace(d.Noncompliant) {
			return nil, fmt.Errorf("identical examples for %s", d.ID)
		}
		chapters[key] = true
		add(retired, d.Replacements)
		add(batteries, d.Tests)
		add(refs, d.References)
		add(checks, d.Checks)
	}
	for id := range retired {
		if _, present := byID[id]; present {
			return nil, fmt.Errorf("cannot replace active directive %s", id)
		}
	}
	runners := strings.Fields("versions bytes gofmt metadata goimports go-mod-tidy go-mod-verify go-build go-test go-test-race govulncheck test-profile gdcscheck")
	for _, field := range []struct {
		name     string
		used     map[string]bool
		declared []string
	}{
		{"chapters", chapters, slices.Collect(maps.Keys(reg.Chapters))},
		{"references", refs, slices.Collect(maps.Keys(reg.References))},
		{"batteries", batteries, slices.Collect(maps.Keys(reg.Batteries))},
		{"checks", checks, slices.Concat(linters, runners)},
	} {
		available := map[string]bool{}
		add(available, field.declared)
		if !maps.Equal(field.used, available) {
			return nil, fmt.Errorf("unknown or unused %s in register", field.name)
		}
	}
	return byID, nil
}

func add(set map[string]bool, values []string) {
	for _, value := range values {
		set[value] = true
	}
}

func validate(sourceData, schema []byte, linters []string) (register, index, error) {
	var reg register
	var model any
	if err := contract.Decode(sourceData, &model); err != nil {
		return reg, nil, err
	}
	if err := contract.Validate(schema, model); err != nil {
		return reg, nil, fmt.Errorf("directive schema: %w", err)
	}
	if err := contract.Decode(sourceData, &reg); err != nil {
		return reg, nil, err
	}
	byID, err := reg.validate(linters)
	return reg, byID, err
}

func enabled(root *os.Root) ([]string, error) {
	config, err := readInput(root, ".golangci.yml")
	if err != nil {
		return nil, err
	}
	var profile struct{ Linters struct{ Enable []string } }
	if err = contract.YAML(config, &profile); err != nil {
		return nil, err
	}
	return profile.Linters.Enable, nil
}

// Generate reads the repository from the working directory. Check mode accepts
// only exact matches and never rewrites a file.
func Generate(check bool) error {
	return GenerateWithDeviations(check, "docs/deviations.csv")
}

// GenerateWithDeviations selects an alternate review register for this invocation.
func GenerateWithDeviations(check bool, path string) error {
	root, err := os.OpenRoot(".")
	if err != nil {
		return err
	}
	return errors.Join(generate(root, path, check), root.Close())
}

func generate(root *os.Root, path string, check bool) error {
	src, err := loadSource(root, "standard/directives.yaml")
	if err != nil {
		return err
	}
	schema, err := loadSource(root, "standard/schema.yaml")
	if err != nil {
		return err
	}
	linters, err := enabled(root)
	if err != nil {
		return err
	}
	reg, ids, err := validate(src.data, schema.data, linters)
	if err != nil {
		return err
	}
	data, err := reviewInput(root, path)
	if err != nil {
		return err
	}
	if err = decisions(data, ids, time.Now().UTC().Format(time.DateOnly)); err != nil {
		return err
	}
	outputs, err := reg.outputs(root, src, schema)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(outputs)) {
		file := "docs/" + name
		if check {
			current, readErr := readInput(root, file)
			if readErr != nil {
				return readErr
			}
			if !bytes.Equal(current, outputs[name]) {
				return fmt.Errorf("stale %s, regenerate the register", file)
			}
		} else if err = publish(root, file, outputs[name]); err != nil {
			return err
		}
	}
	return nil
}

func reviewInput(root *os.Root, path string) ([]byte, error) {
	if filepath.IsLocal(path) {
		return readInput(root, path)
	}
	parent, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	data, readErr := readInput(parent, filepath.Base(path))
	return data, errors.Join(readErr, parent.Close())
}

func publish(root *os.Root, file string, data []byte) error {
	// Refuse existing staging files, including symlinks. Replace only complete files.
	stage := file + ".new"
	out, err := root.OpenFile(stage, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, writeErr := out.Write(data)
	if err = errors.Join(writeErr, out.Close()); err == nil {
		err = root.Rename(stage, file)
	}
	if err != nil {
		return errors.Join(err, root.Remove(stage))
	}
	return nil
}
