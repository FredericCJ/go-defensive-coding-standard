// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package register

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

func checkout(t *testing.T) *os.Root {
	t.Helper()
	root, err := os.OpenRoot("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := root.Close(); closeErr != nil {
			t.Error(closeErr)
		}
	})
	return root
}

func fixture(t *testing.T, root *os.Root) (register, index, source, source, []string) {
	t.Helper()
	src, err := loadSource(root, "standard/directives.yaml")
	if err != nil {
		t.Fatal(err)
	}
	schema, err := loadSource(root, "standard/schema.yaml")
	if err != nil {
		t.Fatal(err)
	}
	linters, err := enabled(root)
	if err != nil {
		t.Fatal(err)
	}
	reg, ids, err := validate(src.data, schema.data, linters)
	if err != nil {
		t.Fatal(err)
	}
	return reg, ids, src, schema, linters
}

func TestPublicExports(t *testing.T) {
	root := checkout(t)
	if err := generate(root, "docs/deviations.csv", true); err != nil {
		t.Fatal(err)
	}
	reg, ids, src, schema, _ := fixture(t, root)
	reserved := map[string]bool{}
	for key, item := range ids {
		reserved[key] = true
		add(reserved, item.Replacements)
	}
	for _, p := range strings.Fields("SRC FMT IMP NAM DOC API CTL ERR NUM DAT RES CON CTX INP SEC NET SYS DEP TST GOV") {
		for i := 1; i <= 6; i++ {
			if !reserved[fmt.Sprintf("%s-%02d", p, i)] {
				t.Errorf("lost original ID %s-%02d", p, i)
			}
		}
	}
	outputs, err := reg.outputs(root, src, schema)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(bytes.NewReader(outputs["rules.csv"])).ReadAll()
	if err != nil || len(rows) != len(ids)+1 {
		t.Fatalf("invalid rule table: %v", err)
	}
	for i, d := range reg.Directives {
		want := []string{d.ID, d.Section, d.Title, d.Level, d.Verification, d.Requirement, d.Evidence, strings.Join(d.References, " ")}
		if !slices.Equal(rows[i+1], want) {
			t.Fatalf("inconsistent rule table for %s", d.ID)
		}
		if bytes.Count(outputs["standard.md"], []byte("\n### "+d.ID+" · ")) != 1 {
			t.Fatalf("missing or duplicate heading %s", d.ID)
		}
	}
}

func TestRegisterMutations(t *testing.T) {
	root := checkout(t)
	_, _, src, schema, linters := fixture(t, root)
	var original map[string]any
	if err := json.Unmarshal(src.data, &original); err != nil {
		t.Fatal(err)
	}
	rows, ok := original["directives"].([]any)
	if !ok || len(rows) == 0 {
		t.Fatal("empty register")
	}
	first, ok := rows[0].(map[string]any)
	if !ok {
		t.Fatal("expected directive")
	}
	for _, change := range []map[string]any{
		{"id": "SRC-02"}, {"section": "Incorrect"}, {"revision": "9999.0.0"}, {"replacements": []string{"SRC-01"}},
		{"references": []string{"999"}}, {"tests": []string{"B999"}}, {"checks": []string{"missing-linter"}},
		{"checks": []string{}}, {"deviations": "approval-required"}, {"level": "Optional"}, {"rationale": " "},
		{"unrecognized": true}, {"compliant": first["noncompliant"]},
	} {
		bad := maps.Clone(first)
		maps.Copy(bad, change)
		rows[0] = bad
		edited, err := json.Marshal(original)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err = validate(edited, schema.data, linters); err == nil {
			t.Errorf("accepted invalid register %v", change)
		}
	}
}

func TestOrderedSource(t *testing.T) {
	s, err := readSource([]byte("z: ['08', '09']\na: '<&>'\n"))
	if err != nil || string(s.data) != "{\n  \"z\": [\n    \"08\",\n    \"09\"\n  ],\n  \"a\": \"<&>\"\n}\n" {
		t.Fatalf("order or escaping changed: %s %v", s.data, err)
	}
	for _, bad := range []string{"a: b\na: c\n", "x: {a: 0, a: 2}", "---\n{}\n---\n{}", "08: 09", "a: !!binary YQ=="} {
		if _, err = readSource([]byte(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestDecisions(t *testing.T) {
	_, ids, _, _, _ := fixture(t, checkout(t))
	type changes = map[string]string
	probe := func(rows ...changes) error {
		var buf bytes.Buffer
		writer := csv.NewWriter(&buf)
		keys := strings.Split(decisionHeader, ",")
		if err := writer.Write(keys); err != nil {
			t.Fatal(err)
		}
		for _, patch := range rows {
			base := changes{
				"decision_id": "DEV-001", "rule_id": "SYS-01", "classification": "deviation", "commit": strings.Repeat("1", 40),
				"owner": "writer", "approver": "reviewer", "status": "active", "approval_date": "2026-01-01", "expiry_or_trigger": "2026-12-01",
			}
			maps.Copy(base, patch)
			row := make([]string, len(keys))
			for i, k := range keys {
				v, ok := base[k]
				if !ok {
					v = "fixture"
				}
				row[i] = v
			}
			if err := writer.Write(row); err != nil {
				t.Fatal(err)
			}
		}
		writer.Flush()
		if err := writer.Error(); err != nil {
			t.Fatal(err)
		}
		return decisions(buf.Bytes(), ids, "2026-06-01")
	}
	if err := probe(); err != nil {
		t.Fatal(err)
	}
	if err := probe(changes{}, changes{"decision_id": "DEV-002", "rule_id": "SRC-01", "classification": "false-positive"},
		changes{"decision_id": "DEV-003", "status": "closed", "expiry_or_trigger": "2026-03-01"},
		changes{"decision_id": "DEV-004", "expiry_or_trigger": "trigger:adapter replacement"}); err != nil {
		t.Fatal(err)
	}
	for _, patch := range []changes{
		{"approver": " Writer "}, {"owner": "straße", "approver": "STRASSE"}, {"compensating_controls": ""}, {"scope": "  "},
		{"commit": "main"}, {"decision_id": "123"}, {"rule_id": "XXX-01"}, {"rule_id": "GOV-02"}, {"rule_id": "GOV-01"}, {"rule_id": "GOV-06"},
		{"approval_date": "2026-12-01"}, {"approval_date": "2026-02-29"}, {"expiry_or_trigger": "2026-06-01"},
		{"expiry_or_trigger": "2026-05-31"}, {"expiry_or_trigger": "trigger: "}, {"expiry_or_trigger": "never"},
		{"classification": "exemption"}, {"status": "accepted"},
	} {
		if err := probe(patch); err == nil {
			t.Errorf("accepted invalid decision %v", patch)
		}
	}
	if err := probe(changes{}, changes{}); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Errorf("missing duplicate detection: %v", err)
	}
}

func FuzzSource(f *testing.F) {
	for _, seed := range []string{"level: Required\nlevel: Advisory", "labels: ['a', true]", "n: 123", "x: &a [*a]"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 4096 {
			t.Skip()
		}
		out, err := readSource([]byte(raw))
		if err != nil {
			return
		}
		if !json.Valid(out.data) {
			t.Fatal("invalid export accepted")
		}
		again, err := readSource([]byte(raw))
		if err != nil || !bytes.Equal(again.data, out.data) {
			t.Fatal("non-repeatable export")
		}
	})
}
