// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package publish

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/FredericCJ/go-defensive-coding-standard/v4/internal/contract"
)

// The same entries feed the catalogue, individual web pages, PDF and proof checks.
type book struct {
	Version    string               `json:"version"`
	License    string               `json:"license"`
	Chapters   map[string]*chapter  `json:"chapters"`
	Rules      []*rule              `json:"directives"`
	References map[string]reference `json:"references"`
	Batteries  map[string]string    `json:"batteries"`
	Position   map[string]int       `json:"byid"`
	Examples   []listing            `json:"samples"`
	Counts     map[string]int       `json:"counts"`
	Preview    bool                 `json:"preview"`
	Path       string               `json:"path"`
	order      []string
}

type chapter struct {
	Title        string   `json:"title"`
	Introduction string   `json:"introduction"`
	Example      string   `json:"example"`
	IDs          []string `json:"ids"`
}
type reference struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type risk struct {
	Severity    string `json:"severity"`
	Likelihood  string `json:"likelihood"`
	Remediation string `json:"remediation"`
}

type rule struct {
	ID            string    `json:"id"`
	Section       string    `json:"section"`
	Title         string    `json:"title"`
	Level         string    `json:"level"`
	Verification  string    `json:"verification"`
	Requirement   string    `json:"requirement"`
	Evidence      string    `json:"evidence"`
	References    []string  `json:"references"`
	Applicability string    `json:"applicability"`
	Rationale     string    `json:"rationale"`
	Compliant     string    `json:"compliant"`
	Noncompliant  string    `json:"noncompliant"`
	Checks        []string  `json:"checks"`
	Tests         []string  `json:"tests"`
	Limits        string    `json:"limitations"`
	Deviations    string    `json:"deviations"`
	Revision      string    `json:"revision"`
	Replacements  []string  `json:"replacements"`
	Profiles      []string  `json:"profiles"`
	Kind          string    `json:"kind"`
	Analysis      string    `json:"analysis"`
	Scope         string    `json:"scope"`
	Risk          risk      `json:"risk"`
	Gloss         string    `json:"gloss"`
	Examples      []listing `json:"examples"`
	Related       []string  `json:"related"`
	Controls      []string  `json:"controls"`
	Ancestry      []string  `json:"ancestry"`
	Previous      string    `json:"previous"`
	Next          string    `json:"next"`
	Extra         []string  `json:"extra_checks"`
	Deviation     string    `json:"deviation"`
}

type pair struct {
	Gloss    string
	Language string
	Related  []string
	Context  string
	Bad      example
	Good     example
}

type example struct {
	Context string
	Code    string
	Note    string
	Focus   string
	Reject  string
}

