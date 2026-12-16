// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package register

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

func (reg register) outputs(root *os.Root, src, schema source) (map[string][]byte, error) {
	guide, err := readInput(root, "standard/guide.md")
	if err != nil {
		return nil, err
	}
	lock, err := readInput(root, "tools/toolchain.json")
	if err != nil {
		return nil, err
	}
	intro, err := reg.intro(string(guide), lock)
	if err != nil {
		return nil, err
	}
	rules, err := reg.table(false)
	if err != nil {
		return nil, err
	}
	enforcement, err := reg.table(true)
	if err != nil {
		return nil, err
	}
	return map[string][]byte{
		"directives.json": src.data, "schema.json": schema.data, "standard.md": reg.markdown(intro, src.order),
		"rules.csv": rules, "enforcement.csv": enforcement,
	}, nil
}

func (reg register) intro(guide string, lock []byte) (string, error) {
	var pins struct {
		Go                     []string
		Lint                   string `json:"golangci-lint"`
		Govulncheck, Goimports string
	}
	if err := json.Unmarshal(lock, &pins); err != nil {
		return "", err
	}
	if len(pins.Go) != 2 || pins.Lint == "" || pins.Govulncheck == "" || pins.Goimports == "" {
		return "", errors.New("incomplete tool lock")
	}
	fill := strings.NewReplacer("{version}", reg.Version, "{older}", pins.Go[0], "{newer}", pins.Go[1],
		"{lint}", pins.Lint, "{vuln}", pins.Govulncheck, "{imports}", pins.Goimports,
		"{misra}", reg.References["39"].URL, "{cert}", reg.References["49"].URL, "{barr}", reg.References["50"].URL,
		"{{", "{", "}}", "}")
	return strings.TrimSpace(fill.Replace(guide)), nil
}

func (reg register) markdown(intro string, order map[string][]string) []byte {
	parts := []string{intro}
	for _, key := range order["chapters"] {
		ch := reg.Chapters[key]
		parts = append(parts, "## "+key+" · "+ch.Title, ch.Introduction)
		refs := map[string]bool{}
		for _, d := range reg.Directives {
			if strings.HasPrefix(d.ID, key+"-") {
				parts = append(parts, d.entry())
				add(refs, d.References)
			}
		}
		sources := []string{"Sources"}
		for _, id := range slices.Sorted(maps.Keys(refs)) {
			ref := reg.References[id]
			sources = append(sources, fmt.Sprintf("[%s %s](%s)", id, ref.Title, ref.URL))
		}
		parts = append(parts, ch.Example, strings.Join(sources, " · "))
	}
	var experiments, bibliography []string
	for _, key := range order["batteries"] {
		experiments = append(experiments, "- "+key+" · "+reg.Batteries[key])
	}
	for _, id := range order["references"] {
		ref := reg.References[id]
		bibliography = append(bibliography, fmt.Sprintf("- [%s · %s](%s)", id, ref.Title, ref.URL))
	}
	parts = append(parts, "## Experiment index",
		"The B numbers identify related study areas. Consult the experiment report for the observations, scope and untested cases. A link alone makes no claim that a directive was exercised or satisfied.",
		strings.Join(experiments, "\n"), "## References", strings.Join(bibliography, "\n"))
	return []byte(strings.Join(parts, "\n\n") + "\n")
}

func (d directive) entry() string {
	kind := "Rule"
	if d.Kind == "directive" {
		kind = "Directive"
	}
	return strings.Join([]string{
		"### " + d.ID + " · " + d.Title,
		"**" + d.Level + " · " + d.Verification + "** — " + d.Applicability,
		d.Requirement,
		fmt.Sprintf("**Assessment** — %s · %s · %s · %s. Severity %s, likelihood %s, repair cost %s.",
			kind, d.Scope, d.Analysis, strings.Join(d.Profiles, ", "), d.Risk.Severity, d.Risk.Likelihood, d.Risk.Remediation),
		"**Rationale** — " + d.Rationale,
		"**Example** — " + d.Compliant,
		"**Pitfall** — " + d.Noncompliant,
		"**Evidence** — " + d.Evidence + " · " + strings.Join(d.Tests, ", "),
		"**Limits** — " + d.Limitations,
	}, "\n\n")
}

func (reg register) table(enforcement bool) ([]byte, error) {
	var buf bytes.Buffer
	out := csv.NewWriter(&buf)
	header := "id section title level verification requirement evidence references"
	if enforcement {
		header = "id profiles level kind scope analysis verification checks tests deviations severity likelihood remediation"
	}
	if err := out.Write(strings.Fields(header)); err != nil {
		return nil, err
	}
	for _, d := range reg.Directives {
		row := []string{d.ID, d.Section, d.Title, d.Level, d.Verification, d.Requirement, d.Evidence, strings.Join(d.References, " ")}
		if enforcement {
			row = []string{d.ID, strings.Join(d.Profiles, " "), d.Level, d.Kind, d.Scope, d.Analysis, d.Verification,
				strings.Join(d.Checks, " "), strings.Join(d.Tests, " "), d.Deviations, d.Risk.Severity, d.Risk.Likelihood, d.Risk.Remediation}
		}
		if err := out.Write(row); err != nil {
			return nil, err
		}
	}
	out.Flush()
	return buf.Bytes(), out.Error()
}
