// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package lineage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

type migration struct {
	ID         string   `json:"-"`
	Action     string   `json:"action"`
	Previous   *string  `json:"previous_level"`
	Level      string   `json:"level"`
	Profiles   []string `json:"profiles"`
	Provisions []string `json:"provisions"`
}

// transitions preserves directive display order in both machine and print views.
type transitions []migration

// MarshalJSON emits an ordered object keyed by the validated directive IDs.
func (t transitions) MarshalJSON() ([]byte, error) {
	data := []byte{'{'}
	for i, v := range t {
		if i > 0 {
			data = append(data, ',')
		}
		name, err := json.Marshal(v.ID)
		if err != nil {
			return nil, err
		}
		row, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		data = append(data, name...)
		data = append(data, ':')
		data = append(data, row...)
	}
	return append(data, '}'), nil
}

type actions struct {
	Retained int `json:"retained"`
	Revised  int `json:"revised"`
	New      int `json:"new"`
}

type totals struct {
	Direct       int `json:"direct"`
	Adapted      int `json:"adapted"`
	Boundary     int `json:"boundary-specific"`
	Inapplicable int `json:"inapplicable"`
	Gap          int `json:"gap"`
}

func (t totals) total() int { return t.Direct + t.Adapted + t.Boundary + t.Inapplicable + t.Gap }

func (t *totals) count(disposition string) {
	switch disposition {
	case "direct":
		t.Direct++
	case "adapted":
		t.Adapted++
	case "boundary-specific":
		t.Boundary++
	case "inapplicable":
		t.Inapplicable++
	case "gap":
		t.Gap++
	}
}

type report struct {
	Battery   string             `json:"battery"`
	Version   string             `json:"version"`
	Baseline  string             `json:"baseline"`
	Fields    []string           `json:"comparison_fields"`
	Actions   actions            `json:"migration_counts"`
	Migration transitions        `json:"migration"`
	Counts    map[string]*totals `json:"counts"`
	Linked    int                `json:"linked_directives"`
	Rejected  []string           `json:"negative_controls_rejected"`
	Review    json.RawMessage    `json:"comparison"`
	Hash      string             `json:"index_sha256"`
	Scope     string             `json:"scope"`
}

func migrate(row object, prior map[string]original, refs []string) (migration, error) {
	item := migration{ID: key(row, "id"), Level: key(row, "level"), Action: "new", Provisions: refs}
	if item.Provisions == nil {
		item.Provisions = []string{}
	}
	profiles, ok := row["profiles"].([]any)
	if !ok || len(profiles) == 0 {
		return item, errors.New("missing profiles")
	}
	for _, value := range profiles {
		name, valid := value.(string)
		if !valid || name == "" {
			return item, errors.New("malformed profile name")
		}
		item.Profiles = append(item.Profiles, name)
	}
	current, err := policy(row)
	if err != nil {
		return item, err
	}
	if previous, exists := prior[item.ID]; exists {
		item.Previous = &previous.Level
		item.Action = "revised"
		if previous.Digest == current.Digest {
			item.Action = "retained"
		}
	}
	return item, nil
}

func (s study) audit() (report, error) {
	output := report{Battery: "B13", Version: s.Version, Baseline: "2.0.1", Fields: comparison, Hash: s.Digest,
		Scope:  "Structural checks plus a separately recorded private source comparison. No certification.",
		Counts: make(map[string]*totals)}
	prior, err := baseline()
	if err != nil {
		return output, err
	}
	for id := range prior {
		if !s.IDs[id] {
			return output, fmt.Errorf("missing baseline directive %s", id)
		}
	}
	output.Review, err = s.receipt()
	if err != nil {
		return output, err
	}
	output.Rejected, err = s.negative()
	if err != nil {
		return output, err
	}
	reverse := make(map[string][]string)
	for _, name := range editions {
		output.Counts[name] = &totals{}
	}
	for _, p := range s.Index.Provisions {
		output.Counts[p.Source].count(p.Disposition)
		for _, id := range p.Directives {
			reverse[id] = append(reverse[id], p.Source+" "+p.ID)
		}
	}
	output.Linked = len(reverse)
	for _, row := range s.Rules {
		item, entryErr := migrate(row, prior, reverse[key(row, "id")])
		if entryErr != nil {
			return output, entryErr
		}
		switch item.Action {
		case "retained":
			output.Actions.Retained++
		case "revised":
			output.Actions.Revised++
		case "new":
			output.Actions.New++
		}
		output.Migration = append(output.Migration, item)
	}
	return output, nil
}

// Generate validates the public source index and review receipt, then checks
// or regenerates the migration audit and the Markdown crosswalk.
func Generate(check bool) error {
	s, err := load()
	if err != nil {
		return err
	}
	output, err := s.audit()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	doc, err := s.markdown(output)
	if err != nil {
		return err
	}
	if check {
		for _, pair := range []struct {
			path string
			want []byte
		}{{"evidence/lineage/audit.json", data}, {"docs/lineage.md", doc}} {
			got, readErr := checkio.Read(pair.path)
			if readErr != nil {
				return readErr
			}
			if !bytes.Equal(pair.want, got) {
				return fmt.Errorf("stale %s, run gdcsdev lineage", pair.path)
			}
		}
	} else {
		if err = os.WriteFile("evidence/lineage/audit.json", data, 0o600); err != nil {
			return err
		}
		if err = os.WriteFile("docs/lineage.md", doc, 0o600); err != nil {
			return err
		}
	}
	_, err = fmt.Printf("B13 validated %d provisions and %d directives.\n", len(s.Index.Provisions), len(output.Migration))
	return err
}
