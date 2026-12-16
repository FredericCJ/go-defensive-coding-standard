// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package diagnostics

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// Verify diagnostic associations independently of the rendering pipeline.
func TestRegisterReferences(t *testing.T) {
	raw, err := os.ReadFile("../../docs/directives.json")
	if err != nil {
		t.Fatal(err)
	}
	var reg struct {
		Directives []struct {
			ID     string
			Checks []string
		}
	}
	if err = json.Unmarshal(raw, &reg); err != nil {
		t.Fatal(err)
	}
	checks := make(map[string][]string)
	for _, row := range reg.Directives {
		checks[row.ID] = row.Checks
	}
	require := func(tool, id string) {
		t.Helper()
		if !slices.Contains(checks[id], tool) {
			t.Errorf("missing %s association for %s", tool, id)
		}
	}
	for tool, id := range defaults {
		require(tool, id)
	}
	for tool, group := range codes {
		for _, id := range group {
			require(tool, id)
		}
	}
}