func readJSON(src fs.FS, name string, dst any) error {
	data, err := fs.ReadFile(src, name)
	if err != nil {
		return err
	}
	if err = contract.Decode(data, dst); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func register(src fs.FS) (*book, error) {
	var b book
	if err := readJSON(src, "docs/directives.json", &b); err != nil {
		return nil, err
	}
	if !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-rc\.[0-9]+)?$`).MatchString(b.Version) || len(b.Rules) == 0 {
		return nil, fmt.Errorf("invalid register version or empty register")
	}
	b.Path = "v" + b.Version
	b.Preview = strings.Contains(b.Version, "-rc.")
	b.Position = make(map[string]int, len(b.Rules))
	b.Counts = make(map[string]int)
	codes := regexp.MustCompile(`^[A-Z]{3}-[0-9]{2}$`)
	for i, d := range b.Rules {
		if d == nil || !codes.MatchString(d.ID) {
			return nil, fmt.Errorf("invalid directive %d", i)
		}
		name := d.ID[:3]
		ch := b.Chapters[name]
		if _, dup := b.Position[d.ID]; dup || ch == nil {
			return nil, fmt.Errorf("unrecognized or repeated directive %s", d.ID)
		}
		if len(ch.IDs) == 0 {
			b.order = append(b.order, name)
		}
		if len(b.order) == 0 || name != b.order[len(b.order)-1] {
			return nil, fmt.Errorf("noncontiguous chapter %s", name)
		}
		ch.IDs = append(ch.IDs, d.ID)
		b.Position[d.ID] = i
		if i > 0 {
			prev := b.Rules[i-1]
			prev.Next = d.ID
			d.Previous = prev.ID
		}
		d.Extra = []string{}
		for _, check := range d.Checks {
			if !strings.Contains(strings.ToLower(d.Evidence), strings.ToLower(check)) {
				d.Extra = append(d.Extra, check)
			}
		}
		switch d.Level {
		case "Advisory":
			d.Deviation = "No waiver needed"
		case "Required":
			d.Deviation = "Approval under GOV-02"
		case "Mandatory":
			d.Deviation = "Prohibited"
		default:
			return nil, fmt.Errorf("unknown level in %s", d.ID)
		}
	}
	if len(b.order) != len(b.Chapters) {
		return nil, fmt.Errorf("invalid chapter count")
	}
	if !strings.HasPrefix(b.Version, "2.") {
		if err := b.relations(src); err != nil {
			return nil, err
		}
	}
	return &b, nil
}

// Read only public relationships. Source documents are never publication inputs.
func (b *book) relations(src fs.FS) error {
	var linked struct {
		Migration map[string]struct{ Provisions []string }
	}
	var controls struct {
		Controls []struct {
			ID         string
			Directives []string
		}
	}
	for name, target := range map[string]any{"evidence/lineage/audit.json": &linked, "standard/controls.json": &controls} {
		raw, err := fs.ReadFile(src, name)
		if err != nil {
			return err
		}
		if err = json.Unmarshal(raw, target); err != nil {
			return err
		}
	}
	for _, d := range b.Rules {
		row, ok := linked.Migration[d.ID]
		if !ok {
			return fmt.Errorf("missing ancestry for %s", d.ID)
		}
		d.Ancestry = row.Provisions
		d.Controls = []string{}
		for _, c := range controls.Controls {
			if slices.Contains(c.Directives, d.ID) {
				d.Controls = append(d.Controls, c.ID)
			}
		}
	}
	return nil
}

func (b *book) illustrate(src fs.FS, styles syntax) error {
	const folder = "standard/illustrations"
	files, err := fs.Glob(src, folder+"/*.json")
	if err != nil || len(files) != len(b.order) {
		return fmt.Errorf("incomplete illustrations in %s", folder)
	}
	specification, err := fs.ReadFile(src, "publishing/illustration.yaml")
	if err != nil {
		return err
	}
	var schema any
	if err = contract.YAML(specification, &schema); err != nil {
		return err
	}
	encoded, err := json.Marshal(schema)
	if err != nil {
		return err
	}
	compiled, err := contract.Schema(encoded)
	if err != nil {
		return err
	}
	for _, name := range b.order {
		var pairs map[string]json.RawMessage
		if err = readJSON(src, folder+"/"+name+".json", &pairs); err != nil {
			return err
		}
		ids := b.Chapters[name].IDs
		if len(pairs) != len(ids) {
			return fmt.Errorf("wrong number of illustrations for %s", name)
		}
		for _, id := range ids {
			if err = b.illustrateRule(styles, compiled, id, pairs[id]); err != nil {
				return fmt.Errorf("%s: %w", id, err)
			}
		}
	}
	return nil
}

func (b *book) illustrateRule(styles syntax, schema *jsonschema.Schema, id string, data json.RawMessage) error {
	var shape any
	if err := contract.Decode(data, &shape); err != nil {
		return err
	}
	if err := schema.Validate(shape); err != nil {
		return err
	}
	var p pair
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	if strings.TrimSpace(p.Good.Code) == strings.TrimSpace(p.Bad.Code) || p.Good.Reject != "" {
		return fmt.Errorf("invalid comparison")
	}
	for _, other := range p.Related {
		if _, ok := b.Position[other]; !ok || other == id {
			return fmt.Errorf("invalid related directive %s", other)
		}
	}
	d := b.Rules[b.Position[id]]
	d.Gloss = p.Gloss
	d.Related = append([]string{}, p.Related...)
	b.Counts[p.Language]++
	bad, good := "Noncompliant", "Compliant"
	if d.Level == "Advisory" {
		bad, good = "Discouraged", "Preferred"
	}
	for _, part := range []struct {
		ex            example
		caption, tone string
	}{{p.Bad, bad, "bad"}, {p.Good, good, "good"}} {
		sample, err := styles.listing(part.ex, p.Language, part.caption, part.tone)
		if err != nil {
			return err
		}
		d.Examples = append(d.Examples, sample)
	}
	return nil
}
