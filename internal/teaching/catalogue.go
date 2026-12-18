// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

// Package teaching binds the B34 case catalogue to the register and
// distinguishes observed test outcomes from illustrative review decisions.
package teaching

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/contract"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/host"
	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/novice"
)

// Catalogue records the tested edition and paired exercises.
type Catalogue struct {
	Edition       string        `json:"edition"`
	ChallengeHash string        `json:"challenge_sha256"`
	Cases         []novice.Case `json:"cases"`
}

func load(name string, dst any) error {
	raw, err := host.Read(name)
	if err != nil {
		return err
	}
	return contract.Decode(raw, dst)
}

func encode(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	return append(b, '\n'), err
}

func catalogue() (Catalogue, error) {
	var c Catalogue
	var index struct {
		Version    string
		Directives []struct{ ID string }
	}
	b, err := host.Read("docs/directives.json")
	if err != nil {
		return c, err
	}
	if err = json.Unmarshal(b, &index); err != nil {
		return c, err
	}
	c.Edition = index.Version
	all := map[string]novice.Case{}
	for _, file := range []string{"exec", "review", "frozen"} {
		var group []novice.Case
		if err = load("internal/novice/testdata/"+file+".json", &group); err != nil {
			return c, err
		}
		for _, item := range group {
			if item.Language == "" {
				item.Language = "go"
			}
			if _, used := all[item.ID]; used || item.ID == "" || item.Bad == item.Good || !slices.Contains([]string{"go", "text"}, item.Language) ||
				!slices.Contains([]string{"checker", "behavior", "syntax", "review"}, item.Mode) || (file == "exec") == (item.Mode == "review") {
				return c, fmt.Errorf("invalid or duplicated case %s", item.ID)
			}
			for _, v := range []string{item.Title, item.Mistake, item.Fix, item.Reason, item.Bad, item.Good} {
				if strings.TrimSpace(v) == "" || strings.ContainsAny(v, "\r\x00") {
					return c, fmt.Errorf("malformed case %s", item.ID)
				}
			}
			all[item.ID] = item
		}
	}
	known := map[string]bool{}
	for _, rule := range index.Directives {
		row, ok := all[rule.ID]
		if !ok || row.Rule != rule.ID || row.Holdout {
			return c, fmt.Errorf("missing primary case %s", rule.ID)
		}
		known[rule.ID] = true
		c.Cases = append(c.Cases, row)
		delete(all, rule.ID)
	}
	chapters := map[string]bool{}
	if len(known) != 165 || len(all) != 33 {
		return c, errors.New("unexpected B34 inventory")
	}
	for i := 1; i <= 33; i++ {
		row, ok := all[fmt.Sprintf("H%02d", i)]
		if !ok || !row.Holdout || !known[row.Rule] {
			return c, fmt.Errorf("bad challenge %d", i)
		}
		chapter, _, _ := strings.Cut(row.Rule, "-")
		chapters[chapter] = true
		c.Cases = append(c.Cases, row)
	}
	if len(chapters) != 21 {
		return c, fmt.Errorf("missing challenge chapters: %v", slices.Sorted(maps.Keys(chapters)))
	}
	raw, err := json.Marshal(c.Cases[len(known):])
	c.ChallengeHash = host.Sum(raw)
	return c, err
}

// Generate only publishes the exercise material. Measurements are separate.
func Generate(check bool) error {
	c, err := catalogue()
	if err != nil {
		return err
	}
	data, err := encode(c)
	if err != nil {
		return err
	}
	const file = "docs/mistakes.json"
	if !check {
		return host.Write(file, data)
	}
	other, err := host.Read(file)
	if err != nil {
		return err
	}
	if !bytes.Equal(data, other) {
		return errors.New("stale B34 catalogue")
	}
	return nil
}
