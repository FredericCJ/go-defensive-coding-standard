// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package diagnostics

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The pinned exporter preserves literal spaces and percent signs and
// reports a start point even for a multiline issue in JSON.
func TestReportIdentities(t *testing.T) {
	const issue = `{"FromLinter":"revive","Text":"exported: missing doc","Pos":{"Filename":"file + %23.go","Line":3,"Column":1},"LineRange":{"From":3,"To":4}}`
	const result = `{"ruleId":"revive","message":{"text":"exported: missing doc"},"locations":[{"physicalLocation":{"artifactLocation":{"uri":"file + %23.go","index":0},"region":{"startLine":3,"startColumn":1}}}]}`
	next := strings.Replace(issue, `"Line":3`, `"Line":5`, 1)
	other := strings.Replace(result, `"startLine":3`, `"startLine":5`, 1)
	for _, tc := range []struct {
		name, issues, results string
		ok                    bool
	}{
		{"ordinary", issue, result, true},
		{"reordered", issue + "," + next, other + "," + result, true},
		{"repeated", issue + "," + issue, result + "," + result, true},
		{"substitution", issue + "," + next, other + "," + other, false},
		{"path", issue, strings.Replace(result, "file", "changed", 1), false},
		{"line", issue, other, false},
		{"column", issue, strings.Replace(result, `"startColumn":1`, `"startColumn":2`, 1), false},
		{"tool", issue, strings.Replace(result, "revive", "govet", 1), false},
		{"message", issue, strings.Replace(result, "missing", "changed", 1), false},
		{"missing", issue, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			prefix := filepath.Join(dir, "out")
			reports := map[string]string{".json": `{"Issues":[` + tc.issues + `]}`, ".sarif": `{"runs":[{"results":[` + tc.results + `]}]}`}
			for suffix, content := range reports {
				if err := os.WriteFile(filepath.Join(dir, "lint"+suffix), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			ids, err := Enrich(dir, prefix)
			if (err == nil) != tc.ok || tc.ok && !slices.Equal(ids, []string{"DOC-01"}) {
				t.Fatalf("ids %v error %v", ids, err)
			}
			for suffix, content := range reports {
				data, readErr := os.ReadFile(filepath.Clean(prefix + ".raw" + suffix))
				if readErr != nil || string(data) != content {
					t.Fatalf("raw report %s: %v", suffix, readErr)
				}
				if _, statErr := os.Stat(prefix + suffix); (statErr == nil) != tc.ok {
					t.Errorf("wrong publication state for %s", suffix)
				}
			}
		})
	}
}
