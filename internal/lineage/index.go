// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package lineage

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

const misra = "MISRA-C:2025"

var editions = []string{"BARR-C:2018", "CERT-C:2016", misra}
var kinds = []string{"direct", "adapted", "boundary-specific", "inapplicable", "gap"}

// Inventory fingerprints cover sorted identifiers separated by LF, with no
// final LF. A changed source inventory must receive a separate edition review.
var inventories = map[string]string{
	"BARR-C:2018": "b56db34f93e3fc3c84df82f677d1292fd51005ca91493e67cf621075d70dfd24",
	"CERT-C:2016": "790fde531311a09ef6c864c675b426ebdc6894ac7d4df5b59693627479820999",
	misra:         "c6071cf1b9805144b7a87cbeb0110d5d5c53015333ea38b5ae263ff5bff09290",
}

type provision struct {
	Source      string   `json:"source"`
	ID          string   `json:"id"`
	Disposition string   `json:"disposition"`
	Directives  []string `json:"directives"`
	Rationale   string   `json:"rationale"`
}

type index struct {
	Sources    map[string]map[string]string `json:"sources"`
	Provisions []provision                  `json:"provisions"`
}

type study struct {
	Version string
	Rules   []object
	IDs     map[string]bool
	Index   index
	Digest  string
}

func key(row object, name string) string {
	v, ok := row[name].(string)
	if !ok || strings.TrimSpace(v) == "" {
		return ""
	}
	return v
}

func decodeRegister(raw []byte) (string, []object, error) {
	var doc object
	if err := checkio.Decode(raw, &doc); err != nil {
		return "", nil, err
	}
	version := key(doc, "version")
	rows, ok := doc["directives"].([]any)
	if version == "" || !ok || len(rows) == 0 {
		return "", nil, errors.New("missing version or directive list")
	}
	rules := make([]object, 0, len(rows))
	for _, value := range rows {
		row, valid := value.(object)
		if !valid || key(row, "id") == "" {
			return "", nil, errors.New("malformed directive")
		}
		rules = append(rules, row)
	}
	return version, rules, nil
}

func load() (study, error) {
	var s study
	raw, err := checkio.Read("docs/directives.json")
	if err != nil {
		return s, err
	}
	s.Version, s.Rules, err = decodeRegister(raw)
	if err != nil {
		return s, err
	}
	s.IDs = make(map[string]bool)
	for _, row := range s.Rules {
		id := key(row, "id")
		if s.IDs[id] {
			return s, fmt.Errorf("duplicate directive %s", id)
		}
		s.IDs[id] = true
	}
	raw, err = checkio.Read("standard/lineage.json")
	if err != nil {
		return s, err
	}
	if s.Index, err = decodeIndex(raw); err != nil {
		return s, err
	}
	s.Digest = checkio.Sum(raw)
	err = s.Index.validate(s.IDs)
	return s, err
}

func (i index) validate(active map[string]bool) error {
	if len(i.Sources) != len(editions) {
		return errors.New("unexpected lineage editions")
	}
	ids := make(map[string]map[string]bool)
	for _, name := range editions {
		ids[name] = make(map[string]bool)
	}
	for _, p := range i.Provisions {
		if ids[p.Source] == nil || ids[p.Source][p.ID] {
			return fmt.Errorf("unknown edition or duplicate provision %s %s", p.Source, p.ID)
		}
		ids[p.Source][p.ID] = true
		if err := p.validate(active); err != nil {
			return fmt.Errorf("provision %s %s: %w", p.Source, p.ID, err)
		}
	}
	for _, name := range editions {
		source := i.Sources[name]
		keys := []string{"url"}
		status := "publisher-edition"
		if name == misra {
			status = "primary-crosscheck"
			keys = append(keys, "corroboration", "second_index", "disapplied")
		}
		fingerprint := checkio.Sum([]byte(strings.Join(slices.Sorted(maps.Keys(ids[name])), "\n")))
		if inventories[name] != fingerprint || source["status"] != status ||
			strings.TrimSpace(source["title"]) == "" || strings.TrimSpace(source["unit"]) == "" {
			return fmt.Errorf("unrecognized inventory or edition status for %s", name)
		}
		for _, k := range keys {
			if !strings.HasPrefix(source[k], "https://") {
				return fmt.Errorf("missing secure reference %s for %s", k, name)
			}
		}
	}
	return nil
}

func (p provision) validate(active map[string]bool) error {
	pos := slices.Index(kinds, p.Disposition)
	if pos < 0 || p.Directives == nil || (len(p.Directives) > 0) != (pos < 3) {
		return errors.New("invalid disposition or missing targets")
	}
	for n, target := range p.Directives {
		if !active[target] || slices.Contains(p.Directives[:n], target) {
			return errors.New("unknown or duplicated target")
		}
	}
	if utf8.RuneCountInString(strings.TrimSpace(p.Rationale)) < 20 || strings.ContainsAny(p.Rationale, "|\r\n") {
		return errors.New("missing or malformed application rationale")
	}
	return nil
}

func (s study) negative() ([]string, error) {
	rows := s.Index.Provisions
	if len(rows) == 0 {
		return nil, errors.New("no control population")
	}
	controls := []struct {
		name   string
		mutate func(items []provision) []provision
	}{
		{"missing", func(a []provision) []provision { return a[1:] }},
		{"duplicate", func(a []provision) []provision { return append(a, a[0]) }},
		{"renumbered", func(a []provision) []provision { a[0].ID = "1.1.z"; return a }},
		{"unknown-target", func(a []provision) []provision { a[0].Directives = []string{"ZZZ-99"}; return a }},
		{"empty-rationale", func(a []provision) []provision { a[0].Rationale = " "; return a }},
		{"false-gap", func(a []provision) []provision { a[0].Disposition = "gap"; return a }},
		{"missing-target", func(a []provision) []provision { a[0].Disposition = "direct"; a[0].Directives = []string{}; return a }},
		{"unknown-relation", func(a []provision) []provision { a[0].Disposition = "certified"; return a }},
	}
	rejected := make([]string, 0, len(controls))
	for _, tc := range controls {
		candidate := s.Index
		candidate.Provisions = tc.mutate(slices.Clone(rows))
		if candidate.validate(s.IDs) == nil {
			return nil, fmt.Errorf("accepted negative control %s", tc.name)
		}
		rejected = append(rejected, tc.name)
	}
	return rejected, nil
}

// Verify the literal field names before decoding typed rows. The Go struct
// decoder alone accepts case variants as aliases for existing fields.
func decodeIndex(raw []byte) (index, error) {
	var data object
	if err := checkio.Decode(raw, &data); err != nil {
		return index{}, err
	}
	rows, ok := data["provisions"].([]any)
	if len(data) != 2 || data["sources"] == nil || !ok {
		return index{}, errors.New("invalid lineage fields")
	}
	for _, item := range rows {
		row, isObject := item.(object)
		if !isObject || len(row) != 5 {
			return index{}, errors.New("unexpected provision fields")
		}
		for _, name := range []string{"source", "id", "disposition", "directives", "rationale"} {
			if row[name] == nil {
				return index{}, fmt.Errorf("missing provision field %s", name)
			}
		}
	}
	var result index
	err := checkio.Decode(raw, &result)
	return result, err
}
